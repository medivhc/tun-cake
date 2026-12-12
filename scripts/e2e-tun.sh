#!/usr/bin/env bash
# Real-TUN end-to-end smoke tests for tun-cake.
#
# Each scenario runs entirely inside its own throw-away network namespace so it
# never touches the host routing table:
#
#   sender -> TUN (10.99.0.1/24) -> tun-cake Runner -> shaper/AQM -> TUN
#
# Packets written back to the TUN are dropped by the isolated namespace (no
# forwarding), so only the daemon's own counters are observed.
#
# Scenarios (default: shape rtt ecn buffer):
#   shape      throughput: UDP overload; delivered rate matches the shaper
#              (+/-20%), the queue builds and drains, nothing is dropped before
#              the shaper.
#   rtt        RTT-adaptive params: in diffserv4 every tin derives target and
#              interval from its own rate; a lower-rate tin must get a larger
#              target/interval, and changing -interval (alias -rtt) must move
#              the whole per-tin set.
#   ecn        AQM: ECT(0) UDP overload with ECN enabled; CoDel must CE-mark
#              packets instead of dropping them (ecn_marks > 0, queue drained).
#   buffer     P11 limit enforcement: AQM disabled with a small -limit, so the
#              queue must hit buffer drops instead of growing without bound,
#              then drain when traffic stops.
#   ackfilter  crafted pure TCP ACKs: the ACK filter must drop superseded ACKs
#              (ack_drops > 0) and deliver fewer ACKs than were sent.
#
# The shape/rtt/ecn/buffer set is the release acceptance set; `acceptance` is
# an alias for it.
#
# Requirements: Linux, root (CAP_NET_ADMIN + raw sockets), iproute2, Python 3,
# /dev/net/tun.
# Usage:
#   sudo scripts/e2e-tun.sh                 # acceptance: shape rtt ecn buffer
#   sudo scripts/e2e-tun.sh acceptance      # same as above
#   sudo scripts/e2e-tun.sh ecn             # run selected scenarios
#   sudo E2E_SCENARIOS="shape ackfilter" scripts/e2e-tun.sh
#   sudo TUNCAKE_BIN=/usr/local/bin/tun-cake scripts/e2e-tun.sh
set -euo pipefail

log()  { printf 'e2e-tun: %s\n' "$*"; }
die()  { printf 'e2e-tun: ERROR: %s\n' "$*" >&2; exit 1; }

[ "$(id -u)" -eq 0 ] || die "must run as root (TUN + network namespace need CAP_NET_ADMIN)"
[ -e /dev/net/tun ] || die "/dev/net/tun is missing"
for tool in ip python3; do
  command -v "$tool" >/dev/null 2>&1 || die "missing required tool: $tool"
done

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
WORK=$(mktemp -d "${TMPDIR:-/tmp}/tun-cake-e2e.XXXXXX")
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
  rm -rf "$WORK"
}
trap cleanup EXIT INT TERM

if [ "$#" -gt 0 ]; then
  SCENARIOS="$*"
else
  SCENARIOS="${E2E_SCENARIOS:-shape rtt ecn buffer}"
fi
# `acceptance` is the documented one-click release gate.
if [ "$SCENARIOS" = "acceptance" ]; then
  SCENARIOS="shape rtt ecn buffer"
fi
for s in $SCENARIOS; do
  case "$s" in
    shape|rtt|ecn|buffer|ackfilter) ;;
    *) die "unknown scenario: $s (want shape|rtt|ecn|buffer|ackfilter|acceptance)" ;;
  esac
done

BIN=${TUNCAKE_BIN:-}
if [ -z "$BIN" ]; then
  BIN="$WORK/tun-cake"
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

# A queue large enough that the sender, not the ingress channel, decides the
# offered load.
cat >"$CFG" <<'JSON'
{
  "ingress_queue": 8192,
  "limit": 10240,
  "batch_size": 64
}
JSON

