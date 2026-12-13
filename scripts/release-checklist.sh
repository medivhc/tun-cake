#!/usr/bin/env bash
# Automated pre-release checklist for tun-cake.
#
# Runs the mechanical parts of docs/SOAK.md §7 / docs/RUNBOOK.md and writes a
# markdown report. Checks are independent: every check runs, the report lists
# PASS / WARN / FAIL, and the script exits non-zero if any check fails.
#
# Modes (default: static + tarball):
#   --e2e       also run the real-TUN acceptance set (root)
#   --drill     also run the RUNBOOK drill (root)
#   --soak      also run the ~2 min soak quick profile (root)
#   --full      --e2e + --drill
#   --all       --e2e + --drill + --soak
#   --strict    a dirty worktree is a failure (release mode)
#
# Usage:
#   scripts/release-checklist.sh                 # static + packaging checks
#   sudo scripts/release-checklist.sh --full     # release gate on this host
#   sudo scripts/release-checklist.sh --all      # adds the quick soak
#   CHECKLIST_OUT=/tmp/checklist.md scripts/release-checklist.sh
#
# Environment:
#   CHECKLIST_OUT   report path (default: dist/release-checklist-report.md)
#   CHECKLIST_KEEP  1 = keep logs/work directory under the temp path
#   GO              go binary (default: discover /usr/local/go/bin/go)
#   VERSION         expected version (default: `var version` in main.go)
#
# Requirements: git, bash, Go, tar, zip, unzip, sha256sum, od/head (packaging
# checks), Python 3 (e2e/drill), root and /dev/net/tun for --e2e / --drill /
# --soak.
set -euo pipefail

log() { printf 'release-checklist: %s\n' "$*"; }
die() { printf 'release-checklist: ERROR: %s\n' "$*" >&2; exit 1; }

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
OUT=${CHECKLIST_OUT:-"$ROOT/dist/release-checklist-report.md"}
WORK=$(mktemp -d "${TMPDIR:-/tmp}/tun-cake-checklist.XXXXXX")
LOGS="$WORK/logs"
mkdir -p "$LOGS" "$(dirname "$OUT")"
REPORT="$WORK/report.md"
RESULTS=()
FAILED=0
WARNED=0
STRICT=${CHECKLIST_STRICT:-0}
RUN_E2E=0
RUN_DRILL=0
RUN_SOAK=0
MODE=static

usage() {
  sed -n '2,32p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --e2e) RUN_E2E=1 ;;
    --drill) RUN_DRILL=1 ;;
    --soak) RUN_SOAK=1 ;;
    --full) RUN_E2E=1; RUN_DRILL=1 ;;
    --all) RUN_E2E=1; RUN_DRILL=1; RUN_SOAK=1 ;;
    --strict) STRICT=1 ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown argument: $1 (try --help)" ;;
  esac
  shift
done

if [ "$RUN_SOAK" -eq 1 ]; then MODE=all
elif [ "$RUN_E2E" -eq 1 ] && [ "$RUN_DRILL" -eq 1 ]; then MODE=full
elif [ "$RUN_E2E" -eq 1 ]; then MODE=e2e
elif [ "$RUN_DRILL" -eq 1 ]; then MODE=drill
fi

GO=${GO:-$(command -v go 2>/dev/null || true)}
if [ -z "$GO" ]; then
  for cand in /usr/local/go/bin/go /usr/lib/go/bin/go; do
    if [ -x "$cand" ]; then GO=$cand; break; fi
  done
fi
[ -n "$GO" ] || die "no Go toolchain found; set GO=/path/to/go"
GOFMT=$(dirname "$GO")/gofmt
[ -x "$GOFMT" ] || GOFMT=$(command -v gofmt 2>/dev/null || true)
[ -n "$GOFMT" ] || die "gofmt not found next to $GO"

VERSION=${VERSION:-$(sed -n 's/^var version = "\([^"]*\)"/\1/p' \
  "$ROOT/cmd/tun-cake/main.go" | head -1)}
[ -n "$VERSION" ] || die "could not determine version from cmd/tun-cake/main.go"

cleanup() {
  set +e
  if [ "${CHECKLIST_KEEP:-0}" = "1" ]; then
    log "work directory kept: $WORK"
  else
    rm -rf "$WORK"
  fi
}
trap cleanup EXIT INT TERM

