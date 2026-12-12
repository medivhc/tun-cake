#!/usr/bin/env bash
# Real-TUN benchmark: throughput (iperf3), one-way p99 latency and queue drops.
#
# Topology (all inside throw-away network namespaces):
#
#   sender (ns A) -- specific /32 route --> TUN --> tun-cake --> TUN
#        |                                                   |
#        +-- iif tun rule --> veth --> ns B receiver <--------+
#
# The forward direction (A -> B) traverses the TUN and tun-cake. The reverse
# path (B -> A) uses the veth directly, so only one direction is shaped and
# TCP control/ACK traffic still works. Packets written back to the TUN carry a
# local source address, so accept_local=1 is required in ns A.
#
# Usage:
#   sudo BENCH_REPEATS=3 scripts/bench-tun.sh
#   sudo TUNCAKE_BIN=/usr/local/bin/tun-cake BENCH_DURATION=6 scripts/bench-tun.sh
#
# Environment:
#   TUNCAKE_BIN       existing binary (default: build ./cmd/tun-cake)
#   TUNBENCH_BIN      existing tunbench binary (default: build ./scripts/tunbench)
#   BENCH_REPEATS     repetitions per scenario, median is reported (default 3)
#   BENCH_DURATION    iperf3 measurement seconds (default 6)
#   BENCH_LAT_DURATION tunbench measurement seconds (default 10)
#   BENCH_PACKET_SIZE UDP payload bytes (default 1200)
#   BENCH_IPERF_PORT  iperf3 server port (default 5201)
#   KEEP=1            keep the work directory (raw JSON, logs, summary)
#
# Requirements: Linux, root/CAP_NET_ADMIN, iproute2, iperf3, python3, and Go
# unless both TUNCAKE_BIN and TUNBENCH_BIN point at existing binaries.
#
# Reading the result: since P11 the daemon enforces -limit/bufferLimit, so
# overload scenarios drop from the longest queue instead of growing an
# unbounded backlog. Delivered rate should stay near the shaper rate while
# drop% rises and backlog/RSS stay bounded; compare against docs/benchmarks
# §19/§20 for the post-P11 baseline. Daemon drops are read from /status
# snapshots (drops/drop_pct), not from the benchmark's top-level ingress
# counter.
set -euo pipefail

log() { printf 'bench-tun: %s\n' "$*"; }
die() { printf 'bench-tun: ERROR: %s\n' "$*" >&2; exit 1; }

[ "$(id -u)" -eq 0 ] || die "must run as root (TUN + network namespace need CAP_NET_ADMIN)"
[ -e /dev/net/tun ] || die "/dev/net/tun is missing"
for tool in ip python3 iperf3; do
  command -v "$tool" >/dev/null 2>&1 || die "missing required tool: $tool"
done
GO=$(command -v go 2>/dev/null || true)
if [ -z "$GO" ]; then
  for cand in /usr/local/go/bin/go /usr/lib/go/bin/go; do
    if [ -x "$cand" ]; then GO=$cand; break; fi
  done
fi

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
WORK=$(mktemp -d "${TMPDIR:-/tmp}/tun-cake-bench.XXXXXX")
NS_A="tun-cake-bench-a-$$"
NS_B="tun-cake-bench-b-$$"
TUN="tun-bench0"
VETH_A="tb-a-$$"
VETH_B="tb-b-$$"
SOCK="$WORK/control.sock"
CFG="$WORK/config.json"
LOG="$WORK/daemon.log"
RESULTS="$WORK/results.jsonl"
SUMMARY="$WORK/summary.md"
BIN=${TUNCAKE_BIN:-}
TUNBENCH=${TUNBENCH_BIN:-}
DPID=""
SPID=""
RPID=""

BENCH_REPEATS=${BENCH_REPEATS:-3}
BENCH_DURATION=${BENCH_DURATION:-6}
BENCH_LAT_DURATION=${BENCH_LAT_DURATION:-10}
BENCH_PACKET_SIZE=${BENCH_PACKET_SIZE:-1200}
BENCH_IPERF_PORT=${BENCH_IPERF_PORT:-5201}

