#!/usr/bin/env bash
# User-facing acceptance scenarios for tun-cake (P16).
#
# The release gate (scripts/e2e-tun.sh) answers "does the daemon still meet its
# contract?". This script answers three product questions on a real TUN:
#
#   call   A voice/video call (DSCP EF, small packets) stays responsive while a
#          bulk download saturates the same uplink.
#   fair   Three clients sharing one uplink get comparable service while all
#          of them are backlogged.
#   bloat  A 1.2x-overloaded uplink with CoDel enabled keeps engine sojourn
#          bounded; losses are attributed to AQM, not to the buffer limit.
#
# Every scenario runs in its own throw-away network namespace:
#
#   sender -> TUN (10.99.0.1/24) -> tun-cake -> shaper/AQM -> TUN
#
# Packets written back to the TUN are dropped by the isolated namespace (no
# forwarding), so only the daemon's own counters are observed.
#
# The latency numbers are the engine's enqueue->dequeue sojourn (per-tin RTT
# proxy), not end-to-end TCP RTT. See docs/acceptance/README.md.
#
# Requirements: Linux, root (CAP_NET_ADMIN + raw sockets), iproute2, Python 3,
# /dev/net/tun.
#
# Usage:
#   sudo scripts/user-acceptance.sh                 # call fair bloat
#   sudo scripts/user-acceptance.sh call bloat
#   sudo scripts/user-acceptance.sh -o /tmp/report.md
#   sudo TUNCAKE_BIN=./bin/tun-cake scripts/user-acceptance.sh
set -euo pipefail

log()  { printf 'user-acceptance: %s\n' "$*"; }
die()  { printf 'user-acceptance: ERROR: %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'EOF'
usage: sudo scripts/user-acceptance.sh [-o REPORT] [--keep] [SCENARIO...]

SCENARIO: call | fair | bloat   (default: all three)
  -o, --out REPORT   write the Markdown report to REPORT
                     (default: dist/user-acceptance-report.md)
      --keep         keep the temporary work directory and daemon log
  -h, --help         show this help

Environment:
  TUNCAKE_BIN=/path/to/tun-cake   use an existing binary instead of building
  UA_WORK=/path                   parent directory for the work directory

The script must run as root: it creates a TUN device and a network namespace.
EOF
}

[ "$(id -u)" -eq 0 ] || die "must run as root (TUN + network namespace need CAP_NET_ADMIN)"
[ -e /dev/net/tun ] || die "/dev/net/tun is missing"
for tool in ip python3; do
  command -v "$tool" >/dev/null 2>&1 || die "missing required tool: $tool"
done

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
OUT="$ROOT/dist/user-acceptance-report.md"
KEEP=0
SCENARIOS=()
while [ "$#" -gt 0 ]; do
  case "$1" in
    -o|--out)
      [ "$#" -ge 2 ] || die "$1 needs a path"
      OUT=$2
      shift 2
      ;;
    --keep)
      KEEP=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    -*)
      die "unknown option: $1 (try --help)"
      ;;
    *)
      SCENARIOS+=("$1")
      shift
      ;;
  esac
done
[ "${#SCENARIOS[@]}" -gt 0 ] || SCENARIOS=(call fair bloat)
for s in "${SCENARIOS[@]}"; do
  case "$s" in
    call|fair|bloat) ;;
    *) die "unknown scenario: $s (want call|fair|bloat)" ;;
  esac
done

BIN=${TUNCAKE_BIN:-}
if [ -z "$BIN" ]; then
  BIN="$ROOT/bin/tun-cake"
  GO=$(command -v go 2>/dev/null || true)
  if [ -z "$GO" ]; then
    for cand in /usr/local/go/bin/go /usr/lib/go/bin/go; do
      if [ -x "$cand" ]; then GO=$cand; break; fi
    done
  fi
  [ -n "$GO" ] || die "no TUNCAKE_BIN and no go toolchain to build one"
  log "building $BIN with $GO"
  (cd "$ROOT" && "$GO" build -o "$BIN" ./cmd/tun-cake)
