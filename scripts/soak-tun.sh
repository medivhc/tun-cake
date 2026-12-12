#!/usr/bin/env bash
# Long-run (24h) stability soak for tun-cake.
#
# The daemon and the traffic generator live in a throw-away network namespace
# with one TUN device. Traffic is written into the TUN, classified/queued by
# tun-cake and written back to the TUN, where the isolated namespace drops it.
# Only the daemon's own counters and /proc/<pid> are sampled, so the host
# routing table is never touched.
#
# Profiles:
#   quick   ~2 minutes, same phases/invariants as the full run. Use this in CI
#           and before every release; it is the accelerated sampling path.
#   full    24 hours. Release gate. Memory/FD/thread/connection trends are
#           only meaningful over this run.
#
# Invariants checked (both profiles):
#   * RSS growth inside a daemon generation stays under the budget
#   * file descriptors and threads do not grow across the run
#   * the flow table never exceeds 8 ways x 1024 queues x tins
#   * idle connections expire after -conn-timeout (flow_count returns to 0)
#   * queues drain when traffic stops; backlog never exceeds the configured
#     buffer/packet limit (P11 enforces Limit/bufferLimit)
#   * snapshot age stays fresh and ingress drops stay at zero
#   * a deliberate overload phase produces buffer-limit drops instead of
#     unbounded growth
#   * repeated daemon restarts leave nothing behind
#
# Usage:
#   sudo scripts/soak-tun.sh                       # quick (~2 min)
#   sudo SOAK_PROFILE=full scripts/soak-tun.sh     # 24h release gate
#   sudo SOAK_DURATION=3600 scripts/soak-tun.sh    # 1h shortened full run
#   sudo TUNCAKE_BIN=/usr/local/bin/tun-cake scripts/soak-tun.sh
#   sudo KEEP=1 scripts/soak-tun.sh                # keep samples/logs
#
# Environment:
#   SOAK_PROFILE           quick|full (default quick)
#   SOAK_DURATION          total seconds; overrides the profile length
#   SOAK_RATE_BITS         shaper rate in bit/s (default 8000000)
#   SOAK_PACKET_BYTES      UDP payload+headers, >=64 (default 1200)
#   SOAK_SAMPLE_INTERVAL   sample period seconds (default profile: 1/5)
#   SOAK_CONN_TIMEOUT      daemon -conn-timeout (default profile: 5s/30s)
#   SOAK_RESTART_INTERVAL  forced restart period seconds (default 45/21600)
#   SOAK_MAX_RSS_GROWTH_MB allowed RSS growth per generation (64/128)
#   SOAK_ALLOW_INGRESS    1 = tolerate <=0.1% ingress drops (default 1), 0 = any
#                          ingress drop fails the run
#   SOAK_KEEP_SAMPLES     1 = keep every sample (default 1 for quick, 0 full)
#   KEEP=1                 keep the work directory (samples, summary, logs)
#   TUNCAKE_BIN            existing binary (default: build ./cmd/tun-cake)
#
# Requirements: Linux, root/CAP_NET_ADMIN, iproute2, python3, /dev/net/tun,
# and Go unless TUNCAKE_BIN points at an existing binary.
set -euo pipefail

log() { printf 'soak-tun: %s\n' "$*"; }
die() { printf 'soak-tun: ERROR: %s\n' "$*" >&2; exit 1; }

[ "$(id -u)" -eq 0 ] || die "must run as root (TUN + network namespace need CAP_NET_ADMIN)"
[ -e /dev/net/tun ] || die "/dev/net/tun is missing"
for tool in ip python3; do
  command -v "$tool" >/dev/null 2>&1 || die "missing required tool: $tool"
