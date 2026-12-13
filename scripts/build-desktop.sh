#!/usr/bin/env bash
# Build and verify the tun-cake desktop (Windows + macOS) release artifacts.
#
# The desktop packager is a focused wrapper around scripts/release.sh. It keeps
# the shared reproducible archive logic (TZ/SOURCE_DATE_EPOCH/zip -qrX/tar
# --sort) and adds desktop-specific verification plus a dedicated artifact
# manifest:
#
#   dist/desktop/desktop-manifest.txt   key=value artifact list
#   dist/desktop/desktop-manifest.json  same data, machine-readable
#   dist/desktop/SHA256SUMS             from release.sh
#   dist/desktop/release-manifest.txt   from release.sh
#
# Windows artifacts are zip archives with tun-cake.exe/tunbench.exe,
# WINDOWS.txt and the PowerShell smoke scripts. wintun.dll is never bundled.
# macOS artifacts are tar.gz archives for amd64 and arm64; they are
# cross-compiled and checked as Mach-O, but tunio still has no utun backend.
#
# Usage:
#   scripts/build-desktop.sh                  # windows + macOS (amd64/arm64)
#   scripts/build-desktop.sh --os windows     # windows/amd64 only
#   scripts/build-desktop.sh --os macos       # darwin/amd64 + darwin/arm64
#   scripts/build-desktop.sh --check          # verify existing archives only
#   scripts/build-desktop.sh --out /tmp/desktop --version 0.3.0
#   scripts/build-desktop.sh --manifest /tmp/desktop.txt
#
# Environment:
#   VERSION, OUT, GO, DESKTOP_MANIFEST, DESKTOP_JSON, DESKTOP_OS
#   The --check mode still regenerates both desktop manifests.
#
# Requirements: git, bash, Go, zip, unzip, tar, sha256sum, od.
# Exit codes: 0 = all requested artifacts verified, 1 = a check failed.
set -euo pipefail

log() { printf 'desktop: %s\n' "$*"; }
die() { printf 'desktop: ERROR: %s\n' "$*" >&2; exit 1; }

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
[ -n "$VERSION" ] || die "could not determine version (set VERSION=...)"

OS=${DESKTOP_OS:-all}
OUT=${OUT:-"$ROOT/dist/desktop"}
MANIFEST=${DESKTOP_MANIFEST:-}
JSON=${DESKTOP_JSON:-}
MANIFEST_SET=0
CHECK=0
TARGETS=""

usage() {
  sed -n '2,32p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --os)
      [ "$#" -ge 2 ] || die "--os needs windows, macos or all"
      OS=$2
      shift
      ;;
    --targets)
      [ "$#" -ge 2 ] || die "--targets needs an os/arch list"
      TARGETS=$2
      shift
      ;;
    --version)
      [ "$#" -ge 2 ] || die "--version needs a value"
      VERSION=$2
      shift
      ;;
    --out)
      [ "$#" -ge 2 ] || die "--out needs a directory"
      OUT=$2
      shift
      ;;
    --manifest)
      [ "$#" -ge 2 ] || die "--manifest needs a path"
      MANIFEST=$2
      MANIFEST_SET=1
      shift
      ;;
    --check) CHECK=1 ;;
    -h|--help) usage; exit 0 ;;
    *) die "unknown argument: $1 (try --help)" ;;
  esac
  shift
done

if [ "$MANIFEST_SET" -eq 0 ]; then
  MANIFEST="$OUT/desktop-manifest.txt"
fi
[ -n "$JSON" ] || JSON="${MANIFEST%.txt}.json"

case "$OS" in
  all) DEFAULT_TARGETS="windows/amd64 darwin/amd64 darwin/arm64" ;;
  windows) DEFAULT_TARGETS="windows/amd64" ;;
  macos) DEFAULT_TARGETS="darwin/amd64 darwin/arm64" ;;
  *) die "--os must be windows, macos or all (got '$OS')" ;;
esac
TARGETS=${TARGETS:-$DEFAULT_TARGETS}

for tool in git tar sha256sum od; do
  command -v "$tool" >/dev/null 2>&1 || die "missing required tool: $tool"
done
command -v zip >/dev/null 2>&1 || die "missing required tool: zip"
command -v unzip >/dev/null 2>&1 || die "missing required tool: unzip"
for target in $TARGETS; do
  case "$target" in
    windows/amd64|darwin/amd64|darwin/arm64) ;;
    *) die "unsupported desktop target '$target' (want windows/amd64, darwin/amd64, darwin/arm64)" ;;
  esac
done

WORK=$(mktemp -d "${TMPDIR:-/tmp}/tun-cake-desktop.XXXXXX")
cleanup() { set +e; rm -rf "$WORK"; }
trap cleanup EXIT INT TERM