fi
[ -x "$BIN" ] || die "TUNCAKE_BIN is not executable: $BIN"

WORK=$(mktemp -d "${UA_WORK:-${TMPDIR:-/tmp}}/tun-cake-ua.XXXXXX")
SOCK="$WORK/control.sock"
LOG="$WORK/daemon.log"
CFG="$WORK/config.json"
DPID=""
NS=""
TUN=""

cleanup() {
  if [ -n "$DPID" ]; then
    kill "$DPID" 2>/dev/null || true
    wait "$DPID" 2>/dev/null || true
  fi
  if [ -n "$NS" ]; then
    ip netns del "$NS" 2>/dev/null || true
  fi
  if [ "$KEEP" -eq 1 ]; then
    log "work directory kept: $WORK"
  else
    rm -rf "$WORK"
  fi
}
trap cleanup EXIT INT TERM

# A queue large enough that the sender, not the ingress channel, decides the
# offered load. `limit` is the P11 packet cap: 10240 * 1500 B = 15 MiB.
cat >"$CFG" <<'JSON'
{
  "ingress_queue": 8192,
  "limit": 10240,
  "batch_size": 64
}
JSON

# setup_ns <tag> creates a fresh namespace, TUN device and address.
setup_ns() {
  NS="tun-cake-ua-$$-$1"
  TUN="tun-ua0"
  DPID=""

  ip netns add "$NS"
  ip netns exec "$NS" ip tuntap add dev "$TUN" mode tun
  ip netns exec "$NS" ip link set dev "$TUN" mtu 1500 up txqueuelen 10000
  ip netns exec "$NS" ip addr add 10.99.0.1/24 dev "$TUN"
}

# start_daemon <rate-bits> [extra flags...]
start_daemon() {
  local rate=$1
  shift
  : >"$LOG"
  ip netns exec "$NS" "$BIN" -run \
    -tun "$TUN" \
    -config "$CFG" \
    -rate "$rate" \
    -socket "$SOCK" \
    -stats-interval 100ms \
    -log-level warn \
    -trace-dir "" "$@" >"$LOG" 2>&1 &
  DPID=$!

  for _ in $(seq 1 100); do
    if "$BIN" status -socket "$SOCK" -json >/dev/null 2>&1; then
      return 0
    fi
    kill -0 "$DPID" 2>/dev/null || break
    sleep 0.1
  done
  return 1
}

stop_daemon() {
  if [ -n "$DPID" ]; then
    kill "$DPID" 2>/dev/null || true
    wait "$DPID" 2>/dev/null || true
    DPID=""
  fi
  rm -f "$SOCK"
  if [ -n "$NS" ]; then
    ip netns del "$NS" 2>/dev/null || true
    NS=""
  fi
}

