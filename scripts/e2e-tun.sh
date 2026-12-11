#!/usr/bin/env bash
# Real-TUN end-to-end smoke test for tun-cake.
#
# The test runs entirely inside a throw-away network namespace so it never
# touches the host routing table:
#
#   UDP sender -> TUN (10.99.0.1/24) -> tun-cake Runner -> shaper -> TUN
#
# Packets written back to the TUN are dropped by the isolated namespace (no
# forwarding), so only the daemon's own counters are observed. The sender
# injects at ~2x the configured rate; the checker asserts that the delivered
# byte rate matches the shaper, that a queue builds and drains, and that no
# packet is lost before the shaper.
#
# Requirements: Linux, root (CAP_NET_ADMIN), iproute2, Python 3, /dev/net/tun.
# Usage:
#   sudo scripts/e2e-tun.sh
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
NS="tun-cake-e2e-$$"
TUN="tun-e2e0"
SOCK="$WORK/control.sock"
LOG="$WORK/daemon.log"
CFG="$WORK/config.json"
DPID=""
READY=0

cleanup() {
  if [ -n "$DPID" ]; then
    kill "$DPID" 2>/dev/null || true
    wait "$DPID" 2>/dev/null || true
  fi
  ip netns del "$NS" 2>/dev/null || true
  rm -rf "$WORK"
}
trap cleanup EXIT INT TERM

RATE_BITS=${E2E_RATE_BITS:-8000000}
PACKET_BYTES=${E2E_PACKET_BYTES:-1200}
INJECT_COUNT=${E2E_INJECT_COUNT:-2500}
INJECT_PPS=${E2E_INJECT_PPS:-1667}

case "$RATE_BITS$PACKET_BYTES$INJECT_COUNT$INJECT_PPS" in
  *[!0-9]*|"") die "E2E_* values must be positive integers" ;;
esac
[ "$RATE_BITS" -gt 0 ] && [ "$PACKET_BYTES" -ge 64 ] && \
  [ "$INJECT_COUNT" -gt 0 ] && [ "$INJECT_PPS" -gt 0 ] || \
  die "invalid E2E_* values"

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

# Build a queue large enough that the sender, not the ingress channel, decides
# the offered load. AQM is disabled below so the shaper rate is isolated.
cat >"$CFG" <<'JSON'
{
  "ingress_queue": 8192,
  "limit": 10240,
  "batch_size": 64
}
JSON

log "netns=$NS tun=$TUN rate=${RATE_BITS}bit/s inject=${INJECT_COUNT}x${PACKET_BYTES}B @ ${INJECT_PPS}pps"
ip netns add "$NS"
ip netns exec "$NS" ip tuntap add dev "$TUN" mode tun
ip netns exec "$NS" ip link set dev "$TUN" mtu 1500 up txqueuelen 10000
ip netns exec "$NS" ip addr add 10.99.0.1/24 dev "$TUN"

ip netns exec "$NS" "$BIN" -run \
  -tun "$TUN" \
  -config "$CFG" \
  -rate "$RATE_BITS" \
  -interval 1h -target 1h -ecn=false \
  -socket "$SOCK" \
  -stats-interval 100ms \
  -log-level warn \
  -trace-dir "" >"$LOG" 2>&1 &
DPID=$!

for _ in $(seq 1 100); do
  if "$BIN" status -socket "$SOCK" -json >/dev/null 2>&1; then
    READY=1
    break
  fi
  kill -0 "$DPID" 2>/dev/null || break
  sleep 0.1
done
if [ "$READY" -ne 1 ]; then
  cat "$LOG" >&2 || true
  die "daemon did not publish a status snapshot"
fi

ip netns exec "$NS" python3 - "$SOCK" "$RATE_BITS" "$PACKET_BYTES" "$INJECT_COUNT" "$INJECT_PPS" <<'PY'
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

print("e2e-tun: injected=%d in %.2fs (%.0f pps), delivered=%d packets/%d bytes"
      % (state["sent"], state["elapsed"], offered_pps, delivered_packets, delivered_bytes))
print("e2e-tun: shaped=%.0f B/s (configured %.0f B/s, %+.1f%%), peak backlog=%d B, drops=%d, ingress_drops=%d"
      % (slope, expected_bps, (ratio - 1.0) * 100.0, peak_backlog, drops, ingress))
PY

log "PASS: shaper honoured the configured rate and the queue drained"