done

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
WORK=$(mktemp -d "${TMPDIR:-/tmp}/tun-cake-soak.XXXXXX")
NS="tun-cake-soak-$$"
TUN="tun-soak0"
SOCK="$WORK/control.sock"
CFG="$WORK/config.json"
LOG="$WORK/daemon.log"
SAMPLES="$WORK/soak-samples.jsonl"
SUMMARY="$WORK/soak-summary.txt"
PROFILE=${SOAK_PROFILE:-quick}
case "$PROFILE" in
  quick|full) ;;
  *) die "SOAK_PROFILE must be quick or full (got '$PROFILE')" ;;
esac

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

cleanup() {
  set +e
  if [ -n "${DPID:-}" ]; then
    kill "$DPID" 2>/dev/null
    wait "$DPID" 2>/dev/null
  fi
  ip netns del "$NS" 2>/dev/null
  if [ "${KEEP:-0}" = "1" ] || [ "$PROFILE" = "quick" ]; then
    log "work directory: $WORK"
  else
    rm -rf "$WORK"
  fi
}
trap cleanup EXIT INT TERM

cat >"$CFG" <<'JSON'
{
  "ingress_queue": 32768,
  "limit": 10240,
  "batch_size": 64
}
JSON

ip netns add "$NS"
ip netns exec "$NS" ip tuntap add dev "$TUN" mode tun
ip netns exec "$NS" ip link set dev "$TUN" mtu 1500 up txqueuelen 10000
ip netns exec "$NS" ip addr add 10.99.0.1/24 dev "$TUN"

# The Python driver starts/stops the daemon and generates traffic inside the
# namespace so restart cycles do not need extra shell plumbing.
set +e
ip netns exec "$NS" python3 - "$BIN" "$TUN" "$SOCK" "$CFG" "$LOG" \
  "$SAMPLES" "$SUMMARY" "$PROFILE" "${SOAK_DURATION:-0}" \
  "${SOAK_RATE_BITS:-8000000}" "${SOAK_PACKET_BYTES:-1200}" \
  "${SOAK_SAMPLE_INTERVAL:-0}" "${SOAK_CONN_TIMEOUT:-}" \
  "${SOAK_RESTART_INTERVAL:-0}" "${SOAK_MAX_RSS_GROWTH_MB:-0}" \
  "${SOAK_ALLOW_INGRESS:-1}" "${SOAK_KEEP_SAMPLES:-}" <<'PY'
import json
import os
import signal
import socket
import statistics
import subprocess
import sys
import threading
import time
from datetime import datetime, timezone

(
    bin_path, tun, sock_path, cfg_path, log_path,
    samples_path, summary_path, profile, duration_arg,
    rate_bits_arg, packet_bytes_arg, sample_arg, conn_timeout_arg,
    restart_arg, max_rss_arg, allow_ingress_arg, keep_samples_arg,
) = sys.argv[1:19]

rate_bits = int(rate_bits_arg)
packet_bytes = max(int(packet_bytes_arg), 64)
allow_ingress = allow_ingress_arg == "1"

# phase = (name, seconds, rate multiplier, AQM on?)
PROFILES = {
    "quick": {
        "phases": [
            ("warmup", 6, 0.5, True),
            ("steady", 18, 1.0, True),
            ("overload", 15, 4.0, True),
            ("burst", 10, 8.0, True),
            ("buffer", 20, 6.0, False),  # AQM off: proves the buffer cap
            ("idle", 10, 0.0, True),
            ("reconnect", 15, 1.5, True),
            ("steady", 20, 1.0, True),
        ],
        "sample": 1.0,
        "conn_timeout": "5s",
        "restart": 45,
        "max_rss_mb": 64,
        "keep_samples": True,
    },
    "full": {
        "phases": [
            ("warmup", 300, 0.5, True),
            ("steady", 14400, 1.0, True),
            ("overload", 7200, 2.5, True),
            ("burst", 3600, 5.0, True),
            ("buffer", 1800, 3.0, False),
            ("idle", 3600, 0.0, True),
            ("reconnect", 7200, 1.2, True),
            ("steady", 18000, 1.0, True),
            ("mixed", 9000, 2.0, True),
            ("steady", 21300, 1.0, True),
        ],
        "sample": 5.0,
        "conn_timeout": "30s",
        "restart": 21600,
        "max_rss_mb": 128,
        "keep_samples": False,
    },
}

