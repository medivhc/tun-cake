#!/usr/bin/env bash
# Real-device Android acceptance for tun-cake (issue #11 / P27).
#
# Drives the demo through the exported activity "smoke" hooks so the run does
# not depend on tapping screen coordinates:
#
#   service start -> tunnel attached -> traffic forwarded -> stream loss
#   -> reconnect -> traffic forwarded again -> fd rebuild -> stop
#
# The VPN consent dialog is still a human step on first install: Android ties
# the grant to the app and device. Everything after the grant is scripted.
#
# This script is outside CI because CI has no Android device. The same critical
# path is covered on the host by
# `go test ./mobile/tuncake -run 'CriticalPath|Reconnect' -v` and
# `go test ./tests/integration -run AndroidFD -v`. `GOOS=android GOARCH=arm64
# go test -exec=true ./...` compiles all Android tests in CI.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PKG="com.medivhc.tuncake.demo"
ACTIVITY="${PKG}/.MainActivity"
APK="${ROOT}/android/app/build/outputs/apk/debug/app-debug.apk"
ADB="${ADB:-adb}"
SERIAL="${ANDROID_SERIAL:-}"
PYTHON="${PYTHON:-python3}"
TIMEOUT=180
TRAFFIC_TIMEOUT=60
SKIP_BUILD=0
DO_TRAFFIC=1
DO_RECONNECT=1
DO_REBUILD=1
DO_STOP=1
AUTO_GRANT=0
EVIDENCE_JSON=""
ORIGINAL_ARGS=("$@")

usage() {
    cat <<'EOF'
Usage: scripts/e2e-android.sh [options]

Options:
  --serial <serial>     adb device serial (default: $ANDROID_SERIAL or the only device)
  --apk <path>          install an already-built debug APK (implies no build)
  --timeout <sec>       wait for start/tunnel/rebuild/stop logs (default: 180)
  --traffic-timeout <s> wait for the traffic-forwarded log (default: 60)
  --skip-build          do not run build-android-aar.sh / gradlew
  --no-traffic          stop after the tunnel is established (no forwarding check)
  --no-reconnect        skip the stream-loss / reconnect phase
  --no-rebuild          do not exercise the fd rebuild generation
  --no-stop             leave the VPN running at the end
  --auto-grant          best-effort `appops set PKG ACTIVATE_VPN allow` before
                        starting; may not work on every ROM
  --evidence-json <p>   on PASS write an A10 evidence bundle JSON to <p>
                        (validate with scripts/v05-platform-evidence.sh)
  -h, --help            show this help

Environment:
  ANDROID_HOME or ANDROID_SDK_ROOT   required unless --skip-build/--apk is used
  ANDROID_SERIAL                     optional default device serial
  ADB                                adb binary (default: adb)
  PYTHON                             python3 binary (default: python3)

Critical-path evidence (logcat tags TunCakeVpnService / TunCakeDemo):
  started engine around fd=...        Start() returned
  tunnel ready ... running=true       supervisor attached to the VpnService fd
  traffic probe complete ... forwarded=true
                                      engine delivered packets (global counter moved)
  disconnected engine running=true   stream loss: supervisor alive, fd unusable
  traffic probe complete ... forwarded=false
                                      no packets traverse the lost interface
  reconnected engine around fd=...   new VpnService fd attached
  tunnel ready ... reconnect=true     reconnected generation is running
  rebuilt engine around fd=...        rebuild generation attached
  stopped engine running=false        clean shutdown

On success the script prints PASS plus the model, Android version and the exact
log lines. On failure it prints the last relevant logcat lines.
EOF
}

fail() {
    echo "e2e-android: $*" >&2
    exit 2
}

while (($#)); do
    case "$1" in
        --serial)
            [[ $# -ge 2 ]] || fail "--serial needs a value"
            SERIAL="$2"
            shift 2
            ;;
        --apk)
            [[ $# -ge 2 ]] || fail "--apk needs a value"
            APK="$2"
            SKIP_BUILD=1
            shift 2
            ;;
        --timeout)
            [[ $# -ge 2 ]] || fail "--timeout needs a value"
            TIMEOUT="$2"
            shift 2
            ;;
        --traffic-timeout)
            [[ $# -ge 2 ]] || fail "--traffic-timeout needs a value"
            TRAFFIC_TIMEOUT="$2"
            shift 2
            ;;
        --skip-build)
            SKIP_BUILD=1
            shift
            ;;
        --no-traffic)
            DO_TRAFFIC=0
            shift
            ;;
        --no-reconnect)
            DO_RECONNECT=0
            shift
            ;;
        --no-rebuild)
            DO_REBUILD=0
            shift
            ;;
        --no-stop)
            DO_STOP=0
            shift
            ;;
        --auto-grant)
            AUTO_GRANT=1
            shift
            ;;
        --evidence-json)
            [[ $# -ge 2 ]] || fail "--evidence-json needs a path"
            EVIDENCE_JSON="$2"
            shift 2
            ;;
        -h|--help)
            usage
            exit 0
            ;;
        *)
            fail "unknown option: $1 (try --help)"
            ;;
    esac
