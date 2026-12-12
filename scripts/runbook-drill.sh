#!/usr/bin/env bash
# One-click RUNBOOK drill for tun-cake.
#
# Exercises the operational paths documented in docs/RUNBOOK.md inside a
# throw-away network namespace and writes a markdown report:
#
#   install/config validation  -> bad target must be rejected with exit 2/1
#   start + control plane      -> status/flows JSON, version, snapshot age
#   HTTP observability         -> /healthz, /metrics, /status
#   overload observability     -> packets increase, backlog/ECN/drops visible
#   stale socket recovery      -> SIGKILL, then restart removes the stale socket
#   SIGTERM shutdown           -> exits cleanly within 15s
#   restart/rollback path      -> start again with a saved config, health OK
#
# Usage:
#   sudo scripts/runbook-drill.sh
#   sudo TUNCAKE_BIN=/usr/local/bin/tun-cake scripts/runbook-drill.sh
#   sudo DRILL_OUT=/tmp/drill.md scripts/runbook-drill.sh
#
# Environment:
#   TUNCAKE_BIN       existing binary (default: build ./cmd/tun-cake)
#   DRILL_OUT         report path (default: dist/runbook-drill-report.md)
#   DRILL_RATE_BITS   shaper rate (default: 8000000)
#   DRILL_KEEP       1 = keep the work directory (logs, configs)
#
# Requirements: Linux, root/CAP_NET_ADMIN, iproute2, Python 3, /dev/net/tun,
# and Go unless TUNCAKE_BIN points at an existing binary.
set -euo pipefail

log() { printf 'runbook-drill: %s\n' "$*"; }
die() { printf 'runbook-drill: ERROR: %s\n' "$*" >&2; exit 1; }

[ "$(id -u)" -eq 0 ] || die "must run as root (TUN + network namespace need CAP_NET_ADMIN)"
[ -e /dev/net/tun ] || die "/dev/net/tun is missing"
for tool in ip python3; do
  command -v "$tool" >/dev/null 2>&1 || die "missing required tool: $tool"
done

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
WORK=$(mktemp -d "${TMPDIR:-/tmp}/tun-cake-drill.XXXXXX")
OUT=${DRILL_OUT:-"$ROOT/dist/runbook-drill-report.md"}
LOGS="$WORK/logs"
NS="tun-cake-drill-$$"
TUN="tun-drill0"
SOCK="$WORK/control.sock"
LOG="$WORK/daemon.log"
CFG="$WORK/restart.json"
RATE=${DRILL_RATE_BITS:-8000000}
mkdir -p "$LOGS" "$(dirname "$OUT")"
REPORT="$WORK/report.md"
RESULTS=()
FAILED=0
DPID=""
PORT=""

cleanup() {
  set +e
  if [ -n "$DPID" ]; then
    kill "$DPID" 2>/dev/null
    wait "$DPID" 2>/dev/null
  fi
  ip netns del "$NS" 2>/dev/null
  if [ "${DRILL_KEEP:-0}" = "1" ]; then
    log "work directory kept: $WORK"
  else
    rm -rf "$WORK"
  fi
}
trap cleanup EXIT INT TERM

record() {
  local status=$1 name=$2 detail=$3
  RESULTS+=("$status|$name|$detail")
  printf 'runbook-drill: %-4s %-24s %s\n' "$status" "$name" "$detail"
  [ "$status" = "PASS" ] || FAILED=1
}

# run_check <name> <shell function>; the function writes evidence to
# $LOGS/<name>.log and returns non-zero on failure.
run_check() {
  local name=$1 fn=$2 detail="" rc=0
  log "==> $name"
  # Run in the current shell: checks update DPID/PORT/etc. and those must
  # survive into the following checks (a pipeline would fork a subshell).
  "$fn" >"$LOGS/$name.log" 2>&1 || rc=$?
  detail=$(tail -n 1 "$LOGS/$name.log" || true)
  if [ "$rc" -eq 0 ]; then
    record PASS "$name" "${detail:-ok}"
  else
    record FAIL "$name" "${detail:-failed (see $LOGS/$name.log)}"
  fi
}

setup_ns() {
  ip netns add "$NS"
  ip netns exec "$NS" ip link set dev lo up
  ip netns exec "$NS" ip tuntap add dev "$TUN" mode tun
  ip netns exec "$NS" ip link set dev "$TUN" mtu 1500 up txqueuelen 10000
  ip netns exec "$NS" ip addr add 10.99.0.1/24 dev "$TUN"
  PORT=$(python3 - <<'PY'
import socket
s = socket.socket()
s.bind(("127.0.0.1", 0))
print(s.getsockname()[1])
s.close()
PY
)
}

status_json() { "$BIN" status -socket "$SOCK" -json; }
flows_json() { "$BIN" flows -socket "$SOCK" -json; }