cleanup() {
  set +e
  [ -n "$RPID" ] && kill "$RPID" 2>/dev/null && wait "$RPID" 2>/dev/null
  [ -n "$SPID" ] && kill "$SPID" 2>/dev/null && wait "$SPID" 2>/dev/null
  stop_daemon
  ip netns del "$NS_A" 2>/dev/null
  ip netns del "$NS_B" 2>/dev/null
  if [ "${KEEP:-0}" = "1" ]; then
    log "work directory kept: $WORK"
  else
    rm -rf "$WORK"
  fi
}
trap cleanup EXIT INT TERM

stop_daemon() {
  if [ -n "$DPID" ]; then
    kill "$DPID" 2>/dev/null || true
    wait "$DPID" 2>/dev/null || true
    DPID=""
  fi
  rm -f "$SOCK"
}

start_daemon() {
  local rate=$1
  local aqm=${2:-on}
  stop_daemon
  cat >"$CFG" <<JSON
{
  "ingress_queue": 32768,
  "limit": 10240,
  "batch_size": 64
}
JSON
  local args=(
    -run -tun "$TUN" -config "$CFG" -rate "$rate"
    -interval 100ms -target 5ms -ecn=false
    -socket "$SOCK" -stats-interval 100ms -log-level warn -trace-dir ""
  )
  if [ "$aqm" = "off" ]; then
    args=(-run -tun "$TUN" -config "$CFG" -rate "$rate"
      -interval 1h -target 1h -ecn=false
      -socket "$SOCK" -stats-interval 100ms -log-level warn -trace-dir "")
  fi
  ip netns exec "$NS_A" "$BIN" "${args[@]}" >"$LOG" 2>&1 &
  DPID=$!
  local i
  for i in $(seq 1 150); do
    if ip netns exec "$NS_A" "$BIN" status -socket "$SOCK" -json >/dev/null 2>&1; then
      return 0
    fi
    kill -0 "$DPID" 2>/dev/null || break
    sleep 0.1
  done
  cat "$LOG" >&2 || true
  die "daemon did not publish a status snapshot"
}

snapshot() {
  local out=$1
  ip netns exec "$NS_A" "$BIN" status -socket "$SOCK" -json >"$out"
}

# read_mem prints "rss_kb peak_rss_kb" for the daemon. VmHWM is the high-water
# mark since the process started, so reading it at the end of a scenario gives
# the peak footprint without a sampling thread.
read_mem() {
  local pid=${1:-$DPID}
  [ -n "$pid" ] && [ -r "/proc/$pid/status" ] || { echo "0 0"; return; }
  awk '/^VmRSS:/{rss=$2} /^VmHWM:/{hwm=$2} END{print rss+0, hwm+0}' "/proc/$pid/status"
}

setup_topology() {
  ip netns add "$NS_A"
  ip netns add "$NS_B"
  ip link add "$VETH_A" type veth peer name "$VETH_B"
  ip link set "$VETH_A" netns "$NS_A"
  ip link set "$VETH_B" netns "$NS_B"

  ip netns exec "$NS_A" ip tuntap add dev "$TUN" mode tun
  ip netns exec "$NS_A" ip link set "$TUN" mtu 1500 up txqueuelen 10000
  ip netns exec "$NS_A" ip addr add 10.99.0.1/24 dev "$TUN"
  ip netns exec "$NS_A" ip addr add 10.99.1.1/24 dev "$VETH_A"
  ip netns exec "$NS_A" ip link set "$VETH_A" up

  ip netns exec "$NS_B" ip addr add 10.99.1.2/24 dev "$VETH_B"
  ip netns exec "$NS_B" ip link set "$VETH_B" up
  ip netns exec "$NS_B" ip link set lo up

  # A -> 10.99.1.2 goes through the TUN. Packets injected by tun-cake come back
  # with iif=$TUN, so policy routing sends those to the veth instead of looping.
  ip netns exec "$NS_A" ip route add 10.99.1.2/32 dev "$TUN"
  ip netns exec "$NS_A" ip rule add iif "$TUN" table 200
  ip netns exec "$NS_A" ip route add 10.99.1.0/24 dev "$VETH_A" table 200
  ip netns exec "$NS_B" ip route add 10.99.0.0/24 via 10.99.1.1 dev "$VETH_B"

  ip netns exec "$NS_A" sh -c '
    echo 1 > /proc/sys/net/ipv4/ip_forward
    for x in all default '"$VETH_A"' '"$TUN"'; do
      echo 0 > /proc/sys/net/ipv4/conf/$x/rp_filter
      echo 1 > /proc/sys/net/ipv4/conf/$x/accept_local
    done
  '
  ip netns exec "$NS_B" sh -c '
    for x in all default '"$VETH_B"'; do
      echo 0 > /proc/sys/net/ipv4/conf/$x/rp_filter
      echo 1 > /proc/sys/net/ipv4/conf/$x/accept_local
    done
  '

  # Fail early if the static topology is broken. The TUN path itself needs the
  # daemon (it reads and writes the device), so only check that the route picks
  # the TUN here; verify_tun_path exercises the full path afterwards.
  ip netns exec "$NS_A" ip route get 10.99.1.2 2>/dev/null | grep -q "dev $TUN" || \
    die "topology check failed: 10.99.1.2 does not route via $TUN"
}

