#!/usr/bin/env bash
# Automated Android VpnService E2E on an x86_64 emulator (issue #11 / P42).
#
# The arm64 APK cannot install on an x86_64 AVD, so this wrapper builds the
# gomobile AAR with both ABIs, boots a headless emulator (or reuses a running
# one), grants the VPN app-op, and drives the same critical path as
# scripts/e2e-android.sh:
#
#   install -> start -> tunnel -> traffic -> disconnect -> reconnect
#           -> traffic again -> fd rebuild -> stop
#
# A real arm64 phone is still the final acceptance target. This path makes the
# Android data plane reproducible on a build host with KVM and the Android SDK.
#
# Preflight: the APK is built/validated (x86_64 slice) and the AVD's free disk
# is checked before an emulator is launched, so a missing ABI or a full disk
# fails fast instead of leaving an unbootable AVD behind.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SDK="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-$HOME/Android/Sdk}}"
EMULATOR="${EMULATOR:-$SDK/emulator/emulator}"
ADB="${ADB:-$SDK/platform-tools/adb}"
AVD="${ANDROID_AVD:-ci35}"
PORT="${ANDROID_EMULATOR_PORT:-5554}"
SERIAL="${ANDROID_SERIAL:-emulator-$PORT}"
TIMEOUT=180
BOOT_TIMEOUT=240
TRAFFIC_TIMEOUT=60
SKIP_BUILD=0
WIPE=1
KEEP=0
MIN_FREE_MB="${ANDROID_EMULATOR_MIN_FREE_MB:-7400}"
MIN_FREE_MB_SET=0
[[ -n "${ANDROID_EMULATOR_MIN_FREE_MB:-}" ]] && MIN_FREE_MB_SET=1
DATA_IMAGE="${ANDROID_EMULATOR_DATA_IMAGE:-}"
PARTITION_MB="${ANDROID_EMULATOR_PARTITION_MB:-1024}"
SDCARD_MB="${ANDROID_EMULATOR_SDCARD_MB:-64}"
APK=""
REPORT=""

usage() {
    cat <<'EOF'
Usage: scripts/e2e-android-emulator.sh [options]

Builds an arm64+x86_64 AAR/APK, boots a headless x86_64 emulator and runs the
Android critical path from scripts/e2e-android.sh.

Options:
  --avd <name>            AVD name (default: $ANDROID_AVD or ci35)
  --port <port>           emulator console port (default: $ANDROID_EMULATOR_PORT or 5554)
  --serial <serial>       reuse an attached device instead of booting an AVD
  --apk <path>            use an existing APK (implies --skip-build)
  --skip-build            do not rebuild the AAR/APK
  --no-wipe               keep emulator user data (default wipes for a clean install)
  --keep-emulator         leave a launched emulator running after the test
  --timeout <sec>         start/tunnel/rebuild/stop log timeout (default 180)
  --boot-timeout <sec>    emulator boot timeout (default 240)
  --traffic-timeout <s>   traffic-forwarded log timeout (default 60)
  --min-free-mb <mb>      required free disk on the AVD filesystem before boot
                          (default: 7400, the user-data partition requirement)
  --data-image <path>     use a persistent user-data image instead of the
                          default 6 GiB <temp> partition; useful on a build
                          host that cannot spare 7.4 GB of free disk
  --partition-size <mb>   data partition size for --data-image (default 1024)
  --sdcard-size <mb>      sdcard image for --data-image (default 64)
  --report <path>         markdown report (default: dist/android-emulator-report.md)
  -h, --help              show this help

Environment:
  ANDROID_HOME or ANDROID_SDK_ROOT   Android SDK (with emulator, platform-tools, NDK)
  ANDROID_NDK_HOME                   optional if the NDK lives under $ANDROID_HOME/ndk
  ANDROID_AVD / ANDROID_EMULATOR_PORT / ANDROID_SERIAL
  ANDROID_EMULATOR_MIN_FREE_MB       default free-disk floor (7400 MB)
  ANDROID_EMULATOR_DATA_IMAGE        persistent user-data image (small-disk mode)
  ANDROID_EMULATOR_PARTITION_MB      data partition size with a data image (1024)
  ANDROID_EMULATOR_SDCARD_MB         sdcard image size with a data image (64)
  ADB / EMULATOR                     override the binaries
  ANDROID_TARGETS                    default android/arm64,android/amd64

Prerequisites: KVM (/dev/kvm) for usable speed, system image for the AVD, and
JDK 17/Gradle for the demo APK. The first VPN consent is granted through
`appops set <pkg> ACTIVATE_VPN allow`; if a ROM ignores that, run the device
path manually as documented in docs/acceptance/android-e2e.md.
EOF
}