start_daemon() {
  : >"$LOG"
  ip netns exec "$NS" "$BIN" -run \
    -tun "$TUN" -rate "$RATE" -socket "$SOCK" \
    -metrics-listen "127.0.0.1:$PORT" \
    -stats-interval 100ms -log-level warn -trace-dir "" "$@" >"$LOG" 2>&1 &
  DPID=$!
  for _ in $(seq 1 100); do
    if status_json >/dev/null 2>&1; then
      return 0
    fi
    kill -0 "$DPID" 2>/dev/null || break
    sleep 0.1
  done
  return 1
}

stop_daemon() {
  if [ -n "$DPID" ]; then
    kill -TERM "$DPID" 2>/dev/null || true
    wait "$DPID" 2>/dev/null || true
    DPID=""
  fi
  rm -f "$SOCK"
}

http_get() {
  ip netns exec "$NS" python3 - "$1" <<'PY'
import sys
import urllib.request

with urllib.request.urlopen(sys.argv[1], timeout=3) as resp:
    if resp.status != 200:
        raise SystemExit("HTTP %d" % resp.status)
    sys.stdout.write(resp.read().decode("utf-8", "replace"))
PY
}

check_config_reject() {
  local out rc
  set +e
  out=$("$BIN" -interval 100ms -target 200ms 2>&1)
  rc=$?
  set -e
  printf '%s\n' "$out" | head -n 3
  [ "$rc" -ne 0 ] || { echo "bad config exited 0"; return 1; }
  printf '%s' "$out" | grep -q "exceeds interval" || {
    echo "missing 'exceeds interval' in output"
    return 1
  }
  echo "rejected target>interval with exit $rc"
}

check_status_flows() {
  local sj fj
  sj=$(status_json) || { echo "status failed"; return 1; }
  fj=$(flows_json) || { echo "flows failed"; return 1; }
  python3 - "$sj" "$fj" "$DPID" <<'PY'
import json
import sys

st = json.loads(sys.argv[1])
flows = json.loads(sys.argv[2])
pid = int(sys.argv[3])
if not st.get("version"):
    raise SystemExit("status version is empty")
if int(st.get("pid", 0)) != pid:
    raise SystemExit("status pid %s != daemon %d" % (st.get("pid"), pid))
if not st.get("config", {}).get("tun"):
    raise SystemExit("status config.tun is empty")
if not st.get("tins"):
    raise SystemExit("status has no tins")
if "snapshot_at" not in st:
    raise SystemExit("status has no snapshot_at")
if "total" not in flows or "flows" not in flows:
    raise SystemExit("flows payload is incomplete")
print("version=%s pid=%d tins=%d flows=%d"
      % (st["version"], pid, len(st["tins"]), flows["total"]))
PY
}

check_http() {
  local health metrics status
  health=$(http_get "http://127.0.0.1:$PORT/healthz") || { echo "/healthz failed"; return 1; }
  metrics=$(http_get "http://127.0.0.1:$PORT/metrics") || { echo "/metrics failed"; return 1; }
  status=$(http_get "http://127.0.0.1:$PORT/status") || { echo "/status failed"; return 1; }
  printf '%s' "$health" | grep -q "ok" || { echo "/healthz body: $health"; return 1; }
  for key in tun_cake_up tun_cake_packets_total tun_cake_queue_depth_packets \
             tun_cake_drop_ratio tun_cake_rtt_seconds; do
    printf '%s' "$metrics" | grep -q "^$key" || {
      echo "/metrics missing $key"
      return 1
    }
  done
  printf '%s' "$status" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert d.get("version")' || {
    echo "/status is not a versioned JSON payload"
    return 1
  }
  echo "healthz=ok metrics=5 keys status=json"
}

check_overload() {
  ip netns exec "$NS" python3 - "$SOCK" <<'PY'
import json
import socket
import sys
import threading
import time

sock_path = sys.argv[1]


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
        raise RuntimeError(obj.get("error"))
    return obj["status"]


def sample():
    st = status()
    g = st["global"]
    return {
        "packets": int(g["packets"]),
        "drops": int(g["drops"]),
        "ecn": int(g["ecn_marks"]),
        "backlog": sum(int(t["backlog_bytes"]) for t in st.get("tins", [])),
        "active": int(st["active_queues"]),
    }


base = sample()
state = {"sent": 0}


def sender():
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_SNDBUF, 4 * 1024 * 1024)
    s.setsockopt(socket.IPPROTO_IP, socket.IP_TOS, 0x02)  # ECT(0)
    s.bind(("10.99.0.1", 0))
    payload = b"d" * 972
    period = 1.0 / 12000
    schedule = time.monotonic()
    try:
        for _ in range(1500):
            s.sendto(payload, ("10.99.0.2", 9999))
            state["sent"] += 1
            schedule += period
            now = time.monotonic()
            if now < schedule:
                time.sleep(schedule - now)
    finally:
        s.close()


th = threading.Thread(target=sender)
th.start()
peak_backlog = 0
while th.is_alive():
    cur = sample()
    peak_backlog = max(peak_backlog, cur["backlog"])
    time.sleep(0.05)