if profile not in PROFILES:
    raise SystemExit("unknown profile %r" % profile)
spec = PROFILES[profile]
phases = [list(p) for p in spec["phases"]]
base_total = sum(p[1] for p in phases)


def parse_duration(s):
    value = s.strip()
    for suffix, mult in (("ms", 0.001), ("us", 0.000001), ("ns", 1e-9),
                         ("s", 1.0), ("m", 60.0), ("h", 3600.0)):
        if value.endswith(suffix):
            return float(value[: -len(suffix)]) * mult
    return float(value)


duration = int(duration_arg) if int(duration_arg) > 0 else base_total
conn_timeout = conn_timeout_arg or spec["conn_timeout"]
conn_timeout_secs = parse_duration(conn_timeout)
if duration != base_total:
    scale = duration / float(base_total)
    for p in phases:
        p[1] = max(0.5, p[1] * scale)
    # Shortened runs must still cover the invariants they check: connections
    # need longer than conn_timeout to expire, and the buffer phase needs
    # enough offered bytes to hit the limit.
    for p in phases:
        if p[0] == "idle":
            p[1] = max(p[1], conn_timeout_secs + 3.0)
        elif p[0] == "buffer":
            p[1] = max(p[1], 8.0)

sample_interval = float(sample_arg) if float(sample_arg) > 0 else spec["sample"]
restart_interval = int(restart_arg) if int(restart_arg) > 0 else spec["restart"]
max_rss_growth = (int(max_rss_arg) if int(max_rss_arg) > 0 else spec["max_rss_mb"]) * (1 << 20)
keep_samples = keep_samples_arg == "1" if keep_samples_arg else spec["keep_samples"]

log = open(log_path, "ab", buffering=0)
samples_fh = open(samples_path, "w", encoding="utf-8")
gen_markers = []
problems = []
warnings = []


def emit(obj):
    samples_fh.write(json.dumps(obj, sort_keys=True) + "\n")
    samples_fh.flush()


def logline(msg):
    print("soak-tun: " + msg, flush=True)


def query_status(timeout=3.0):
    s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    s.settimeout(timeout)
    try:
        s.connect(sock_path)
        s.sendall(b'{"op":"status"}\n')
        chunks = []
        while True:
            b = s.recv(65536)
            if not b:
                break
            chunks.append(b)
        obj = json.loads(b"".join(chunks).decode())
    finally:
        s.close()
    if not obj.get("ok"):
        raise RuntimeError(obj.get("error") or "status failed")
    return obj["status"]


def parse_time(s):
    # RFC3339 from Go time.Time carries nanoseconds; datetime only accepts up to
    # microseconds, so trim the fraction and keep the offset.
    if s.endswith("Z"):
        s = s[:-1] + "+00:00"
    if "." in s:
        head, rest = s.split(".", 1)
        for i, ch in enumerate(rest):
            if ch in "+-":
                frac, off = rest[:i], rest[i:]
                break
        else:
            frac, off = rest, ""
        s = head + "." + frac[:6].ljust(6, "0") + off
    return datetime.fromisoformat(s)


def proc_status(pid):
    rss = hwm = 0
    threads = 0
    try:
        with open("/proc/%d/status" % pid, encoding="utf-8") as fh:
            for line in fh:
                if line.startswith("VmRSS:"):
                    rss = int(line.split()[1])
                elif line.startswith("VmHWM:"):
                    hwm = int(line.split()[1])
                elif line.startswith("Threads:"):
                    threads = int(line.split()[1])
    except OSError:
        return None
    try:
        fds = len(os.listdir("/proc/%d/fd" % pid))
    except OSError:
        fds = -1
    return {"rss_kb": rss, "hwm_kb": hwm, "threads": threads, "fds": fds}