done

[[ "$TIMEOUT" =~ ^[0-9]+$ ]] && ((TIMEOUT > 0)) || fail "--timeout must be a positive integer"
[[ "$TRAFFIC_TIMEOUT" =~ ^[0-9]+$ ]] && ((TRAFFIC_TIMEOUT > 0)) || \
    fail "--traffic-timeout must be a positive integer"

if [[ $SKIP_BUILD -eq 0 ]]; then
    : "${ANDROID_HOME:=${ANDROID_SDK_ROOT:-}}"
    [[ -n "$ANDROID_HOME" ]] || fail "set ANDROID_HOME or ANDROID_SDK_ROOT (or use --skip-build)"
    export ANDROID_HOME
    echo "==> building AAR and debug APK"
    "${ROOT}/scripts/build-android-aar.sh"
    (cd "${ROOT}/android" && ./gradlew :app:assembleDebug)
fi

[[ -f "$APK" ]] || fail "APK not found: $APK (build it or pass --apk)"

ADB_ARGS=()
if [[ -n "$SERIAL" ]]; then
    ADB_ARGS=(-s "$SERIAL")
fi

adb_cmd() {
    "$ADB" "${ADB_ARGS[@]}" "$@"
}

sha256_file() {
    local file="$1"
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$file" | awk '{print $1}'
    elif command -v shasum >/dev/null 2>&1; then
        shasum -a 256 "$file" | awk '{print $1}'
    else
        "$PYTHON" -c 'import hashlib,sys; print(hashlib.sha256(open(sys.argv[1],"rb").read()).hexdigest())' "$file"
    fi
}

logcat_dump() {
    adb_cmd logcat -d -v brief -s TunCakeVpnService:I TunCakeDemo:I '*:S' 2>/dev/null || true
}

# wait_log <fixed-string> <timeout-seconds> -> prints the matching line
wait_log() {
    local pattern="$1" timeout="$2" deadline=$((SECONDS + $2)) out=""
    while ((SECONDS < deadline)); do
        out="$(logcat_dump | grep -m1 -F "$pattern" || true)"
        if [[ -n "$out" ]]; then
            printf '%s\n' "$out"
            return 0
        fi
        sleep 1
    done
    return 1
}

dump_logcat_on_fail() {
    echo "--- last TunCakeVpnService / TunCakeDemo logcat ---" >&2
    logcat_dump | tail -n 60 >&2 || true
}

# start_activity <action> launches the exported demo activity with a smoke
# action; MainActivity.onCreate/onNewIntent forwards it to the button handler.
start_activity() {
    adb_cmd shell am start -W -n "$ACTIVITY" -a "$1" >/dev/null
}

adb_cmd get-state >/dev/null 2>&1 || \
    fail "no adb device (set --serial or ANDROID_SERIAL; check 'adb devices')"

model="$(adb_cmd shell getprop ro.product.model | tr -d '\r')"
release="$(adb_cmd shell getprop ro.build.version.release | tr -d '\r')"
sdk="$(adb_cmd shell getprop ro.build.version.sdk | tr -d '\r')"
abi="$(adb_cmd shell getprop ro.product.cpu.abi | tr -d '\r')"
echo "==> device: ${model:-unknown} Android ${release:-?} (SDK ${sdk:-?}), ABI ${abi:-unknown}"

echo "==> installing $APK"
adb_cmd install -r "$APK" >/dev/null

adb_cmd logcat -c 2>/dev/null || true
adb_cmd shell am force-stop "$PKG" >/dev/null 2>&1 || true

if [[ $AUTO_GRANT -eq 1 ]]; then
    echo "==> best-effort VPN appop grant"
    adb_cmd shell appops set "$PKG" ACTIVATE_VPN allow >/dev/null 2>&1 || true
fi

cat <<'EOF'
==> starting the demo
    First install: grant the Android VPN permission dialog when it appears.
    The script then waits for the tunnel and drives Traffic / Rebuild / Stop.
EOF