record() {
  local status=$1 name=$2 detail=$3
  RESULTS+=("$status|$name|$detail")
  printf 'release-checklist: %-4s %-26s %s\n' "$status" "$name" "$detail"
  case "$status" in
    FAIL) FAILED=1 ;;
    WARN) WARNED=$((WARNED + 1)) ;;
  esac
}

# run_check <name> <function>. Runs in the current shell so a check can reuse
# the built binary / extracted tarball from an earlier check. Exit 77 = skip.
run_check() {
  local name=$1 fn=$2 rc=0 detail=""
  log "==> $name"
  "$fn" >"$LOGS/$name.log" 2>&1 || rc=$?
  detail=$(grep -v '^[[:space:]]*$' "$LOGS/$name.log" | tail -n 1 || true)
  case "$rc" in
    0) record PASS "$name" "${detail:-ok}" ;;
    77) record WARN "$name" "${detail:-skipped}" ;;
    *) record FAIL "$name" "${detail:-failed (see $LOGS/$name.log)}" ;;
  esac
}

need_root() {
  if [ "$(id -u)" -ne 0 ]; then
    echo "requires root (run with sudo): $*"
    return 77
  fi
}

DAEMON_BIN=""
ensure_daemon_bin() {
  if [ -n "$DAEMON_BIN" ] && [ -x "$DAEMON_BIN" ]; then
    echo "using $DAEMON_BIN"
    return 0
  fi
  DAEMON_BIN="$WORK/bin/tun-cake"
  mkdir -p "$WORK/bin"
  (cd "$ROOT" && "$GO" build -trimpath -o "$DAEMON_BIN" ./cmd/tun-cake) || return 1
  echo "built $DAEMON_BIN"
}

check_git() {
  local status
  status=$(git -C "$ROOT" status --porcelain)
  if [ -z "$status" ]; then
    echo "worktree clean at $(git -C "$ROOT" rev-parse --short=12 HEAD)"
    return 0
  fi
  local n
  n=$(printf '%s\n' "$status" | wc -l)
  if [ "$STRICT" = "1" ]; then
    echo "worktree dirty ($n paths); --strict requires a clean release tree"
    return 1
  fi
  echo "worktree dirty ($n paths); run with --strict for a release gate"
  return 77
}