th.join()

deadline = time.monotonic() + 15.0
final = sample()
while time.monotonic() < deadline:
    final = sample()
    if final["active"] == 0:
        break
    time.sleep(0.15)

delivered = final["packets"] - base["packets"]
marks = final["ecn"] - base["ecn"]
drops = final["drops"] - base["drops"]
if delivered <= 0:
    raise SystemExit("no packets delivered")
if marks + drops <= 0:
    raise SystemExit("neither ECN marks nor drops observed under overload")
if final["active"] != 0:
    raise SystemExit("queue did not drain: active=%d backlog=%d"
                     % (final["active"], final["backlog"]))
print("sent=%d delivered=%d ecn=%d drops=%d peak_backlog=%d"
      % (state["sent"], delivered, marks, drops, peak_backlog))
PY
}

check_stale_socket() {
  [ -S "$SOCK" ] || { echo "socket file missing before kill"; return 1; }
  kill -KILL "$DPID"
  wait "$DPID" 2>/dev/null || true
  DPID=""
  [ -S "$SOCK" ] || { echo "SIGKILL did not leave a stale socket"; return 1; }
  start_daemon || { echo "restart with stale socket failed"; return 1; }
  status_json >/dev/null || { echo "status after stale-socket restart failed"; return 1; }
  echo "stale socket recovered and new daemon is serving"
}

check_sigterm() {
  local start now
  start=$(date +%s)
  kill -TERM "$DPID"
  while kill -0 "$DPID" 2>/dev/null; do
    now=$(date +%s)
    if [ $((now - start)) -ge 15 ]; then
      echo "daemon still running 15s after SIGTERM"
      return 1
    fi
    sleep 0.1
  done
  wait "$DPID" 2>/dev/null || true
  DPID=""
  now=$(date +%s)
  [ -e "$SOCK" ] && { echo "socket was not removed on shutdown"; return 1; }
  echo "clean shutdown in $((now - start))s, socket removed"
}

check_restart_config() {
  cat >"$CFG" <<'JSON'
{
  "rate_bits": 8000000,
  "tin_mode": "diffserv4",
  "conn_timeout": "5s"
}
JSON
  start_daemon -config "$CFG" || { echo "restart with saved config failed"; return 1; }
  local sj
  sj=$(status_json) || { echo "status after restart failed"; return 1; }
  printf '%s' "$sj" | python3 -c '
import json, sys
st = json.load(sys.stdin)
cfg = st["config"]
assert cfg["rate_bits"] == 8000000, cfg
assert cfg["tin_mode"] == "diffserv4", cfg
assert cfg["conn_timeout_ns"] == 5000000000, cfg
' || { echo "restart config was not applied"; return 1; }
  echo "restart with saved config applied rate/tin/conn-timeout"
}

render_report() {
  local version commit branch now status
  version=$("$BIN" -version 2>/dev/null || echo unknown)
  if git -C "$ROOT" rev-parse --short HEAD >/dev/null 2>&1; then
    commit=$(git -C "$ROOT" rev-parse --short HEAD)
    branch=$(git -C "$ROOT" rev-parse --abbrev-ref HEAD)
  else
    commit=unknown
    branch=unknown
  fi
  now=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  if [ "$FAILED" -eq 0 ]; then status=PASS; else status=FAIL; fi
  {
    echo "# tun-cake RUNBOOK drill"
    echo
    echo "- date: $now"
    echo "- host: $(uname -srm)"
    echo "- branch: $branch"
    echo "- commit: $commit"
    echo "- binary version: $version"
    echo "- rate: $RATE bit/s"
    echo "- namespace: $NS"
    echo "- result: **$status**"
    echo
    echo "| check | result | evidence |"
    echo "|---|---|---|"
    local row st name detail
    for row in "${RESULTS[@]}"; do
      IFS='|' read -r st name detail <<<"$row"
      echo "| $name | $st | ${detail//|/\\|} |"
    done
    echo
    echo "Logs: \`$LOGS\` (kept only with \`DRILL_KEEP=1\`)."
  } >"$REPORT"
  cp "$REPORT" "$OUT"
  log "report: $OUT"
}

# ---- drill ----------------------------------------------------------------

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

log "binary: $BIN"
setup_ns
trap cleanup EXIT INT TERM

run_check config-reject check_config_reject

if ! start_daemon; then
  cat "$LOG" >&2 || true
  die "daemon did not publish a status snapshot"
fi
run_check status-flows check_status_flows
run_check http-observability check_http
run_check overload-observability check_overload
run_check stale-socket check_stale_socket
run_check sigterm-shutdown check_sigterm
run_check restart-config check_restart_config
stop_daemon
render_report

if [ "$FAILED" -ne 0 ]; then
  log "FAIL: one or more RUNBOOK drills failed"
  exit 1
fi
log "PASS: RUNBOOK drill completed"
