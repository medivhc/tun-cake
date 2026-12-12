#!/usr/bin/env bash
# Build the gomobile AAR consumed by android/app.
#
# Requirements:
#   - Go 1.23+
#   - Android SDK + NDK (ANDROID_HOME or ANDROID_SDK_ROOT; optional
#     ANDROID_NDK_HOME)
#   - Java 17 and Gradle are only needed to build the example APK, not the AAR.
#
# The script pins golang.org/x/mobile so gomobile does not need to be present in
# the repository module graph. Everything it downloads/builds stays under
# out/android-bind and out/android-tools (both gitignored).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="${ROOT}/out/android-bind"
TOOLS_DIR="${ROOT}/out/android-tools"
AAR="${ROOT}/android/app/libs/tuncake.aar"
XMOBILE_VERSION="${XMOBILE_VERSION:-v0.0.0-20240520174638-fa72addaaa1b}"
# Default to the issue's arm64 target. Set ANDROID_TARGETS=android/arm64,android/amd64
# when side-loading on an x86_64 emulator.
ANDROID_TARGETS="${ANDROID_TARGETS:-android/arm64}"

: "${ANDROID_HOME:=${ANDROID_SDK_ROOT:-}}"
if [[ -z "${ANDROID_HOME}" ]]; then
  echo "build-android-aar: set ANDROID_HOME or ANDROID_SDK_ROOT" >&2
  exit 2
fi
export ANDROID_HOME
if [[ -z "${ANDROID_NDK_HOME:-}" ]]; then
  if [[ -d "${ANDROID_HOME}/ndk" ]]; then
    ANDROID_NDK_HOME="$(find "${ANDROID_HOME}/ndk" -mindepth 1 -maxdepth 1 -type d | sort -V | tail -n 1)"
    export ANDROID_NDK_HOME
  fi
fi

if ! command -v go >/dev/null 2>&1; then
  echo "build-android-aar: go is not on PATH" >&2
  exit 2
fi

mkdir -p "${OUT_DIR}" "${TOOLS_DIR}" "$(dirname "${AAR}")"

echo "==> installing pinned gomobile ($XMOBILE_VERSION)"
GOBIN="${TOOLS_DIR}" go install "golang.org/x/mobile/cmd/gobind@${XMOBILE_VERSION}"
GOBIN="${TOOLS_DIR}" go install "golang.org/x/mobile/cmd/gomobile@${XMOBILE_VERSION}"
export PATH="${TOOLS_DIR}:${PATH}"

# gomobile's generated JNI glue imports golang.org/x/mobile/bind from the target
# module graph. Keep that graph in a throwaway module so tun-cake's go.mod stays
# limited to the data plane.
cat >"${OUT_DIR}/go.mod" <<EOF
module tuncakeandroid

go 1.23.1

require (
	github.com/medivhc/tun-cake v0.0.0
	golang.org/x/mobile ${XMOBILE_VERSION}
)

replace github.com/medivhc/tun-cake => ${ROOT}
replace medivhc/tracekit => ${ROOT}/third_party/tracekit
EOF
cat >"${OUT_DIR}/deps.go" <<'EOF'
package tuncakeandroid

import (
	_ "github.com/medivhc/tun-cake/mobile/tuncake"
	_ "golang.org/x/mobile/bind"
)
EOF
(
  cd "${OUT_DIR}"
  go mod tidy
)
rm -f "${OUT_DIR}/deps.go"

echo "==> gomobile bind ${ANDROID_TARGETS}"
(
  cd "${OUT_DIR}"
  gomobile bind \
    -target="${ANDROID_TARGETS}" \
    -androidapi 26 \
    -javapkg=com.medivhc \
    -o "${AAR}" \
    github.com/medivhc/tun-cake/mobile/tuncake
)
echo "==> wrote ${AAR}"
