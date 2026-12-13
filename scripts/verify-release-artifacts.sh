#!/usr/bin/env bash
# Verify tun-cake release artifacts without trusting the build that made them.
#
# The verifier is deliberately version-agnostic: it works for the current 0.x
# train and for the legacy 1.x packages that were published before the release
# train was reset. It checks archive layout, SHA-256 membership, the embedded
# Go target (GOOS/GOARCH), the version reported by a host-compatible binary,
# Windows PE/zip rules, and Android AAR contents.
#
# It never upgrades a check to PASS because another check passed: every row is
# recorded independently and a FAIL always makes the command exit non-zero.
#
# Usage:
#   scripts/verify-release-artifacts.sh                    # current version, dist/
#   scripts/verify-release-artifacts.sh --version 1.2.0    # legacy 1.x artifacts
#   scripts/verify-release-artifacts.sh --all              # every version in dist/
#   scripts/verify-release-artifacts.sh --dir /tmp/release --version 1.2.0 \
#     --report dist/artifact-report.md --json dist/artifact-report.json
#   scripts/verify-release-artifacts.sh dist/tun-cake-1.2.0-linux-amd64.tar.gz
#
# Environment:
#   GO                 Go toolchain used for `go version -m` metadata checks
#   ARTIFACT_REPORT    default report path
#   ARTIFACT_JSON      default machine report path
#
# Exit codes: 0 = no FAIL rows (WARN/SKIP allowed), 1 = at least one FAIL.
set -euo pipefail

log() { printf 'artifact-check: %s\n' "$*"; }
die() { printf 'artifact-check: ERROR: %s\n' "$*" >&2; exit 1; }

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
GO=${GO:-$(command -v go 2>/dev/null || true)}
if [ -z "$GO" ]; then
  for cand in /usr/local/go/bin/go /usr/lib/go/bin/go; do
    if [ -x "$cand" ]; then GO=$cand; break; fi
  done
fi

DIR="$ROOT/dist"
VERSION=""
ALL=0
STRICT=0
REPORT=${ARTIFACT_REPORT:-}
JSON=${ARTIFACT_JSON:-}
ARCHIVES=()

usage() {
  sed -n '2,27p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --dir)
      [ "$#" -ge 2 ] || die "--dir needs a path"
      DIR=$2; shift ;;
    --version)
      [ "$#" -ge 2 ] || die "--version needs a value"
      VERSION=$2; shift ;;
    --all) ALL=1 ;;
    --strict) STRICT=1 ;;
    --report)
      [ "$#" -ge 2 ] || die "--report needs a path"
      REPORT=$2; shift ;;
    --json)
      [ "$#" -ge 2 ] || die "--json needs a path"
      JSON=$2; shift ;;
    -h|--help) usage; exit 0 ;;
    --*) die "unknown argument: $1 (try --help)" ;;
    *) ARCHIVES+=("$1") ;;
  esac
  shift
done

[ -n "$VERSION" ] || VERSION=$(sed -n 's/^var version = "\([^"]*\)"/\1/p' \
  "$ROOT/cmd/tun-cake/main.go" | head -1)
[ -n "$VERSION" ] || die "could not determine version (set --version)"

if [ "${#ARCHIVES[@]}" -eq 0 ]; then
  if [ "$ALL" -eq 1 ]; then
    while IFS= read -r f; do ARCHIVES+=("$f"); done < <(
      find "$DIR" -maxdepth 1 -type f \
        \( -name 'tun-cake-*.tar.gz' -o -name 'tun-cake-*.zip' -o -name 'tun-cake-*.aar' \) \
        | sort
    )
  else
    while IFS= read -r f; do ARCHIVES+=("$f"); done < <(
      find "$DIR" -maxdepth 1 -type f \
        \( -name "tun-cake-${VERSION}-*.tar.gz" -o -name "tun-cake-${VERSION}-*.zip" \
           -o -name "tun-cake-${VERSION}-*.aar" \) | sort
    )
  fi
fi
[ "${#ARCHIVES[@]}" -gt 0 ] || die "no release archives found for version $VERSION under $DIR"

[ -n "$REPORT" ] || REPORT="$DIR/artifact-verify-report.md"
[ -n "$JSON" ] || JSON="${REPORT%.md}.json"
mkdir -p "$(dirname "$REPORT")" "$(dirname "$JSON")"

