#!/usr/bin/env bash
# Script the Windows/wintun and Android platform smoke for release preparation.
#
# The heavy lifting stays in the existing per-platform entry points:
#   - Windows build host: scripts/smoke-windows-build.sh
#   - Windows real device: scripts/e2e-windows.ps1 (elevated Windows host)
#   - Android build host: scripts/build-android-aar.sh + GOOS=android build/vet
#   - Android emulator: scripts/e2e-android-emulator.sh
#   - Android real device: scripts/e2e-android.sh
#
# This wrapper runs the build-host checks that are safe on Linux, records the
# target-device items as BLOCKED/SKIP instead of upgrading them, and writes one
# release-oriented report:
#
#   dist/platform-smoke-report.md
#   dist/platform-smoke-report.json
#
# Usage:
#   scripts/smoke-platforms.sh                     # Windows host + Android host/AAR
#   scripts/smoke-platforms.sh --windows           # Windows build-host smoke only
#   scripts/smoke-platforms.sh --android           # Android build-host/AAR only
#   scripts/smoke-platforms.sh --no-release        # skip the Windows zip step
#   scripts/smoke-platforms.sh --no-android-aar    # skip gomobile
#   scripts/smoke-platforms.sh --android-emulator  # additionally boot the x86_64 AVD
#   scripts/smoke-platforms.sh --android-serial emulator-5554
#   scripts/smoke-platforms.sh --report /tmp/platform.md --json /tmp/platform.json
#
# Environment:
#   SMOKE_PLATFORM_REPORT, SMOKE_PLATFORM_JSON, SMOKE_PLATFORM_OUT
#   SMOKE_ANDROID_TARGETS (default: android/arm64)
#   SMOKE_EMULATOR_TIMEOUT (default: 180)
#   ANDROID_HOME / ANDROID_SDK_ROOT, ANDROID_SERIAL, GO
#
# Exit codes: 0 = every executed check passed (BLOCKED/SKIP allowed),
#             1 = a check failed.
set -euo pipefail

log() { printf 'platform-smoke: %s\n' "$*"; }
die() { printf 'platform-smoke: ERROR: %s\n' "$*" >&2; exit 1; }

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
GO=${GO:-$(command -v go 2>/dev/null || true)}
if [ -z "$GO" ]; then
  for cand in /usr/local/go/bin/go /usr/lib/go/bin/go; do
    if [ -x "$cand" ]; then GO=$cand; break; fi
  done
fi
[ -n "$GO" ] || die "no Go toolchain found; set GO=/path/to/go"

VERSION=${VERSION:-$(sed -n 's/^var version = "\([^"]*\)"/\1/p' \
  "$ROOT/cmd/tun-cake/main.go" | head -1)}
[ -n "$VERSION" ] || die "could not determine version from cmd/tun-cake/main.go"

OUT=${SMOKE_PLATFORM_OUT:-"$ROOT/dist"}
REPORT=${SMOKE_PLATFORM_REPORT:-}
JSON=${SMOKE_PLATFORM_JSON:-}
RUN_WINDOWS=1
RUN_ANDROID=1
NO_RELEASE=0
ANDROID_AAR=1
ANDROID_EMULATOR=0
ANDROID_SERIAL=${ANDROID_SERIAL:-}
SMOKE_ANDROID_TARGETS=${SMOKE_ANDROID_TARGETS:-android/arm64}
EMULATOR_TIMEOUT=${SMOKE_EMULATOR_TIMEOUT:-180}

usage() {
  sed -n '2,35p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --windows) RUN_WINDOWS=1; RUN_ANDROID=0 ;;
    --android) RUN_WINDOWS=0; RUN_ANDROID=1 ;;
    --all) RUN_WINDOWS=1; RUN_ANDROID=1 ;;
    --no-release) NO_RELEASE=1 ;;
    --no-android-aar) ANDROID_AAR=0 ;;
    --android-emulator) ANDROID_EMULATOR=1; ANDROID_AAR=1 ;;
    --android-serial)
      [ "$#" -ge 2 ] || die "--android-serial needs a value"
      ANDROID_SERIAL=$2
      shift
      ;;
    --report)
      [ "$#" -ge 2 ] || die "--report needs a path"
      REPORT=$2
      shift
      ;;
    --json)
      [ "$#" -ge 2 ] || die "--json needs a path"
      JSON=$2
      shift
      ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown argument: $1 (try --help)" ;;
  esac
  shift
done

[ "$RUN_WINDOWS" -eq 1 ] || [ "$RUN_ANDROID" -eq 1 ] ||
  die "nothing selected (use --windows/--android/--all)"
if [ -z "$REPORT" ]; then
  REPORT="$OUT/platform-smoke-report.md"
fi
[ -n "$JSON" ] || JSON="${REPORT%.md}.json"

