#!/usr/bin/env bash
# Build-host Windows smoke for tun-cake.
#
# Runs every Windows/wintun checklist item in docs/platform-smoke.md that can
# be automated without a Windows machine or the Wintun driver, then packs the
# real Windows artifact and inspects it:
#
#   - select the windows/amd64 sources (open_windows.go, system_windows.go)
#     and prove the wintun module is linked into the target build
#   - cross-compile every package and every test binary for windows/amd64
#   - run the host-side fake-ring/clock/contract tests (Wine when installed)
#   - verify the PE header (PE32+, machine 0x8664) of daemon and tunbench
#   - statically verify the PowerShell operator scripts and their flags
#   - run scripts/release.sh for windows/amd64 and verify the zip layout,
#     Windows scripts, WINDOWS.txt, SHA256SUMS and release-manifest.txt
#   - write a machine-readable report next to the Markdown report
#     (default: dist/windows-smoke-report.md + dist/windows-smoke-report.json)
#
# Wintun traffic still needs scripts/e2e-windows.ps1 on a real elevated
# Windows host; this script records that item as BLOCKED instead of PASS.
#
# Usage:
#   scripts/smoke-windows-build.sh
#   scripts/smoke-windows-build.sh --no-release
#   scripts/smoke-windows-build.sh --report /tmp/win.md --json /tmp/win.json
#   scripts/smoke-windows-build.sh --artifacts /tmp/win-dist
#
# Environment: SMOKE_REPORT, SMOKE_JSON, SMOKE_ARTIFACTS, SMOKE_KEEP.
# Exit codes: 0 = PASS (Wine/real Wintun may be SKIP/BLOCKED), 1 = a check failed.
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
JSON=${SMOKE_JSON:-"${REPORT%.md}.json"}
ARTIFACTS=${SMOKE_ARTIFACTS:-"$ROOT/dist/windows-smoke"}
KEEP=${SMOKE_KEEP:-0}

usage() {
  sed -n '2,32p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --no-release) RELEASE=0 ;;
    --report) [ "$#" -ge 2 ] || die "--report needs a path"; REPORT=$2; shift ;;
    --json) [ "$#" -ge 2 ] || die "--json needs a path"; JSON=$2; shift ;;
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

# The CI cross-compile job exports GOOS=windows/GOARCH=amd64 for the whole
# step. Keep the build-host values so host-side checks (go test) never inherit
# the Windows target and try to exec a .exe on Linux.
HOST_OS=$("$GO" env GOHOSTOS)
HOST_ARCH=$("$GO" env GOHOSTARCH)
[ -n "$HOST_OS" ] && [ -n "$HOST_ARCH" ] ||
  die "could not determine the build-host GOOS/GOARCH"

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
    WARN|BLOCKED) WARNED=$((WARNED + 1)) ;;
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
    *)
      if [ -s "$WORK/$name.log" ]; then
        log "--- $name log (last 20 lines) ---"
        tail -n 20 "$WORK/$name.log" >&2
        log "--- end $name log ---"
      fi
      record FAIL "$name" "${detail:-failed (see $WORK/$name.log)}" ;;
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

# check_platform_sources proves the windows/amd64 build selected the Wintun
# device and QPC clock files, rather than silently compiling a stub, and that
# the pinned wintun package is part of the target dependency graph.
check_platform_sources() {
  local tunio_files clock_files deps
  tunio_files=$( cd "$ROOT" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
    "$GO" list -f '{{join .GoFiles " "}}' ./internal/tunio ) || return 1
  case " $tunio_files " in
    *" open_windows.go "*) ;;
    *) echo "windows build did not select open_windows.go: $tunio_files"; return 1 ;;
  esac
  case " $tunio_files " in
    *" open_linux.go "*|*" open_android.go "*)
      echo "windows build selected a non-Windows tunio file: $tunio_files"; return 1 ;;
  esac

  clock_files=$( cd "$ROOT" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
    "$GO" list -f '{{join .GoFiles " "}}' ./internal/clock ) || return 1
  case " $clock_files " in
    *" system_windows.go "*) ;;
    *) echo "windows build did not select system_windows.go: $clock_files"; return 1 ;;
  esac

  deps=$( cd "$ROOT" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 \
    "$GO" list -deps ./internal/tunio ) || return 1
  grep -qx 'golang.zx2c4.com/wintun' <<<"$deps" || {
    echo "golang.zx2c4.com/wintun is not in the windows/amd64 dependency graph"
    return 1
  }
  echo "selected open_windows.go + system_windows.go, wintun linked"
}