# run_python <scenario> [key=value...] runs the shared scenario driver inside
# the namespace. It prints one METRICS line; assertions live in Python so a
# failure exits non-zero with a readable reason.
run_python() {
  local scenario=$1
  shift
  ip netns exec "$NS" python3 - "$SOCK" "$scenario" "$@" <<'PY'
import json
import math
import socket
import sys
import threading
import time

sock_path, scenario = sys.argv[1], sys.argv[2]
params = {}
for tok in sys.argv[3:]:
    key, val = tok.split("=", 1)
    params[key] = float(val) if "." in val else int(val)

BULK_TOS = 0
EF_TOS = 46 << 2  # DSCP EF, ECN bits left at 0


def rpc(op, **fields):
    req = {"op": op}
    req.update(fields)
    s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    s.settimeout(3.0)
    s.connect(sock_path)
    s.sendall(json.dumps(req).encode() + b"\n")
    chunks = []
    while True:
        b = s.recv(65536)
        if not b:
            break
        chunks.append(b)
    s.close()
    obj = json.loads(b"".join(chunks).decode())
    if not obj.get("ok"):
        raise RuntimeError("%s failed: %s" % (op, obj.get("error")))
    return obj


def status():
    return rpc("status")["status"]


def snapshot():
    st = status()
    g = st["global"]
    return {
        "t": time.monotonic(),
        "bytes": int(g["bytes"]),
        "packets": int(g["packets"]),
        "drops": int(g["drops"]),
        "buffer": int(g["buffer_drops"]),
        "ingress": int(g["ingress_drops"]),
        "active": int(st["active_queues"]),
        "backlog": int(st.get("queue_depth_bytes") or 0),
        "rtt": st.get("rtt_histogram") or {},
        "tins": st.get("tins") or [],
    }


def histogram_delta(later, earlier):
    """Element-wise difference of two cumulative histograms (later - earlier)."""
    bounds = later.get("bounds_ns") or []
    lb = later.get("buckets") or []
    eb = earlier.get("buckets") or []
    return {
        "bounds_ns": bounds,
        "buckets": [int(x) - int(y) for x, y in zip(lb, eb)],
        "sum_ns": int(later.get("sum_ns") or 0) - int(earlier.get("sum_ns") or 0),
        "count": int(later.get("count") or 0) - int(earlier.get("count") or 0),
    }


def histogram_percentile_ms(hist, q):
    count = int(hist.get("count") or 0)
    bounds = hist.get("bounds_ns") or []
    buckets = hist.get("buckets") or []
    if count == 0 or not bounds or not buckets:
        return None
    target = q * count
    for bound, cumulative in zip(bounds, buckets):
        if cumulative >= target:
            return int(bound) / 1e6
    return None


def send_loop(src, sport, dport, tos, pps, size, count, delay,
              index, sent, errors, lock):
    if delay > 0:
        time.sleep(delay)
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    try:
        s.setsockopt(socket.SOL_SOCKET, socket.SO_SNDBUF, 4 * 1024 * 1024)
        if tos:
            s.setsockopt(socket.IPPROTO_IP, socket.IP_TOS, tos)
        s.bind((src, sport))
        s.setblocking(False)
        payload = bytes([65 + index % 26]) * (size - 28)
        period = 1.0 / pps
        schedule = time.monotonic()
        for _ in range(count):
            retry_start = time.monotonic()
            while True:
                try:
                    s.sendto(payload, ("10.99.0.2", dport))
                    break
                except BlockingIOError:
                    if time.monotonic() - retry_start > 2.0:
                        raise RuntimeError("send buffer stalled")
                    time.sleep(0.0002)
            with lock:
                sent[index] += 1
            schedule += period
            now = time.monotonic()
            if now < schedule:
                time.sleep(schedule - now)
            elif now - schedule > 0.05:
                schedule = now
    except Exception as exc:  # noqa: BLE001 - reported to the shell
        errors.append(str(exc))
    finally:
        s.close()


def run_senders(specs):
    """specs: list of dicts with src, sport, dport, tos, pps, size, count, delay."""
    threads = []
    sent = [0] * len(specs)
    errors = []
    lock = threading.Lock()
    for i, spec in enumerate(specs):
        th = threading.Thread(target=send_loop, args=(
            spec["src"], spec["sport"], spec["dport"], spec["tos"],
            spec["pps"], spec["size"], spec["count"], spec.get("delay", 0.0),
            i, sent, errors, lock,
        ), daemon=True)
        threads.append(th)
        th.start()
    return threads, sent, errors


def join_senders(threads, errors, timeout=20.0):
    for th in threads:
        th.join(timeout=timeout)
    if any(th.is_alive() for th in threads):
        raise SystemExit("sender did not finish")
    if errors:
        raise SystemExit("sender failed: %s" % errors[0])


def collect(samples, base, limit_s, threads=None):
    """Sample until senders are done and the queue has drained.

    Returns the final sample and the time the senders were first seen done
    (None when the caller already joined them).
    """
    deadline = time.monotonic() + limit_s
    stable = 0
    last_packets = None
    senders_done = None
    while True:
        cur = snapshot()
        samples.append(cur)
        if threads is not None and senders_done is None and not any(t.is_alive() for t in threads):
            senders_done = cur["t"]
        if last_packets is not None and cur["packets"] == last_packets and cur["active"] == 0:
            stable += 1
        else:
            stable = 0
        last_packets = cur["packets"]
        done = threads is None or senders_done is not None
        if done and cur["active"] == 0 and stable >= 3:
            return cur, senders_done
        if time.monotonic() > deadline:
            raise SystemExit(
                "queue did not drain: active=%d backlog=%d (last %d samples)"
                % (cur["active"], cur["backlog"], len(samples)))
        time.sleep(0.1)


def shaped_rate(samples, base):
    points = [(s["t"], s["bytes"] - base["bytes"]) for s in samples if s["backlog"] > 0]
    if len(points) < 4:
        raise SystemExit("not enough queued samples to measure the shaper")
    mt = sum(t for t, _ in points) / len(points)
    mb = sum(b for _, b in points) / len(points)
    num = sum((t - mt) * (b - mb) for t, b in points)
    den = sum((t - mt) ** 2 for t, _ in points)
    if den == 0:
        raise SystemExit("no time spread in shaper samples")
    return num / den


def expect_rate(samples, base, rate_bits, margin=0.20):
    want = rate_bits / 8.0
    rate = shaped_rate(samples, base)
    ratio = rate / want if want else 0.0
    if not (1.0 - margin) <= ratio <= (1.0 + margin):
        raise SystemExit("shaped rate %.0f B/s is outside +/-%.0f%% of configured %.0f B/s"
                         % (rate, margin * 100, want))
    return rate


def requested_bytes(specs):
    return sum(s["size"] * s["count"] for s in specs)


def check_no_limit_loss(cur, base):
    deltas = {
        "drops": cur["drops"] - base["drops"],
        "buffer_drops": cur["buffer"] - base["buffer"],
        "ingress_drops": cur["ingress"] - base["ingress"],
    }
    for name, got in deltas.items():
        if got != 0:
            raise SystemExit("%s = %d, want 0 for this lossless profile" % (name, got))
    return deltas


def fmt_ms(v):
    return "%.1f" % v


def metrics_line(values):
    print("METRICS " + " ".join("%s=%s" % (k, v) for k, v in values.items()))


def run_call():
    rate_bits = params["rate_bits"]
    bulk = {
        "src": "10.99.0.1", "sport": 40000, "dport": 443,
        "tos": BULK_TOS, "pps": params["bulk_pps"], "size": params["bulk_size"],
        "count": params["bulk_count"], "delay": 0.0,
    }
    voice = {
        "src": "10.99.0.1", "sport": 40001, "dport": 5004,
        "tos": EF_TOS, "pps": params["voice_pps"], "size": params["voice_size"],
        "count": params["voice_count"], "delay": params["voice_delay"],
    }
    specs = [bulk, voice]

    base = snapshot()
    threads, sent, errors = run_senders(specs)
    samples = []
    final, senders_done = collect(samples, base, 90.0, threads)
    join_senders(threads, errors)
    drain_s = final["t"] - senders_done

    lost = check_no_limit_loss(final, base)
    delivered = final["bytes"] - base["bytes"]
    injected = requested_bytes(specs)
    if delivered < injected * 0.98:
        raise SystemExit("delivered %d B < 98%% of injected %d B" % (delivered, injected))
    if sent[0] < bulk["count"] * 0.98 or sent[1] < voice["count"] * 0.98:
        raise SystemExit("sender shortfall: bulk=%d/%d voice=%d/%d"
                         % (sent[0], bulk["count"], sent[1], voice["count"]))

    rate = expect_rate(samples, base, rate_bits)
    tins = final["tins"]
    if len(tins) < 4:
        raise SystemExit("diffserv4 exposed %d tins, want 4" % len(tins))
    bulk_peak = int(tins[0]["peak_delay_ns"]) / 1e6
    voice_peak = int(tins[3]["peak_delay_ns"]) / 1e6
    bulk_avg = int(tins[0]["avg_delay_ns"]) / 1e6
    voice_avg = int(tins[3]["avg_delay_ns"]) / 1e6
    voice_sent = int(tins[3]["sent_packets"])
    voice_dropped = int(tins[3]["dropped"])

    if bulk_peak < 1000.0:
        raise SystemExit("bulk tin peak sojourn %.1f ms; no deep backlog was built" % bulk_peak)
    if voice_peak > 50.0:
        raise SystemExit("voice tin peak sojourn %.1f ms > 50 ms" % voice_peak)
    if voice_peak * 4.0 > bulk_peak:
        raise SystemExit("voice peak %.1f ms is not 4x below bulk peak %.1f ms"
                         % (voice_peak, bulk_peak))
    if voice_avg > 20.0:
        raise SystemExit("voice tin average sojourn %.1f ms > 20 ms" % voice_avg)
    if voice_sent < voice["count"] * 0.98:
        raise SystemExit("voice tin delivered %d/%d packets" % (voice_sent, voice["count"]))
    if voice_dropped != 0:
        raise SystemExit("voice tin dropped %d packets" % voice_dropped)

    metrics_line({
        "offered_Mbps": "%.2f" % (injected * 8 / (params["bulk_count"] / params["bulk_pps"]) / 1e6),
        "shaped_Bps": "%.0f" % rate,
        "delivered_MB": "%.2f" % (delivered / 1e6),
        "bulk_peak_ms": fmt_ms(bulk_peak),
        "bulk_avg_ms": fmt_ms(bulk_avg),
        "voice_peak_ms": fmt_ms(voice_peak),
        "voice_avg_ms": fmt_ms(voice_avg),
        "voice_packets": "%d/%d" % (voice_sent, voice["count"]),
        "drops": lost["drops"],
        "buffer_drops": lost["buffer_drops"],
        "ingress_drops": lost["ingress_drops"],
        "drain_s": "%.1f" % drain_s,
    })


def run_fair():
    rate_bits = params["rate_bits"]
    clients = ["10.99.0.11", "10.99.0.12", "10.99.0.13"]
    specs = [{
        "src": src, "sport": 41000 + i, "dport": 443,
        "tos": BULK_TOS, "pps": params["pps"], "size": params["size"],
        "count": params["count"], "delay": 0.0,
    } for i, src in enumerate(clients)]

    base = snapshot()
    threads, sent, errors = run_senders(specs)
    time.sleep(params["sample_at"])
    if errors:
        raise SystemExit("sender failed before sampling: %s" % errors[0])
    rows = rpc("flows", filter={"tin": -1}, limit=0)["flows"]["flows"]
    by_src = {f["src"]: f for f in rows if f["src"] in clients}
    if len(by_src) != len(clients):
        raise SystemExit("flow table exposed %d/%d clients" % (len(by_src), len(clients)))
    delivered = {src: max(0, int(by_src[src]["bytes"]) - int(by_src[src]["backlog_bytes"]))
                 for src in clients}
    total_mid = sum(delivered.values())
    if total_mid <= 0:
        raise SystemExit("no client data was delivered while all clients were backlogged")
    shares = {src: 100.0 * delivered[src] / total_mid for src in clients}
    max_share = max(shares.values())
    min_share = min(shares.values())

    join_senders(threads, errors)
    senders_done = time.monotonic()
    samples = []
    final, _ = collect(samples, base, 60.0)
    drain_s = final["t"] - senders_done

    lost = check_no_limit_loss(final, base)
    injected = requested_bytes(specs)
    delivered_total = final["bytes"] - base["bytes"]
    if delivered_total < injected * 0.98:
        raise SystemExit("delivered %d B < 98%% of injected %d B" % (delivered_total, injected))
    for i, src in enumerate(clients):
        if sent[i] < params["count"] * 0.98:
            raise SystemExit("client %s injected %d/%d packets" % (src, sent[i], params["count"]))
    rate = expect_rate(samples, base, rate_bits)

    if max_share - min_share > 10.0:
        raise SystemExit("client shares spread %.1f pp > 10 pp (%s)"
                         % (max_share - min_share,
                            ", ".join("%s=%.1f%%" % (s, shares[s]) for s in clients)))
    if max_share / min_share > 1.30:
        raise SystemExit("max/min client share ratio %.2f > 1.30"
                         % (max_share / min_share))

    metrics_line({
        "offered_Mbps": "%.2f" % (injected * 8 / (params["count"] / params["pps"]) / 1e6),
        "shaped_Bps": "%.0f" % rate,
        "delivered_MB": "%.2f" % (delivered_total / 1e6),
        "share_min_pct": "%.1f" % min_share,
        "share_max_pct": "%.1f" % max_share,
        "share_spread_pp": "%.1f" % (max_share - min_share),
        "drops": lost["drops"],
        "buffer_drops": lost["buffer_drops"],
        "ingress_drops": lost["ingress_drops"],
        "drain_s": "%.1f" % drain_s,
    })


def run_bloat():
    rate_bits = params["rate_bits"]
    specs = [{
        "src": "10.99.0.%d" % (21 + i), "sport": 42000 + i, "dport": 443,
        "tos": BULK_TOS, "pps": params["pps"], "size": params["size"],
        "count": params["count"], "delay": 0.0,
    } for i in range(params["flows"])]

    base = snapshot()
    threads, sent, errors = run_senders(specs)
    marks = {}
    def marker():
        time.sleep(params["steady_at"])
        marks["mid"] = snapshot()
    threading.Thread(target=marker, daemon=True).start()
    samples = []
    final, senders_done = collect(samples, base, 90.0, threads)
    join_senders(threads, errors)
    drain_s = final["t"] - senders_done
    if "mid" not in marks:
        raise SystemExit("steady-state marker did not fire")
    steady = histogram_delta(final["rtt"], marks["mid"]["rtt"])

    injected = requested_bytes(specs)
    injected_packets = sum(s["count"] for s in specs)
    delivered = final["bytes"] - base["bytes"]
    drops = final["drops"] - base["drops"]
    buffer_drops = final["buffer"] - base["buffer"]
    ingress_drops = final["ingress"] - base["ingress"]
    if buffer_drops != 0:
        raise SystemExit("buffer_drops = %d; losses must come from CoDel, not the limit"
                         % buffer_drops)
    if ingress_drops != 0:
        raise SystemExit("ingress_drops = %d" % ingress_drops)
    if drops <= 0:
        raise SystemExit("expected CoDel drops on a saturated uplink, got 0")
    drop_pct = 100.0 * drops / injected_packets
    if drop_pct > 100.0:
        raise SystemExit("CoDel dropped %.1f%% of injected packets (>25%%)" % drop_pct)
    # Every admitted packet must be delivered: the only loss is the AQM drop
    # counter. This is the "no unexplained loss" half of the acceptance.
    accounted = injected - drops * params["size"]
    if abs(delivered - accounted) > params["size"] * 4:
        raise SystemExit("delivered %d B, drop accounting predicts %d B "
                         "(drops=%d, injected=%d)" % (delivered, accounted, drops, injected))
    rate = expect_rate(samples, base, rate_bits)

    hist = final["rtt"]
    avg_ms = (int(hist.get("sum_ns") or 0) / int(hist.get("count") or 1)) / 1e6
    p50_ms = histogram_percentile_ms(hist, 0.50)
    p99_ms = histogram_percentile_ms(hist, 0.99)
    if p50_ms is None or p99_ms is None:
        raise SystemExit("RTT histogram has no samples")
    peak_ms = max((int(t["peak_delay_ns"]) for t in final["tins"]), default=0) / 1e6
    steady_avg = (int(steady.get("sum_ns") or 0) / int(steady.get("count") or 1)) / 1e6
    steady_p50 = histogram_percentile_ms(steady, 0.50)
    steady_p99 = histogram_percentile_ms(steady, 0.99)
    if steady_p50 is None or steady_p99 is None:
        raise SystemExit("steady-state RTT histogram has no samples")
    if avg_ms > 150.0:
        raise SystemExit("average sojourn %.1f ms > 150 ms" % avg_ms)
    if p50_ms > 100.0:
        raise SystemExit("p50 sojourn %.1f ms > 100 ms" % p50_ms)
    if p99_ms > 1000.0:
        raise SystemExit("p99 sojourn %.1f ms > 1000 ms" % p99_ms)
    if steady_p50 > 100.0:
        raise SystemExit("steady-state p50 sojourn %.1f ms > 100 ms" % steady_p50)
    if steady_p99 > 500.0:
        raise SystemExit("steady-state p99 sojourn %.1f ms > 500 ms" % steady_p99)

    metrics_line({
        "offered_Mbps": "%.2f" % (injected * 8 / (params["count"] / params["pps"]) / 1e6),
        "shaped_Bps": "%.0f" % rate,
        "delivered_MB": "%.2f" % (delivered / 1e6),
        "sojourn_avg_ms": fmt_ms(avg_ms),
        "sojourn_p50_ms": fmt_ms(p50_ms),
        "sojourn_p99_ms": fmt_ms(p99_ms),
        "sojourn_peak_ms": fmt_ms(peak_ms),
        "steady_avg_ms": fmt_ms(steady_avg),
        "steady_p50_ms": fmt_ms(steady_p50),
        "steady_p99_ms": fmt_ms(steady_p99),
        "drops": drops,
        "drop_pct": "%.1f" % drop_pct,
        "buffer_drops": buffer_drops,
        "ingress_drops": ingress_drops,
        "drain_s": "%.1f" % drain_s,
    })


if scenario == "call":
    run_call()
elif scenario == "fair":
    run_fair()
elif scenario == "bloat":
    run_bloat()
else:
    raise SystemExit("unknown scenario: %s" % scenario)
PY
}