mkdir -p "$(dirname "$REPORT")" "$(dirname "$JSON")"
WORK=$(mktemp -d "${TMPDIR:-/tmp}/tun-cake-platform-smoke.XXXXXX")
RESULTS="$WORK/results.tsv"
: >"$RESULTS"
FAILED=0
BLOCKED=0

cleanup() { set +e; rm -rf "$WORK"; }
trap cleanup EXIT INT TERM

record() {
  local status=$1 id=$2 name=$3 detail=$4
  printf '%s\t%s\t%s\t%s\n' "$status" "$id" "$name" "$detail" >>"$RESULTS"
  printf 'platform-smoke: %-8s %-24s %s\n' "$status" "$name" "$detail"
  case "$status" in
    FAIL) FAILED=1 ;;
    BLOCKED|SKIP) BLOCKED=$((BLOCKED + 1)) ;;
  esac
}

# run_check <id> <name> <command...>. Exit 77 = SKIP.
run_check() {
  local id=$1 name=$2 rc=0 detail=""
  local logfile="$WORK/$id.log"
  shift 2
  log "==> $id $name"
  "$@" >"$logfile" 2>&1 || rc=$?
  detail=$(grep -v '^[[:space:]]*$' "$logfile" | tail -n 1 || true)
  case "$rc" in
    0) record PASS "$id" "$name" "${detail:-ok}" ;;
    77) record SKIP "$id" "$name" "${detail:-skipped}" ;;
    *)
      if [ -s "$logfile" ]; then
        log "--- $id log (last 20 lines) ---"
        tail -n 20 "$logfile" >&2
        log "--- end $id log ---"
      fi
      record FAIL "$id" "$name" "${detail:-failed (see $logfile)}"
      ;;
  esac
}

check_windows_host() {
  local args=()
  if [ "$NO_RELEASE" -eq 1 ]; then args+=(--no-release); fi
  ( cd "$ROOT" && SMOKE_REPORT="$OUT/windows-smoke-report.md" \
      SMOKE_JSON="$OUT/windows-smoke-report.json" \
      SMOKE_ARTIFACTS="$OUT/windows-smoke" \
      "$ROOT/scripts/smoke-windows-build.sh" "${args[@]}" )
}

check_android_build() {
  ( cd "$ROOT" && GOOS=android GOARCH=arm64 CGO_ENABLED=0 "$GO" build ./... )
}

check_android_vet() {
  ( cd "$ROOT" && GOOS=android GOARCH=arm64 CGO_ENABLED=0 "$GO" vet ./... )
}

check_android_test_compile() {
  ( cd "$ROOT" && GOOS=android GOARCH=arm64 CGO_ENABLED=0 \
      "$GO" test -exec=true -count=1 ./... )
}

check_android_aar() {
  if [ -z "${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}" ]; then
    echo "ANDROID_HOME/ANDROID_SDK_ROOT not set; AAR build needs the Android SDK"
    return 77
  fi
  command -v unzip >/dev/null 2>&1 || {
    echo "unzip is required to inspect the AAR"
    return 1
  }
  local aar="$ROOT/android/app/libs/tuncake.aar"
  ( cd "$ROOT" && ANDROID_TARGETS="$SMOKE_ANDROID_TARGETS" \
      ./scripts/build-android-aar.sh ) || return 1
  [ -f "$aar" ] || { echo "AAR not found at $aar"; return 1; }
  local entries
  entries=$(unzip -Z1 "$aar") || return 1
  printf '%s\n' "$entries" | grep -Fqx classes.jar ||
    { echo "AAR missing classes.jar"; return 1; }
  printf '%s\n' "$entries" | grep -Fq 'jni/arm64-v8a/libgojni.so' ||
    { echo "AAR missing arm64-v8a libgojni.so"; return 1; }
  if printf '%s' "$SMOKE_ANDROID_TARGETS" | grep -Fq 'android/amd64'; then
    printf '%s\n' "$entries" | grep -Fq 'jni/x86_64/libgojni.so' ||
      { echo "AAR missing x86_64 libgojni.so"; return 1; }
  fi
  echo "$(stat -c %s "$aar") bytes; $(printf '%s\n' "$entries" | wc -l) entries"
}

check_android_emulator() {
  if [ "$ANDROID_EMULATOR" -eq 0 ]; then
    echo "not requested; pass --android-emulator to boot the x86_64 AVD"
    return 77
  fi
  ( cd "$ROOT" && ./scripts/e2e-android-emulator.sh \
      --timeout "$EMULATOR_TIMEOUT" )
}

check_android_device() {
  ( cd "$ROOT" && ./scripts/e2e-android.sh --serial "$ANDROID_SERIAL" )
}

