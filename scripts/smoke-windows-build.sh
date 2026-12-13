#!/usr/bin/env bash
# Build-host Windows smoke for tun-cake.
#
# Runs the Windows checks that do not need a Windows machine or the Wintun
# driver, then packs the real Windows artifact and inspects it:
#
#   - cross-compile every package and every test binary for windows/amd64
#   - verify the PE header (PE32+, machine 0x8664) of daemon and tunbench
#   - run the Windows test binaries under Wine when Wine is installed
#   - run scripts/release.sh for windows/amd64 and verify the zip layout,
#     Windows scripts, WINDOWS.txt, SHA256SUMS and release-manifest.txt
#
# Wintun traffic still needs scripts/e2e-windows.ps1 on a real elevated
# Windows host; this script only proves the build/packaging path is intact.
#
# Usage:
#   scripts/smoke-windows-build.sh
#   scripts/smoke-windows-build.sh --no-release
#   scripts/smoke-windows-build.sh --report /tmp/win.md --artifacts /tmp/win-dist
#
# Exit codes: 0 = PASS (Wine may be SKIP), 1 = a check failed.
set -euo pipefail

log() { printf 'win-smoke: %s\n' "$*"; }
die() { printf 'win-smoke: ERROR: %s\n' "$*" >&2; exit 1; }

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
GO=${GO:-$(command -v go 2>/dev/null || true)}
if [ -z "$GO" ]; then
  for cand in /usr/local/go/bin/go /usr/lib/go/bin/go; do
    if [ -x "$cand" ]; then GO=$cand; break; fi
  done
fi
[ -n "$GO" ] || die "no Go toolchain found; set GO=/path/to/go"

RELEASE=1
REPORT=${SMOKE_REPORT:-"$ROOT/dist/windows-smoke-report.md"}
ARTIFACTS=${SMOKE_ARTIFACTS:-"$ROOT/dist/windows-smoke"}
KEEP=${SMOKE_KEEP:-0}

usage() {
  sed -n '2,20p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --no-release) RELEASE=0 ;;
    --report) [ "$#" -ge 2 ] || die "--report needs a path"; REPORT=$2; shift ;;
    --artifacts) [ "$#" -ge 2 ] || die "--artifacts needs a directory"; ARTIFACTS=$2; shift ;;
    --keep) KEEP=1 ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown argument: $1 (try --help)" ;;
  esac
  shift
done

VERSION=${VERSION:-$(sed -n 's/^var version = "\([^"]*\)"/\1/p' \
  "$ROOT/cmd/tun-cake/main.go" | head -1)}
[ -n "$VERSION" ] || die "could not determine version from cmd/tun-cake/main.go"

SPEC="windows/amd64"
WORK=$(mktemp -d "${TMPDIR:-/tmp}/tun-cake-win-smoke.XXXXXX")
RESULTS=()
FAILED=0
WARNED=0

cleanup() {
  set +e
  if [ "$KEEP" = "1" ]; then
    log "work directory kept: $WORK"
  else
    rm -rf "$WORK"
  fi
}
trap cleanup EXIT INT TERM

record() {
  local status=$1 name=$2 detail=$3
  RESULTS+=("$status|$name|$detail")
  printf 'win-smoke: %-4s %-28s %s\n' "$status" "$name" "$detail"
  case "$status" in
    FAIL) FAILED=1 ;;
    WARN) WARNED=$((WARNED + 1)) ;;
  esac
}

# run_check <name> <function>. Exit 77 means SKIP.
run_check() {
  local name=$1 fn=$2 rc=0 detail=""
  log "==> $name"
  "$fn" >"$WORK/$name.log" 2>&1 || rc=$?
  detail=$(grep -v '^[[:space:]]*$' "$WORK/$name.log" | tail -n 1 || true)
  case "$rc" in
    0) record PASS "$name" "${detail:-ok}" ;;
    77) record SKIP "$name" "${detail:-skipped}" ;;
    *) record FAIL "$name" "${detail:-failed (see $WORK/$name.log)}" ;;
  esac
}