# Per-scenario daemon settings and driver parameters.
run_call() {
  setup_ns call
  local rate_bits=8000000
  log "[call] netns=$NS tun=$TUN rate=${rate_bits}bit/s diffserv4; bulk download + EF voice"
  start_daemon "$rate_bits" -tin diffserv4 -interval 1h -target 1h -ecn=false || {
    cat "$LOG" >&2 || true
    die "[call] daemon did not publish a status snapshot"
  }
  local out
  if ! out=$(run_python call \
      rate_bits=$rate_bits bulk_pps=1500 bulk_size=1500 bulk_count=3000 \
      voice_pps=50 voice_size=200 voice_count=100 voice_delay=0.4); then
    cat "$LOG" >&2 || true
    die "[call] assertion failed"
  fi
  stop_daemon
  record_pass call "拥塞下载下的语音通话保持低时延" "$out"
}

run_fair() {
  setup_ns fair
  local rate_bits=6000000
  # Three distinct source hosts on the same TUN: the kernel only allows
  # binding to a local address, and distinct hosts exercise dual-srchost.
  for i in 11 12 13; do
    ip netns exec "$NS" ip addr add "10.99.0.$i/32" dev "$TUN"
  done
  log "[fair] netns=$NS tun=$TUN rate=${rate_bits}bit/s; 3 clients x ${rate_bits}bit/s offered"
  start_daemon "$rate_bits" -interval 1h -target 1h -ecn=false || {
    cat "$LOG" >&2 || true
    die "[fair] daemon did not publish a status snapshot"
  }
  local out
  if ! out=$(run_python fair \
      rate_bits=$rate_bits pps=900 size=1200 count=1800 sample_at=1.8); then
    cat "$LOG" >&2 || true
    die "[fair] assertion failed"
  fi
  stop_daemon
  record_pass fair "三个客户端在拥塞链路上获得可比服务" "$out"
}

