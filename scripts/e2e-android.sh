#!/usr/bin/env bash
# Optional real-device Android smoke test for tun-cake (W-31 / P25).
#
# Builds the gomobile AAR and demo APK, installs the APK on a connected adb
# device, launches the demo and waits for the Go engine start/rebuild log lines.
# The VPN consent dialog is intentionally a human step: Android ties the grant
# to the app and device, so this script waits for the operator to tap Start.
#
# This script is outside CI: CI has no Android device. `go test ./...` covers
# the fd/session/mobile paths on the host with a socketpair, and
# `GOOS=android GOARCH=arm64 go test -exec=true ./...` compiles all tests.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PKG="com.medivhc.tuncake.demo"
ACTIVITY="${PKG}/.MainActivity"
SERVICE="${PKG}/.TunCakeVpnService"
APK="${ROOT}/android/app/build/outputs/apk/debug/app-debug.apk"
ADB="${ADB:-adb}"
SERIAL="${ANDROID_SERIAL:-}"
TIMEOUT=180
SKIP_BUILD=0
DO_REBUILD=1

usage() {
    cat <<'EOF'
Usage: scripts/e2e-android.sh [options]

Options:
  --serial <serial>   adb device serial (default: $ANDROID_SERIAL or the only device)
  --apk <path>        install an already-built debug APK (implies no build)
  --timeout <sec>     wait for the engine start log (default: 180)
  --skip-build        do not run build-android-aar.sh / gradlew
  --no-rebuild        do not exercise the Rebuild fd action
  -h, --help          show this help

Environment:
  ANDROID_HOME or ANDROID_SDK_ROOT   required unless --skip-build/--apk is used
  ANDROID_SERIAL                     optional default device serial
  ADB                                adb binary (default: adb)

The operator must grant the VPN permission and tap Start in the demo activity.
On success the script prints PASS plus the model, Android version and the log
lines that prove the Go engine started and survived a descriptor rebuild.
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
        --skip-build)
            SKIP_BUILD=1
            shift
            ;;
        --no-rebuild)
            DO_REBUILD=0
            shift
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
"$ADB" "${ADB_ARGS[@]}" get-state >/dev/null 2>&1 || \
    fail "no adb device (set --serial or ANDROID_SERIAL; check 'adb devices')"

model="$("$ADB" "${ADB_ARGS[@]}" shell getprop ro.product.model | tr -d '\r')"
release="$("$ADB" "${ADB_ARGS[@]}" shell getprop ro.build.version.release | tr -d '\r')"
sdk="$("$ADB" "${ADB_ARGS[@]}" shell getprop ro.build.version.sdk | tr -d '\r')"
echo "==> device: ${model:-unknown} Android ${release:-?} (SDK ${sdk:-?})"

echo "==> installing $APK"
"$ADB" "${ADB_ARGS[@]}" install -r "$APK" >/dev/null

"$ADB" "${ADB_ARGS[@]}" logcat -c 2>/dev/null || true
"$ADB" "${ADB_ARGS[@]}" shell am force-stop "$PKG" >/dev/null 2>&1 || true
"$ADB" "${ADB_ARGS[@]}" shell am start -W -n "$ACTIVITY" >/dev/null

cat <<'EOF'
==> waiting for VPN start
    1. On the device, tap Start.
    2. Grant the VPN permission dialog if it appears.
    The script watches logcat for "started engine around fd=".
EOF

start_deadline=$((SECONDS + TIMEOUT))
started=""
while ((SECONDS < start_deadline)); do
    started="$("$ADB" "${ADB_ARGS[@]}" logcat -d -v brief \
        -s TunCakeVpnService:I '*:S' 2>/dev/null | grep -m1 'started engine around fd=' || true)"
    [[ -n "$started" ]] && break
    sleep 1
done
if [[ -z "$started" ]]; then
    echo "--- last TunCakeVpnService logcat ---" >&2
    "$ADB" "${ADB_ARGS[@]}" logcat -d -v brief -s TunCakeVpnService:I '*:S' 2>/dev/null | tail -n 40 >&2 || true
    fail "engine did not start within ${TIMEOUT}s; grant VPN permission and tap Start"
fi
echo "PASS start: $started"

if [[ $DO_REBUILD -eq 1 ]]; then
    echo "==> exercising Rebuild fd"
    "$ADB" "${ADB_ARGS[@]}" shell am start-foreground-service \
        -n "$SERVICE" -a "${PKG}.REBUILD" >/dev/null 2>&1 || true
    rebuild_deadline=$((SECONDS + 30))
    rebuilt=""
    while ((SECONDS < rebuild_deadline)); do
        rebuilt="$("$ADB" "${ADB_ARGS[@]}" logcat -d -v brief \
            -s TunCakeVpnService:I '*:S' 2>/dev/null | grep -m1 'rebuilt engine around fd=' || true)"
        [[ -n "$rebuilt" ]] && break
        sleep 1
    done
    [[ -n "$rebuilt" ]] || fail "no rebuild log after ACTION_REBUILD (check logcat)"
    echo "PASS rebuild: $rebuilt"
fi

cat <<EOF
==> manual finish
    - Tap Traffic; expect snapshot.global.packets/bytes to grow in statusJSON.
    - Tap Stop; expect running=false and the foreground notification to disappear.
    - Record model=${model:-?} android=${release:-?} sdk=${sdk:-?} and the logs above.
EOF