adb_cmd shell am start -W -n "$ACTIVITY" >/dev/null
start_activity "${PKG}.SMOKE_START"

started="$(wait_log 'started engine around fd=' "$TIMEOUT")" || {
    dump_logcat_on_fail
    fail "engine did not start within ${TIMEOUT}s; grant the VPN permission and rerun"
}
echo "PASS start: $started"

tunnel="$(wait_log 'tunnel ready' "$TIMEOUT")" || {
    dump_logcat_on_fail
    fail "tunnel was not attached within ${TIMEOUT}s"
}
echo "PASS tunnel: $tunnel"

traffic_packets=0
traffic=""
disconnected=""
reconnected=""
reconnect_traffic_packets=0
rebuilt=""
stopped=""
if [[ $DO_TRAFFIC -eq 1 ]]; then
    echo "==> generating traffic into 10.8.0.0/24"
    start_activity "${PKG}.SMOKE_TRAFFIC"
    traffic="$(wait_log 'traffic probe complete' "$TRAFFIC_TIMEOUT")" || {
        dump_logcat_on_fail
        fail "traffic probe did not finish within ${TRAFFIC_TIMEOUT}s"
    }
    grep -q 'forwarded=true' <<<"$traffic" || {
        dump_logcat_on_fail
        fail "traffic was sent but the engine global packet counter did not move: $traffic"
    }
    traffic_packets="$(sed -n 's/.* packets=\([0-9][0-9]*\).*/\1/p' <<<"$traffic")"
    [[ -n "$traffic_packets" && "$traffic_packets" -gt 0 ]] || {
        dump_logcat_on_fail
        fail "traffic probe reported no forwarded packets: $traffic"
    }
    echo "PASS traffic: $traffic"

    start_activity "${PKG}.SMOKE_STATUS"
    status="$(wait_log 'smoke status ' "$TIMEOUT")" || {
        dump_logcat_on_fail
        fail "statusJSON was not logged within ${TIMEOUT}s"
    }
    grep -q '"running":true' <<<"$status" || {
        dump_logcat_on_fail
        fail "statusJSON does not report running=true: $status"
    }
    echo "PASS statusJSON: running=true"
fi

if [[ $DO_RECONNECT -eq 1 ]]; then
    echo "==> simulating stream loss"
    adb_cmd logcat -c 2>/dev/null || true
    start_activity "${PKG}.SMOKE_DISCONNECT"
    disconnected="$(wait_log 'disconnected engine running=true' "$TIMEOUT")" || {
        dump_logcat_on_fail
        fail "disconnect did not keep the supervisor running within ${TIMEOUT}s"
    }
    echo "PASS disconnect: $disconnected"

    start_activity "${PKG}.SMOKE_STATUS"
    offline="$(wait_log 'smoke status ' "$TIMEOUT")" || {
        dump_logcat_on_fail
        fail "statusJSON after disconnect was not logged within ${TIMEOUT}s"
    }
    grep -q '"running":true' <<<"$offline" || {
        dump_logcat_on_fail
        fail "supervisor is not running after stream loss: $offline"
    }
    echo "PASS disconnected statusJSON: running=true"

    if [[ $DO_TRAFFIC -eq 1 ]]; then
        echo "==> traffic must not traverse the lost interface"
        adb_cmd logcat -c 2>/dev/null || true
        start_activity "${PKG}.SMOKE_TRAFFIC"
        lost_traffic="$(wait_log 'traffic probe complete' "$TRAFFIC_TIMEOUT")" || {
            dump_logcat_on_fail
            fail "stream-loss traffic probe did not finish within ${TRAFFIC_TIMEOUT}s"
        }
        grep -q 'forwarded=false' <<<"$lost_traffic" || {
            dump_logcat_on_fail
            fail "traffic still forwarded after stream loss: $lost_traffic"
        }
        echo "PASS stream loss: $lost_traffic"
    fi

    echo "==> reconnecting the VpnService fd"
    adb_cmd logcat -c 2>/dev/null || true
    start_activity "${PKG}.SMOKE_RECONNECT"
    reconnected="$(wait_log 'reconnected engine around fd=' "$TIMEOUT")" || {
        dump_logcat_on_fail
        fail "no reconnect log within ${TIMEOUT}s"
    }
    echo "PASS reconnect: $reconnected"
    wait_log 'reconnect=true' "$TIMEOUT" >/dev/null || {
        dump_logcat_on_fail
        fail "reconnected generation did not attach the new tunnel"
    }

    if [[ $DO_TRAFFIC -eq 1 ]]; then
        echo "==> traffic after reconnect"
        resumed=""
        # VpnService.establish() returns before the new route/interface has
        # necessarily settled. The first post-reconnect probe can occasionally
        # see forwarded=false even though the next one forwards normally, so
        # retry the probe a bounded number of times instead of failing the
        # whole run on that transient. A real regression still fails all three.
        for attempt in 1 2 3; do
            adb_cmd logcat -c 2>/dev/null || true
            start_activity "${PKG}.SMOKE_TRAFFIC"
            resumed="$(wait_log 'traffic probe complete' "$TRAFFIC_TIMEOUT")" || {
                dump_logcat_on_fail
                fail "post-reconnect traffic probe did not finish within ${TRAFFIC_TIMEOUT}s"
            }
            if grep -q 'forwarded=true' <<<"$resumed"; then
                break
            fi
            if ((attempt < 3)); then
                echo "==> post-reconnect traffic attempt ${attempt} did not forward; retrying in 2s" >&2
                sleep 2
            fi
        done
        grep -q 'forwarded=true' <<<"$resumed" || {
            dump_logcat_on_fail
            fail "traffic did not resume after reconnect: $resumed"
        }
        reconnect_traffic_packets="$(sed -n 's/.* packets=\([0-9][0-9]*\).*/\1/p' <<<"$resumed")"
        [[ -n "$reconnect_traffic_packets" && "$reconnect_traffic_packets" -gt 0 ]] || {
            dump_logcat_on_fail
            fail "post-reconnect probe reported no forwarded packets: $resumed"
        }
        echo "PASS reconnect traffic: $resumed"
    fi