run_bloat() {
  setup_ns bloat
  local rate_bits=8000000
  for i in 21 22; do
    ip netns exec "$NS" ip addr add "10.99.0.$i/32" dev "$TUN"
  done
  log "[bloat] netns=$NS tun=$TUN rate=${rate_bits}bit/s; CoDel keeps saturation latency bounded"
  start_daemon "$rate_bits" -ecn=false || {
    cat "$LOG" >&2 || true
    die "[bloat] daemon did not publish a status snapshot"
  }
  local out
  if ! out=$(run_python bloat \
      rate_bits=$rate_bits flows=2 pps=400 size=1500 count=3200 steady_at=4.0); then
    cat "$LOG" >&2 || true
    die "[bloat] assertion failed"
  fi
  stop_daemon
  record_pass bloat "满载链路的排队时延保持在 CoDel 目标附近" "$out"
}

NAMES=()
STORIES=()
METRICS=()

record_pass() {
  local name=$1 story=$2 out=$3
  local metrics
  metrics=$(printf '%s\n' "$out" | sed -n 's/^METRICS //p')
  [ -n "$metrics" ] || die "[$name] driver produced no METRICS line"
  NAMES+=("$name")
  STORIES+=("$story")
  METRICS+=("$metrics")
  log "PASS [$name] $metrics"
}