fail() {
    echo "e2e-android-emulator: $*" >&2
    exit 2
}

while (($#)); do
    case "$1" in
        --avd)
            [[ $# -ge 2 ]] || fail "--avd needs a value"
            AVD="$2"
            shift 2
            ;;
        --port)
            [[ $# -ge 2 ]] || fail "--port needs a value"
            PORT="$2"
            shift 2
            ;;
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
        --skip-build)
            SKIP_BUILD=1
            shift
            ;;
        --no-wipe)
            WIPE=0
            shift
            ;;
        --keep-emulator)
            KEEP=1
            shift
            ;;
        --timeout)
            [[ $# -ge 2 ]] || fail "--timeout needs a value"
            TIMEOUT="$2"
            shift 2
            ;;
        --boot-timeout)
            [[ $# -ge 2 ]] || fail "--boot-timeout needs a value"
            BOOT_TIMEOUT="$2"
            shift 2
            ;;
        --traffic-timeout)
            [[ $# -ge 2 ]] || fail "--traffic-timeout needs a value"
            TRAFFIC_TIMEOUT="$2"
            shift 2
            ;;
        --min-free-mb)
            [[ $# -ge 2 ]] || fail "--min-free-mb needs a value"
            MIN_FREE_MB="$2"
            MIN_FREE_MB_SET=1
            shift 2
            ;;
        --data-image)
            [[ $# -ge 2 ]] || fail "--data-image needs a value"
            DATA_IMAGE="$2"
            shift 2
            ;;
        --partition-size)
            [[ $# -ge 2 ]] || fail "--partition-size needs a value"
            PARTITION_MB="$2"
            shift 2
            ;;
        --sdcard-size)
            [[ $# -ge 2 ]] || fail "--sdcard-size needs a value"
            SDCARD_MB="$2"
            shift 2
            ;;
        --report)
            [[ $# -ge 2 ]] || fail "--report needs a value"
            REPORT="$2"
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

[[ "$PORT" =~ ^[0-9]+$ ]] && ((PORT > 0 && PORT < 65535)) || \
    fail "--port must be a number between 1 and 65535"
[[ "$TIMEOUT" =~ ^[0-9]+$ ]] && ((TIMEOUT > 0)) || fail "--timeout must be a positive integer"
[[ "$BOOT_TIMEOUT" =~ ^[0-9]+$ ]] && ((BOOT_TIMEOUT > 0)) || \
    fail "--boot-timeout must be a positive integer"
[[ "$TRAFFIC_TIMEOUT" =~ ^[0-9]+$ ]] && ((TRAFFIC_TIMEOUT > 0)) || \
    fail "--traffic-timeout must be a positive integer"
[[ "$MIN_FREE_MB" =~ ^[0-9]+$ ]] || fail "--min-free-mb must be a non-negative integer"
[[ "$PARTITION_MB" =~ ^[0-9]+$ ]] && ((PARTITION_MB >= 512)) || \
    fail "--partition-size must be an integer >= 512"
[[ "$SDCARD_MB" =~ ^[0-9]+$ ]] || fail "--sdcard-size must be a non-negative integer"

SDCARD_IMAGE=""
if [[ -n "$DATA_IMAGE" ]]; then
    mkdir -p "$(dirname "$DATA_IMAGE")" || fail "cannot create $(dirname "$DATA_IMAGE")"
    if [[ ! -e "$DATA_IMAGE" ]]; then
        truncate -s "${PARTITION_MB}M" "$DATA_IMAGE" || \
            fail "cannot create data image $DATA_IMAGE"
    fi
    [[ -w "$DATA_IMAGE" ]] || fail "data image is not writable: $DATA_IMAGE"
    if ((SDCARD_MB > 0)); then
        SDCARD_IMAGE="${DATA_IMAGE%.*}-sdcard.img"
        if [[ ! -e "$SDCARD_IMAGE" ]]; then
            truncate -s "${SDCARD_MB}M" "$SDCARD_IMAGE" || \
                fail "cannot create sdcard image $SDCARD_IMAGE"
        fi
    fi
    # The default 7400 MB floor is for the AVD's 6 GiB <temp> userdata. With an
    # explicit image only that file plus a small metadata margin is needed.
    if ((MIN_FREE_MB_SET == 0)); then
        MIN_FREE_MB=$((PARTITION_MB + 500))
    fi
fi

[[ -d "$SDK" ]] || fail "Android SDK not found: $SDK (set ANDROID_HOME or ANDROID_SDK_ROOT)"
[[ -x "$ADB" ]] || fail "adb not found: $ADB"

REPORT="${REPORT:-$ROOT/dist/android-emulator-report.md}"
mkdir -p "$(dirname "$REPORT")"
EMU_LOG="${REPORT%.md}.emulator.log"
E2E_LOG="${REPORT%.md}.e2e.log"
: >"$EMU_LOG"
: >"$E2E_LOG"

REUSE=0
LAUNCHED=0
EMU_PID=""
cleanup() {
    local rc=$?
    trap - EXIT
    if [[ $LAUNCHED -eq 1 && $KEEP -eq 0 ]]; then
        echo "==> shutting down emulator $SERIAL" >&2
        "$ADB" -s "$SERIAL" emu kill >/dev/null 2>&1 || true
        if [[ -n "$EMU_PID" ]]; then
            kill "$EMU_PID" >/dev/null 2>&1 || true
        fi
    fi
    exit "$rc"
}
trap cleanup EXIT

# Preflight build: produce the APK and prove it carries the x86_64 slice before
# an emulator is booted. Building after boot used to waste minutes when the AAR
# was built for arm64 only, and left an AVD half-initialised for nothing.
if [[ $SKIP_BUILD -eq 0 ]]; then
    export ANDROID_HOME="$SDK"
    if [[ -z "${ANDROID_NDK_HOME:-}" && -d "$SDK/ndk" ]]; then
        ANDROID_NDK_HOME="$(find "$SDK/ndk" -mindepth 1 -maxdepth 1 -type d | sort -V | tail -n 1)"
        export ANDROID_NDK_HOME
    fi
    echo "==> building universal AAR (${ANDROID_TARGETS:-android/arm64,android/amd64}) and demo APK"
    ANDROID_TARGETS="${ANDROID_TARGETS:-android/arm64,android/amd64}" \
        "$ROOT/scripts/build-android-aar.sh"
    (cd "$ROOT/android" && ./gradlew :app:assembleDebug --no-daemon)
fi

APK="${APK:-$ROOT/android/app/build/outputs/apk/debug/app-debug.apk}"
[[ -f "$APK" ]] || fail "APK not found: $APK (run without --skip-build or pass --apk)"
apk_listing="$(unzip -l "$APK" 2>/dev/null || true)"
if ! grep -q 'lib/x86_64/libgojni.so' <<<"$apk_listing"; then
    fail "APK has no x86_64 libgojni.so: $APK (rebuild with ANDROID_TARGETS=android/arm64,android/amd64)"
fi
echo "==> preflight: APK has the x86_64 slice"

if "$ADB" -s "$SERIAL" get-state >/dev/null 2>&1; then
    REUSE=1
    echo "==> reusing attached device $SERIAL"
else
    [[ -x "$EMULATOR" ]] || fail "emulator not found: $EMULATOR"
    if ! "$EMULATOR" -list-avds 2>/dev/null | grep -qx "$AVD"; then
        fail "AVD '$AVD' not found; create it with:
  avdmanager create avd -n $AVD -k 'system-images;android-35;google_atd;x86_64' --device pixel_6"
    fi
    # A full disk makes the emulator exit before boot; fail before launching so
    # the operator gets the free-space number instead of an emulator log tail.
    avd_home="${ANDROID_AVD_HOME:-${ANDROID_USER_HOME:-$HOME/.android}/avd}"
    if [[ -n "$DATA_IMAGE" ]]; then
        # The explicit image lives next to this path; that is the filesystem
        # that must hold it, not the default AVD home.
        disk_path="$(dirname "$DATA_IMAGE")"
    else
        disk_path="$avd_home"
    fi
    [[ -d "$disk_path" ]] || disk_path="${HOME:-$ROOT}"
    avail_mb="$(df -Pm "$disk_path" 2>/dev/null | awk 'NR==2 {print $4}')"
    if [[ ! "$avail_mb" =~ ^[0-9]+$ ]]; then
        echo "==> WARNING: cannot read free space on $disk_path; skipping disk preflight" >&2
    elif ((avail_mb < MIN_FREE_MB)); then
        fail "only ${avail_mb} MB free on $disk_path, below the ${MIN_FREE_MB} MB floor; the AVD/data image needs about 7.4 GB for its user-data partition. Free disk or lower --min-free-mb."
    else
        echo "==> preflight: ${avail_mb} MB free on $disk_path (floor ${MIN_FREE_MB} MB)"
    fi
    if [[ ! -r /dev/kvm ]]; then
        echo "==> WARNING: /dev/kvm is not readable; booting without acceleration will be slow" >&2
    fi
    echo "==> booting AVD $AVD as $SERIAL (headless)"
    EMU_ARGS=(
        -avd "$AVD"
        -port "$PORT"
        -no-window
        -no-audio
        -no-boot-anim
        -gpu swiftshader_indirect
        -no-snapshot
        -no-snapshot-save
    )
    if [[ $WIPE -eq 1 ]]; then
        EMU_ARGS+=(-wipe-data)
    fi
    if [[ -n "$DATA_IMAGE" ]]; then
        EMU_ARGS+=(-data "$DATA_IMAGE" -partition-size "$PARTITION_MB")
        if [[ -n "$SDCARD_IMAGE" ]]; then
            EMU_ARGS+=(-sdcard "$SDCARD_IMAGE")
        fi
    fi
    if [[ -r /dev/kvm ]]; then
        EMU_ARGS+=(-accel on)
    else
        EMU_ARGS+=(-accel off)
    fi
    "$EMULATOR" "${EMU_ARGS[@]}" >"$EMU_LOG" 2>&1 &
    EMU_PID=$!
    LAUNCHED=1
fi

echo "==> waiting for $SERIAL to attach (timeout ${BOOT_TIMEOUT}s)"
deadline=$((SECONDS + BOOT_TIMEOUT))
while ! "$ADB" -s "$SERIAL" get-state >/dev/null 2>&1; do
    if ((SECONDS >= deadline)); then
        tail -n 40 "$EMU_LOG" >&2 || true
        fail "emulator $SERIAL did not attach within ${BOOT_TIMEOUT}s; log: $EMU_LOG"
    fi
    if [[ $LAUNCHED -eq 1 && -n "$EMU_PID" ]] && ! kill -0 "$EMU_PID" 2>/dev/null; then
        tail -n 40 "$EMU_LOG" >&2 || true
        fail "emulator exited before attaching; log: $EMU_LOG"
    fi
    sleep 1
done

echo "==> waiting for $SERIAL to boot (timeout ${BOOT_TIMEOUT}s)"
while ((SECONDS < deadline)); do
    boot="$("$ADB" -s "$SERIAL" shell getprop sys.boot_completed 2>/dev/null | tr -d '\r' || true)"
    if [[ "$boot" == "1" ]]; then
        break
    fi
    if [[ $LAUNCHED -eq 1 && -n "$EMU_PID" ]] && ! kill -0 "$EMU_PID" 2>/dev/null; then
        tail -n 40 "$EMU_LOG" >&2 || true
        fail "emulator exited before boot; log: $EMU_LOG"
    fi
    sleep 2
done
boot="$("$ADB" -s "$SERIAL" shell getprop sys.boot_completed 2>/dev/null | tr -d '\r' || true)"
[[ "$boot" == "1" ]] || {
    tail -n 40 "$EMU_LOG" >&2 || true
    fail "emulator did not finish booting within ${BOOT_TIMEOUT}s"
}

# Keep the run deterministic and avoid the lock screen on ATD images.
"$ADB" -s "$SERIAL" shell settings put global window_animation_scale 0 >/dev/null 2>&1 || true
"$ADB" -s "$SERIAL" shell settings put global transition_animation_scale 0 >/dev/null 2>&1 || true
"$ADB" -s "$SERIAL" shell settings put global animator_duration_scale 0 >/dev/null 2>&1 || true
"$ADB" -s "$SERIAL" shell input keyevent 82 >/dev/null 2>&1 || true

model="$("$ADB" -s "$SERIAL" shell getprop ro.product.model 2>/dev/null | tr -d '\r' || true)"
release="$("$ADB" -s "$SERIAL" shell getprop ro.build.version.release 2>/dev/null | tr -d '\r' || true)"
sdk="$("$ADB" -s "$SERIAL" shell getprop ro.build.version.sdk 2>/dev/null | tr -d '\r' || true)"
abi="$("$ADB" -s "$SERIAL" shell getprop ro.product.cpu.abi 2>/dev/null | tr -d '\r' || true)"
echo "==> device: ${model:-unknown} Android ${release:-?} (SDK ${sdk:-?}, ${abi:-?})"

set +e
ADB="$ADB" "$ROOT/scripts/e2e-android.sh" \
    --serial "$SERIAL" \
    --apk "$APK" \
    --skip-build \
    --auto-grant \
    --timeout "$TIMEOUT" \
    --traffic-timeout "$TRAFFIC_TIMEOUT" 2>&1 | tee "$E2E_LOG"
rc=${PIPESTATUS[0]}
set -e

result="FAIL"
if [[ $rc -eq 0 ]] && grep -q '^e2e-android: PASS ' "$E2E_LOG"; then
    result="PASS"
fi
summary_line="$(grep -m1 '^e2e-android: PASS ' "$E2E_LOG" || true)"
traffic_packets="$(sed -n 's/.* traffic_packets=\([0-9][0-9]*\).*/\1/p' <<<"$summary_line")"
reconnect_packets="$(sed -n 's/.* reconnect_traffic_packets=\([0-9][0-9]*\).*/\1/p' <<<"$summary_line")"

cat >"$REPORT" <<EOF
# Android emulator E2E report

- **Result**: **$result**
- **Date**: $(date -u '+%Y-%m-%dT%H:%M:%SZ')
- **Device**: ${model:-unknown} / Android ${release:-?} (SDK ${sdk:-?}, ${abi:-?})
- **AVD**: \`$AVD\` (reused=$REUSE, launched=$LAUNCHED, wipe=$WIPE)
- **APK**: \`$APK\`
- **Command**: \`scripts/e2e-android.sh --serial $SERIAL --apk $APK --skip-build --auto-grant\`
- **Critical path**: install → start → tunnel → traffic → disconnect → reconnect → traffic → rebuild → stop
- **traffic_packets**: ${traffic_packets:-n/a}
- **reconnect_traffic_packets**: ${reconnect_packets:-n/a}

## e2e-android output

\`\`\`text
$(cat "$E2E_LOG")
\`\`\`

## Emulator log

\`\`\`text
$(tail -n 80 "$EMU_LOG" 2>/dev/null || true)
\`\`\`
EOF

echo "==> report: $REPORT"
if [[ $result != "PASS" ]]; then
    tail -n 40 "$E2E_LOG" >&2 || true
    fail "Android emulator E2E failed (exit=$rc); see $REPORT"
fi
echo "e2e-android-emulator: PASS model=${model:-unknown} sdk=${sdk:-?} abi=${abi:-?} traffic_packets=${traffic_packets:-n/a} reconnect_traffic_packets=${reconnect_packets:-n/a}"