WORK=$(mktemp -d "${TMPDIR:-/tmp}/tun-cake-artifact-check.XXXXXX")
RESULTS="$WORK/results.tsv"
: >"$RESULTS"
FAILED=0
WARNED=0
COUNT=0

cleanup() { set +e; rm -rf "$WORK"; }
trap cleanup EXIT INT TERM

record() {
  local status=$1 id=$2 name=$3 detail=$4
  printf '%s\t%s\t%s\t%s\n' "$status" "$id" "$name" "$detail" >>"$RESULTS"
  printf 'artifact-check: %-5s %-30s %s\n' "$status" "$name" "$detail" >&2
  case "$status" in
    FAIL) FAILED=1 ;;
    WARN) WARNED=$((WARNED + 1)) ;;
  esac
}

sha256_of() { sha256sum "$1" | awk '{print $1}'; }

host_os() {
  case "$(uname -s)" in
    Linux) echo linux ;;
    Darwin) echo darwin ;;
    *) echo unknown ;;
  esac
}
host_arch() {
  case "$(uname -m)" in
    x86_64|amd64) echo amd64 ;;
    arm64|aarch64) echo arm64 ;;
    *) echo unknown ;;
  esac
}

check_sums() {
  local id=$1 archive=$2
  local base expected actual sums="$DIR/SHA256SUMS"
  base=$(basename "$archive")
  actual=$(sha256_of "$archive")
  if [ ! -f "$sums" ]; then
    if [ "$STRICT" -eq 1 ]; then
      record FAIL "$id-sums" "sha256:$base" "no SHA256SUMS in $DIR (sha256 $actual)"
    else
      record WARN "$id-sums" "sha256:$base" "no SHA256SUMS; computed $actual"
    fi
    printf '%s\n' "$actual"
    return 0
  fi
  expected=$(awk -v f="$base" '$2 == f || $2 == "*" f {print $1; exit}' "$sums")
  if [ -z "$expected" ]; then
    if [ "$STRICT" -eq 1 ]; then
      record FAIL "$id-sums" "sha256:$base" "not listed in SHA256SUMS (legacy/local artifact)"
    else
      record WARN "$id-sums" "sha256:$base" "not listed in SHA256SUMS (legacy/local artifact); computed $actual"
    fi
    printf '%s\n' "$actual"
    return 0
  fi
  if [ "$expected" = "$actual" ]; then
    record PASS "$id-sums" "sha256:$base" "$actual matches SHA256SUMS"
  else
    record FAIL "$id-sums" "sha256:$base" "expected $expected, got $actual"
  fi
  printf '%s\n' "$actual"
}

# verify_go_target <id> <binary> <want-os> <want-arch> <label>
verify_go_target() {
  local id=$1 bin=$2 os=$3 arch=$4 label=$5 meta
  if [ -z "$GO" ]; then
    record WARN "$id-meta" "$label" "no Go toolchain; skipped go version -m"
    return 0
  fi
  if ! meta=$("$GO" version -m "$bin" 2>&1); then
    record FAIL "$id-meta" "$label" "go version -m failed: $(printf '%s' "$meta" | tail -1)"
    return 0
  fi
  if ! printf '%s\n' "$meta" | grep -Fq "GOOS=$os"; then
    record FAIL "$id-meta" "$label" "embedded GOOS does not match $os"
    return 0
  fi
  if ! printf '%s\n' "$meta" | grep -Fq "GOARCH=$arch"; then
    record FAIL "$id-meta" "$label" "embedded GOARCH does not match $arch"
    return 0
  fi
  if ! printf '%s\n' "$meta" | grep -Fq 'github.com/medivhc/tun-cake'; then
    record FAIL "$id-meta" "$label" "embedded module path is not tun-cake"
    return 0
  fi
  record PASS "$id-meta" "$label" "go1 binary; GOOS=$os GOARCH=$arch"
}