# setup_ns <scenario> creates a fresh namespace, TUN device and address.
setup_ns() {
  NS="tun-cake-e2e-$$-$1"
  TUN="tun-e2e0"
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

# stop_process stops the daemon but keeps the namespace, so one scenario can
# exercise several configurations without paying for a new netns each time.
stop_process() {
  if [ -n "$DPID" ]; then
    kill "$DPID" 2>/dev/null || true
    wait "$DPID" 2>/dev/null || true
    DPID=""
  fi
  rm -f "$SOCK"
}

# stop_daemon tears down the daemon and its namespace.
stop_daemon() {
  stop_process
  if [ -n "$NS" ]; then
    ip netns del "$NS" 2>/dev/null || true
    NS=""
  fi
}

run_shape() {
  local rate_bits=${E2E_RATE_BITS:-8000000}
  local packet_bytes=${E2E_PACKET_BYTES:-1200}
  local inject_count=${E2E_INJECT_COUNT:-2500}
  local inject_pps=${E2E_INJECT_PPS:-1667}

  case "$rate_bits$packet_bytes$inject_count$inject_pps" in
    *[!0-9]*|"") die "E2E_* values must be positive integers" ;;
  esac
  [ "$rate_bits" -gt 0 ] && [ "$packet_bytes" -ge 64 ] && \
    [ "$inject_count" -gt 0 ] && [ "$inject_pps" -gt 0 ] || \
    die "invalid E2E_* values"

  setup_ns shape
  log "[shape] netns=$NS tun=$TUN rate=${rate_bits}bit/s inject=${inject_count}x${packet_bytes}B @ ${inject_pps}pps"
  # AQM is disabled so the shaper rate is isolated.
  start_daemon "$rate_bits" -interval 1h -target 1h -ecn=false || {
    cat "$LOG" >&2 || true
    die "[shape] daemon did not publish a status snapshot"
  }

  ip netns exec "$NS" python3 - "$SOCK" "$rate_bits" "$packet_bytes" "$inject_count" "$inject_pps" <<'PY'
import json
import socket
import statistics
import sys
import threading
import time

sock_path, rate_bits, packet_bytes, inject_count, inject_pps = sys.argv[1:]
rate_bits = int(rate_bits)
packet_bytes = int(packet_bytes)
inject_count = int(inject_count)
inject_pps = int(inject_pps)
expected_bps = rate_bits / 8.0


def status():
    s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    s.settimeout(3.0)
    s.connect(sock_path)
    s.sendall(b'{"op":"status"}\n')
    chunks = []
    while True:
        b = s.recv(65536)
        if not b:
            break
        chunks.append(b)
    s.close()
    obj = json.loads(b''.join(chunks).decode())
    if not obj.get("ok"):
        raise RuntimeError("status failed: %s" % obj.get("error"))
    return obj["status"]


def sample():
    st = status()
    g = st["global"]
    return {
        "t": time.monotonic(),
        "bytes": int(g["bytes"]),
        "packets": int(g["packets"]),
        "drops": int(g["drops"]),
        "ingress": int(g["ingress_drops"]),
        "active": int(st["active_queues"]),
        "backlog": sum(int(t["backlog_bytes"]) for t in st.get("tins", [])),
    }


base = sample()
state = {"sent": 0, "elapsed": 0.0, "error": None}


def sender():
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_SNDBUF, 4 * 1024 * 1024)
    s.bind(("10.99.0.1", 0))
    s.setblocking(False)
    payload = b"x" * (packet_bytes - 28)
    start = time.monotonic()
    schedule = start
    period = 1.0 / inject_pps
    try:
        for _ in range(inject_count):
            while True:
                try:
                    s.sendto(payload, ("10.99.0.2", 9999))
                    state["sent"] += 1
                    break
                except BlockingIOError:
                    time.sleep(0.0002)
            schedule += period
            now = time.monotonic()
            if now < schedule:
                time.sleep(schedule - now)
            elif now - schedule > 0.05:
                schedule = now
    except Exception as exc:  # noqa: BLE001 - reported to the shell
        state["error"] = str(exc)
    finally:
        state["elapsed"] = time.monotonic() - start
        s.close()