# pe_machine prints the PE kind/architecture and fails unless the file is a
# PE32+ amd64 image. Kept in sync with scripts/smoke-windows-build.sh.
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

# macho_machine verifies the 64-bit little-endian Mach-O magic and cputype.
# Go emits a thin binary for the requested GOARCH, never a universal file.
macho_machine() {
  local f=$1 want=$2 magic cpu
  [ -f "$f" ] || { echo "missing $f"; return 1; }
  magic=$(od -An -tx1 -N4 "$f" | tr -d ' \n')
  [ "$magic" = "cffaedfe" ] || { echo "$f: magic $magic (want cffaedfe/Mach-O 64-bit LE)"; return 1; }
  cpu=$(od -An -tx1 -j4 -N4 "$f" | tr -d ' \n')
  case "$want" in
    amd64) [ "$cpu" = "07000001" ] || { echo "$f: cputype $cpu (want 07000001/x86_64)"; return 1; } ;;
    arm64) [ "$cpu" = "0c000001" ] || { echo "$f: cputype $cpu (want 0c000001/arm64)"; return 1; } ;;
    *) echo "unknown Mach-O arch $want"; return 1 ;;
  esac
  echo "Mach-O 64-bit $want"
}

verify_windows() {
  local archive=$1 name=$2 list=$WORK/list-$name.txt dir=$WORK/extract-$name
  unzip -Z1 "$archive" >"$list" || return 1
  local f
  for f in bin/tun-cake.exe bin/tunbench.exe README.md CHANGELOG.md WINDOWS.txt \
    scripts/smoke-windows.ps1 scripts/e2e-windows.ps1 docs/PLATFORMS.md \
    docs/RELEASE.md configs/tun-cake.example.json; do
    grep -Fqx "$name/$f" "$list" || { echo "Windows zip missing $f"; return 1; }
  done
  if grep -qiE '(^|/)wintun\.dll$' "$list"; then
    echo "Windows zip must not bundle wintun.dll"
    return 1
  fi
  rm -rf "$dir"
  unzip -q "$archive" -d "$dir" || return 1
  pe_machine "$dir/$name/bin/tun-cake.exe" >/dev/null || return 1
  pe_machine "$dir/$name/bin/tunbench.exe" >/dev/null || return 1
  "$GO" version -m "$dir/$name/bin/tun-cake.exe" >/dev/null 2>&1 || {
    echo "Windows tun-cake.exe is not a readable Go binary"
    return 1
  }
  grep -qi 'wintun.dll' "$dir/$name/WINDOWS.txt" || {
    echo "WINDOWS.txt does not explain wintun.dll"
    return 1
  }
  echo "PE32+ amd64; wintun.dll absent"
}

verify_macos() {
  local archive=$1 name=$2 arch=$3 list=$WORK/list-$name.txt dir=$WORK/extract-$name
  tar -tzf "$archive" >"$list" || return 1
  local f
  for f in bin/tun-cake bin/tunbench README.md CHANGELOG.md \
    docs/RELEASE.md docs/PLATFORMS.md configs/tun-cake.example.json; do
    grep -Fqx "$name/$f" "$list" || { echo "macOS tarball missing $f"; return 1; }
  done
  rm -rf "$dir"
  mkdir -p "$dir"
  tar -xzf "$archive" -C "$dir" || return 1
  macho_machine "$dir/$name/bin/tun-cake" "$arch" >/dev/null || return 1
  macho_machine "$dir/$name/bin/tunbench" "$arch" >/dev/null || return 1
  "$GO" version -m "$dir/$name/bin/tun-cake" >/dev/null 2>&1 || {
    echo "macOS tun-cake is not a readable Go binary"
    return 1
  }
  echo "Mach-O 64-bit $arch; no utun data plane (build/start only)"
}

# Build once through the shared reproducible packager.
if [ "$CHECK" -eq 0 ]; then
  log "building desktop targets: $TARGETS"
  ( cd "$ROOT" && TARGETS="$TARGETS" ANDROID=0 OUT="$OUT" VERSION="$VERSION" \
      ./scripts/release.sh ) || die "release.sh failed"
else
  log "checking existing desktop artifacts in $OUT"
fi

[ -f "$OUT/SHA256SUMS" ] || die "missing $OUT/SHA256SUMS (run without --check first)"
( cd "$OUT" && sha256sum -c --quiet SHA256SUMS ) || die "SHA256SUMS verification failed"

mkdir -p "$(dirname "$MANIFEST")" "$(dirname "$JSON")"
ARTIFACTS=()
TXT="$WORK/desktop-manifest.txt"
JSN="$WORK/desktop-manifest.json"

