#!/usr/bin/env bash
# Verify that the release version agrees in three places:
#
#   1. the source tree (daemon, mobile facade, Android app, docs links);
#   2. CHANGELOG.md and docs/release-notes/<version>.md;
#   3. the release artifacts (release-manifest.txt and the packaged -version).
#
# The version defaults to cmd/tun-cake/main.go. When --dir is omitted the
# artifact checks are recorded as SKIP, so the source/CHANGELOG gate can still
# run before packaging. Artifact layout/SHA/PE/ABI checks stay in
# scripts/verify-release-artifacts.sh; this script only proves the version.
#
# Usage:
#   scripts/verify-release-version.sh
#   scripts/verify-release-version.sh --dir /tmp/tun-cake-0.5.0
#   scripts/verify-release-version.sh --version 0.5.0 --report dist/version-report.md
#
# Exit codes: 0 = every executed check is PASS, 1 = at least one FAIL.
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
GO=${GO:-$(command -v go 2>/dev/null || true)}
if [ -z "$GO" ]; then
  for cand in /usr/local/go/bin/go /usr/lib/go/bin/go; do
    if [ -x "$cand" ]; then GO=$cand; break; fi
  done
fi

DIR=""
VERSION=""
REPORT=""

usage() {
  sed -n '2,21p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

die() { printf 'version-check: ERROR: %s\n' "$*" >&2; exit 1; }

while [ "$#" -gt 0 ]; do
  case "$1" in
    --dir) [ "$#" -ge 2 ] || die "--dir needs a path"; DIR=$2; shift ;;
    --version) [ "$#" -ge 2 ] || die "--version needs a value"; VERSION=$2; shift ;;
    --report) [ "$#" -ge 2 ] || die "--report needs a path"; REPORT=$2; shift ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown argument: $1 (try --help)" ;;
  esac
  shift
done

[ -n "$VERSION" ] || VERSION=$(sed -n 's/^var version = "\([^"]*\)"/\1/p' \
  "$ROOT/cmd/tun-cake/main.go" | head -1)
[ -n "$VERSION" ] || die "could not determine version from cmd/tun-cake/main.go"
[ -n "$REPORT" ] || REPORT="$ROOT/dist/version-report.md"
mkdir -p "$(dirname "$REPORT")"
: >"$REPORT"

FAILS=0
CHECKS=0

record() {
  local status=$1 id=$2 detail=$3
  CHECKS=$((CHECKS + 1))
  [ "$status" = "FAIL" ] && FAILS=$((FAILS + 1))
  printf 'version-check: %-4s %-24s %s\n' "$status" "$id" "$detail"
  printf '| %s | %s | %s |\n' "$status" "$id" "$detail" >>"$REPORT"
}

check() {
  local id=$1 detail=$2
  shift 2
  if "$@" >/dev/null 2>&1; then
    record PASS "$id" "$detail"
  else
    record FAIL "$id" "$detail"
  fi
}

contains() { grep -Fq -- "$2" "$1"; }
matches() { grep -Eq -- "$2" "$1"; }

{
  printf '# tun-cake version consistency report\n\n'
  printf -- '- version: `%s`\n' "$VERSION"
  printf -- '- repo: `%s`\n' "$ROOT"
  printf -- '- artifacts: `%s`\n' "${DIR:-not checked}"
  printf -- '- result: pending\n\n'
  printf '| Status | Check | Evidence |\n|---|---|---|\n'
} >>"$REPORT"

# 1. Source tree.
check source-daemon "cmd/tun-cake/main.go reports $VERSION" \
  contains "$ROOT/cmd/tun-cake/main.go" "var version = \"$VERSION\""
check source-mobile "mobile facade reports $VERSION" \
  contains "$ROOT/mobile/tuncake/tuncake.go" "const Version = \"$VERSION\""
check source-android "Android versionName is $VERSION" \
  contains "$ROOT/android/app/build.gradle.kts" "versionName = \"$VERSION\""
check source-android-code "Android versionCode is present" \
  matches "$ROOT/android/app/build.gradle.kts" '^[[:space:]]*versionCode[[:space:]]*=[[:space:]]*[0-9]+'
check docs-readme "README links release-notes/$VERSION.md" \
  contains "$ROOT/README.md" "release-notes/$VERSION.md"