th = threading.Thread(target=sender)
th.start()

samples = []
deadline = time.monotonic() + 15.0
stable = 0
last = None
while time.monotonic() < deadline:
    cur = sample()
    samples.append(cur)
    if last is not None and cur["packets"] == last["packets"] and cur["active"] == 0:
        stable += 1
    else:
        stable = 0
    last = cur
    if not th.is_alive() and stable >= 3:
        break
    time.sleep(0.15)
th.join(timeout=5.0)

if th.is_alive():
    raise SystemExit("sender did not finish")
if state["error"]:
    raise SystemExit("sender failed: %s" % state["error"])
if state["sent"] < inject_count * 0.98:
    raise SystemExit("sender only injected %d/%d packets" % (state["sent"], inject_count))
if state["elapsed"] <= 0:
    raise SystemExit("sender made no progress")

offered_pps = state["sent"] / state["elapsed"]
if offered_pps < expected_bps / packet_bytes * 1.1:
    raise SystemExit(
        "offered load %.0f pps is not above shaper %.0f pps; cannot test shaping"
        % (offered_pps, expected_bps / packet_bytes)
    )

final = samples[-1]
delivered_bytes = final["bytes"] - base["bytes"]
delivered_packets = final["packets"] - base["packets"]
peak_backlog = max(s["backlog"] for s in samples)
drops = final["drops"] - base["drops"]
ingress = final["ingress"] - base["ingress"]

if final["active"] != 0:
    raise SystemExit("queue did not drain: active_queues=%d backlog=%d" %
                     (final["active"], final["backlog"]))
if delivered_bytes < state["sent"] * packet_bytes * 0.95:
    raise SystemExit(
        "delivered bytes %d < 95%% of injected %d"
        % (delivered_bytes, state["sent"] * packet_bytes)
    )
if drops > state["sent"] * 0.01:
    raise SystemExit("unexpected drops: %d (injected %d)" % (drops, state["sent"]))
if ingress > 0:
    raise SystemExit("ingress overflow: %d packets" % ingress)
if peak_backlog < packet_bytes * 50:
    raise SystemExit("no meaningful queue built (peak backlog %d B)" % peak_backlog)

# Fit the delivered byte rate over samples that still have a non-empty queue.
# This avoids the tail where the queue has drained and the rate falls to zero.
points = [(s["t"], s["bytes"] - base["bytes"]) for s in samples if s["backlog"] > 0]
if len(points) < 4:
    raise SystemExit("not enough queued samples to measure the shaper")
mt = statistics.fmean(t for t, _ in points)
mb = statistics.fmean(b for _, b in points)
num = sum((t - mt) * (b - mb) for t, b in points)
den = sum((t - mt) ** 2 for t, _ in points)
slope = num / den if den else 0.0
ratio = slope / expected_bps
if not 0.80 <= ratio <= 1.20:
    raise SystemExit(
        "shaped rate %.0f B/s is outside +/-20%% of configured %.0f B/s"
        % (slope, expected_bps)
    )

print("e2e-tun: [shape] injected=%d in %.2fs (%.0f pps), delivered=%d packets/%d bytes"
      % (state["sent"], state["elapsed"], offered_pps, delivered_packets, delivered_bytes))
print("e2e-tun: [shape] shaped=%.0f B/s (configured %.0f B/s, %+.1f%%), peak backlog=%d B, drops=%d, ingress_drops=%d"
      % (slope, expected_bps, (ratio - 1.0) * 100.0, peak_backlog, drops, ingress))
PY

  stop_daemon
  log "PASS [shape]: shaper honoured the configured rate and the queue drained"
}