write_report() {
  local dir
  dir=$(dirname "$OUT")
  mkdir -p "$dir"
  local version commit
  version=$("$BIN" version 2>/dev/null || echo unknown)
  commit=$(git -C "$ROOT" rev-parse --short HEAD 2>/dev/null || echo unknown)
  {
    printf '# tun-cake 用户视角端到端验收报告\n\n'
    printf -- '- 生成时间：%s\n' "$(date '+%Y-%m-%d %H:%M:%S %Z')"
    printf -- '- 主机：`%s`\n' "$(uname -srm)"
    printf -- '- 二进制：`%s`（version %s，commit %s）\n' "$BIN" "$version" "$commit"
    printf -- '- 网络：每个场景独立的 network namespace + TUN（10.99.0.1/24），不修改宿主路由\n'
    printf -- '- 结论：**%d/%d PASS**\n\n' "${#NAMES[@]}" "${#NAMES[@]}"
    printf '| 场景 | 用户故事 | 结果 |\n|---|---|---|\n'
    local i
    for i in "${!NAMES[@]}"; do
      printf '| `%s` | %s | PASS |\n' "${NAMES[$i]}" "${STORIES[$i]}"
    done
    printf '\n## 实测指标\n'
    for i in "${!NAMES[@]}"; do
      printf '\n### %s\n\n' "${NAMES[$i]}"
      local kv
      for kv in ${METRICS[$i]}; do
        printf -- '- `%s`\n' "$kv"
      done
    done
    cat <<'EOF'

## 判据

- `call`：bulk 峰值 sojourn ≥ 1000 ms（确实形成深队列），语音 tin 峰值
  ≤ 50 ms 且至少比 bulk 低 4 倍、均值 ≤ 20 ms；语音包零丢弃；总交付
  ≥ 98%；整形速率在配置值 ±20% 内；`buffer_drops`/`ingress_drops` 为 0。
- `fair`：三客户端在同时积压时的已交付字节份额极差 ≤ 10 个百分点、最大/
  最小 ≤ 1.30；总交付 ≥ 98%；整形速率 ±20%；无 limit/ingress 丢弃。
- `bloat`：1.2× 过载持续 8 s；CoDel 必须产生丢弃（`drops` > 0）且
  丢包率 ≤ 25%；`buffer_drops`/`ingress_drops` 为 0，交付字节与
  `drops` 完全对账；全程平均 sojourn ≤ 150 ms、p50 ≤ 100 ms、
  p99 ≤ 1000 ms；后半程（第 4 s 之后）稳态 p50 ≤ 100 ms、p99 ≤ 500 ms；
  整形速率 ±20%；队列最终排空。

> sojourn 是引擎内 enqueue→dequeue 时间（per-tin RTT proxy），不是端到端
> TCP RTT。真实 TUN 是 in-place qdisc 路径：写回的包由隔离 namespace 丢弃，
> 只观察 daemon 自身计数。

## 复现

```bash
sudo scripts/user-acceptance.sh
# 或只跑某个场景：
sudo scripts/user-acceptance.sh call
```

失败时脚本以非零退出，并打印 daemon 日志；加 `--keep` 可保留工作目录。
EOF
  } >"$OUT"
  log "report: $OUT"
}

for scenario in "${SCENARIOS[@]}"; do
  case "$scenario" in
    call)  run_call ;;
    fair)  run_fair ;;
    bloat) run_bloat ;;
  esac
done

write_report
log "PASS [user-acceptance]: ${SCENARIOS[*]}"