verify_tun_path() {
  # Start an unshaped daemon and confirm the full A -> TUN -> tun-cake -> B
  # path works before running any measurement.
  start_daemon 0 on
  if ! ip netns exec "$NS_A" ping -c 1 -W 2 10.99.1.2 >/dev/null 2>&1; then
    cat "$LOG" >&2 || true
    die "topology check failed: TUN path cannot reach 10.99.1.2"
  fi
  stop_daemon
}

build_binaries() {
  if [ -z "$BIN" ]; then
    BIN="$WORK/tun-cake"
    [ -n "$GO" ] || die "no TUNCAKE_BIN and no Go toolchain"
    log "building $BIN"
    (cd "$ROOT" && "$GO" build -o "$BIN" ./cmd/tun-cake)
  fi
  [ -x "$BIN" ] || die "TUNCAKE_BIN is not executable: $BIN"
  BIN_BYTES=$(stat -c %s "$BIN")
  log "daemon binary: $BIN ($BIN_BYTES bytes)"
  if [ -z "$TUNBENCH" ]; then
    TUNBENCH="$WORK/tunbench"
    [ -n "$GO" ] || die "no Go toolchain to build scripts/tunbench (set TUNBENCH_BIN)"
    (cd "$ROOT" && "$GO" build -o "$TUNBENCH" ./scripts/tunbench)
  fi
  [ -x "$TUNBENCH" ] || die "TUNBENCH_BIN is not executable: $TUNBENCH"
  log "tunbench binary: $TUNBENCH ($(stat -c %s "$TUNBENCH") bytes)"
}