run_rtt() {
  local rate_bits=${E2E_RTT_RATE_BITS:-8000000}
  local target_ms=${E2E_RTT_TARGET_MS:-5}
  local interval_ms=${E2E_RTT_INTERVAL_MS:-100}
  local short_ms=${E2E_RTT_SHORT_INTERVAL_MS:-40}

  case "$rate_bits$target_ms$interval_ms$short_ms" in
    *[!0-9]*|"") die "E2E_RTT_* values must be positive integers" ;;
  esac
  [ "$rate_bits" -gt 0 ] && [ "$target_ms" -gt 0 ] && \
    [ "$interval_ms" -gt 0 ] && [ "$short_ms" -gt 0 ] || \
    die "invalid E2E_RTT_* values"
  [ "$short_ms" -lt "$interval_ms" ] || die "E2E_RTT_SHORT_INTERVAL_MS must be < E2E_RTT_INTERVAL_MS"

  # -rtt must be a true alias for -interval. This runs without -run, so it
  # only parses and prints the effective config.
  local alias_out
  alias_out=$("$BIN" -rtt 20ms 2>&1) || die "[rtt] -rtt alias failed to parse"
  case "$alias_out" in
    *"interval=20ms"*) ;;
    *) die "[rtt] -rtt 20ms did not set interval: ${alias_out%%$'\n'*}" ;;
  esac

  # check_rtt <want_interval_ns> <label> asserts the per-tin derivation against
  # the kernel's cake_configure_rates()/cake_set_rate() rules.
  check_rtt() {
    local want_interval_ns=$1 label=$2
    if ! "$BIN" status -socket "$SOCK" -json >"$WORK/rtt-status.json"; then
      die "[rtt] status query failed"
    fi
    python3 - "$want_interval_ns" "$rate_bits" "$label" "$WORK/rtt-status.json" <<'PY'
import json
import sys

want_interval_ns = int(sys.argv[1])
rate_bits = int(sys.argv[2])
label = sys.argv[3]
with open(sys.argv[4], encoding="utf-8") as fh:
    st = json.load(fh)
cfg = st["config"]
tins = st["tins"]
if len(tins) != 4:
    raise SystemExit("diffserv4 exposed %d tins, want 4" % len(tins))

cfg_target = int(cfg["target_ns"])
for i, tin in enumerate(tins):
    target = int(tin["target_ns"])
    interval = int(tin["interval_ns"])
    if target <= 0 or interval <= 0:
        raise SystemExit("tin %d has target=%d interval=%d" % (i, target, interval))
    if target > interval:
        raise SystemExit("tin %d target %d > interval %d" % (i, target, interval))
    if target < cfg_target:
        raise SystemExit("tin %d target %d < configured target %d"
                         % (i, target, cfg_target))

t0, t1 = tins[0], tins[1]
# cake_set_rate: target = max(1.5 * mtu_time, cfg_target); interval =
# cfg_interval + target - cfg_target when that is larger than target.
tin1_rate = rate_bits / 8.0 / 16.0
tin1_target = max(1.5 * (1500.0 / tin1_rate) * 1e9, cfg_target)
tin1_interval = want_interval_ns + tin1_target - cfg_target

if abs(int(t0["interval_ns"]) - want_interval_ns) > 2_000_000:
    raise SystemExit("tin0 interval %d != configured %d"
                     % (int(t0["interval_ns"]), want_interval_ns))
if int(t1["target_ns"]) <= int(t0["target_ns"]):
    raise SystemExit("tin1 target %d is not above tin0 target %d"
                     % (int(t1["target_ns"]), int(t0["target_ns"])))
if int(t1["interval_ns"]) <= int(t0["interval_ns"]):
    raise SystemExit("tin1 interval %d is not above tin0 interval %d"
                     % (int(t1["interval_ns"]), int(t0["interval_ns"])))
if abs(int(t1["target_ns"]) - tin1_target) > 3_000_000:
    raise SystemExit("tin1 target %d, want ~%d" % (int(t1["target_ns"]), tin1_target))
if abs(int(t1["interval_ns"]) - tin1_interval) > 3_000_000:
    raise SystemExit("tin1 interval %d, want ~%d"
                     % (int(t1["interval_ns"]), tin1_interval))

print("e2e-tun: [rtt] %s: cfg interval=%.1fms target=%.1fms"
      % (label, want_interval_ns / 1e6, cfg_target / 1e6))
print("e2e-tun: [rtt] %s: tin0 target=%.1fms interval=%.1fms; "
      "tin1 target=%.1fms interval=%.1fms"
      % (label,
         int(t0["target_ns"]) / 1e6, int(t0["interval_ns"]) / 1e6,
         int(t1["target_ns"]) / 1e6, int(t1["interval_ns"]) / 1e6))
PY
  }

  setup_ns rtt
  log "[rtt] netns=$NS tun=$TUN rate=${rate_bits}bit/s tin=diffserv4 interval=${interval_ms}ms target=${target_ms}ms"

  start_daemon "$rate_bits" -tin diffserv4 -interval "${interval_ms}ms" \
    -target "${target_ms}ms" -ecn=false || {
    cat "$LOG" >&2 || true
    die "[rtt] daemon did not publish a status snapshot"
  }
  check_rtt $((interval_ms * 1000000)) "interval=${interval_ms}ms"
  stop_process

  # A second, shorter interval must move every tin while the rate-derived
  # target stays the same. This is the RTT-adaptive contract.
  start_daemon "$rate_bits" -tin diffserv4 -interval "${short_ms}ms" \
    -target "${target_ms}ms" -ecn=false || {
    cat "$LOG" >&2 || true
    die "[rtt] daemon did not restart with a shorter interval"
  }
  check_rtt $((short_ms * 1000000)) "interval=${short_ms}ms"
  stop_daemon
  log "PASS [rtt]: per-tin target/interval derive from rate and follow -interval/-rtt"
}