# check_wintun_module pins the DLL wrapper version the source is compiled
# against. The DLL itself is never downloaded or bundled; the operator must
# supply a matching architecture.
check_wintun_module() {
  local want
  want=$(awk '$1 == "golang.zx2c4.com/wintun" { print $2; exit }' "$ROOT/go.mod")
  [ -n "$want" ] || { echo "go.mod has no golang.zx2c4.com/wintun requirement"; return 1; }
  grep -q "golang.zx2c4.com/wintun $want" "$ROOT/go.sum" || {
    echo "go.sum has no entry for golang.zx2c4.com/wintun $want"
    return 1
  }
  echo "golang.zx2c4.com/wintun $want pinned (DLL supplied by operator)"
}

# check_host_tests runs the Wintun fake-ring, clock and contract suites on the
# build host. On a native Windows/Wine run these are the real platform tests;
# on Linux they are the documented fake-ring substitutes for W3/W6.
#
# GOOS/GOARCH are pinned to the build host on purpose: the CI cross-compile
# job exports GOOS=windows, and an inherited GOOS makes `go test` build .exe
# binaries and then fail with "exec format error" instead of running them.
check_host_tests() {
  ( cd "$ROOT" && GOOS="$HOST_OS" GOARCH="$HOST_ARCH" CGO_ENABLED=0 \
      "$GO" test -count=1 ./internal/tunio ./internal/clock ./tests/contract ) ||
    return 1
  echo "host fake-ring + clock + contract tests ok ($HOST_OS/$HOST_ARCH)"
}

# check_windows_scripts statically verifies the opt-in PowerShell entry points
# still expose the documented flags. It cannot execute them without Windows;
# executable coverage remains the windows-latest CI job and e2e-windows.ps1.
check_windows_scripts() {
  local f
  for f in scripts/smoke-windows.ps1 scripts/e2e-windows.ps1; do
    [ -f "$ROOT/$f" ] || { echo "missing $f"; return 1; }
  done
  grep -qF '#Requires -Version 5.1' "$ROOT/scripts/smoke-windows.ps1" || {
    echo "smoke-windows.ps1 lost its PowerShell version requirement"; return 1
  }
  grep -qF -- '-WintunDll' "$ROOT/scripts/smoke-windows.ps1" || {
    echo "smoke-windows.ps1 has no -WintunDll option"; return 1
  }
  grep -qF -- '-E2E' "$ROOT/scripts/smoke-windows.ps1" || {
    echo "smoke-windows.ps1 has no -E2E opt-in"; return 1
  }
  grep -qF '$TunCakeExe' "$ROOT/scripts/e2e-windows.ps1" || {
    echo "e2e-windows.ps1 has no TunCakeExe parameter"; return 1
  }
  grep -qF '$WintunDll' "$ROOT/scripts/e2e-windows.ps1" || {
    echo "e2e-windows.ps1 has no WintunDll parameter"; return 1
  }
  grep -qF 'tun_cake_packets_total' "$ROOT/scripts/e2e-windows.ps1" || {
    echo "e2e-windows.ps1 does not assert tun_cake_packets_total"; return 1
  }
  echo "smoke-windows.ps1 + e2e-windows.ps1 flags/tokens present"
}

check_tunbench_pe() {
  local out="$WORK/bin/tunbench.exe" kind
  mkdir -p "$WORK/bin"
  ( cd "$ROOT" && GOOS=windows GOARCH=amd64 CGO_ENABLED=0 "$GO" build \
      -trimpath -ldflags "-s -w" -o "$out" ./scripts/tunbench ) || return 1
  "$GO" version -m "$out" >/dev/null 2>&1 || { echo "not a readable Go binary"; return 1; }
  kind=$(pe_machine "$out") || return 1
  echo "$kind"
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
    status="PASS (with $WARNED warning/blocked item(s))"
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
    echo "- machine report: \`$JSON\`"
    echo
    echo "| result | checklist | check | evidence |"
    echo "|---|---|---|---|"
    local row st name detail
    for row in "${RESULTS[@]}"; do
      IFS='|' read -r st name detail <<<"$row"
      echo "| $st | $(checklist_id "$name") | $name | ${detail//|/\\|} |"
    done
    echo
    echo "Real Wintun traffic is not covered here; run"
    echo "\`scripts/e2e-windows.ps1\` on an elevated Windows host with the"
    echo "matching \`wintun.dll\`."
  } >"$REPORT"
  log "report: $REPORT"
}