run_iperf() {
  local name=$1 rate=$2 offer_mbps=$3 duration=$4 aqm=${5:-on}
  local before="$WORK/${name}.before.json"
  local after="$WORK/${name}.after.json"
  local json="$WORK/${name}.iperf.json"
  local t0 t1
  start_daemon "$rate" "$aqm"
  snapshot "$before"
  read_mem "$DPID" >"$WORK/${name}.start.mem"

  ip netns exec "$NS_B" timeout 30s iperf3 -s -1 -p "$BENCH_IPERF_PORT" -J \
    >"$WORK/${name}.iperf-server.json" 2>"$WORK/${name}.iperf-server.log" &
  SPID=$!
  sleep 0.4
  t0=$(date +%s%N)
  set +e
  ip netns exec "$NS_A" timeout 30s iperf3 -c 10.99.1.2 \
    -p "$BENCH_IPERF_PORT" -u -b "${offer_mbps}M" -t "$duration" \
    -l "$BENCH_PACKET_SIZE" -J >"$json" 2>"$WORK/${name}.iperf.err"
  local rc=$?
  set -e
  wait "$SPID" 2>/dev/null || true
  SPID=""
  t1=$(date +%s%N)
  snapshot "$after"
  read_mem "$DPID" >"$WORK/${name}.mem"
  stop_daemon

  if [ "$rc" -ne 0 ]; then
    log "WARN: iperf3 $name exited $rc; see $WORK/${name}.iperf.err"
  fi
  python3 - "$name" "$rate" "$offer_mbps" "$BENCH_PACKET_SIZE" "$t0" "$t1" \
    "$before" "$after" "$json" "$WORK/${name}.iperf-server.json" \
    "$WORK/${name}.start.mem" "$WORK/${name}.mem" >>"$RESULTS" <<'PY'
import json, sys

name, rate, offer, size, t0, t1, bp, ap, ip, sp, sm, em = sys.argv[1:13]
rate = int(rate); offer = float(offer); size = int(size)
base_rss = int(open(sm).read().split()[0])
end_rss, peak_rss = (int(x) for x in open(em).read().split()[:2])
elapsed = max((int(t1) - int(t0)) / 1e9, 1e-9)
b = json.load(open(bp)); a = json.load(open(ap))
g0, g1 = b["global"], a["global"]
keys = ("packets", "bytes", "drops", "ecn_marks", "overlimits",
        "ingress_drops", "blue_drops", "buffer_drops", "ack_drops")
d = {k: int(g1[k]) - int(g0[k]) for k in keys}
backlog = sum(int(t["backlog_bytes"]) for t in a.get("tins", []))

def sum_intervals(path):
    doc = json.load(open(path))
    if isinstance(doc, list):
        doc = doc[-1]
    iv = doc.get("intervals") or []
    b = s = 0.0
    lost = pkts = 0
    jitter = 0.0
    for it in iv:
        x = it["sum"]
        b += float(x.get("bytes") or 0)
        s += float(x.get("seconds") or 0)
        lost += int(x.get("lost_packets") or 0)
        pkts += int(x.get("packets") or 0)
        jitter = float(x.get("jitter_ms") or jitter)
    mbps = (b * 8 / s / 1e6) if s > 0 else 0.0
    return mbps, s, lost, pkts, jitter

sent = recv = lost = 0.0
jitter = 0.0
iperf_s = 0.0
try:
    # iperf 3.7 leaves end.sum.bytes at zero on the UDP server; the interval
    # sums are reliable, so aggregate those instead.
    sent = sum_intervals(ip)[0]
    recv, iperf_s, lost_n, pkts_n, jitter = sum_intervals(sp)
    lost = (lost_n / pkts_n * 100.0) if pkts_n else 0.0
except Exception as exc:  # noqa: BLE001
    print(json.dumps({"name": name, "error": "iperf-json: %s" % exc}), flush=True)
    raise SystemExit(0)

enqueued = int(g1.get("classify_hits", 0)) + int(g1.get("classify_misses", 0)) \
    - int(g0.get("classify_hits", 0)) - int(g0.get("classify_misses", 0))
denom = d["packets"] + d["drops"]
drop_pct = (d["drops"] / denom * 100.0) if denom else 0.0
out = {
    "name": name,
    "kind": "throughput",
    "rate_bits": rate,
    "offer_mbps": offer,
    "sender_mbps": round(sent, 2),
    "receiver_mbps": round(recv, 2),
    "delivered_mbps": round(recv, 2),
    "iperf_seconds": round(iperf_s, 3),
    "duration_s": round(elapsed, 2),
    "enqueued": enqueued,
    "packets": d["packets"],
    "drops": d["drops"],
    "drop_pct": round(drop_pct, 3),
    "loss_pct": round(lost, 3),
    "jitter_ms": round(jitter, 3),
    "ingress_drops": d["ingress_drops"],
    "overlimits": d["overlimits"],
    "ecn_marks": d["ecn_marks"],
    "backlog_bytes": backlog,
    "packet_size": size,
    "base_rss_kb": base_rss,
    "end_rss_kb": end_rss,
    "peak_rss_kb": peak_rss,
}
print(json.dumps(out), flush=True)
PY
}