# pe_machine prints the PE kind/architecture and fails unless the file is a
# PE32+ amd64 image. od is used instead of a Python/Go helper so the release
# gate keeps its existing host dependencies.
pe_machine() {
  local f=$1 magic machine off
  [ -f "$f" ] || { echo "missing $f"; return 1; }
  [ "$(head -c 2 "$f")" = "MZ" ] || { echo "$f: missing MZ header"; return 1; }
  off=$(od -An -tu4 -j60 -N4 "$f" | tr -d ' \n')
  [ -n "$off" ] || { echo "$f: cannot read PE offset"; return 1; }
  magic=$(od -An -tx2 -j$((off + 24)) -N2 "$f" | tr -d ' \n')
  machine=$(od -An -tx2 -j$((off + 4)) -N2 "$f" | tr -d ' \n')
  [ "$magic" = "020b" ] || { echo "$f: optional-header magic $magic (want 020b/PE32+)"; return 1; }
  [ "$machine" = "8664" ] || { echo "$f: machine $machine (want 8664/amd64)"; return 1; }
  echo "PE32+ amd64"
}

check_tools() {
  command -v "$GO" >/dev/null 2>&1 || { echo "go not found: $GO"; return 1; }
  local c
  for c in git head od tr; do
    command -v "$c" >/dev/null 2>&1 || { echo "missing tool: $c"; return 1; }
  done
  if [ "$RELEASE" = "1" ]; then
    for c in zip unzip sha256sum; do
      command -v "$c" >/dev/null 2>&1 || { echo "missing packaging tool: $c"; return 1; }
    done
  fi
  echo "$("$GO" version), wines=$(command -v wine >/dev/null 2>&1 && echo yes || echo no)"
}