def buffer_limit_bytes(aqm_on):
    # Mirrors internal/engine/derive.go computeBufferLimit for MTU 1500.
    interval_us = 100000 if aqm_on else 3600 * 1000000
    rate_bytes = rate_bits // 8
    t = rate_bytes * interval_us // 250000
    t = max(t, 4 << 20)
    t = min(t, 10240 * 1500)
    # The packet limit can bind before the byte limit.
    return min(t, 10240 * packet_bytes)


class Daemon:
    def __init__(self):
        self.proc = None
        self.gen = 0
        self.aqm = None
        self.started = 0.0
        self.first = None

    def stop(self):
        if self.proc is None:
            return
        p = self.proc
        try:
            p.send_signal(signal.SIGTERM)
        except ProcessLookupError:
            pass
        try:
            p.wait(timeout=15)
        except subprocess.TimeoutExpired:
            p.kill()
            p.wait(timeout=5)
            warnings.append("generation %d did not stop within 15s" % self.gen)
        try:
            os.unlink(sock_path)
        except FileNotFoundError:
            pass
        self.proc = None

    def start(self, aqm_on):
        args = [
            bin_path, "-run", "-tun", tun, "-config", cfg_path,
            "-rate", str(rate_bits), "-socket", sock_path,
            "-stats-interval", "100ms", "-log-level", "warn",
            "-trace-dir", "", "-conn-timeout", conn_timeout,
            "-flow", "triple", "-tin", "besteffort",
        ]
        if aqm_on:
            args += ["-interval", "100ms", "-target", "5ms", "-ecn=false"]
        else:
            args += ["-interval", "1h", "-target", "1h", "-ecn=false"]
        self.aqm = aqm_on
        self.gen += 1
        self.started = time.monotonic()
        self.first = None
        log.write(("\n=== soak generation %d aqm=%s at %s ===\n" %
                   (self.gen, aqm_on, datetime.now(timezone.utc).isoformat())).encode())
        self.proc = subprocess.Popen(args, stdout=log, stderr=subprocess.STDOUT)
        deadline = time.monotonic() + 15
        while time.monotonic() < deadline:
            if self.proc.poll() is not None:
                raise RuntimeError("daemon exited %s during startup" % self.proc.returncode)
            try:
                query_status(0.5)
                break
            except Exception:
                time.sleep(0.1)
        else:
            raise RuntimeError("daemon did not publish a status snapshot")
        st = query_status()
        ps = proc_status(self.proc.pid)
        marker = {
            "type": "restart", "gen": self.gen, "aqm": aqm_on,
            "pid": self.proc.pid, "at": time.monotonic() - run_start,
            "rss_kb": ps["rss_kb"] if ps else 0,
            "fds": ps["fds"] if ps else 0,
            "threads": ps["threads"] if ps else 0,
            "flow_count": st["flow_count"],
        }
        gen_markers.append(marker)
        emit(marker)
        self.first = marker
        logline("generation %d started (aqm=%s pid=%d rss=%.1fMiB fds=%d threads=%d)" % (
            self.gen, aqm_on, self.proc.pid,
            (ps["rss_kb"] / 1024.0) if ps else 0,
            ps["fds"] if ps else 0, ps["threads"] if ps else 0))

    @property
    def pid(self):
        return self.proc.pid if self.proc else 0