run_latency() {
  local name=$1 rate=$2 offer_mbps=$3 flows=$4 duration=$5
  local before="$WORK/${name}.before.json"
  local after="$WORK/${name}.after.json"
  local send="$WORK/${name}.send.json"
  local recv="$WORK/${name}.recv.json"
  local t0 t1
  start_daemon "$rate" on
  snapshot "$before"
  read_mem "$DPID" >"$WORK/${name}.start.mem"

  ip netns exec "$NS_B" "$TUNBENCH" -mode recv -addr 10.99.1.2:9999 \
    -size "$BENCH_PACKET_SIZE" -idle 2s -timeout 40s \
    -json-out "$recv" >"$WORK/${name}.recv.log" 2>&1 &
  RPID=$!
  sleep 0.4
  t0=$(date +%s%N)
  set +e
  ip netns exec "$NS_A" "$TUNBENCH" -mode send -addr 10.99.1.2:9999 \
    -size "$BENCH_PACKET_SIZE" -mbps "$offer_mbps" -flows "$flows" \
    -warmup 2s -duration "${duration}s" -json-out "$send" \
    >"$WORK/${name}.send.log" 2>&1
  local rc=$?
  set -e
  wait "$RPID" 2>/dev/null || true
  RPID=""
  t1=$(date +%s%N)
  snapshot "$after"
  read_mem "$DPID" >"$WORK/${name}.mem"
  stop_daemon

  if [ "$rc" -ne 0 ]; then
    log "WARN: tunbench $name exited $rc; see $WORK/${name}.send.log"
  fi
  python3 - "$name" "$rate" "$offer_mbps" "$flows" "$t0" "$t1" \
    "$before" "$after" "$send" "$recv" "$WORK/${name}.start.mem" \
    "$WORK/${name}.mem" >>"$RESULTS" <<'PY'
import json, sys

name, rate, offer, flows, t0, t1, bp, ap, sp, rp, sm, em = sys.argv[1:13]
rate = int(rate); offer = float(offer); flows = int(flows)
base_rss = int(open(sm).read().split()[0])
end_rss, peak_rss = (int(x) for x in open(em).read().split()[:2])
elapsed = max((int(t1) - int(t0)) / 1e9, 1e-9)
b = json.load(open(bp)); a = json.load(open(ap))
g0, g1 = b["global"], a["global"]
keys = ("packets", "bytes", "drops", "ecn_marks", "overlimits",
        "ingress_drops", "blue_drops", "buffer_drops", "ack_drops")
d = {k: int(g1[k]) - int(g0[k]) for k in keys}
backlog = sum(int(t["backlog_bytes"]) for t in a.get("tins", []))
try:
    s = json.load(open(sp)); r = json.load(open(rp))
except Exception as exc:  # noqa: BLE001
    print(json.dumps({"name": name, "error": "tunbench-json: %s" % exc}), flush=True)
    raise SystemExit(0)

lat = r.get("latency_ns") or {}
sent = int(s.get("sent") or 0)
received = int(r.get("received") or 0)
denom = d["packets"] + d["drops"]
drop_pct = (d["drops"] / denom * 100.0) if denom else 0.0
loss_pct = ((sent - received) / sent * 100.0) if sent else 0.0
out = {
    "name": name,
    "kind": "latency",
    "rate_bits": rate,
    "offer_mbps": offer,
    "flows": flows,
    "offered_mbps": round(float(s.get("offered_mbps") or 0), 2),
    "received_mbps": round(float(r.get("received_mbps") or 0), 2),
    "sent": sent,
    "received": received,
    "duration_s": round(float(s.get("duration_s") or 0), 2),
    "drop_pct": round(drop_pct, 3),
    "loss_pct": round(loss_pct, 3),
    "drops": d["drops"],
    "ingress_drops": d["ingress_drops"],
    "overlimits": d["overlimits"],
    "ecn_marks": d["ecn_marks"],
    "p50_ms": round(float(lat.get("p50_ns") or 0) / 1e6, 3),
    "p90_ms": round(float(lat.get("p90_ns") or 0) / 1e6, 3),
    "p99_ms": round(float(lat.get("p99_ns") or 0) / 1e6, 3),
    "max_ms": round(float(lat.get("max_ns") or 0) / 1e6, 3),
    "mean_ms": round(float(lat.get("mean_ns") or 0) / 1e6, 3),
    "samples": int(lat.get("samples") or 0),
    "backlog_bytes": backlog,
    "packet_size": int(s.get("packet_size") or 0),
    "base_rss_kb": base_rss,
    "end_rss_kb": end_rss,
    "peak_rss_kb": peak_rss,
}
print(json.dumps(out), flush=True)
PY
}