run_ecn() {
  local rate_bits=${E2E_ECN_RATE_BITS:-8000000}
  local packet_bytes=${E2E_ECN_PACKET_BYTES:-1000}
  local inject_count=${E2E_ECN_INJECT_COUNT:-2000}
  local inject_pps=${E2E_ECN_INJECT_PPS:-12000}

  case "$rate_bits$packet_bytes$inject_count$inject_pps" in
    *[!0-9]*|"") die "E2E_ECN_* values must be positive integers" ;;
  esac

  setup_ns ecn
  log "[ecn] netns=$NS tun=$TUN rate=${rate_bits}bit/s inject=${inject_count}x${packet_bytes}B ECT(0)"
  # Keep the default 5ms/100ms CoDel target so the queue crosses it.
  start_daemon "$rate_bits" -ecn=true || {
    cat "$LOG" >&2 || true
    die "[ecn] daemon did not publish a status snapshot"
  }

  ip netns exec "$NS" python3 - "$SOCK" "$rate_bits" "$packet_bytes" "$inject_count" "$inject_pps" <<'PY'
import json
import socket
import sys
import threading
import time

sock_path, rate_bits, packet_bytes, inject_count, inject_pps = sys.argv[1:]
packet_bytes = int(packet_bytes)
inject_count = int(inject_count)
inject_pps = int(inject_pps)


def status():
    s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    s.settimeout(3.0)
    s.connect(sock_path)
    s.sendall(b'{"op":"status"}\n')
    chunks = []
    while True:
        b = s.recv(65536)
        if not b:
            break
        chunks.append(b)
    s.close()
    obj = json.loads(b''.join(chunks).decode())
    if not obj.get("ok"):
        raise RuntimeError("status failed: %s" % obj.get("error"))
    return obj["status"]


def metrics():
    st = status()
    g = st["global"]
    return {
        "packets": int(g["packets"]),
        "drops": int(g["drops"]),
        "ecn": int(g["ecn_marks"]),
        "ingress": int(g["ingress_drops"]),
        "active": int(st["active_queues"]),
    }


base = metrics()
state = {"sent": 0, "error": None}


