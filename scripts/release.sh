#!/usr/bin/env bash
# Build reproducible release artifacts for tun-cake.
#
# Output (dist/ by default):
#   tun-cake-<version>-<os>-<arch>.tar.gz      Linux / macOS
#   tun-cake-<version>-<os>-<arch>.zip        Windows
#   tun-cake-<version>-android-<arch>.aar     Android (optional)
#   SHA256SUMS
#   release-manifest.txt
#
# Each Linux/macOS tarball and Windows zip contains the static daemon and
# tunbench binaries, README/CHANGELOG, the full docs tree, example configs, the
# user-journey scenario examples, and the operator scripts (acceptance,
# benchmark, soak, RUNBOOK drill and release
# checklist). Windows zips additionally ship WINDOWS.txt plus the
# smoke-windows.ps1 / e2e-windows.ps1 scripts; wintun.dll is never bundled.
# The Android artifact is the gomobile AAR consumed by
# android/app.
#
# Usage:
#   scripts/release.sh                        # linux + darwin + windows + android (auto)
#   make dist                                 # same, via the top-level Makefile
#   VERSION=0.4.0 scripts/release.sh          # explicit version
#   TARGETS="linux/amd64" scripts/release.sh  # one binary target
#   ANDROID=0 scripts/release.sh              # skip the Android AAR
#   ANDROID=1 scripts/release.sh              # require the AAR (fail without SDK)
#   OUT=/tmp/release scripts/release.sh       # alternate output directory
#
# The version defaults to the `var version` in cmd/tun-cake/main.go. Release
# builds are static (CGO_ENABLED=0), trimmed (-trimpath) and stripped (-s -w);
# the version is injected with -ldflags so the source tree need not be edited.
# The host-compatible daemon is started (`-version`) and every other binary is
# validated with `go version -m`, so a broken cross build fails the release.
set -euo pipefail

# Pin the archive timezone so zip DOS timestamps and tar headers do not depend
# on the build host's local time.
export TZ=UTC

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
HOST_OS=$("$GO" env GOHOSTOS)
HOST_ARCH=$("$GO" env GOHOSTARCH)

# Reproducible artifacts: every staged file is stamped with the same mtime
# (SOURCE_DATE_EPOCH, default 1980-01-01 = the zip epoch) before archiving.
# Without this, the freshly built binaries carry the build time and two runs of
# the same source tree produce different SHA-256 digests.
STAMP_EPOCH=${SOURCE_DATE_EPOCH:-315532800}
STAMP_UTC=$(date -u -d "@$STAMP_EPOCH" +%Y%m%d%H%M.%S 2>/dev/null ||
  date -u -r "$STAMP_EPOCH" +%Y%m%d%H%M.%S)

TARGETS=${TARGETS:-"linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64"}
ANDROID=${ANDROID:-auto}
ANDROID_TARGETS=${ANDROID_TARGETS:-android/arm64}
case "$ANDROID" in
  auto|1|0) ;;
  *) die "ANDROID must be auto, 1 or 0 (got '$ANDROID')" ;;
esac

OUT=${OUT:-"$ROOT/dist"}
STAGE="$OUT/stage"
rm -rf "$STAGE"
mkdir -p "$STAGE" "$OUT"

# Shared payload for every binary target. Ship the full docs tree so the
# README's RUNBOOK/benchmark links resolve inside the archive.
mkdir -p "$STAGE/share/docs" "$STAGE/share/configs" "$STAGE/share/examples" \
  "$STAGE/share/scripts"
cp "$ROOT/README.md" "$ROOT/CHANGELOG.md" "$STAGE/share/"
cp -r "$ROOT/docs/." "$STAGE/share/docs/"
cp -r "$ROOT/configs/." "$STAGE/share/configs/"
cp -r "$ROOT/examples/." "$STAGE/share/examples/"
cp "$ROOT/scripts/e2e-tun.sh" "$ROOT/scripts/bench-tun.sh" \
  "$ROOT/scripts/soak-tun.sh" "$ROOT/scripts/runbook-drill.sh" \
  "$ROOT/scripts/release-checklist.sh" "$ROOT/scripts/user-acceptance.sh" \
  "$STAGE/share/scripts/"

ARTIFACTS=()
for target in $TARGETS; do
  os=${target%/*}
  arch=${target#*/}
  [ "$os" != "$target" ] && [ -n "$os" ] && [ -n "$arch" ] || \
    die "bad target '$target' (want os/arch)"

  name="tun-cake-$VERSION-$os-$arch"
  dir="$STAGE/$name"
  ext=""
  if [ "$os" = "windows" ]; then
    ext=".exe"
  fi
  log "building $name"
  mkdir -p "$dir/bin"
  (
    cd "$ROOT"
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" "$GO" build \
      -trimpath -ldflags "-s -w -X main.version=$VERSION" \
      -o "$dir/bin/tun-cake$ext" ./cmd/tun-cake
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" "$GO" build \
      -trimpath -ldflags "-s -w" -o "$dir/bin/tunbench$ext" ./scripts/tunbench
  )
  cp -r "$STAGE/share/." "$dir/"

  # Every daemon must be a readable Go executable for its target. The one that
  # matches the host OS/arch is actually started; the rest are inspected with
  # `go version -m`, which works on cross-built binaries without executing.
  "$GO" version -m "$dir/bin/tun-cake$ext" >/dev/null 2>&1 || \
    die "$name: tun-cake is not a readable Go binary"
  "$GO" version -m "$dir/bin/tunbench$ext" >/dev/null 2>&1 || \
    die "$name: tunbench is not a readable Go binary"
  if [ "$os" = "$HOST_OS" ] && [ "$arch" = "$HOST_ARCH" ]; then
    got=$("$dir/bin/tun-cake$ext" -version)
    [ "$got" = "$VERSION" ] || die "$name -version = '$got', want '$VERSION'"
    log "  host smoke: tun-cake -version = $got"
  fi

  if [ "$os" = "windows" ]; then
    # Windows operators need the PowerShell smoke scripts and a quickstart;
    # wintun.dll itself is intentionally not bundled (license and arch match).
    mkdir -p "$dir/scripts"
    cp "$ROOT/scripts/e2e-windows.ps1" "$ROOT/scripts/smoke-windows.ps1" "$dir/scripts/"
    cat >"$dir/WINDOWS.txt" <<EOF