# checklist_id maps a script check to the docs/platform-smoke.md item it
# evidences. W3/W6 share the host fake-ring run; W7 is always BLOCKED here.
checklist_id() {
  case "$1" in
    tools) echo W0 ;;
    platform-sources|cross-build|cross-vet) echo W1 ;;
    test-compile) echo W2 ;;
    host-tests|wine-tests) echo "W3/W6" ;;
    wintun-module) echo W6 ;;
    daemon-pe|tunbench-pe) echo W4 ;;
    package|package-zip|artifacts) echo W5 ;;
    real-wintun) echo W7 ;;
    windows-scripts) echo W8 ;;
    *) echo "-" ;;
  esac
}

json_escape() {
  local s=$1
  s=${s//\\/\\\\}
  s=${s//\"/\\\"}
  s=${s//$'\t'/ }
  s=${s//$'\r'/}
  s=${s//$'\n'/ }
  printf '%s' "$s"
}

render_json() {
  local status now host branch commit first=1 row st name detail blocked_first=1
  now=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  host=$(uname -srm)
  branch=$(git -C "$ROOT" rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)
  commit=$(git -C "$ROOT" rev-parse --short=12 HEAD 2>/dev/null || echo unknown)
  if [ "$FAILED" -ne 0 ]; then
    status=FAIL
  elif [ "$WARNED" -ne 0 ]; then
    status="PASS_WITH_BLOCKED"
  else
    status=PASS
  fi
  mkdir -p "$(dirname "$JSON")"
  {
    printf '{\n'
    printf '  "generated_at": "%s",\n' "$(json_escape "$now")"
    printf '  "host": "%s",\n' "$(json_escape "$host")"
    printf '  "go": "%s",\n' "$(json_escape "$("$GO" version | awk '{print $3}')")"
    printf '  "branch": "%s",\n' "$(json_escape "$branch")"
    printf '  "commit": "%s",\n' "$(json_escape "$commit")"
    printf '  "version": "%s",\n' "$(json_escape "$VERSION")"
    printf '  "target": "%s",\n' "$(json_escape "$SPEC")"
    printf '  "packaging": %s,\n' "$([ "$RELEASE" = "1" ] && echo true || echo false)"
    printf '  "result": "%s",\n' "$status"
    printf '  "checks": [\n'
    for row in "${RESULTS[@]}"; do
      IFS='|' read -r st name detail <<<"$row"
      [ "$first" -eq 1 ] || printf ',\n'
      first=0
      printf '    {"id": "%s", "check": "%s", "status": "%s", "detail": "%s"}' \
        "$(checklist_id "$name")" "$(json_escape "$name")" "$(json_escape "$st")" \
        "$(json_escape "$detail")"
    done
    printf '\n  ],\n'
    printf '  "blocked": ['
    for row in "${RESULTS[@]}"; do
      IFS='|' read -r st name detail <<<"$row"
      [ "$st" = "BLOCKED" ] || continue
      [ "$blocked_first" -eq 1 ] || printf ', '
      blocked_first=0
      printf '"%s: %s"' "$(json_escape "$name")" "$(json_escape "$detail")"
    done
    printf ']\n'
    printf '}\n'
  } >"$JSON"
  log "json: $JSON"
}

log "version $VERSION, target $SPEC, packaging=$RELEASE"
run_check tools check_tools
run_check platform-sources check_platform_sources
run_check wintun-module check_wintun_module
run_check cross-build check_cross_build
run_check cross-vet check_cross_vet
run_check test-compile check_test_compile
run_check host-tests check_host_tests
run_check windows-scripts check_windows_scripts
run_check daemon-pe check_daemon_pe
run_check tunbench-pe check_tunbench_pe
run_check wine-tests check_wine_tests
if [ "$RELEASE" = "1" ]; then
  run_check package check_package
  run_check package-zip check_zip
else
  record SKIP package "--no-release"
  record SKIP package-zip "--no-release"
fi
run_check artifacts copy_artifacts
record BLOCKED real-wintun \
  "needs Windows 10/11 + administrator + matching wintun.dll; run scripts/e2e-windows.ps1"
render_report
render_json

if [ "$FAILED" -ne 0 ]; then
  log "FAIL"
  exit 1
fi
log "PASS"
