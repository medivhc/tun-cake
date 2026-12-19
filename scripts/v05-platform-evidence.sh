#!/usr/bin/env bash
# V05-08 (P80) Windows / Android platform closure evidence helper.
#
#   scripts/v05-platform-evidence.sh preflight [--json PATH]
#   scripts/v05-platform-evidence.sh emit --id ID --output BUNDLE.json ...
#   scripts/v05-platform-evidence.sh validate --file BUNDLE.json [--allow-synthetic]
#   scripts/v05-platform-evidence.sh report [--bundle BUNDLE.json ...]
#       [--directory DIR] [--json PATH] [--markdown PATH] [--allow-synthetic]
#   scripts/v05-platform-evidence.sh backfill --report REPORT.json
#       [--json PATH] [--markdown PATH]
#   scripts/v05-platform-evidence.sh audit --report REPORT.json
#       [--packet BACKFILL.json] [--json PATH] [--markdown PATH]
#
# preflight inspects the host (Windows/admin/wintun.dll, arm64 adb device) and
# reports READY/BLOCKED/NOT RUN; it never marks W7/A9/A10 PASS. emit builds a
# bundle from target-machine run inputs (used by e2e-windows.ps1 and
# e2e-android.sh on PASS). validate checks a target-machine evidence bundle
# (see docs/acceptance/v05-platform-evidence-schema.md) and refuses PASS
# unless raw target-machine logs and artifact metadata match. report validates
# a set of bundles, derives evidence_status/closure_ready, and keeps
# repository platform_status (W7=BLOCKED/A9=NOT RUN/A10=BLOCKED) and
# upgrades_status=false until the ledger is backfilled manually. backfill turns
# a report into a manual review packet (applied=false, upgrades_status=false);
# it never edits the matrix or ledger and returns 0 only when closure_ready.
# audit re-checks a saved report (and optional packet) against bundle files on
# disk for hash drift/safety invariants; it never edits the matrix or ledger.
set -euo pipefail
ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
PYTHON=${PYTHON:-python3}
command -v "$PYTHON" >/dev/null 2>&1 || {
  echo "v05-evidence: ERROR: python3 is required" >&2
  exit 2
}
exec "$PYTHON" "$ROOT/scripts/v05-platform-evidence.py" "$@"