if [ "$RUN_WINDOWS" -eq 1 ]; then
  run_check W1 windows-host check_windows_host
  record BLOCKED W7 windows-real-wintun \
    "needs Windows 10/11 + administrator + matching wintun.dll; run scripts/e2e-windows.ps1"
fi

if [ "$RUN_ANDROID" -eq 1 ]; then
  run_check A1 android-cross-build check_android_build
  run_check A1 android-cross-vet check_android_vet
  run_check A2 android-test-compile check_android_test_compile
  if [ "$ANDROID_AAR" -eq 1 ]; then
    run_check A5 android-aar check_android_aar
  else
    record SKIP A5 android-aar "skipped by --no-android-aar"
  fi
  run_check A8 android-emulator check_android_emulator
  if [ -n "$ANDROID_SERIAL" ]; then
    run_check A10 android-real-device check_android_device
  else
    record BLOCKED A10 android-real-device \
      "no ANDROID_SERIAL/--android-serial; arm64 device acceptance remains BLOCKED"
  fi
fi

if [ "$FAILED" -eq 1 ]; then RESULT=FAIL
elif [ "$BLOCKED" -gt 0 ]; then RESULT=PASS_WITH_BLOCKED
else RESULT=PASS
fi

COMMIT=$(git -C "$ROOT" rev-parse --short=12 HEAD 2>/dev/null || echo unknown)
if [ -n "$(git -C "$ROOT" status --porcelain 2>/dev/null || true)" ]; then
  DIRTY=true
else
  DIRTY=false
fi
NOW=$(date -u +%Y-%m-%dT%H:%M:%SZ)
HOST=$(uname -srm)
GO_VERSION=$("$GO" version | awk '{print $3}')

json_escape() {
  local s=$1
  s=${s//\\/\\\\}
  s=${s//\"/\\\"}
  s=${s//$'\t'/ }
  s=${s//$'\n'/ }
  printf '%s' "$s"
}

{
  echo "# tun-cake Windows/Android platform smoke (P55)"
  echo
  echo "- date: $NOW"
  echo "- host: $HOST"
  echo "- go: $GO_VERSION"
  echo "- branch: $(git -C "$ROOT" branch --show-current 2>/dev/null || echo unknown)"
  echo "- commit: $COMMIT"
  echo "- version: $VERSION"
  echo "- windows: $RUN_WINDOWS"
  echo "- android: $RUN_ANDROID"
  echo "- result: **$RESULT**"
  echo "- windows report: $OUT/windows-smoke-report.md"
  echo "- machine report: $JSON"
  echo
  echo "| result | id | check | evidence |"
  echo "|---|---|---|---|"
  while IFS=$'\t' read -r status id name detail; do
    printf '| %s | %s | %s | %s |\n' "$status" "$id" "$name" "$detail"
  done <"$RESULTS"
  echo
  echo "Real Wintun traffic and arm64 device acceptance are not covered here;"
  echo "run scripts/e2e-windows.ps1 and scripts/e2e-android.sh on the target"
  echo "devices and attach the evidence before marking W7/A10 PASS."
} >"$REPORT"

{
  echo "{"
  echo "  \"generated_at\": \"$NOW\","
  echo "  \"host\": \"$HOST\","
  echo "  \"go\": \"$GO_VERSION\","
  echo "  \"branch\": \"$(git -C "$ROOT" branch --show-current 2>/dev/null || echo unknown)\","
  echo "  \"commit\": \"$COMMIT\","
  echo "  \"dirty\": $DIRTY,"
  echo "  \"version\": \"$VERSION\","
  echo "  \"windows\": $RUN_WINDOWS,"
  echo "  \"android\": $RUN_ANDROID,"
  echo "  \"result\": \"$RESULT\","
  echo "  \"checks\": ["
  first=1
  while IFS=$'\t' read -r status id name detail; do
    if [ "$first" -eq 1 ]; then first=0; else echo ","; fi
    printf '    {"id":"%s","check":"%s","status":"%s","detail":"%s"}' \
      "$(json_escape "$id")" "$(json_escape "$name")" \
      "$(json_escape "$status")" "$(json_escape "$detail")"
  done <"$RESULTS"
  echo
  echo "  ],"
  echo "  \"blocked\": ["
  first=1
  while IFS=$'\t' read -r status id name detail; do
    case "$status" in BLOCKED|SKIP) ;; *) continue ;; esac
    if [ "$first" -eq 1 ]; then first=0; else echo ","; fi
    printf '    {"id":"%s","status":"%s","detail":"%s"}' \
      "$(json_escape "$id")" "$(json_escape "$status")" "$(json_escape "$detail")"
  done <"$RESULTS"
  echo
  echo "  ]"
  echo "}"
} >"$JSON"

log "result: $RESULT"
log "report: $REPORT"
log "json: $JSON"
if [ "$FAILED" -eq 1 ]; then exit 1; fi