aggregate() {
  python3 - "$RESULTS" "$SUMMARY" <<'PY'
import json, statistics, sys

raw, out_path = sys.argv[1:3]
rows = []
for line in open(raw):
    line = line.strip()
    if line:
        rows.append(json.loads(line))
if not rows:
    raise SystemExit("no results")
by = {}
for r in rows:
    by.setdefault(r["name"], []).append(r)

def med(name, key):
    vals = [float(r[key]) for r in by[name] if isinstance(r.get(key), (int, float))]
    return statistics.median(vals) if vals else None

def fmt(v, nd=2, suffix=""):
    return "-" if v is None else f"{v:.{nd}f}{suffix}"

lines = []
lines.append("| 场景 | 速率 | 提供 | 交付 | 丢弃 | loss | p50 | p99 | max | backlog | RSS 起/峰 |")
lines.append("|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|")
for name, rs in by.items():
    kind = rs[0].get("kind")
    rate = rs[0].get("rate_bits", 0)
    rate_s = "unlimited" if rate == 0 else f"{rate/1e6:.0f} Mbit"
    offer = med(name, "offer_mbps")
    base_rss = med(name, "base_rss_kb") or 0
    peak_rss = med(name, "peak_rss_kb") or 0
    mem = f"{base_rss/1024:.1f}/{peak_rss/1024:.1f} MiB"
    if kind == "throughput":
        delivered = med(name, "delivered_mbps")
        lines.append(
            f"| {name} | {rate_s} | {fmt(offer)} Mbit | {fmt(delivered)} Mbit | "
            f"{fmt(med(name,'drop_pct'),3)}% | {fmt(med(name,'loss_pct'),3)}% | - | - | - | "
            f"{fmt((med(name,'backlog_bytes') or 0)/1e6)} MB | {mem} |"
        )
    else:
        received = med(name, "received_mbps")
        lines.append(
            f"| {name} | {rate_s} | {fmt(offer)} Mbit | {fmt(received)} Mbit | "
            f"{fmt(med(name,'drop_pct'),3)}% | {fmt(med(name,'loss_pct'),3)}% | "
            f"{fmt(med(name,'p50_ms'),3)} ms | {fmt(med(name,'p99_ms'),3)} ms | "
            f"{fmt(med(name,'max_ms'),3)} ms | "
            f"{fmt((med(name,'backlog_bytes') or 0)/1e6)} MB | {mem} |"
        )
text = "\n".join(lines) + "\n"
open(out_path, "w").write(text)
print(text)
PY
}

log "work=$WORK netns=$NS_A/$NS_B tun=$TUN repeats=$BENCH_REPEATS"
build_binaries
setup_topology
verify_tun_path

: >"$RESULTS"
for rep in $(seq 1 "$BENCH_REPEATS"); do
  log "repeat $rep/$BENCH_REPEATS: throughput"
  run_iperf "iperf-10mbit"    10000000  15   "$BENCH_DURATION"
  run_iperf "iperf-100mbit"   100000000 150  "$BENCH_DURATION"
  run_iperf "iperf-500mbit"   500000000 625  "$BENCH_DURATION"
  run_iperf "iperf-1000mbit"  1000000000 1250 "$BENCH_DURATION"
  run_iperf "iperf-unshaped"  0          2000 "$BENCH_DURATION" off

  log "repeat $rep/$BENCH_REPEATS: latency / drop"
  run_latency "lat-10mbit-light"    10000000  8   1 "$BENCH_LAT_DURATION"
  run_latency "lat-10mbit-overload" 10000000  15  1 "$BENCH_LAT_DURATION"
  run_latency "lat-100mbit-light"   100000000 80  8 "$BENCH_LAT_DURATION"
  run_latency "lat-100mbit-overload" 100000000 150 8 "$BENCH_LAT_DURATION"
done

log "summary"
aggregate
log "daemon binary size: ${BIN_BYTES:-unknown} bytes"
log "raw results: $RESULTS"
if [ "${KEEP:-0}" = "1" ]; then
  log "work directory: $WORK"
fi