check_cross_build() {
  ( cd "$ROOT" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$GO" build ./... ) || return 1
  echo "go build ./... ($SPEC) ok"
}

check_cross_vet() {
  ( cd "$ROOT" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$GO" vet ./... ) || return 1
  echo "go vet ./... ($SPEC) ok"
}

check_test_compile() {
  local dir="$WORK/tests" n=0 pkg out
  mkdir -p "$dir"
  while IFS= read -r pkg; do
    out="$dir/$(printf '%s' "$pkg" | tr '/.' '__').test.exe"
    ( cd "$ROOT" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
        "$GO" test -c -o "$out" "$pkg" ) || return 1
    if [ -f "$out" ]; then n=$((n + 1)); fi
  done < <( cd "$ROOT" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$GO" list ./... )
  echo "compiled $n $SPEC test binaries"
}

check_daemon_pe() {
  local out="$WORK/bin/tun-cake.exe" kind
  mkdir -p "$WORK/bin"
  ( cd "$ROOT" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$GO" build \
      -trimpath -ldflags "-s -w -X main.version=$VERSION" \
      -o "$out" ./cmd/tun-cake ) || return 1
  "$GO" version -m "$out" >/dev/null 2>&1 || { echo "not a readable Go binary"; return 1; }
  kind=$(pe_machine "$out") || return 1
  grep -a -q -- "$VERSION" "$out" || { echo "version $VERSION not embedded"; return 1; }
  echo "$kind, version $VERSION embedded"
}

check_wine_tests() {
  command -v wine >/dev/null 2>&1 || { echo "wine not installed; native run stays on windows-latest"; return 77; }
  local got
  got=$(wine "$WORK/bin/tun-cake.exe" -version 2>/dev/null | tr -d '\r' | tail -n 1)
  [ "$got" = "$VERSION" ] || { echo "wine -version = '$got', want '$VERSION'"; return 1; }
  ( cd "$ROOT" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
      "$GO" test -count=1 -exec=wine ./internal/clock ./internal/tunio ./tests/contract ) || return 1
  echo "wine ran the daemon (-version=$got) and clock/tunio/contract tests"
}

check_package() {
  local out="$WORK/dist"
  mkdir -p "$out"
  ( cd "$ROOT" && VERSION="$VERSION" TARGETS="$SPEC" ANDROID=0 OUT="$out" \
      ./scripts/release.sh ) >"$WORK/release.log" 2>&1 || {
    tail -n 20 "$WORK/release.log"
    return 1
  }
  echo "scripts/release.sh built $(basename "$out"/tun-cake-"$VERSION"-windows-amd64.zip)"
}

check_zip() {
  local out="$WORK/dist" zip name listing extracted
  zip="$out/tun-cake-$VERSION-windows-amd64.zip"
  name="tun-cake-$VERSION-windows-amd64"
  [ -f "$zip" ] || { echo "missing $zip"; return 1; }
  command -v unzip >/dev/null 2>&1 || { echo "unzip not installed"; return 1; }
  ( cd "$out" && sha256sum -c SHA256SUMS >/dev/null ) || return 1
  grep -qx "version=$VERSION" "$out/release-manifest.txt" || { echo "manifest version mismatch"; return 1; }
  grep -qx "artifact=$(basename "$zip")" "$out/release-manifest.txt" || { echo "manifest has no zip entry"; return 1; }

  listing="$WORK/zip-list.txt"
  unzip -Z1 "$zip" >"$listing" || return 1
  local f
  for f in bin/tun-cake.exe bin/tunbench.exe README.md CHANGELOG.md WINDOWS.txt \
    scripts/e2e-windows.ps1 scripts/smoke-windows.ps1 scripts/e2e-tun.sh \
    docs/PLATFORMS.md docs/RELEASE.md docs/acceptance/p29-win-smoke.md \
    configs/tun-cake.example.json examples/README.md \
    examples/edge-100mbit.json examples/low-latency-voice.json; do
    grep -qx "$name/$f" "$listing" || { echo "zip is missing $f"; return 1; }
  done
  if grep -qE '(^|/)wintun\.dll$' "$listing"; then
    echo "zip must not bundle wintun.dll (operator supplies the matching build)"
    return 1
  fi

  extracted="$WORK/unzip"
  rm -rf "$extracted"
  mkdir -p "$extracted"
  unzip -q "$zip" -d "$extracted" || return 1
  pe_machine "$extracted/$name/bin/tun-cake.exe" >/dev/null || return 1
  pe_machine "$extracted/$name/bin/tunbench.exe" >/dev/null || return 1
  grep -qi 'wintun.dll' "$extracted/$name/WINDOWS.txt" || { echo "WINDOWS.txt does not explain wintun.dll"; return 1; }
  grep -qiE 'elevat|administrator' "$extracted/$name/WINDOWS.txt" || { echo "WINDOWS.txt does not mention elevation"; return 1; }
  echo "zip layout ok, both exe PE32+ amd64, WINDOWS.txt notes DLL/elevation"
}

copy_artifacts() {
  [ "$RELEASE" = "1" ] || { echo "packaging skipped"; return 77; }
  mkdir -p "$ARTIFACTS"
  cp "$WORK/dist"/tun-cake-"$VERSION"-windows-amd64.zip \
     "$WORK/dist/SHA256SUMS" "$WORK/dist/release-manifest.txt" "$ARTIFACTS/" || return 1
  echo "artifacts copied to $ARTIFACTS"
}

render_report() {
  local status now host branch commit
  now=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  host=$(uname -srm)
  branch=$(git -C "$ROOT" rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)
  commit=$(git -C "$ROOT" rev-parse --short=12 HEAD 2>/dev/null || echo unknown)
  if [ "$FAILED" -ne 0 ]; then
    status=FAIL
  elif [ "$WARNED" -ne 0 ]; then
    status="PASS (with $WARNED warning(s))"
  else
    status=PASS
  fi
  mkdir -p "$(dirname "$REPORT")"
  {
    echo "# tun-cake Windows build/packaging smoke"
    echo
    echo "- date: $now"
    echo "- host: $host"
    echo "- go: $("$GO" version | awk '{print $3}')"
    echo "- branch: $branch"
    echo "- commit: $commit"
    echo "- version: $VERSION"
    echo "- target: $SPEC"
    echo "- packaging: $([ "$RELEASE" = "1" ] && echo yes || echo no)"
    echo "- result: **$status**"
    echo
    echo "| result | check | evidence |"
    echo "|---|---|---|"
    local row st name detail
    for row in "${RESULTS[@]}"; do
      IFS='|' read -r st name detail <<<"$row"
      echo "| $st | $name | ${detail//|/\\|} |"
    done
    echo
    echo "Real Wintun traffic is not covered here; run"
    echo "\`scripts/e2e-windows.ps1\` on an elevated Windows host with the"
    echo "matching \`wintun.dll\`."
  } >"$REPORT"
  log "report: $REPORT"
}

log "version $VERSION, target $SPEC, packaging=$RELEASE"
run_check tools check_tools
run_check cross-build check_cross_build
run_check cross-vet check_cross_vet
run_check test-compile check_test_compile
run_check daemon-pe check_daemon_pe
run_check wine-tests check_wine_tests
if [ "$RELEASE" = "1" ]; then
  run_check package check_package
  run_check package-zip check_zip
else
  record SKIP package "--no-release"
  record SKIP package-zip "--no-release"
fi
run_check artifacts copy_artifacts
render_report

if [ "$FAILED" -ne 0 ]; then
  log "FAIL"
  exit 1
fi
log "PASS"
