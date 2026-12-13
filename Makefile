# tun-cake release entry points.
#
# `make dist` is the one-command equivalent of `scripts/release.sh`: it builds
# Linux, macOS and Windows archives plus an Android AAR when an SDK is
# available, then writes dist/SHA256SUMS and dist/release-manifest.txt.
#
# Common overrides (environment or command line):
#   make dist VERSION=0.3.0
#   make dist TARGETS="linux/amd64 darwin/arm64"
#   make dist ANDROID=0
#   make dist OUT=/tmp/tun-cake-dist
#
# The release script discovers Go via $GO or /usr/local/go/bin/go, so `make`
# does not need a pre-configured PATH.

SHELL := /bin/bash
GO ?= $(shell command -v go 2>/dev/null || echo /usr/local/go/bin/go)

.PHONY: all help dist release-check test fmt-check vendor-check windows-smoke android-contract android-emulator-e2e clean

all: help

help:
	@printf 'tun-cake targets:\n'
	@printf '  make dist            build linux/macOS/windows/android artifacts\n'
	@printf '  make release-check   run scripts/release-checklist.sh\n'
	@printf '  make vendor-check    compare third_party/tracekit with its pinned upstream ref\n'
	@printf '  make test            go test -count=1 ./...\n'
	@printf '  make fmt-check       fail if gofmt would change a file\n'
	@printf '  make windows-smoke   cross-build + verify the Windows release zip\n'
	@printf '  make android-contract  run host-side Android critical-path contract/smoke tests\n'
	@printf '  make android-emulator-e2e  boot an x86_64 AVD and run the Android critical path\n'
	@printf '  make clean           remove dist/ and out/\n'

dist:
	GO="$(GO)" ./scripts/release.sh

release-check:
	GO="$(GO)" ./scripts/release-checklist.sh

vendor-check:
	./scripts/check-vendored-tracekit.sh

test:
	GO="$(GO)" go test -count=1 ./...

fmt-check:
	@test -z "$$(gofmt -l .)" || { echo "gofmt needs to run on:"; gofmt -l .; exit 1; }

windows-smoke:
	./scripts/smoke-windows-build.sh

android-contract:
	GO="$(GO)" go test -count=1 ./mobile/tuncake ./tests/integration ./tests/contract

android-emulator-e2e:
	./scripts/e2e-android-emulator.sh

clean:
	rm -rf dist out