verify_layout_tar() {
  local id=$1 archive=$2 top entries missing=()
  entries=$(tar -tzf "$archive") || { record FAIL "$id-layout" "layout" "tar listing failed"; return 0; }
  top=$(printf '%s\n' "$entries" | head -1 | cut -d/ -f1)
  for entry in bin/tun-cake bin/tunbench README.md CHANGELOG.md docs configs scripts; do
    case "$entry" in
      docs|configs|scripts)
        printf '%s\n' "$entries" | grep -Fqx "$top/$entry/" >/dev/null ||
          printf '%s\n' "$entries" | grep -Fqx "$top/$entry" >/dev/null ||
          missing+=("$entry")
        ;;
      *)
        printf '%s\n' "$entries" | grep -Fqx "$top/$entry" >/dev/null || missing+=("$entry")
        ;;
    esac
  done
  if [ "${#missing[@]}" -gt 0 ]; then
    record FAIL "$id-layout" "layout:$top" "missing ${missing[*]}"
  else
    record PASS "$id-layout" "layout:$top" "bin/docs/configs/scripts present"
  fi
}

verify_layout_zip() {
  local id=$1 archive=$2 top entries missing=()
  entries=$(unzip -Z1 "$archive") || { record FAIL "$id-layout" "layout" "zip listing failed"; return 0; }
  top=$(printf '%s\n' "$entries" | head -1 | cut -d/ -f1)
  for entry in bin/tun-cake.exe bin/tunbench.exe README.md CHANGELOG.md docs configs scripts; do
    case "$entry" in
      docs|configs|scripts)
        printf '%s\n' "$entries" | grep -Fqx "$top/$entry/" >/dev/null ||
          printf '%s\n' "$entries" | grep -Fqx "$top/$entry" >/dev/null ||
          missing+=("$entry")
        ;;
      *)
        printf '%s\n' "$entries" | grep -Fqx "$top/$entry" >/dev/null || missing+=("$entry")
        ;;
    esac
  done
  if [ "${#missing[@]}" -gt 0 ]; then
    record FAIL "$id-layout" "layout:$top" "missing ${missing[*]}"
  else
    record PASS "$id-layout" "layout:$top" "bin/docs/configs/scripts present"
  fi
  if printf '%s\n' "$entries" | grep -Fqx "$top/WINDOWS.txt" >/dev/null; then
    record PASS "$id-windows-txt" "windows-readme" "WINDOWS.txt present"
  else
    # 0.2.0 predates WINDOWS.txt; the current layout gate lives in
    # scripts/smoke-windows-build.sh, so an old archive is a warning here.
    record WARN "$id-windows-txt" "windows-readme" "WINDOWS.txt absent (legacy/older layout)"
  fi
  if printf '%s\n' "$entries" | grep -Fiq 'wintun.dll'; then
    record FAIL "$id-dll" "windows-dll" "wintun.dll must not be bundled"
  else
    record PASS "$id-dll" "windows-dll" "wintun.dll not bundled"
  fi
}

check_pe() {
  local id=$1 bin=$2 label=$3 magic
  magic=$(head -c2 "$bin" | od -An -tx1 | tr -d ' \n')
  if [ "$magic" = "4d5a" ]; then
    record PASS "$id-pe" "$label" "PE MZ header"
  else
    record FAIL "$id-pe" "$label" "not a PE executable (magic $magic)"
  fi
}