check_version() {
  local got
  got=$(sed -n 's/^var version = "\([^"]*\)"/\1/p' \
    "$ROOT/cmd/tun-cake/main.go" | head -1)
  [ "$got" = "$VERSION" ] || {
    echo "main.go version '$got' != expected '$VERSION'"
    return 1
  }
  local rel
  rel=$(sed -n 's/^var version = "\([^"]*\)"/\1/p' \
    "$ROOT/cmd/tun-cake/main.go" | head -1)
  [ "$rel" = "$VERSION" ] || {
    echo "release.sh version extraction '$rel' != '$VERSION'"
    return 1
  }
  grep -q "^## \[$VERSION\]" "$ROOT/CHANGELOG.md" || {
    echo "CHANGELOG.md has no '## [$VERSION]' section"
    return 1
  }
  local section
  section=$(awk -v v="$VERSION" '
    $0 ~ "^## \\[" v "\\]" { in_section = 1; next }
    /^## \[/ { in_section = 0 }
    in_section { print }
  ' "$ROOT/CHANGELOG.md")
  grep -q '^### Added' <<<"$section" || {
    echo "CHANGELOG.md [$VERSION] has no Added section"
    return 1
  }
  grep -q '^### Changed' <<<"$section" || {
    echo "CHANGELOG.md [$VERSION] has no Changed section"
    return 1
  }
  for f in README.md docs/RELEASE.md docs/manual/README.md; do
    grep -q "$VERSION" "$ROOT/$f" || {
      echo "$f does not mention $VERSION"
      return 1
    }
  done
  grep -q "^const Version = \"$VERSION\"" "$ROOT/mobile/tuncake/tuncake.go" || {
    echo "mobile/tuncake Version != $VERSION"
    return 1
  }
  grep -q "versionName = \"$VERSION\"" "$ROOT/android/app/build.gradle.kts" || {
    echo "android versionName != $VERSION"
    return 1
  }
  grep -q '^dist:' "$ROOT/Makefile" || {
    echo "Makefile has no dist target"
    return 1
  }
  grep -q 'darwin/amd64' "$ROOT/scripts/release.sh" || {
    echo "scripts/release.sh does not build darwin/amd64"
    return 1
  }
  echo "version=$VERSION main.go/mobile/android/CHANGELOG/README/RELEASE/manual/Makefile agree"
}

# check_vendor compares third_party/tracekit with the upstream ref pinned in
# VERSION/UPSTREAM. A missing tracekit checkout is a WARN (77) for the static
# gate so it still works offline; --strict requires the checkout because a
# release must verify the vendored bytes. CI checks out the upstream repository
# and runs the same script as a hard gate.
check_vendor() {
  local out rc=0
  out=$("$ROOT/scripts/check-vendored-tracekit.sh" 2>&1) || rc=$?
  printf '%s\n' "$out"
  [ "$rc" -eq 0 ] || return 1
  if printf '%s\n' "$out" | grep -q '^SKIP:'; then
    if [ "$STRICT" = "1" ]; then
      echo "release gate needs a tracekit checkout; set TRACEKIT_SRC or clone medivhc/tracekit next to this worktree"
      return 1
    fi
    return 77
  fi
}

check_shell_syntax() {
  local f n=0
  for f in "$ROOT"/scripts/*.sh; do
    bash -n "$f" || {
      echo "bash -n failed: $f"
      return 1
    }
    n=$((n + 1))
  done
  echo "$n shell scripts parse with bash -n"
}

check_gofmt() {
  local out
  out=$("$GOFMT" -l "$ROOT" | sed "s#^$ROOT/##") || return 1
  if [ -n "$out" ]; then
    echo "gofmt -l reports:"
    printf '%s\n' "$out"
    return 1
  fi
  echo "gofmt -l is clean"
}

check_build() {
  (cd "$ROOT" && "$GO" build ./...) || return 1
  echo "go build ./... ok"
}

check_vet() {
  (cd "$ROOT" && "$GO" vet ./...) || return 1
  echo "go vet ./... ok"
}

check_test() {
  local out rc=0
  out=$(cd "$ROOT" && "$GO" test -count=1 ./... 2>&1) || rc=$?
  printf '%s\n' "$out"
  [ "$rc" -eq 0 ] || return 1
  local ok fail
  ok=$(printf '%s\n' "$out" | grep -c '^ok ') || true
  fail=$(printf '%s\n' "$out" | grep -c '^FAIL' || true)
  [ "$fail" -eq 0 ] || return 1
  echo "$ok packages ok, 0 FAIL"
}

# pe_machine fails unless the file is a PE32+ amd64 image. od keeps the
# packaging gate free of extra host dependencies.
pe_machine() {
  local f=$1 magic machine off
  [ -f "$f" ] || { echo "missing $f"; return 1; }
  [ "$(head -c 2 "$f")" = "MZ" ] || { echo "$f: missing MZ header"; return 1; }
  off=$(od -An -tu4 -j60 -N4 "$f" | tr -d ' \n')
  [ -n "$off" ] || { echo "$f: cannot read PE offset"; return 1; }
  magic=$(od -An -tx2 -j$((off + 24)) -N2 "$f" | tr -d ' \n')
  machine=$(od -An -tx2 -j$((off + 4)) -N2 "$f" | tr -d ' \n')
  [ "$magic" = "020b" ] || { echo "$f: not PE32+ (magic $magic)"; return 1; }
  [ "$machine" = "8664" ] || { echo "$f: machine $machine (want 8664/amd64)"; return 1; }
  echo "PE32+ amd64"
}

check_release() {
  local out="$WORK/release"
  rm -rf "$out"
  (cd "$ROOT" && OUT="$out" VERSION="$VERSION" ./scripts/release.sh) >/dev/null || return 1
  (cd "$out" && sha256sum -c SHA256SUMS >/dev/null) || return 1
  local manifest="$out/release-manifest.txt"
  [ -f "$manifest" ] || { echo "missing release-manifest.txt"; return 1; }
  grep -qx "version=$VERSION" "$manifest" || {
    echo "manifest version mismatch"
    return 1
  }
  local commit head
  commit=$(sed -n 's/^commit=//p' "$manifest")
  head=$(git -C "$ROOT" rev-parse --short=12 HEAD)
  [ "${commit%%+*}" = "$head" ] || {
    echo "manifest commit '$commit' != HEAD '$head'"
    return 1
  }
  if [ "$STRICT" = "1" ] && [ "$commit" != "$head" ]; then
    echo "manifest is dirty: $commit"
    return 1
  fi

  local host_arch tarball name required extracted
  host_arch=$("$GO" env GOHOSTARCH)
  tarball="$out/tun-cake-$VERSION-linux-$host_arch.tar.gz"
  [ -f "$tarball" ] || { echo "missing $tarball"; return 1; }
  name=$(basename "$tarball" .tar.gz)
  required="bin/tun-cake bin/tunbench README.md CHANGELOG.md
docs/RELEASE.md docs/RUNBOOK.md docs/SOAK.md
configs/tun-cake.example.json
examples/README.md examples/edge-100mbit.json examples/low-latency-voice.json
examples/bufferbloat-aqm-only.json examples/fair-share-hosts.json
scripts/e2e-tun.sh scripts/bench-tun.sh scripts/soak-tun.sh
scripts/runbook-drill.sh scripts/release-checklist.sh
scripts/user-acceptance.sh"
  local listing="$WORK/tarball-list.txt"
  tar -tzf "$tarball" >"$listing" || return 1
  local f
  for f in $required; do
    grep -qx "$name/$f" "$listing" || {
      echo "tarball is missing $f"
      return 1
    }
  done

  extracted="$WORK/extract"
  rm -rf "$extracted"
  mkdir -p "$extracted"
  tar -xzf "$tarball" -C "$extracted" || return 1
  local got
  got=$("$extracted/$name/bin/tun-cake" -version) || return 1
  [ "$got" = "$VERSION" ] || {
    echo "packaged -version '$got' != '$VERSION'"
    return 1
  }

  # Windows artifacts are zip archives with .exe binaries and Windows-only
  # operator scripts. wintun.dll must stay out of the archive: the operator's
  # DLL has to match their OS build and architecture.
  local winzip="$out/tun-cake-$VERSION-windows-amd64.zip"
  [ -f "$winzip" ] || { echo "missing $winzip"; return 1; }
  command -v unzip >/dev/null 2>&1 || {
    echo "unzip is required to verify the Windows artifact"
    return 1
  }
  local wlist="$WORK/zip-list.txt"
  unzip -Z1 "$winzip" >"$wlist" || return 1
  local wname="tun-cake-$VERSION-windows-amd64"
  for f in bin/tun-cake.exe bin/tunbench.exe README.md CHANGELOG.md WINDOWS.txt \
    scripts/e2e-windows.ps1 scripts/smoke-windows.ps1 docs/PLATFORMS.md \
    docs/acceptance/p29-win-smoke.md; do
    grep -qx "$wname/$f" "$wlist" || {
      echo "Windows zip is missing $f"
      return 1
    }
  done
  if grep -qE '(^|/)wintun\.dll$' "$wlist"; then
    echo "Windows zip must not bundle wintun.dll"
    return 1
  fi
  local wdir="$WORK/windows-extract"
  rm -rf "$wdir"
  mkdir -p "$wdir"
  unzip -q "$winzip" -d "$wdir" || return 1
  pe_machine "$wdir/$wname/bin/tun-cake.exe" >/dev/null || return 1
  pe_machine "$wdir/$wname/bin/tunbench.exe" >/dev/null || return 1
  grep -qi 'wintun.dll' "$wdir/$wname/WINDOWS.txt" || {
    echo "WINDOWS.txt does not explain wintun.dll"
    return 1
  }

  # macOS packages are cross-compiled; verify layout and that the daemon is a
  # valid Go binary without executing it on this host.
  local darwin="$out/tun-cake-$VERSION-darwin-arm64.tar.gz"
  [ -f "$darwin" ] || { echo "missing $darwin"; return 1; }
  local dname dlist="$WORK/darwin-list.txt"
  dname=$(basename "$darwin" .tar.gz)
  tar -tzf "$darwin" >"$dlist" || return 1
  for f in bin/tun-cake bin/tunbench README.md CHANGELOG.md docs/RELEASE.md; do
    grep -qx "$dname/$f" "$dlist" || {
      echo "macOS tarball is missing $f"
      return 1
    }
  done
  tar -xzf "$darwin" -C "$extracted" || return 1
  "$GO" version -m "$extracted/$dname/bin/tun-cake" >/dev/null 2>&1 || {
    echo "macOS tun-cake is not a readable Go binary"
    return 1
  }

  echo "built $(cd "$out" && ls -1 tun-cake-*.tar.gz tun-cake-*.zip | tr '\n' ' ')"
  echo "SHA256SUMS ok, manifest version=$VERSION commit=$commit, packaged -version=$got"
}

check_e2e() {
  need_root "real TUN acceptance" || return 77
  ensure_daemon_bin || return 1
  (cd "$ROOT" && TUNCAKE_BIN="$DAEMON_BIN" ./scripts/e2e-tun.sh acceptance) || return 1
  echo "acceptance (shape rtt ecn buffer) passed"
}

check_drill() {
  need_root "RUNBOOK drill" || return 77
  ensure_daemon_bin || return 1
  local drill_out="$(dirname "$OUT")/runbook-drill-report.md"
  (cd "$ROOT" && TUNCAKE_BIN="$DAEMON_BIN" DRILL_OUT="$drill_out" \
    ./scripts/runbook-drill.sh) || return 1
  echo "RUNBOOK drill passed; report: $drill_out"
}

check_soak() {
  need_root "soak quick profile" || return 77
  ensure_daemon_bin || return 1
  (cd "$ROOT" && SOAK_PROFILE=quick KEEP=1 TUNCAKE_BIN="$DAEMON_BIN" \
    ./scripts/soak-tun.sh) || return 1
  echo "soak quick profile passed"
}

render_report() {
  local status now branch commit host
  now=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  host=$(uname -srm)
  branch=$(git -C "$ROOT" rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)
  commit=$(git -C "$ROOT" rev-parse --short=12 HEAD 2>/dev/null || echo unknown)
  if [ "$FAILED" -ne 0 ]; then status=FAIL
  elif [ "$WARNED" -ne 0 ]; then status="PASS (with $WARNED warning(s))"
  else status=PASS
  fi
  {
    echo "# tun-cake release checklist"
    echo
    echo "- date: $now"
    echo "- host: $host"
    echo "- branch: $branch"
    echo "- commit: $commit"
    echo "- version: $VERSION"
    echo "- mode: $MODE (root=$([ "$(id -u)" -eq 0 ] && echo yes || echo no), strict=$STRICT)"
    echo "- result: **$status**"
    echo
    echo "| check | result | evidence |"
    echo "|---|---|---|"
    local row st name detail
    for row in "${RESULTS[@]}"; do
      IFS='|' read -r st name detail <<<"$row"
      echo "| $name | $st | ${detail//|/\\|} |"
    done
    echo
    echo "Re-run: \`scripts/release-checklist.sh --full\` (root) for the"
    echo "complete gate; logs are kept only with \`CHECKLIST_KEEP=1\`."
  } >"$REPORT"
  cp "$REPORT" "$OUT"
  log "report: $OUT"
}

# ---- checklist ------------------------------------------------------------

log "version $VERSION, mode $MODE"
run_check git-state check_git
run_check version-consistency check_version
run_check vendor-pin check_vendor
run_check shell-syntax check_shell_syntax
run_check gofmt check_gofmt
run_check build check_build
run_check vet check_vet
run_check test check_test
run_check release-tarball check_release

if [ "$RUN_E2E" -eq 1 ]; then
  run_check e2e-acceptance check_e2e
fi
if [ "$RUN_DRILL" -eq 1 ]; then
  run_check runbook-drill check_drill
fi
if [ "$RUN_SOAK" -eq 1 ]; then
  run_check soak-quick check_soak
fi

render_report

if [ "$FAILED" -ne 0 ]; then
  log "FAIL: one or more checks failed"
  exit 1
fi
log "PASS: release checklist completed"
