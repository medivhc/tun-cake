# tun-cake release entry points.
#
# `make dist` is the one-command equivalent of `scripts/release.sh`: it builds
# Linux, macOS and Windows archives plus an Android AAR when an SDK is
# available, then writes dist/SHA256SUMS and dist/release-manifest.txt.
#
# Common overrides (environment or command line):
#   make dist VERSION=0.5.0
#   make dist TARGETS="linux/amd64 darwin/arm64"
#   make dist ANDROID=0
#   make dist OUT=/tmp/tun-cake-dist
#   make desktop                     # Windows/macOS archives + desktop manifest
#   make desktop OUT=/tmp/desktop
#   make smoke-platforms             # scripted Windows + Android platform smoke
#   make acceptance-platforms        # smoke + docs/acceptance-{windows,android}.md
#   make verify-release              # verify dist/ archives (layout, SHA-256, version)
#   make verify-release VERSION=1.2.0 # verify the legacy 1.x packages
#   make verify-version              # version/CHANGELOG/artifact consistency
#
# The release script discovers Go via $GO or /usr/local/go/bin/go, so `make`
# does not need a pre-configured PATH.

SHELL := /bin/bash
GO ?= $(shell command -v go 2>/dev/null || echo /usr/local/go/bin/go)

.PHONY: all help dist desktop desktop-check release-check verify-release verify-version test fmt-check vendor-check windows-smoke smoke-platforms acceptance-platforms acceptance-windows acceptance-android android-contract android-emulator-e2e clean

all: help

help:
	@printf 'tun-cake targets:\n'
	@printf '  make dist            build linux/macOS/windows/android artifacts\n'
	@printf '  make desktop         build + verify Windows/macOS archives and desktop-manifest\n'
	@printf '  make desktop-check   verify existing desktop archives and regenerate the manifest\n'
	@printf '  make release-check   run scripts/release-checklist.sh\n'
	@printf '  make vendor-check    compare third_party/tracekit with its pinned upstream ref\n'
	@printf '  make test            go test -count=1 ./...\n'
	@printf '  make fmt-check       fail if gofmt would change a file\n'
	@printf '  make windows-smoke   cross-build + verify the Windows release zip\n'
	@printf '  make smoke-platforms script Windows(wintun) + Android build-host smoke\n'
	@printf '  make acceptance-platforms  smoke + docs/acceptance-{windows,android}.md\n'
	@printf '  make acceptance-windows    Windows acceptance record only\n'
	@printf '  make acceptance-android    Android acceptance record only\n'
	@printf '  make verify-release  verify dist/ archives (layout, SHA-256, version)\n'
	@printf '  make verify-version  check version/CHANGELOG/artifact consistency\n'
	@printf '  make android-contract  run host-side Android critical-path contract/smoke tests\n'
	@printf '  make android-emulator-e2e  boot an x86_64 AVD and run the Android critical path\n'
	@printf '  make clean           remove dist/ and out/\n'

dist:
	GO="$(GO)" ./scripts/release.sh

desktop:
	GO="$(GO)" ./scripts/build-desktop.sh

desktop-check:
	GO="$(GO)" ./scripts/build-desktop.sh --check

release-check:
	GO="$(GO)" ./scripts/release-checklist.sh

verify-release:
	GO="$(GO)" ./scripts/verify-release-artifacts.sh $(if $(VERSION),--version $(VERSION),)

verify-version:
	GO="$(GO)" ./scripts/verify-release-version.sh $(if $(ARTIFACTS),--dir $(ARTIFACTS),)

vendor-check:
	./scripts/check-vendored-tracekit.sh

test:
	GO="$(GO)" go test -count=1 ./...

fmt-check:
	@test -z "$$(gofmt -l .)" || { echo "gofmt needs to run on:"; gofmt -l .; exit 1; }

windows-smoke:
	./scripts/smoke-windows-build.sh

smoke-platforms:
	./scripts/smoke-platforms.sh

acceptance-platforms:
	./scripts/acceptance-platforms.sh

acceptance-windows:
	./scripts/acceptance-windows.sh

acceptance-android:
	./scripts/acceptance-android.sh

android-contract:
	GO="$(GO)" go test -count=1 ./mobile/tuncake ./tests/integration ./tests/contract

android-emulator-e2e:
	./scripts/e2e-android-emulator.sh

clean:
	rm -rf dist out