fi

if [[ $DO_REBUILD -eq 1 ]]; then
    echo "==> exercising fd rebuild"
    start_activity "${PKG}.SMOKE_REBUILD"
    rebuilt="$(wait_log 'rebuilt engine around fd=' "$TIMEOUT")" || {
        dump_logcat_on_fail
        fail "no rebuild log within ${TIMEOUT}s"
    }
    echo "PASS rebuild: $rebuilt"
    wait_log 'rebuild=true' "$TIMEOUT" >/dev/null || {
        dump_logcat_on_fail
        fail "rebuilt generation did not attach a new tunnel"
    }
fi

if [[ $DO_STOP -eq 1 ]]; then
    echo "==> stopping the VPN"
    start_activity "${PKG}.SMOKE_STOP"
    stopped="$(wait_log 'stopped engine running=false' "$TIMEOUT")" || {
        dump_logcat_on_fail
        fail "VPN did not stop cleanly within ${TIMEOUT}s"
    }
    echo "PASS stop: $stopped"
else
    echo "==> leaving the VPN running (--no-stop)"
fi

cat <<EOF
e2e-android: PASS model=${model:-unknown} android=${release:-?} sdk=${sdk:-?} \
traffic_packets=${traffic_packets} reconnect_traffic_packets=${reconnect_traffic_packets}
    start:      $started
    tunnel:     $tunnel
    disconnect: ${disconnected:-skipped}
    reconnect:  ${reconnected:-skipped}
    rebuild:    ${rebuilt:-skipped}
    stop:       ${stopped:-skipped}
EOF

if [[ -n "$EVIDENCE_JSON" ]]; then
    apk_sha="$(sha256_file "$APK")"
    original_cmd="scripts/e2e-android.sh"
    if ((${#ORIGINAL_ARGS[@]})); then
        for arg in "${ORIGINAL_ARGS[@]}"; do
            original_cmd+=" $(printf '%q' "$arg")"
        done
    fi
    evidence_args=(
        emit --id A10 --status PASS --output "$EVIDENCE_JSON"
        --machine-model "${model:-unknown}"
        --machine-os "Android ${release:-?} (SDK ${sdk:-?})"
        --machine-arch "${abi:-unknown}"
        --machine-abi "${abi:-unknown}"
        --artifact-name "$(basename "$APK")"
        --artifact-version "0.5.0"
        --artifact-sha256 "$apk_sha"
        --command "$original_cmd"
        --raw-log "PASS start: $started"
        --raw-log "PASS tunnel: $tunnel"
    )
    if [[ -n "$traffic" ]]; then
        evidence_args+=(--raw-log "PASS traffic: $traffic")
    fi
    if [[ -n "$rebuilt" ]]; then
        evidence_args+=(--raw-log "PASS rebuild: $rebuilt")
    fi
    if [[ -n "$stopped" ]]; then
        evidence_args+=(--raw-log "PASS stop: $stopped")
    fi
    "${ROOT}/scripts/v05-platform-evidence.sh" "${evidence_args[@]}"
fi