class Traffic(threading.Thread):
    def __init__(self):
        super().__init__(daemon=True)
        self.mult = 0.0
        self.phase = "warmup"
        self.running = True
        self.sent = 0
        self.reconnects = 0
        self.payload = b"x" * (packet_bytes - 28)
        self.socks = []
        self.rc_port = 30000

    def new_sock(self, port):
        s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        s.setsockopt(socket.SOL_SOCKET, socket.SO_SNDBUF, 4 * 1024 * 1024)
        s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        s.bind(("10.99.0.1", port))
        s.setblocking(False)
        return s

    def run(self):
        self.socks = [self.new_sock(41000 + i) for i in range(8)]
        seq = 0
        next_send = time.monotonic()
        while self.running:
            mult = self.mult
            if mult <= 0:
                time.sleep(0.02)
                next_send = time.monotonic()
                continue
            now = time.monotonic()
            if now < next_send:
                time.sleep(min(next_send - now, 0.02))
                continue
            if now - next_send > 0.2:
                next_send = now
            period = 1.0 / ((rate_bits / 8.0 * mult) / packet_bytes)
            sock = self.socks[seq % len(self.socks)]
            dport = 1 + (seq % 60000)
            try:
                sock.sendto(self.payload, ("10.99.0.2", dport))
                self.sent += 1
            except (BlockingIOError, OSError):
                time.sleep(0.0002)
            if self.phase == "reconnect" and seq and seq % 128 == 0:
                i = (seq // 128) % len(self.socks)
                try:
                    self.socks[i].close()
                except OSError:
                    pass
                self.rc_port = 30000 + (self.rc_port - 30000 + 1) % 20000
                self.socks[i] = self.new_sock(self.rc_port)
                self.reconnects += 1
            seq += 1
            next_send += period

    def stop(self):
        self.running = False
        for s in self.socks:
            try:
                s.close()
            except OSError:
                pass


run_start = time.monotonic()
samples = []
daemon = Daemon()
traffic = Traffic()
# Tracks buffer-limit drops inside the no-AQM phase. Counters restart with the
# daemon, so compare against the phase's own baseline instead of a global one.
buffer_state = {"baseline": None, "seen": False}


def sample(phase):
    st = query_status()
    now_mono = time.monotonic()
    ps = proc_status(daemon.pid)
    if ps is None:
        raise RuntimeError("daemon process disappeared")
    g = st["global"]
    backlog = sum(int(t["backlog_bytes"]) for t in st.get("tins", []))
    snapshot_age = (datetime.now(timezone.utc) - parse_time(st["snapshot_at"])).total_seconds()
    idle = int(st["flow_count"]) - int(st["active_flows"])
    rec = {
        "type": "sample",
        "gen": daemon.gen,
        "phase": phase,
        "at": now_mono - run_start,
        "rss_kb": ps["rss_kb"],
        "hwm_kb": ps["hwm_kb"],
        "threads": ps["threads"],
        "fds": ps["fds"],
        "packets": int(g["packets"]),
        "bytes": int(g["bytes"]),
        "drops": int(g["drops"]),
        "buffer_drops": int(g["buffer_drops"]),
        "blue_drops": int(g["blue_drops"]),
        "ack_drops": int(g["ack_drops"]),
        "ingress_drops": int(g["ingress_drops"]),
        "ecn_marks": int(g["ecn_marks"]),
        "flow_count": int(st["flow_count"]),
        "active_flows": int(st["active_flows"]),
        "idle_flows": idle,
        "active_queues": int(st["active_queues"]),
        "backlog": backlog,
        "snapshot_age": snapshot_age,
        "tin_count": len(st.get("tins", [])),
        "aqm": bool(daemon.aqm),
        "buffer_limit": buffer_limit_bytes(bool(daemon.aqm)),
    }
    samples.append(rec)
    if keep_samples or phase != "warmup":
        emit(rec)
    if phase == "buffer":
        if buffer_state["baseline"] is None:
            buffer_state["baseline"] = rec["buffer_drops"]
        elif rec["buffer_drops"] > buffer_state["baseline"]:
            buffer_state["seen"] = True

    # ---- per-sample invariants -------------------------------------------
    capacity = rec["tin_count"] * 1024 * 8
    if rec["flow_count"] > capacity:
        problems.append("flow_count %d exceeds table capacity %d" %
                        (rec["flow_count"], capacity))
    if backlog > rec["buffer_limit"] + 3 * 1500:
        problems.append("backlog %d exceeds buffer limit %d" %
                        (backlog, rec["buffer_limit"]))
    if snapshot_age > 3.0:
        problems.append("snapshot age %.1fs at %.0fs (phase %s)" %
                        (snapshot_age, rec["at"], phase))
    if rec["ingress_drops"] > 0 and not allow_ingress:
        problems.append("ingress drops %d at %.0fs" %
                        (rec["ingress_drops"], rec["at"]))
    if rec["fds"] < 0 or rec["threads"] <= 0:
        problems.append("cannot read /proc for pid %d" % daemon.pid)
    return rec


def check_idle(rec):
    if rec["active_flows"] != 0:
        problems.append("idle phase: %d active flows remain" % rec["active_flows"])
    if rec["idle_flows"] != 0:
        problems.append("idle phase: %d idle connections did not expire" %
                        rec["idle_flows"])
    if rec["backlog"] != 0:
        problems.append("idle phase: backlog %d did not drain" % rec["backlog"])
    if rec["active_queues"] != 0:
        problems.append("idle phase: %d queues still active" % rec["active_queues"])


def phase_duration(name, secs, mult, aqm):
    start = time.monotonic()
    traffic.phase = name
    traffic.mult = mult
    end = start + secs
    last = None
    while True:
        now = time.monotonic()
        if now >= end:
            break
        time.sleep(min(sample_interval, max(0.05, end - now)))
        last = sample(name)
    return last


try:
    daemon.start(phases[0][3])
    traffic.start()
    next_restart = time.monotonic() + restart_interval

    logline("profile=%s duration=%ds rate=%dbit/s packet=%dB sample=%.1fs conn_timeout=%s restart=%ds" %
            (profile, duration, rate_bits, packet_bytes, sample_interval,
             conn_timeout, restart_interval))

    for idx, (name, secs, mult, aqm) in enumerate(phases):
        if secs <= 0:
            continue
        if daemon.aqm != aqm:
            daemon.stop()
            daemon.start(aqm)
            next_restart = time.monotonic() + restart_interval
        logline("phase %-10s %6.0fs x%.1f aqm=%s" % (name, secs, mult, aqm))
        if name == "buffer":
            buffer_state["baseline"] = None
            buffer_state["seen"] = False
        rec = phase_duration(name, secs, mult, aqm)
        if name == "idle" and rec is not None:
            check_idle(rec)

        # Forced restart cycles: startup/shutdown cleanup is part of the run.
        # Do not restart near the end: a fresh generation would still hold its
        # first connections when the settle check runs, which looks like an
        # expired-connection failure even though retention is working.
        remaining = sum(p[1] for p in phases[idx + 1:])
        now = time.monotonic()
        if (now >= next_restart and name != "idle"
                and remaining > conn_timeout_secs + 10.0):
            daemon.stop()
            daemon.start(aqm)
            next_restart = time.monotonic() + restart_interval

    traffic.mult = 0.0
    time.sleep(min(conn_timeout_secs + 2.0, 120.0))
    rec = sample("settle")
    check_idle(rec)
finally:
    traffic.stop()
    daemon.stop()
    samples_fh.close()
    log.close()

# ---- summary -------------------------------------------------------------
total_sent = traffic.sent
if not samples:
    raise SystemExit("no samples collected")

gen_samples = {}
for s in samples:
    gen_samples.setdefault(s["gen"], []).append(s)

rss_growth = 0
fd_growth = 0
thread_growth = 0
for gen, rows in sorted(gen_samples.items()):
    stable = [r for r in rows if r["phase"] != "warmup"] or rows
    if len(stable) < 2:
        continue
    rss_growth = max(rss_growth, max(r["rss_kb"] for r in stable) - min(r["rss_kb"] for r in stable))
    fd_growth = max(fd_growth, max(r["fds"] for r in stable) - min(r["fds"] for r in stable))
    thread_growth = max(thread_growth, max(r["threads"] for r in stable) - min(r["threads"] for r in stable))

if rss_growth * 1024 > max_rss_growth:
    problems.append("RSS grew %.1f MiB in one generation (budget %.1f MiB)" %
                    (rss_growth / 1024.0, max_rss_growth / float(1 << 20)))
if fd_growth > 16:
    problems.append("file descriptors grew by %d within a generation" % fd_growth)
if thread_growth > 32:
    problems.append("threads grew by %d within a generation" % thread_growth)

if len(gen_markers) > 1:
    first = gen_markers[0]
    for m in gen_markers[1:]:
        if m["fds"] > first["fds"] + 16:
            problems.append("restart %d starts with %d fds (first generation %d)" %
                            (m["gen"], m["fds"], first["fds"]))
        if m["threads"] > first["threads"] + 32:
            problems.append("restart %d starts with %d threads (first generation %d)" %
                            (m["gen"], m["threads"], first["threads"]))

if buffer_state["baseline"] is not None and not buffer_state["seen"]:
    problems.append("buffer phase produced no buffer-limit drops (baseline=%d)" %
                    buffer_state["baseline"])

def gen_total(field):
    # Counters reset at every daemon restart, so sum each generation's final
    # value instead of reporting only the last generation.
    return sum(max(r[field] for r in rows) for rows in gen_samples.values())


overall_ingress = gen_total("ingress_drops")
if allow_ingress:
    total = gen_total("packets") + gen_total("drops") + overall_ingress
    ratio = overall_ingress / float(max(total, 1))
    if ratio > 0.001:
        problems.append("ingress drop ratio %.4f%% exceeds 0.1%%" % (ratio * 100))

rss_min = min(s["rss_kb"] for s in samples)
rss_max = max(s["rss_kb"] for s in samples)
hwm_max = max(s["hwm_kb"] for s in samples)
flow_peak = max(s["flow_count"] for s in samples)
backlog_peak = max(s["backlog"] for s in samples)
final = samples[-1]
lines = []
lines.append("tun-cake soak (%s, %ds)" % (profile, duration))
lines.append("generations=%d samples=%d packets_sent=%d reconnects=%d" %
             (len(gen_markers), len(samples), total_sent, traffic.reconnects))
lines.append("rss_kb: min=%d max=%d growth=%d (budget=%d) hwm_max=%d" %
             (rss_min, rss_max, rss_growth, max_rss_growth // 1024, hwm_max))
lines.append("fds=%d threads=%d max_growth(fds=%d threads=%d)" %
             (final["fds"], final["threads"], fd_growth, thread_growth))
lines.append("counters: packets=%d bytes=%d drops=%d buffer=%d blue=%d ack=%d ingress=%d ecn=%d" %
             (gen_total("packets"), gen_total("bytes"), gen_total("drops"),
              gen_total("buffer_drops"), gen_total("blue_drops"),
              gen_total("ack_drops"), overall_ingress, gen_total("ecn_marks")))
lines.append("flows: final_count=%d active=%d idle=%d peak=%d peak_backlog=%d" %
             (final["flow_count"], final["active_flows"],
              final["idle_flows"], flow_peak, backlog_peak))
for w in warnings:
    lines.append("WARN: " + w)
if problems:
    lines.append("FAIL:")
    for p in problems:
        lines.append("  - " + p)
else:
    lines.append("PASS: no memory, fd, thread, connection or queue-growth anomaly")
text = "\n".join(lines) + "\n"
with open(summary_path, "w", encoding="utf-8") as fh:
    fh.write(text)
print(text, end="")

if problems:
    raise SystemExit(1)
PY
rc=$?
set -e
if [ "$rc" -ne 0 ]; then
  log "FAIL: see $SUMMARY and $SAMPLES"
  cat "$SUMMARY" 2>/dev/null || true
  exit "$rc"
fi
log "PASS: summary $SUMMARY samples $SAMPLES"
