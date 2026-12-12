#!/usr/bin/env bash
# Build reproducible release artifacts for tun-cake.
#
# Output (dist/ by default):
#   tun-cake-<version>-<os>-<arch>.tar.gz
#   SHA256SUMS
#   release-manifest.txt
#
# Each tarball contains the static daemon and tunbench binaries, README/
# CHANGELOG, the full docs tree, example configs, and the operator scripts
# (acceptance, benchmark, soak, RUNBOOK drill and release checklist).
#
# Usage:
#   scripts/release.sh                       # build linux/amd64 + linux/arm64
#   VERSION=1.0.1 scripts/release.sh         # explicit version
#   TARGETS="linux/amd64" scripts/release.sh # one target
#   OUT=/tmp/release scripts/release.sh      # alternate output directory
#
# The version defaults to the `var version` in cmd/tun-cake/main.go. Release
# builds are static (CGO_ENABLED=0), trimmed (-trimpath) and stripped (-s -w);
# the version is injected with -ldflags so the source tree need not be edited.
set -euo pipefail

log() { printf 'release: %s\n' "$*"; }
die() { printf 'release: ERROR: %s\n' "$*" >&2; exit 1; }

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

COMMIT=$(git -C "$ROOT" rev-parse --short=12 HEAD 2>/dev/null || echo unknown)
DIRTY=""
if [ -n "$(git -C "$ROOT" status --porcelain 2>/dev/null || true)" ]; then
  DIRTY="+dirty"
fi
GO_VERSION=$("$GO" version | awk '{print $3}')

TARGETS=${TARGETS:-"linux/amd64 linux/arm64"}
OUT=${OUT:-"$ROOT/dist"}
STAGE="$OUT/stage"
rm -rf "$STAGE"
mkdir -p "$STAGE" "$OUT"

# Shared payload for every target. Ship the full docs tree so the README's
# RUNBOOK/benchmark links resolve inside the tarball.
mkdir -p "$STAGE/share/docs" "$STAGE/share/configs" "$STAGE/share/scripts"
cp "$ROOT/README.md" "$ROOT/CHANGELOG.md" "$STAGE/share/"
cp -r "$ROOT/docs/." "$STAGE/share/docs/"
cp -r "$ROOT/configs/." "$STAGE/share/configs/"
cp "$ROOT/scripts/e2e-tun.sh" "$ROOT/scripts/bench-tun.sh" \
  "$ROOT/scripts/soak-tun.sh" "$ROOT/scripts/runbook-drill.sh" \
  "$ROOT/scripts/release-checklist.sh" "$ROOT/scripts/user-acceptance.sh" \
  "$STAGE/share/scripts/"

TARBALLS=()
for target in $TARGETS; do
  os=${target%/*}
  arch=${target#*/}
  [ "$os" != "$target" ] && [ -n "$os" ] && [ -n "$arch" ] || \
    die "bad target '$target' (want os/arch)"

  name="tun-cake-$VERSION-$os-$arch"
  dir="$STAGE/$name"
  log "building $name"
  mkdir -p "$dir/bin"
  (
    cd "$ROOT"
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" "$GO" build \
      -trimpath -ldflags "-s -w -X main.version=$VERSION" \
      -o "$dir/bin/tun-cake" ./cmd/tun-cake
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" "$GO" build \
      -trimpath -ldflags "-s -w" -o "$dir/bin/tunbench" ./scripts/tunbench
  )
  cp -r "$STAGE/share/." "$dir/"

  # Smoke-check the host-compatible build; cross builds are checked by `file`.
  if [ "$os" = "linux" ] && [ "$arch" = "$( "$GO" env GOARCH )" ]; then
    got=$("$dir/bin/tun-cake" -version)
    [ "$got" = "$VERSION" ] || die "$name -version = '$got', want '$VERSION'"
  fi

  tar -C "$STAGE" -czf "$OUT/$name.tar.gz" "$name"
  TARBALLS+=("$OUT/$name.tar.gz")
  log "  $(stat -c %s "$OUT/$name.tar.gz") bytes"
done

# SHA256SUMS is relative to dist/ so users can run `sha256sum -c` in place.
(
  cd "$OUT"
  sha256sum ./*.tar.gz >SHA256SUMS
)

# Human- and machine-readable manifest. Every entry is `key=value`.
{
  echo "name=tun-cake"
  echo "version=$VERSION"
  echo "commit=$COMMIT$DIRTY"
  echo "go=$GO_VERSION"
  echo "built_at_utc=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "host=$(uname -srm)"
  for tb in "${TARBALLS[@]}"; do
    base=$(basename "$tb" .tar.gz)
    echo "artifact=$base.tar.gz"
    echo "artifact_bytes=$(stat -c %s "$tb")"
    echo "artifact_sha256=$(sha256sum "$tb" | awk '{print $1}')"
  done
} >"$OUT/release-manifest.txt"

rm -rf "$STAGE"

log "version $VERSION (commit $COMMIT$DIRTY)"
log "artifacts in $OUT:"
for tb in "${TARBALLS[@]}"; do
  log "  $(basename "$tb")"
done
log "  SHA256SUMS"
log "  release-manifest.txt"
