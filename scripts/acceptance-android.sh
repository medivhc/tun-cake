#!/usr/bin/env bash
# Android/VpnService acceptance record.
#
# Runs the Android arm64 build/test-compile/AAR smoke (optionally the x86_64
# emulator or an attached device) through scripts/smoke-platforms.sh and writes
# docs/acceptance-android.md.
#
# Usage:
#   scripts/acceptance-android.sh [--no-aar] [--out-dir DIR]
#   scripts/acceptance-android.sh --emulator
#   scripts/acceptance-android.sh --serial emulator-5554
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
exec "$ROOT/scripts/acceptance-platforms.sh" --android "$@"