tun-cake $VERSION (windows/amd64)

1. Put a matching amd64 wintun.dll next to bin\\tun-cake.exe
   (https://www.wintun.net/). The DLL is not bundled because its license and
   architecture must match the operating system.
2. Run the daemon from an elevated prompt, for example:
      bin\\tun-cake.exe -run -tun tun-cake0 -mtu 1500 -rate 1000000000
3. Build/run smoke without a driver (build, tests, -version, missing-DLL hint):
      powershell -ExecutionPolicy Bypass -File scripts\\smoke-windows.ps1
4. Real Wintun traffic smoke (elevated, DLL present, spare 10.99.0.0/24):
      powershell -ExecutionPolicy Bypass -File scripts\\e2e-windows.ps1 -TunCakeExe bin\\tun-cake.exe -WintunDll wintun.dll

Docs: docs\\PLATFORMS.md, docs\\acceptance\\p29-win-smoke.md
EOF
    command -v zip >/dev/null 2>&1 || die "zip is required for Windows artifacts"
  fi

  # Normalize every staged mtime right before archiving. Go binaries are
  # already byte-identical across builds; only their build-time mtime made the
  # zip/tarball differ. -X also drops the uid/gid extra fields from the zip.
  ( cd "$STAGE" && find "$name" -exec touch -t "$STAMP_UTC" {} + )

  if [ "$os" = "windows" ]; then
    ( cd "$STAGE" && zip -qrX "$OUT/$name.zip" "$name" )
    ARTIFACTS+=("$OUT/$name.zip")
    log "  $(stat -c %s "$OUT/$name.zip") bytes"
  else
    if tar --version 2>/dev/null | grep -q 'GNU tar'; then
      tar -C "$STAGE" --sort=name --mtime="@$STAMP_EPOCH" \
        --owner=0 --group=0 --numeric-owner -czf "$OUT/$name.tar.gz" "$name"
    else
      # BSD tar: mtimes are already normalized; keep the portable invocation.
      tar -C "$STAGE" -czf "$OUT/$name.tar.gz" "$name"
    fi
    ARTIFACTS+=("$OUT/$name.tar.gz")
    log "  $(stat -c %s "$OUT/$name.tar.gz") bytes"
  fi
done

# Android is optional locally: auto skips with a warning when no SDK is
# configured, while ANDROID=1 (used by CI) turns that into a release error.
if [ "$ANDROID" != "0" ]; then
  SDK=${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}
  if [ -z "$SDK" ]; then
    if [ "$ANDROID" = "1" ]; then
      die "android: ANDROID_HOME/ANDROID_SDK_ROOT is not set (use ANDROID=0 to skip)"
    fi
    log "android: skipped (no Android SDK; set ANDROID=1 to require, ANDROID=0 to silence)"
  else
    suffix=$(printf '%s' "$ANDROID_TARGETS" | tr ',/' '--')
    aar="$OUT/tun-cake-$VERSION-$suffix.aar"
    log "building android AAR ($ANDROID_TARGETS)"
    ( cd "$ROOT" && ANDROID_HOME="$SDK" ANDROID_TARGETS="$ANDROID_TARGETS" \
        ./scripts/build-android-aar.sh )
    [ -f "$ROOT/android/app/libs/tuncake.aar" ] || die "android: missing built AAR"
    if command -v unzip >/dev/null 2>&1; then
      # Deliberately not `grep -q`: with `set -o pipefail`, grep -q exits as
      # soon as it matches, unzip can take SIGPIPE, and the pipeline reports
      # 141 even though classes.jar is present (observed intermittently on the
      # AAR step). Reading the full listing keeps the check deterministic.
      unzip -l "$ROOT/android/app/libs/tuncake.aar" | grep 'classes.jar' >/dev/null || \
        die "android: AAR has no classes.jar"
    fi
    cp "$ROOT/android/app/libs/tuncake.aar" "$aar"
    ARTIFACTS+=("$aar")
    log "  $(stat -c %s "$aar") bytes"
  fi
fi

# SHA256SUMS is relative to dist/ so users can run `sha256sum -c` in place.
(
  cd "$OUT"
  for a in "${ARTIFACTS[@]}"; do
    sha256sum "$(basename "$a")"
  done >SHA256SUMS
)

# Human- and machine-readable manifest. Every entry is `key=value`.
{
  echo "name=tun-cake"
  echo "version=$VERSION"
  echo "commit=$COMMIT$DIRTY"
  echo "go=$GO_VERSION"
  echo "built_at_utc=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo "host=$(uname -srm)"
  for a in "${ARTIFACTS[@]}"; do
    base=$(basename "$a")
    echo "artifact=$base"
    echo "artifact_bytes=$(stat -c %s "$a")"
    echo "artifact_sha256=$(sha256sum "$a" | awk '{print $1}')"
  done
} >"$OUT/release-manifest.txt"

rm -rf "$STAGE"

log "version $VERSION (commit $COMMIT$DIRTY)"
log "artifacts in $OUT:"
for a in "${ARTIFACTS[@]}"; do
  log "  $(basename "$a")"
done
log "  SHA256SUMS"
log "  release-manifest.txt"