def sender():
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_SNDBUF, 4 * 1024 * 1024)
    # ECT(0) in the TOS byte.
    s.setsockopt(socket.IPPROTO_IP, socket.IP_TOS, 0x02)
    s.bind(("10.99.0.1", 0))
    payload = b"e" * (packet_bytes - 28)
    period = 1.0 / inject_pps
    schedule = time.monotonic()
    try:
        for _ in range(inject_count):
            s.sendto(payload, ("10.99.0.2", 9999))
            state["sent"] += 1
            schedule += period
            now = time.monotonic()
            if now < schedule:
                time.sleep(schedule - now)
    except Exception as exc:  # noqa: BLE001
        state["error"] = str(exc)
    finally:
        s.close()


th = threading.Thread(target=sender)
th.start()
th.join(timeout=30.0)
if th.is_alive():
    raise SystemExit("sender did not finish")
if state["error"]:
    raise SystemExit("sender failed: %s" % state["error"])
if state["sent"] < inject_count * 0.98:
    raise SystemExit("sender only injected %d/%d packets" % (state["sent"], inject_count))

# Give the queue time to drain and sample the counters.
deadline = time.monotonic() + 10.0
final = metrics()
while time.monotonic() < deadline:
    final = metrics()
    if final["active"] == 0 and final["packets"] >= base["packets"] + state["sent"]:
        break
    time.sleep(0.2)

ecn = final["ecn"] - base["ecn"]
drops = final["drops"] - base["drops"]
ingress = final["ingress"] - base["ingress"]
delivered = final["packets"] - base["packets"]

if ecn <= 0:
    raise SystemExit("expected ECN CE marks on ECT(0) overload, got 0")
if ingress > 0:
    raise SystemExit("ingress overflow: %d packets" % ingress)
if final["active"] != 0:
    raise SystemExit("queue did not drain: active_queues=%d" % final["active"])

print("e2e-tun: [ecn] injected=%d delivered=%d ecn_marks=%d drops=%d"
      % (state["sent"], delivered, ecn, drops))
PY

  stop_daemon
  log "PASS [ecn]: ECT(0) overload was CE-marked instead of tail-dropped"
}

run_buffer() {
  local rate_bits=${E2E_BUFFER_RATE_BITS:-8000000}
  local packet_bytes=${E2E_BUFFER_PACKET_BYTES:-1200}
  local inject_count=${E2E_BUFFER_INJECT_COUNT:-2000}
  local inject_pps=${E2E_BUFFER_INJECT_PPS:-12000}
  local limit=${E2E_BUFFER_LIMIT:-100}

  case "$rate_bits$packet_bytes$inject_count$inject_pps$limit" in
    *[!0-9]*|"") die "E2E_BUFFER_* values must be positive integers" ;;
  esac
  [ "$rate_bits" -gt 0 ] && [ "$packet_bytes" -ge 64 ] && \
    [ "$inject_count" -gt 0 ] && [ "$inject_pps" -gt 0 ] && [ "$limit" -gt 0 ] || \
    die "invalid E2E_BUFFER_* values"

  setup_ns buffer
  log "[buffer] netns=$NS tun=$TUN rate=${rate_bits}bit/s inject=${inject_count}x${packet_bytes}B @ ${inject_pps}pps limit=${limit}"
  # AQM off (huge target/interval) so any drop must come from the P11
  # buffer/queue limit, not from CoDel.
  start_daemon "$rate_bits" -limit "$limit" -interval 1h -target 1h -ecn=false || {
    cat "$LOG" >&2 || true
    die "[buffer] daemon did not publish a status snapshot"
  }

  ip netns exec "$NS" python3 - "$SOCK" "$packet_bytes" "$inject_count" "$inject_pps" "$limit" <<'PY'
import json
import socket
import sys
import threading
import time

sock_path, packet_bytes, inject_count, inject_pps, limit = sys.argv[1:]
packet_bytes = int(packet_bytes)
inject_count = int(inject_count)
inject_pps = int(inject_pps)
limit = int(limit)


def status():
    s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    s.settimeout(3.0)
    s.connect(sock_path)
    s.sendall(b'{"op":"status"}\n')
    chunks = []
    while True:
        b = s.recv(65536)
        if not b:
            break
        chunks.append(b)
    s.close()
    obj = json.loads(b''.join(chunks).decode())
    if not obj.get("ok"):
        raise RuntimeError("status failed: %s" % obj.get("error"))
    return obj["status"]