{
  echo "name=tun-cake-desktop"
  echo "version=$VERSION"
  echo "commit=$(git -C "$ROOT" rev-parse --short=12 HEAD 2>/dev/null || echo unknown)"
  if [ -n "$(git -C "$ROOT" status --porcelain 2>/dev/null || true)" ]; then
    echo "dirty=true"
  else
    echo "dirty=false"
  fi
  echo "go=$("$GO" version | awk '{print $3}')"
  echo "generated_at_utc=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "host=$(uname -srm)"
  echo "targets=$TARGETS"
  echo "artifact_count=$(printf '%s\n' $TARGETS | wc -l)"
  echo
} >"$TXT"

JSON_ITEMS=()
for target in $TARGETS; do
  os=${target%/*}
  arch=${target#*/}
  if [ "$os" = "windows" ]; then
    ext=zip
    executables=("bin/tun-cake.exe" "bin/tunbench.exe")
    companions=("WINDOWS.txt" "scripts/smoke-windows.ps1" "scripts/e2e-windows.ps1")
    note="wintun.dll is not bundled; real Wintun traffic remains BLOCKED"
  else
    ext=tar.gz
    executables=("bin/tun-cake" "bin/tunbench")
    companions=("README.md" "CHANGELOG.md" "docs/RELEASE.md")
    note="build/start verification only; tunio has no utun backend"
  fi
  name="tun-cake-$VERSION-$os-$arch"
  artifact="$name.$ext"
  path="$OUT/$artifact"
  [ -f "$path" ] || die "missing artifact $path"

  verify=""
  if [ "$os" = "windows" ]; then
    verify=$(verify_windows "$path" "$name") || die "$artifact failed verification"
  else
    verify=$(verify_macos "$path" "$name" "$arch") || die "$artifact failed verification"
  fi
  ARTIFACTS+=("$artifact|$os|$arch|$ext|$path|$verify")

  bytes=$(stat -c %s "$path")
  sha=$(sha256sum "$path" | awk '{print $1}')
  {
    echo "artifact=$artifact"
    echo "artifact_os=$os"
    echo "artifact_arch=$arch"
    echo "artifact_format=$ext"
    echo "artifact_bytes=$bytes"
    echo "artifact_sha256=$sha"
    for e in "${executables[@]}"; do echo "artifact_executable=$e"; done
    for c in "${companions[@]}"; do echo "artifact_companion=$c"; done
    echo "artifact_verify=$verify"
    echo "artifact_note=$note"
    echo
  } >>"$TXT"

  exe_json=""
  for e in "${executables[@]}"; do
    [ -n "$exe_json" ] && exe_json+=","
    exe_json+="\"$e\""
  done
  comp_json=""
  for c in "${companions[@]}"; do
    [ -n "$comp_json" ] && comp_json+=","
    comp_json+="\"$c\""
  done
  JSON_ITEMS+=("    {\"name\":\"$artifact\",\"os\":\"$os\",\"arch\":\"$arch\",\"format\":\"$ext\",\"bytes\":$bytes,\"sha256\":\"$sha\",\"executables\":[$exe_json],\"companions\":[$comp_json],\"verify\":\"$verify\",\"note\":\"$note\"}")
done

{
  echo "{"
  echo "  \"name\": \"tun-cake-desktop\","
  echo "  \"version\": \"$VERSION\","
  echo "  \"commit\": \"$(git -C "$ROOT" rev-parse --short=12 HEAD 2>/dev/null || echo unknown)\","
  if [ -n "$(git -C "$ROOT" status --porcelain 2>/dev/null || true)" ]; then
    echo "  \"dirty\": true,"
  else
    echo "  \"dirty\": false,"
  fi
  echo "  \"generated_at_utc\": \"$(date -u +%Y-%m-%dT%H:%M:%SZ)\","
  echo "  \"host\": \"$(uname -srm)\","
  echo "  \"targets\": [$(printf '"%s",' $TARGETS | sed 's/,$//')],"
  echo "  \"artifacts\": ["
  saved_ifs=$IFS
  IFS=$'\n'
  first=1
  for item in "${JSON_ITEMS[@]}"; do
    if [ "$first" -eq 1 ]; then first=0; else echo ","; fi
    printf '%s' "$item"
  done
  IFS=$saved_ifs
  echo
  echo "  ]"
  echo "}"
} >"$JSN"

mv "$TXT" "$MANIFEST"
mv "$JSN" "$JSON"

log "verified ${#ARTIFACTS[@]} desktop artifact(s)"
for row in "${ARTIFACTS[@]}"; do
  IFS='|' read -r artifact os arch ext path verify <<<"$row"
  log "  $artifact ($os/$arch, $ext): $verify"
done
log "manifest: $MANIFEST"
log "manifest: $JSON"
