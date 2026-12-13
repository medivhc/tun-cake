#!/usr/bin/env bash
# Windows/wintun acceptance record.
#
# Runs the Windows build-host/package smoke through
# scripts/smoke-platforms.sh and writes docs/acceptance-windows.md.
#
# Usage: scripts/acceptance-windows.sh [--no-release] [--out-dir DIR]
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
exec "$ROOT/scripts/acceptance-platforms.sh" --windows "$@"