check docs-release "RELEASE links release-notes/$VERSION.md" \
  contains "$ROOT/docs/RELEASE.md" "release-notes/$VERSION.md"
check docs-release-current "RELEASE marks $VERSION as current release" \
  contains "$ROOT/docs/RELEASE.md" "Current release: **$VERSION**"
check docs-notes "docs/release-notes/$VERSION.md exists" \
  test -f "$ROOT/docs/release-notes/$VERSION.md"
check docs-notes-version "release notes name $VERSION" \
  contains "$ROOT/docs/release-notes/$VERSION.md" "$VERSION"
check docs-notes-index "release-notes index has a $VERSION row" \
  contains "$ROOT/docs/release-notes/README.md" "($VERSION.md)"
check docs-notes-current "release-notes index states current version $VERSION" \
  contains "$ROOT/docs/release-notes/README.md" "当前代码版本仍是 **$VERSION**"
check docs-checklist "release checklist marks current version $VERSION" \
  contains "$ROOT/docs/release-checklist.md" "当前代码版本：\`$VERSION\`"

# 2. CHANGELOG.
check changelog-heading "CHANGELOG has ## [$VERSION]" \
  contains "$ROOT/CHANGELOG.md" "## [$VERSION]"
check changelog-date "CHANGELOG heading carries a release date" \
  matches "$ROOT/CHANGELOG.md" "^## \\[$VERSION\\] - [0-9]{4}-[0-9]{2}-[0-9]{2}$"

# 3. Artifacts.
if [ -z "$DIR" ]; then
  record SKIP artifacts-dir "no --dir supplied; artifact version not checked"
elif [ ! -d "$DIR" ]; then
  record FAIL artifacts-dir "artifact directory does not exist: $DIR"
else
  manifest="$DIR/release-manifest.txt"
  check artifacts-manifest "release-manifest.txt exists" test -f "$manifest"
  check artifacts-manifest-version "manifest reports version=$VERSION" \
    contains "$manifest" "version=$VERSION"

  host_arch=$("$GO" env GOHOSTARCH 2>/dev/null || true)
  host_tarball="$DIR/tun-cake-$VERSION-linux-$host_arch.tar.gz"
  if [ -n "$host_arch" ] && [ -f "$host_tarball" ]; then
    work=$(mktemp -d "${TMPDIR:-/tmp}/tun-cake-version.XXXXXX")
    trap 'rm -rf "$work"' EXIT
    if tar -xzf "$host_tarball" -C "$work" >/dev/null 2>&1 &&
      got=$("$work/tun-cake-$VERSION-linux-$host_arch/bin/tun-cake" -version 2>/dev/null) &&
      [ "$got" = "$VERSION" ]; then
      record PASS artifacts-binary "packaged linux/$host_arch -version is $got"
    else
      record FAIL artifacts-binary "packaged linux/$host_arch -version did not report $VERSION"
    fi
  else
    record SKIP artifacts-binary "no host-compatible archive for linux/$host_arch"
  fi

  if [ -x "$ROOT/scripts/verify-release-artifacts.sh" ]; then
    if "$ROOT/scripts/verify-release-artifacts.sh" --dir "$DIR" --version "$VERSION" --strict \
      --report "$(dirname "$REPORT")/artifact-verify-report.md" \
      --json "$(dirname "$REPORT")/artifact-verify-report.json" >/dev/null 2>&1; then
      record PASS artifacts-verifier "verify-release-artifacts.sh passed"
    else
      record FAIL artifacts-verifier "verify-release-artifacts.sh failed"
    fi
  else
    record SKIP artifacts-verifier "verify-release-artifacts.sh not available"
  fi
fi

result=PASS
[ "$FAILS" -gt 0 ] && result=FAIL
{
  printf '\nResult: **%s** (%d failed of %d checks).\n' "$result" "$FAILS" "$CHECKS"
} >>"$REPORT"
# Replace the pending header now that the result is known.
sed -i "s/^- result: pending$/- result: **$result**/" "$REPORT"

printf 'version-check: result: %s (%d failed of %d checks)\n' "$result" "$FAILS" "$CHECKS"
printf 'version-check: report: %s\n' "$REPORT"
[ "$FAILS" -eq 0 ]