verify_tar() {
  local archive=$1 base version os arch id dest src top actual sum
  base=$(basename "$archive")
  if [[ "$base" =~ ^tun-cake-(.+)-(linux|darwin)-(amd64|arm64)\.tar\.gz$ ]]; then
    version=${BASH_REMATCH[1]}
    os=${BASH_REMATCH[2]}
    arch=${BASH_REMATCH[3]}
  fi
  [ -n "${version:-}" ] || { record FAIL "x-$base" "archive:$base" "unrecognised tarball name"; return 0; }
  id="$os-$arch"
  COUNT=$((COUNT + 1))

  record PASS "$id-name" "archive:$base" "version=$version target=$os/$arch"
  sum=$(check_sums "$id" "$archive")
  verify_layout_tar "$id" "$archive"

  dest="$WORK/$base"
  mkdir -p "$dest"
  tar -xzf "$archive" -C "$dest" || { record FAIL "$id-extract" "extract:$base" "tar extraction failed"; return 0; }
  top=$(find "$dest" -mindepth 1 -maxdepth 1 -type d | head -1)
  [ -n "$top" ] || { record FAIL "$id-extract" "extract:$base" "no top-level directory"; return 0; }
  src="$top"

  local magic
  magic=$(head -c4 "$src/bin/tun-cake" | od -An -tx1 | tr -d ' \n')
  case "$os" in
    linux)
      [ "$magic" = "7f454c46" ] || record FAIL "$id-elf" "elf:$base" "bad ELF magic $magic"
      ;;
    darwin)
      case "$magic" in
        cffaedfe|cefaedfe|cafebabe|feedface|feedfacf) ;;
        *) record FAIL "$id-macho" "macho:$base" "bad Mach-O magic $magic" ;;
      esac
      ;;
  esac
  verify_go_target "$id" "$src/bin/tun-cake" "$os" "$arch" "tun-cake $os/$arch"
  verify_go_target "$id" "$src/bin/tunbench" "$os" "$arch" "tunbench $os/$arch"

  if [ "$os" = "$(host_os)" ] && [ "$arch" = "$(host_arch)" ]; then
    actual=$("$src/bin/tun-cake" -version 2>&1) || {
      record FAIL "$id-run" "binary:$base" "-version exited non-zero: $actual"
      return 0
    }
    if [ "$actual" = "$version" ]; then
      record PASS "$id-run" "binary:$base" "-version = $actual"
    else
      record FAIL "$id-run" "binary:$base" "-version = '$actual', want '$version'"
    fi
  else
    record SKIP "$id-run" "binary:$base" "not host-runnable; metadata checks cover $os/$arch"
  fi
  record PASS "$id-summary" "artifact:$base" "sha256=$sum"
}

verify_zip() {
  local archive=$1 base version id dest src actual
  base=$(basename "$archive")
  if [[ "$base" =~ ^tun-cake-(.+)-windows-amd64\.zip$ ]]; then
    version=${BASH_REMATCH[1]}
  fi
  [ -n "${version:-}" ] || { record FAIL "x-$base" "archive:$base" "unrecognised Windows zip name"; return 0; }
  id="windows-amd64"
  COUNT=$((COUNT + 1))

  record PASS "$id-name" "archive:$base" "version=$version target=windows/amd64"
  check_sums "$id" "$archive" >/dev/null
  verify_layout_zip "$id" "$archive"

  dest="$WORK/$base"
  mkdir -p "$dest"
  unzip -q "$archive" -d "$dest" || { record FAIL "$id-extract" "extract:$base" "unzip failed"; return 0; }
  src=$(find "$dest" -mindepth 1 -maxdepth 1 -type d | head -1)
  [ -n "$src" ] || { record FAIL "$id-extract" "extract:$base" "no top-level directory"; return 0; }

  check_pe "$id" "$src/bin/tun-cake.exe" "tun-cake.exe"
  check_pe "$id" "$src/bin/tunbench.exe" "tunbench.exe"
  verify_go_target "$id" "$src/bin/tun-cake.exe" windows amd64 "tun-cake windows/amd64"
}

verify_aar() {
  local archive=$1 base version arch id entries
  base=$(basename "$archive")
  if [[ "$base" =~ ^tun-cake-(.+)-android-(arm64|amd64)\.aar$ ]]; then
    version=${BASH_REMATCH[1]}
    arch=${BASH_REMATCH[2]}
  fi
  [ -n "${version:-}" ] || { record FAIL "x-$base" "archive:$base" "unrecognised AAR name"; return 0; }
  id="android-$arch"
  COUNT=$((COUNT + 1))

  record PASS "$id-name" "archive:$base" "version=$version target=android/$arch"
  check_sums "$id" "$archive" >/dev/null
  entries=$(unzip -Z1 "$archive") || { record FAIL "$id-layout" "aar:$base" "zip listing failed"; return 0; }
  if ! printf '%s\n' "$entries" | grep -Fqx 'classes.jar'; then
    record FAIL "$id-layout" "aar:$base" "missing classes.jar"
    return 0
  fi
  local so="jni/arm64-v8a/libgojni.so"
  [ "$arch" = "amd64" ] && so="jni/x86_64/libgojni.so"
  if printf '%s\n' "$entries" | grep -Fqx "$so"; then
    record PASS "$id-layout" "aar:$base" "classes.jar + $so"
  else
    record FAIL "$id-layout" "aar:$base" "missing $so"
  fi
}