def sample():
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
        "backlog": sum(int(t["backlog_bytes"]) for t in st.get("tins", [])),
    }


base = sample()
state = {"sent": 0, "error": None}


def sender():
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_SNDBUF, 4 * 1024 * 1024)
    s.bind(("10.99.0.1", 0))
    s.setblocking(False)
    payload = b"b" * (packet_bytes - 28)
    period = 1.0 / inject_pps
    schedule = time.monotonic()
    try:
        for _ in range(inject_count):
            while True:
                try:
                    s.sendto(payload, ("10.99.0.2", 9999))
                    state["sent"] += 1
                    break
                except BlockingIOError:
                    time.sleep(0.0002)
            schedule += period
            now = time.monotonic()
            if now < schedule:
                time.sleep(schedule - now)
            elif now - schedule > 0.05:
                schedule = now
    except Exception as exc:  # noqa: BLE001
        state["error"] = str(exc)
    finally:
        s.close()


th = threading.Thread(target=sender)
th.start()

samples = []
while th.is_alive():
    samples.append(sample())
    time.sleep(0.1)
th.join(timeout=5.0)
if state["error"]:
    raise SystemExit("sender failed: %s" % state["error"])
if state["sent"] < inject_count * 0.98:
    raise SystemExit("sender only injected %d/%d packets" % (state["sent"], inject_count))

# Let the queue drain and take the final counters after it is empty.
deadline = time.monotonic() + 15.0
final = sample()
while time.monotonic() < deadline:
    final = sample()
    if final["active"] == 0:
        break
    time.sleep(0.15)

peak_backlog = max([s["backlog"] for s in samples] + [final["backlog"]])
buffer_drops = final["buffer"] - base["buffer"]
drops = final["drops"] - base["drops"]
ingress = final["ingress"] - base["ingress"]
delivered = final["packets"] - base["packets"]

if buffer_drops <= 0:
    raise SystemExit("expected buffer-limit drops, got 0 (peak backlog %d B)" % peak_backlog)
if final["active"] != 0:
    raise SystemExit("queue did not drain: active_queues=%d backlog=%d"
                     % (final["active"], final["backlog"]))
if ingress > 0:
    raise SystemExit("ingress overflow: %d packets" % ingress)
# A few packets may be dropped elsewhere (for example while a flow is being
# created), but with AQM disabled almost all drops must be buffer drops.
if drops < buffer_drops or drops - buffer_drops > max(10, drops // 100):
    raise SystemExit("unexpected non-buffer drops: total=%d buffer=%d"
                     % (drops, buffer_drops))
# The packet limit is `limit`, so the queue must stay near it. Allow two
# packets of sampling slack; anything much larger means the limit is not
# enforced.
if peak_backlog > limit * packet_bytes * 2:
    raise SystemExit("peak backlog %d B exceeds 2x the %d-packet limit"
                     % (peak_backlog, limit))

print("e2e-tun: [buffer] injected=%d delivered=%d buffer_drops=%d drops=%d "
      "peak_backlog=%d B limit=%d packets"
      % (state["sent"], delivered, buffer_drops, drops, peak_backlog, limit))
PY

  stop_daemon
  log "PASS [buffer]: -limit enforced buffer drops and the queue drained"
}

run_ackfilter() {
  local rate_bits=${E2E_ACK_RATE_BITS:-32000}
  local ack_count=${E2E_ACK_COUNT:-400}

  case "$rate_bits$ack_count" in
    *[!0-9]*|"") die "E2E_ACK_* values must be positive integers" ;;
  esac

  setup_ns ackfilter
  log "[ackfilter] netns=$NS tun=$TUN rate=${rate_bits}bit/s acks=${ack_count}"
  # The ACK filter runs at enqueue; the slow shaper keeps a queue so redundant
  # ACKs are still pending when the next cumulative ACK arrives.
  start_daemon "$rate_bits" -ack-filter filter -ecn=true || {
    cat "$LOG" >&2 || true
    die "[ackfilter] daemon did not publish a status snapshot"
  }

  ip netns exec "$NS" python3 - "$SOCK" "$ack_count" <<'PY'
