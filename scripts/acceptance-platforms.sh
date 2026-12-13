#!/usr/bin/env bash
# Generate committed Windows/Android acceptance records.
#
# The real checks live in scripts/smoke-platforms.sh (which in turn calls the
# per-platform build-host smoke entry points). This script only orchestrates
# one run per platform and renders docs/acceptance-windows.md and
# docs/acceptance-android.md from the machine-readable reports.
#
# Usage:
#   scripts/acceptance-platforms.sh                 # Windows + Android
#   scripts/acceptance-platforms.sh --windows
#   scripts/acceptance-platforms.sh --android
#   scripts/acceptance-platforms.sh --android --emulator
#   scripts/acceptance-platforms.sh --android --serial emulator-5554
#   scripts/acceptance-platforms.sh --no-release    # skip the Windows zip
#   scripts/acceptance-platforms.sh --no-aar        # skip gomobile
#   scripts/acceptance-platforms.sh --out-dir /tmp/acceptance
#
# Exit codes: 0 = every selected platform's executed checks passed
#             (BLOCKED/SKIP allowed), 1 = a check failed.
set -euo pipefail

log() { printf 'acceptance: %s\n' "$*"; }
die() { printf 'acceptance: ERROR: %s\n' "$*" >&2; exit 1; }

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
GO=${GO:-$(command -v go 2>/dev/null || true)}
if [ -z "$GO" ]; then
  for cand in /usr/local/go/bin/go /usr/lib/go/bin/go; do
    if [ -x "$cand" ]; then GO=$cand; break; fi
  done
fi
[ -n "$GO" ] || die "no Go toolchain found; set GO=/path/to/go"
PYTHON=${PYTHON:-python3}
command -v "$PYTHON" >/dev/null 2>&1 || die "python3 is required to render the acceptance records"

RUN_WINDOWS=1
RUN_ANDROID=1
EMULATOR=0
SERIAL=""
NO_RELEASE=0
NO_AAR=0
OUT_DIR="$ROOT/docs"

usage() {
  sed -n '2,20p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --windows) RUN_WINDOWS=1; RUN_ANDROID=0 ;;
    --android) RUN_WINDOWS=0; RUN_ANDROID=1 ;;
    --all) RUN_WINDOWS=1; RUN_ANDROID=1 ;;
    --emulator) EMULATOR=1 ;;
    --serial)
      [ "$#" -ge 2 ] || die "--serial needs a value"
      SERIAL=$2
      shift
      ;;
    --no-release) NO_RELEASE=1 ;;
    --no-aar) NO_AAR=1 ;;
    --out-dir)
      [ "$#" -ge 2 ] || die "--out-dir needs a path"
      OUT_DIR=$2
      shift
      ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown argument: $1 (try --help)" ;;
  esac
  shift
done

[ "$RUN_WINDOWS" -eq 1 ] || [ "$RUN_ANDROID" -eq 1 ] ||
  die "nothing selected (use --windows/--android/--all)"

mkdir -p "$OUT_DIR" "$ROOT/dist"
OVERALL=0

render() {
  local platform=$1 json=$2 out=$3 command=$4
  if [ ! -f "$json" ]; then
    log "missing machine report $json; cannot render $out" >&2
    OVERALL=1
    return 0
  fi
  "$PYTHON" "$ROOT/scripts/render-acceptance-report.py" \
    "$platform" "$json" "$out" "$command" || OVERALL=1
}

run_windows() {
  local report="$ROOT/dist/acceptance-windows-smoke.md"
  local json="$ROOT/dist/acceptance-windows-smoke.json"
  local args=(--report "$report" --json "$json")
  if [ "$NO_RELEASE" -eq 1 ]; then args+=(--no-release); fi
  log "==> Windows host/package smoke"
  if ! "$ROOT/scripts/smoke-windows-build.sh" "${args[@]}"; then OVERALL=1; fi
  local cmd="scripts/acceptance-windows.sh"
  if [ "$NO_RELEASE" -eq 1 ]; then cmd+=" --no-release"; fi
  render windows "$json" "$OUT_DIR/acceptance-windows.md" "$cmd"
}

run_android() {
  local report="$ROOT/dist/acceptance-android-smoke.md"
  local json="$ROOT/dist/acceptance-android-smoke.json"
  local args=(--android --report "$report" --json "$json")
  if [ "$NO_AAR" -eq 1 ]; then args+=(--no-android-aar); fi
  if [ "$EMULATOR" -eq 1 ]; then args+=(--android-emulator); fi
  if [ -n "$SERIAL" ]; then args+=(--android-serial "$SERIAL"); fi
  log "==> Android build/AAR/device smoke"
  if ! "$ROOT/scripts/smoke-platforms.sh" "${args[@]}"; then OVERALL=1; fi
  local cmd="scripts/acceptance-android.sh"
  [ "$NO_AAR" -eq 1 ] && cmd+=" --no-aar"
  [ "$EMULATOR" -eq 1 ] && cmd+=" --emulator"
  [ -n "$SERIAL" ] && cmd+=" --serial $SERIAL"
  render android "$json" "$OUT_DIR/acceptance-android.md" "$cmd"
}

if [ "$RUN_WINDOWS" -eq 1 ]; then run_windows; fi
if [ "$RUN_ANDROID" -eq 1 ]; then run_android; fi

if [ "$OVERALL" -eq 1 ]; then
  log "one or more acceptance checks failed; records still written for review"
  exit 1
fi
log "acceptance records: $OUT_DIR/acceptance-windows.md $OUT_DIR/acceptance-android.md"