# check_release_manifest reads $DIR/release-manifest.txt. The manifest is
# written next to the archives, not inside them, so it is checked once per
# directory rather than per archive.
check_release_manifest() {
  local manifest="$DIR/release-manifest.txt"
  if [ ! -f "$manifest" ]; then
    record WARN "release-manifest" "manifest" "release-manifest.txt absent (legacy/local directory)"
    return 0
  fi
  if grep -Fq "$VERSION" "$manifest"; then
    record PASS "release-manifest" "manifest" "release-manifest.txt mentions $VERSION"
  else
    record WARN "release-manifest" "manifest" "release-manifest.txt does not mention $VERSION"
  fi
}

for archive in "${ARCHIVES[@]}"; do
  [ -f "$archive" ] || { record FAIL "x-missing" "archive:$(basename "$archive")" "file not found"; continue; }
  case "$archive" in
    *.tar.gz) verify_tar "$archive" ;;
    *.zip) verify_zip "$archive" ;;
    *.aar) verify_aar "$archive" ;;
    *) record WARN "x-$(basename "$archive")" "archive:$(basename "$archive")" "unknown artifact type" ;;
  esac
done

check_release_manifest

if [ "$FAILED" -eq 1 ]; then RESULT=FAIL
elif [ "$WARNED" -gt 0 ]; then RESULT=PASS_WITH_WARNINGS
else RESULT=PASS
fi

NOW=$(date -u +%Y-%m-%dT%H:%M:%SZ)
HOST="$(uname -srm)"
GO_VERSION="unknown"
[ -n "$GO" ] && GO_VERSION=$("$GO" version 2>/dev/null | awk '{print $3}')
COMMIT=$(git -C "$ROOT" rev-parse --short=12 HEAD 2>/dev/null || echo unknown)

json_escape() {
  local s=$1
  s=${s//\\/\\\\}; s=${s//\"/\\\"}; s=${s//$'\t'/ }; s=${s//$'\n'/ }
  printf '%s' "$s"
}

{
  echo "# tun-cake release artifact verification (P56)"
  echo
  echo "- date: $NOW"
  echo "- host: $HOST"
  echo "- go: $GO_VERSION"
  echo "- commit: $COMMIT"
  echo "- version: $VERSION"
  echo "- directory: $DIR"
  echo "- archives: $COUNT"
  echo "- result: **$RESULT**"
  echo
  echo "| result | id | check | evidence |"
  echo "|---|---|---|---|"
  while IFS=$'\t' read -r status id name detail; do
    printf '| %s | %s | %s | %s |\n' "$status" "$id" "$name" "$detail"
  done <"$RESULTS"
  echo
  if [ "${VERSION#1.}" != "$VERSION" ]; then
    echo "Legacy 1.x note: this package belongs to the pre-reset release train."
    echo "It is verified as a published artifact, not as the current release line;"
    echo "see docs/migration-0.3.0.md for the 0.x train and upgrade rules."
  fi
  echo "A host-runnable binary check is stronger than cross metadata, but neither"
  echo "replaces a target-device install/data-plane run (W7/A10)."
} >"$REPORT"

{
  echo "{"
  echo "  \"generated_at\": \"$NOW\","
  echo "  \"host\": \"$HOST\","
  echo "  \"go\": \"$GO_VERSION\","
  echo "  \"commit\": \"$COMMIT\","
  echo "  \"version\": \"$VERSION\","
  echo "  \"directory\": \"$DIR\","
  echo "  \"archives\": $COUNT,"
  echo "  \"result\": \"$RESULT\","
  echo "  \"checks\": ["
  first=1
  while IFS=$'\t' read -r status id name detail; do
    [ "$first" -eq 1 ] && first=0 || echo ","
    printf '    {"id":"%s","check":"%s","status":"%s","detail":"%s"}' \
      "$(json_escape "$id")" "$(json_escape "$name")" \
      "$(json_escape "$status")" "$(json_escape "$detail")"
  done <"$RESULTS"
  echo
  echo "  ]"
  echo "}"
} >"$JSON"

log "result: $RESULT"
log "report: $REPORT"
log "json: $JSON"
if [ "$FAILED" -eq 1 ]; then exit 1; fi