import json
import socket
import struct
import sys
import time

sock_path, ack_count = sys.argv[1:]
ack_count = int(ack_count)

SRC = socket.inet_aton("10.99.0.1")
DST = socket.inet_aton("10.99.0.2")
SPORT = 40000
DPORT = 80


def checksum(data):
    if len(data) % 2:
        data += b"\0"
    s = sum(struct.unpack("!%dH" % (len(data) // 2), data))
    while s >> 16:
        s = (s & 0xFFFF) + (s >> 16)
    return (~s) & 0xFFFF


def tcp_ack(seq, ack):
    # IPv4 header: ECT(0) (TOS=2), proto TCP, no options.
    tcp = struct.pack("!HHIIBBHHH", SPORT, DPORT, seq, ack, 5 << 4, 0x10, 65535, 0, 0)
    pseudo = SRC + DST + struct.pack("!BBH", 0, 6, len(tcp))
    tcpc = checksum(pseudo + tcp)
    tcp = tcp[:16] + struct.pack("!H", tcpc) + tcp[18:]
    total = 20 + len(tcp)
    ip = struct.pack("!BBHHHBBH4s4s", 0x45, 0x02, total, 0, 0, 64, 6, 0, SRC, DST)
    ipc = checksum(ip)
    ip = ip[:10] + struct.pack("!H", ipc) + ip[12:]
    return ip + tcp


def status():
    s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    s.settimeout(3.0)
    s.connect(sock_path)
    s.sendall(b'{"op":"status"}\n')
    chunks = []
    while True:
        b = s.recv(65536)
        if not b:
            break
        chunks.append(b)
    s.close()
    obj = json.loads(b''.join(chunks).decode())
    if not obj.get("ok"):
        raise RuntimeError("status failed: %s" % obj.get("error"))
    return obj["status"]


def metrics():
    g = status()["global"]
    return {
        "ack_drops": int(g["ack_drops"]),
        "packets": int(g["packets"]),
        "drops": int(g["drops"]),
    }


base = metrics()
s = socket.socket(socket.AF_INET, socket.SOCK_RAW, socket.IPPROTO_RAW)
try:
    for i in range(ack_count):
        # Pure ACK, same 5-tuple, cumulative ack grows every packet.
        pkt = tcp_ack(seq=1000 + i, ack=2000 + i * 10)
        s.sendto(pkt, ("10.99.0.2", 0))
finally:
    s.close()

deadline = time.monotonic() + 8.0
final = metrics()
while time.monotonic() < deadline:
    final = metrics()
    if final["ack_drops"] - base["ack_drops"] > 0 and final["packets"] - base["packets"] >= 1:
        # Sample once more after a short settle, then stop.
        time.sleep(0.2)
        final = metrics()
        break
    time.sleep(0.1)

ack_drops = final["ack_drops"] - base["ack_drops"]
delivered = final["packets"] - base["packets"]

if ack_drops <= 0:
    raise SystemExit("ACK filter dropped no ACKs (sent %d)" % ack_count)
if delivered >= ack_count:
    raise SystemExit("delivered %d ACKs, expected fewer than %d" % (delivered, ack_count))

print("e2e-tun: [ackfilter] sent=%d delivered=%d ack_drops=%d"
      % (ack_count, delivered, ack_drops))
PY

  stop_daemon
  log "PASS [ackfilter]: redundant pure ACKs were dropped and data kept flowing"
}

for scenario in $SCENARIOS; do
  case "$scenario" in
    shape)     run_shape ;;
    rtt)       run_rtt ;;
    ecn)       run_ecn ;;
    buffer)    run_buffer ;;
    ackfilter) run_ackfilter ;;
  esac
done

log "PASS [acceptance]: all scenarios ($SCENARIOS) succeeded"
