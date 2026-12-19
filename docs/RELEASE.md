# Release and verification

> Current release: **0.5.0** (V05-07 docs/migration/release finalize: source,
> CHANGELOG and release notes agree on 0.5.0; the V05 trace work packages
> V05-01…V05-06 are complete and the vendored tracekit is re-pinned to upstream
> `v0.5.0`; W7/A9/A10 remain blocked, so this is a platform-preview release).
> Release notes and upgrade steps: [release-notes/0.5.0.md](release-notes/0.5.0.md).
> Version-ordering migration: [migration-0.5.0.md](migration-0.5.0.md).
> Feature list and known limitations: [../CHANGELOG.md](../CHANGELOG.md).
> 0.5.0 release gate: [release-checklist.md](release-checklist.md).
> P56 Windows/Android acceptance records: [acceptance-windows.md](acceptance-windows.md),
> [acceptance-android.md](acceptance-android.md).
> 24-hour soak plan, leak triage and the release checklist:
> [SOAK.md](SOAK.md).

This page documents how tun-cake is versioned and packaged, records the
clean-room verification performed for 1.0.0, the P10 acceptance run for 1.1.0,
the automated 1.2.0 release gate, and describes the 0.2.0 release-engineering
cut that adds macOS/Windows/Android artifacts, `make dist` and CI uploads. The
0.2.1 patch drill re-runs that gate after P29-P31 and verifies the Windows zip
and Android AAR again; 0.2.2 prepares the next patch cut with the P38 platform
smoke checklist and a tag-flow rehearsal; 0.3.0 is the first minor cut on that
train and turns the Windows/Android install smoke into a checklist contract;
0.4.0 finalizes the platform acceptance records and the release-candidate
version without changing the data plane; 0.5.0 completes the v0.5 trace work
packages (V05-01…V05-07), re-pins the vendored tracekit to upstream v0.5.0 and
keeps the 0.4.0 data-plane/CLI/metric/wire contracts compatible.

## 1. Versioning

- Releases follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
  1.0.0 was the first production-oriented release; 1.1.0 merged W-15, P8 and
  P9; 1.2.0 added P11–P13 and the W-16 one-click release gate; 0.2.0 unifies
  the version string across the daemon, Android facade, example app and docs,
  and packages Linux, macOS, Windows and Android artifacts from one script;
  0.2.1 is the P29-P31 patch cut and keeps the same packaging contract; 0.2.2
  is the P38/P39 release-prep cut with the same contract; 0.3.0 is the P41
  minor cut that adds the platform install-smoke contract and migration notes
  without changing the config/CLI/metric/wire contracts; 0.4.0 is the P57
  release-candidate finalize that aligns the version, adds the release notes
  and records the Windows/Android smoke evidence; 0.5.0 is the V05-07 finalize
  that ships the v0.5 trace cache/export work packages, re-pins the vendored
  tracekit to upstream v0.5.0 and adds the 0.5.0 migration/release notes.
- The version lives in `cmd/tun-cake/main.go` (`var version`), with matching
  values in `mobile/tuncake` (`Version`) and
  `android/app/build.gradle.kts` (`versionName`). It can be overridden at build
  time:

  ```bash
  go build -trimpath -ldflags "-X main.version=0.5.0" ./cmd/tun-cake
  ```

- `tun-cake -version` and the control-plane `status` report the injected value.
- Every user-visible change is recorded in `CHANGELOG.md` under
  `Added` / `Changed` / `Fixed` / `Known limitations`.

## 2. Release artifacts

`make dist` is the one-command entry point; it wraps `scripts/release.sh`,
which builds static, reproducible Linux, macOS, Windows and Android artifacts:

```bash
make dist                                    # linux + darwin + windows + android (auto)
make dist VERSION=0.5.0                      # explicit version
make dist TARGETS="linux/amd64"              # one binary target
make dist ANDROID=1                          # require the AAR (fail if no SDK)
make dist ANDROID=0                          # skip the AAR
make dist OUT=/tmp/release                   # alternate output directory
```

`scripts/release.sh` accepts the same `VERSION`/`TARGETS`/`ANDROID`/`OUT`
environment variables when a Makefile is not available.

Output in `dist/` (not committed):

```text
tun-cake-<version>-linux-amd64.tar.gz
tun-cake-<version>-linux-arm64.tar.gz
tun-cake-<version>-darwin-amd64.tar.gz
tun-cake-<version>-darwin-arm64.tar.gz
tun-cake-<version>-windows-amd64.zip
tun-cake-<version>-android-arm64.aar        # when ANDROID_HOME is available
SHA256SUMS
release-manifest.txt
```

The Linux/macOS tarballs and Windows zip are reproducible: `release.sh` pins
`TZ=UTC`, stamps every staged file from `SOURCE_DATE_EPOCH` (default
`315532800`, the zip epoch), uses `zip -qrX`, and passes
`--sort=name --mtime --owner=0 --group=0 --numeric-owner` to GNU tar. Two runs
over the same source tree therefore produce identical archive SHA-256 digests.
`release-manifest.txt` still records `built_at_utc` and is not itself expected
to be identical across runs.

### 2.1 Desktop-only packaging (P47)

When only the Windows/macOS artifacts matter, `make desktop` (wrapping
`scripts/build-desktop.sh`) builds and verifies just those targets and writes a
desktop-specific artifact list:

```bash
make desktop
# windows/amd64, darwin/amd64, darwin/arm64 -> dist/desktop/
scripts/build-desktop.sh --os windows
scripts/build-desktop.sh --os macos
scripts/build-desktop.sh --check      # verify existing archives, rewrite manifests
```

Output in `dist/desktop/`:

```text
tun-cake-<version>-windows-amd64.zip
tun-cake-<version>-darwin-amd64.tar.gz
tun-cake-<version>-darwin-arm64.tar.gz
SHA256SUMS
release-manifest.txt
desktop-manifest.txt
desktop-manifest.json
```

The desktop packager reuses the same `release.sh` build/staging path, so the
archives stay reproducible. It additionally checks archive members, the PE32+
amd64 headers on both Windows binaries, the Mach-O CPU type on both macOS
binaries, `go version -m` readability, the `WINDOWS.txt` DLL guidance and the
absence of `wintun.dll`. `desktop-manifest.txt` uses `key=value` entries
(`artifact_os`, `artifact_arch`, `artifact_sha256`, `artifact_verify`, …);
`desktop-manifest.json` carries the same `artifacts[]` data for tooling.
See [desktop-packaging.md](desktop-packaging.md) for the schema and status
table. Real Wintun traffic and the macOS data plane remain BLOCKED; the
desktop PASS is packaging-only. `.github/workflows/release.yml` runs
`make dist`, then `scripts/build-desktop.sh --check --out dist` to verify the
same archives and upload `desktop-manifest.txt`/`.json` next to
`SHA256SUMS`/`release-manifest.txt`.

Linux/macOS tarballs and Windows zips contain:

```text
bin/tun-cake[.exe]       static daemon (-trimpath, CGO_ENABLED=0, stripped)
bin/tunbench[.exe]       one-way latency generator used by bench-tun.sh
README.md, CHANGELOG.md
docs/                    full docs tree (manual, RUNBOOK, benchmarks, DESIGN)
configs/                 example JSON config
scripts/e2e-tun.sh       real-TUN acceptance (shape/rtt/ecn/buffer)
scripts/bench-tun.sh     real-TUN throughput/latency/drop/RSS benchmark
scripts/soak-tun.sh      quick/full long-run stability soak
scripts/runbook-drill.sh one-click RUNBOOK drill with markdown report
scripts/release-checklist.sh automated pre-release checklist
scripts/user-acceptance.sh user-story acceptance (call/fair/bloat) with report
WINDOWS.txt              Windows quickstart + DLL/elevation notes (zip only)
scripts/smoke-windows.ps1 Windows build/run smoke (no driver or admin)
scripts/e2e-windows.ps1  real Wintun traffic smoke (admin + wintun.dll)
```

`wintun.dll` is deliberately not bundled: its license and binary architecture
must match the operator's Windows installation. `WINDOWS.txt` in the Windows
zip explains how to place it next to `bin/tun-cake.exe` and how to run the two
PowerShell smoke scripts.

The packager starts the host-compatible daemon (`bin/tun-cake -version`) and
checks that `-version` matches the release version. Cross builds (darwin,
other Linux arches, Windows) are inspected with `go version -m`, so a broken
binary fails the release instead of being silently archived. macOS packages
contain a working CLI/tunbench, but `tunio.Open` still returns
`ErrUnsupported` until a utun backend lands; see
[PLATFORMS.md](PLATFORMS.md).

The Android artifact is the gomobile AAR built by
`scripts/build-android-aar.sh`; it is packaged directly as
`tun-cake-<version>-android-arm64.aar`, and the packager checks that it
contains `classes.jar`. `ANDROID=auto` (the default) skips it with a warning
when no Android SDK is configured, while `ANDROID=1` makes a missing SDK a
release error (this is what CI uses).

Verification:

```bash
cd dist
sha256sum -c SHA256SUMS
cat release-manifest.txt
```

`release-manifest.txt` records the version, source commit, Go version, build
time, host and the size/SHA-256 of every artifact, so an artifact can be
traced back to an exact commit without keeping binaries in git.

`.github/workflows/release.yml` runs the same packager on `v*` tags and manual
dispatch, builds the AAR with the runner's Android SDK/NDK, and uploads all
artifacts plus `SHA256SUMS`/`release-manifest.txt` via
`actions/upload-artifact`.

## 3. Clean-room verification (1.0.0, 2026-12-12)

The release path was exercised from a fresh clone of `p7-release-e2e`, not from
the development worktree.

### 3.1 Build and test from source

```bash
git clone --branch p7-release-e2e <repo> tun-cake
cd tun-cake
go build -trimpath -o bin/tun-cake ./cmd/tun-cake
./bin/tun-cake -version          # 1.0.0
go test -count=1 ./...
scripts/release.sh
```

Results: build/vet/test green; `go test` ran the unit, contract and
integration suites. `-version` printed `1.0.0`. The source built with the local
`tracekit` directory replace, so `go mod verify` is not usable for this repo
(known; see `AGENTS.md`).

### 3.2 Verify the published tarball

```bash
cd dist && sha256sum -c SHA256SUMS
tar -xzf tun-cake-1.0.0-linux-amd64.tar.gz
cd tun-cake-1.0.0-linux-amd64
./bin/tun-cake -version          # 1.0.0
file bin/tun-cake                # statically linked, stripped
```

### 3.3 Smoke test from the tarball (no Go toolchain)

```bash
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh
```

Result on the benchmark host (three runs of this step during P7 gave
1.0004–1.0026 MB/s, all PASS):

```text
e2e-tun: injected=2500 in 1.50s (1667 pps), delivered=2500 packets/3000000 bytes
e2e-tun: shaped=1002607 B/s (configured 1000000 B/s, +0.3%), peak backlog=1477200 B, drops=0
e2e-tun: PASS: shaper honoured the configured rate and the queue drained
```

### 3.4 Benchmark from the tarball (no Go toolchain)

```bash
sudo TUNCAKE_BIN=$PWD/bin/tun-cake TUNBENCH_BIN=$PWD/bin/tunbench \
  BENCH_REPEATS=1 BENCH_DURATION=2 BENCH_LAT_DURATION=3 scripts/bench-tun.sh
```

The packaged script ran without a Go toolchain and produced the full summary
table (throughput, p99, drops, RSS). The 1-repeat smoke run is not the
baseline; the 3-repeat numbers are in
[benchmarks.md §12](benchmarks.md#12-真实-tun-端到端吞吐--p99--队列丢弃--内存p5--p7).

### 3.5 P10 acceptance (1.1.0, 2026-12-12)

The 1.1.0 tarball was unpacked on the benchmark host and the acceptance gate
was run with **no Go toolchain** (only the packaged binaries):

```bash
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh acceptance
```

```text
e2e-tun: [shape] injected=2500 in 1.50s (1667 pps), delivered=2501 packets/3000048 bytes
e2e-tun: [shape] shaped=1003262 B/s (configured 1000000 B/s, +0.3%), peak backlog=1477200 B, drops=0, ingress_drops=0
e2e-tun: PASS [shape]: shaper honoured the configured rate and the queue drained
e2e-tun: [rtt] interval=100ms: tin0 target=5.0ms interval=100.0ms; tin1 target=36.0ms interval=131.0ms
e2e-tun: [rtt] interval=40ms: tin0 target=5.0ms interval=40.0ms; tin1 target=36.0ms interval=72.0ms
e2e-tun: PASS [rtt]: per-tin target/interval derive from rate and follow -interval/-rtt
e2e-tun: [ecn] injected=2000 delivered=2000 ecn_marks=124 drops=0
e2e-tun: PASS [ecn]: ECT(0) overload was CE-marked instead of tail-dropped
e2e-tun: PASS [acceptance]: all scenarios (shape rtt ecn) succeeded
```

The `rtt` scenario is the regression test for the RTT-adaptive path: in
diffserv4 the low-rate tin (rate/16) must derive a larger target/interval than
the full-rate tin, and changing `-interval` (or its alias `-rtt`) must move the
derived values while the rate-derived target stays fixed.

The packaged benchmark was also checked on the same host without Go:

```bash
sudo TUNCAKE_BIN=$PWD/bin/tun-cake TUNBENCH_BIN=$PWD/bin/tunbench \
  BENCH_REPEATS=1 BENCH_DURATION=2 BENCH_LAT_DURATION=2 scripts/bench-tun.sh
```

It produced the full throughput/latency/RSS summary. That 1-repeat run is a
packaging smoke test; the baselines are in
[benchmarks.md §12–§14](benchmarks.md#12-真实-tun-端到端吞吐--p99--队列丢弃--内存p5--p7).

### 3.6 P11 GA hardening (1.1.x → 1.2.0)

P11 adds the long-run gate and the fixes it found. The automated 24-hour soak
lives in `scripts/soak-tun.sh` (profiles `quick` and `full`); the methodology,
pass/fail thresholds, leak-triage steps and the complete release checklist are
in [SOAK.md](SOAK.md).

Release gate:

```bash
sudo scripts/e2e-tun.sh acceptance     # real TUN acceptance
sudo scripts/soak-tun.sh               # ~2 min quick, every merge
sudo SOAK_PROFILE=full scripts/soak-tun.sh   # 24 h, release gate
```

The soak found and P11 fixed: `-limit`/bufferLimit was accounted but not
enforced, the Runner reserved 64 KiB per read buffer (≈40× RSS on a 1500-byte
link), DRR could spin under many bulk flows behind one host (delaying
SIGTERM shutdown), and the metrics HTTP server had no read/write/idle
timeouts. Each fix has a regression test; see `docs/SOAK.md` §6.

### 3.7 W-16 one-click release gate (1.2.0)

Two scripts turn the manual checklist into executable gates:

```bash
scripts/release-checklist.sh                 # git/version/gofmt/build/vet/test/tarball
sudo scripts/release-checklist.sh --full     # + real-TUN acceptance + RUNBOOK drill
sudo scripts/release-checklist.sh --all      # + quick soak
sudo scripts/runbook-drill.sh                # just the RUNBOOK drill
```

`scripts/release-checklist.sh` checks the worktree (strict mode rejects a dirty
tree), version/CHANGELOG/docs consistency, the vendored tracekit pin
(`vendor-pin`), `bash -n` on every script, `gofmt -l`, `go build`, `go vet`,
`go test -count=1`, and a real `scripts/release.sh` build with `sha256sum -c`,
manifest verification, required tarball members and packaged
`bin/tun-cake -version`. It writes `dist/release-checklist-report.md`.

The `vendor-pin` check runs `scripts/check-vendored-tracekit.sh`; when no
tracekit checkout is available it warns instead of failing, so the static gate
still works offline. `--strict` (release mode) requires the checkout: clone
`medivhc/tracekit` next to the worktree or set `TRACEKIT_SRC`. The
`vendored-tracekit` CI job checks out `medivhc/tracekit` and turns the same
comparison into a hard gate on `main`, `w*-*`, `p*-*` and every pull request.

`scripts/runbook-drill.sh` exercises the operational paths in
[RUNBOOK.md](RUNBOOK.md) inside a throw-away network namespace: bad config
rejection, `status`/`flows`, `/healthz` + `/metrics` + `/status`, overload
counters, stale-socket recovery after `SIGKILL`, SIGTERM shutdown and restart
with a saved config. It writes `dist/runbook-drill-report.md`.

The 1.2.0 clean-tree run (`5f09349`) passed the full checklist: worktree clean,
21 test packages, `gofmt`/build/vet clean, `linux/amd64` and `linux/arm64`
tarballs verified by `sha256sum -c` and manifest, real-TUN
`shape rtt ecn buffer` acceptance, and the 7-step RUNBOOK drill. The packaged
amd64 tarball was also unpacked and its acceptance re-run without a Go
toolchain (`shape` 1,000,401 B/s, +0.0%).

Both scripts are shipped in the release tarball. On a host with the packaged
binaries but no Go toolchain, `runbook-drill.sh` and the real-TUN acceptance /
benchmark scripts still run; the full `release-checklist.sh` gate (build, vet,
test, tarball build) needs Go. `acceptance` now includes the `buffer` scenario
(`shape rtt ecn buffer`) to cover P11 limit enforcement in addition to shaping,
RTT-adaptive parameters and ECN.

### 3.8 W-32 publish engineering (0.2.0)

0.2.0 is the first cut produced by one command for every packaged platform:

- The daemon version (`cmd/tun-cake/main.go`), the Android facade
  (`mobile/tuncake.Version`) and the example app
  (`android/app/build.gradle.kts`) all report **0.2.0**; the checklist rejects
  drift.
- `make dist` (wrapping `scripts/release.sh`) emits `linux/amd64`,
  `linux/arm64`, `darwin/amd64`, `darwin/arm64` and `windows/amd64` archives
  plus an Android `arm64` AAR, and writes one
  `SHA256SUMS`/`release-manifest.txt` over the whole set.
- The packager starts the host-compatible daemon and compares `-version`;
  cross-built binaries are validated with `go version -m`, and the AAR is
  checked for `classes.jar`.
- `.github/workflows/release.yml` builds and uploads the same artifacts on
  `v*` tags or manual dispatch, so the release can be downloaded without a
  local Go/Android toolchain.
- macOS packages are build/start verification only: there is no utun backend
  yet, so `tunio.Open` keeps returning `ErrUnsupported` on darwin.
- Historical benchmark and acceptance numbers stay tied to the 1.2.0 package;
  they are not re-measured by the 0.2.0 version bump.

### 3.9 P32 0.2.1 patch release drill (2026-12-13)

P32 exercises the patch-release path on `p32-release-iter` with the same
packaging contract as 0.2.0. The version is aligned in `cmd/tun-cake`,
`mobile/tuncake`, `android/app/build.gradle.kts` (`versionName=0.2.1`,
`versionCode=4`), `README.md`, `docs/RELEASE.md`, the platform matrix, the
runbooks/manual and `tests/contract/platform_contract_test.go`.

`scripts/release-checklist.sh` was run with `ANDROID_HOME` and the Android
NDK present, so the Android artifact was required rather than skipped. All
checks passed:

| Check | Result |
|---|---|
| version consistency (`main.go`/mobile/Android/CHANGELOG/README/RELEASE/manual) | PASS |
| shell syntax (12 scripts) | PASS |
| `gofmt`, `go build ./...`, `go vet ./...` | PASS |
| `go test -count=1 ./...` | PASS (24 packages) |
| Linux/macOS/Windows archives, Android AAR, `SHA256SUMS`, manifest | PASS |
| Windows zip PE32+/amd64 headers and `wintun.dll` exclusion | PASS |
| packaged `tun-cake -version` | `0.2.1` |

Artifact set from the checklist work directory:

```text
tun-cake-0.2.1-linux-amd64.tar.gz
tun-cake-0.2.1-linux-arm64.tar.gz
tun-cake-0.2.1-darwin-amd64.tar.gz
tun-cake-0.2.1-darwin-arm64.tar.gz
tun-cake-0.2.1-windows-amd64.zip
tun-cake-0.2.1-android-arm64.aar
SHA256SUMS
release-manifest.txt
```

The Android AAR is 2,149,501 bytes and contains `classes.jar` plus
`jni/arm64-v8a/libgojni.so`; the Windows zip is 3,985,782 bytes and contains
the `.exe` binaries, `WINDOWS.txt` and both PowerShell smoke scripts without a
bundled `wintun.dll`.

`scripts/smoke-windows-build.sh` (`make windows-smoke`) also passed: it
cross-built and vetted `windows/amd64`, compiled 23 Windows test binaries,
found `PE32+ amd64` headers with `0.2.1` embedded, and re-verified the zip
layout. Wine is not installed, so native execution remains covered by the
`windows-latest` CI job and the real Wintun traffic smoke stays on the target
host. The committed tree also passed `scripts/release-checklist.sh --strict`
with a clean worktree: version consistency, shell syntax, `gofmt`, build, vet,
24 test packages and the complete artifact set all passed.

### 3.10 P33 post-release documentation sync (2026-12-13)

P33 audits the 0.2.1 cut from the outside and adds the user-facing release
notes that the P32 drill did not ship:

- Version references were re-checked across `cmd/tun-cake/main.go`,
  `mobile/tuncake`, `android/app/build.gradle.kts`, `README.md`,
  `CHANGELOG.md`, `docs/RELEASE.md`, `docs/manual/README.md`,
  `docs/PLATFORMS.md` and the contract test. All agree on **0.2.1**; the
  remaining `1.3.0` strings in `docs/acceptance/p29-win-smoke.md` are dated
  evidence captured on the pre-P32 tree, not current version claims (the file
  now says so explicitly).
- Stale `1.3.1` examples in `docs/RELEASE.md`, `Makefile` and
  `scripts/release.sh` were moved to `0.2.2` so the override examples do not
  look like the current release.
- [release-notes/0.2.1.md](release-notes/0.2.1.md) records highlights,
  artifact names/sizes, upgrade and rollback steps, compatibility and the
  known limitations, and [release-notes/README.md](release-notes/README.md)
  indexes releases. README, this page and the manual link to them.
- `tests/contract/release_notes_contract_test.go` pins the release-notes file,
  its version and the README/RELEASE/manual links to the `main.go` version, so
  a future bump fails instead of silently leaving stale notes.

There are no code, configuration or artifact changes in this pass; the gate is
`gofmt`, `go build`, `go vet`, `go test -count=1 ./...` and the version
consistency check.

### 3.11 P37 p32–p36 release regression (2026-12-13)

P37 closes the p32–p36 series on `p37-release-iter`, based on `origin/main`
`a26a823`. It merges `p35-docs-links` (the Markdown link/anchor contract) and
`p36-vendor-gates` (the vendored tracekit pin in CI and the release checklist);
P32, P33 and the P34 anchor fix were already on `main`.

The version stays **0.2.1**; there are no data-plane, configuration or artifact
changes in this pass. Full gate on the merged tree:

| Check | Result |
|---|---|
| `bash -n scripts/*.sh` | PASS (12 scripts) |
| `gofmt -l .` | PASS (clean) |
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test -count=1 ./...` | PASS (24 packages) |
| version consistency (`main.go`/mobile/Android/CHANGELOG/README/RELEASE/manual/Makefile) | PASS (`0.2.1`) |
| `vendor-pin` | WARN: no tracekit checkout on this host; CI `vendored-tracekit` is the hard gate |
| release tarball | PASS: `SHA256SUMS`, manifest `version=0.2.1`, packaged `-version=0.2.1` |

`CHANGELOG.md` now carries entries for P32 (0.2.1 patch drill), P33 (post-release
docs), P34 (release anchors), P35 (docs-link contract) and P36 (vendored
gate) in addition to this P37 regression. `docs/ROADMAP.md` marks P32/P33 as
merged and records P34–P37 without calling an old branch "current".

### 3.12 P39 0.2.2 release prep and tag flow rehearsal (2026-12-13)

P39 prepares 0.2.2 on `p39-release-prep` (base `cd6e048`). The daemon, mobile
facade and example app (`versionName=0.2.2`, `versionCode=5`), README, release
notes, runbooks and manual are aligned on **0.2.2**. The packaging contract is
unchanged from 0.2.1.

Release gate on the prepared tree:

| Check | Result |
|---|---|
| `bash -n scripts/*.sh` | PASS (12 scripts) |
| `gofmt -l .` | PASS (clean) |
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test -count=1 ./...` | PASS (24 packages) |
| version consistency | PASS (`0.2.2` in main.go/mobile/Android/CHANGELOG/README/RELEASE/manual/Makefile) |
| `vendor-pin` | WARN: no tracekit checkout on this host; CI `vendored-tracekit` remains the hard gate |
| release tarball | PASS: `SHA256SUMS`, manifest `version=0.2.2`, packaged `-version=0.2.2` |

The locally verifiable items from `docs/platform-smoke.md` were re-run on this
branch: Windows cross-build/vet/test-compile/PE/zip (PASS, zip 4,004,212 B),
Android `arm64` cross-build/vet/test-compile (PASS, 24 packages), AAR
(2,149,599 B) and demo APK (4,665,277 B, `versionName=0.2.2`,
`versionCode=5`). Real Windows/Wintun and Android device runs remain BLOCKED;
statuses and hashes are in [platform-smoke.md](platform-smoke.md).

**Tag-flow rehearsal.** The annotated tag was created and deleted locally; it
was not pushed. The rehearsal used the branch base commit, so the real tag must
be recreated on `main` after merge:

```bash
git tag -a v0.2.2 -m "tun-cake 0.2.2"
git cat-file -p v0.2.2
git describe --tags --match 'v*' --exact-match
git tag -n1 --list v0.2.2
git tag -d v0.2.2
```

Observed:

```text
object cd6e048803415b08d996c58cff2e8ef85795e707
type commit
tag v0.2.2
tagger medivhc <medivhc@users.noreply.github.com> 1797125116 +0800

tun-cake 0.2.2
v0.2.2
v0.2.2          tun-cake 0.2.2
已删除标签 'v0.2.2'（曾为 8e5039e）
```

Actual release sequence (not performed here):

1. Merge `p39-release-prep` into `main` and wait for the Linux/Windows CI jobs.
2. Create the annotated tag on `main`: `git tag -a v0.2.2 -m "tun-cake 0.2.2"`.
3. Push only the tag: `git push origin v0.2.2`. The `v*` push triggers
   `.github/workflows/release.yml`, which runs `make dist`, verifies the
   manifest and uploads the archives/AAR as the `tun-cake-v0.2.2` artifact.
4. Confirm `git ls-remote --tags origin v0.2.2` matches the local tag object,
   then attach the release notes to the tag/release.

Do not create the release tag on an iteration branch; the tag must point at the
reviewed `main` commit.

### 3.13 P41 0.3.0 release prep and install-smoke contract (2026-12-13)

P41 prepares **0.3.0** on `p41-release-030` (base `ba5ad17`). The daemon, mobile
facade and example app (`versionName=0.3.0`, `versionCode=6`), README,
PLATFORMS, RELEASE, runbooks, manual, Makefile examples and contract tests are
aligned on 0.3.0. The data-plane/config/CLI/metric/wire contract is unchanged
from 0.2.2; the release notes and migration guide document the release-train
and Android `versionCode` changes.

Release gate on the prepared tree:

| Check | Result |
|---|---|
| `bash -n scripts/*.sh` | PASS (12 scripts) |
| `gofmt -l .` | PASS (clean) |
| `go build ./...` | PASS |
| `go vet ./...` | PASS |
| `go test -count=1 ./...` | PASS (24 packages) |
| version consistency | PASS (`0.3.0` in main.go/mobile/Android/CHANGELOG/README/RELEASE/manual/Makefile) |
| `vendor-pin` | WARN: no tracekit checkout on this host; CI `vendored-tracekit` remains the hard gate |
| release tarball | PASS: `SHA256SUMS`, manifest `version=0.3.0`, packaged `-version=0.3.0` |
| install-smoke contract | PASS: `tests/contract/platform_install_smoke_contract_test.go` |

The locally verifiable install inputs were rebuilt at 0.3.0: Windows
cross-build/vet/test-compile/PE/zip (PASS, zip 4,036,575 B), Android `arm64`
cross-build/vet/test-compile (PASS, 24 packages), AAR (2,149,411 B) and demo
APK (4,665,213 B, `versionName=0.3.0`, `versionCode=6`). Real Windows/Wintun
and arm64-device installs remain BLOCKED; statuses, commands and hashes are in
[platform-install-smoke.md](platform-install-smoke.md).

`docs/migration-0.3.0.md` records the breaking items: version ordering (0.3.0
supersedes 1.2.0/1.3.0), Android `versionCode` 5 → 6 and its downgrade path,
the install-smoke release gate, and the added `examples/` archive content. It
also states the explicit non-breaking contract: config keys, CLI flags,
control-socket commands, metric names and tracekit NDJSON `v:1`.

### 3.14 P43 Windows automatable smoke checklist (2026-12-13)

P43 turns the Windows/wintun items in
[`platform-smoke.md`](platform-smoke.md) §3 into one repeatable host-side run
without pretending to be a Windows acceptance:

- `scripts/smoke-windows-build.sh` maps `platform-sources`, `cross-build`,
  `cross-vet`, `test-compile`, `host-tests`, `wintun-module`, `windows-scripts`,
  `daemon-pe`, `tunbench-pe`, `package`, `package-zip` and `artifacts` to
  W1–W6/W8; `real-wintun` is reported as **BLOCKED**.
- `platform-sources` asserts the windows/amd64 build selects `open_windows.go`
  and `system_windows.go` and links `golang.zx2c4.com/wintun`; `wintun-module`
  pins the `go.mod`/`go.sum` version. `host-tests` runs the fake-ring, clock
  and contract suites on the build host.
- The script writes both `dist/windows-smoke-report.md` and
  `dist/windows-smoke-report.json` (`--json` overrides the path). The JSON
  `blocked` array keeps W7 visible for release checklists.
- Result on this Linux build host: W1–W6/W8 PASS, Wine SKIP, W7 BLOCKED, zip
  `tun-cake-0.3.0-windows-amd64.zip` 4,045,007 B,
  SHA-256 `6459f2f298f53d574d442448657ec599765c00e3ee5d7e4a82e67d4c89317a6b`.
  Native execution still belongs to the `windows-latest` CI job and
  `scripts/smoke-windows.ps1` / `scripts/e2e-windows.ps1` on a real host.

### 3.15 P44 Windows smoke CI fix (2026-12-13)

The P43 `host-tests` check ran `go test ./internal/tunio ./internal/clock
./tests/contract` without pinning the platform. The `windows/amd64
cross-compile` CI job exports `GOOS=windows` for the whole step, so the check
built Windows test binaries and failed with `exec format error` on the Linux
runner; the `tests/contract` package looked like a build failure and the job
went red.

`scripts/smoke-windows-build.sh` now reads `go env GOHOSTOS` /
`GOHOSTARCH` once and passes them explicitly to the host test run, and
`run_check` prints the failing check log (last 20 lines) before recording
`FAIL`. Re-running the script with `GOOS=windows GOARCH=amd64 CGO_ENABLED=0`
now reports `host fake-ring + clock + contract tests ok (linux/amd64)` and
passes; `TestWindowsSmokeHostTestsUseHostToolchain` pins the fix. The P44
packaging run produced
`dist/windows-smoke/tun-cake-0.3.0-windows-amd64.zip` (4,046,546 B,
SHA-256 `259964d7d624c535c3c211eb926a95bbc4d357725154864a9746b11a9f7fc37d`)
with the same W1–W6/W8 PASS, Wine SKIP and W7 BLOCKED status.

### 3.16 P55 0.4.0 release checklist and scripted platform smoke (2026-12-13)

P55 adds two release-prep entry points:

- `scripts/smoke-platforms.sh` (also `make smoke-platforms`) runs the
  Windows build-host smoke and the Android build-host/AAR checks from one
  command, then writes `dist/platform-smoke-report.md` and
  `dist/platform-smoke-report.json`. Device items stay explicit:
  `windows-real-wintun` and `android-real-device` are `BLOCKED`,
  `android-emulator` is `SKIP` unless `--android-emulator` is supplied.
  `--android-serial <serial>` delegates to `scripts/e2e-android.sh`.
- `docs/release-checklist.md` is the 0.4.0 gate: branch/version, code
  quality, W1–W8/A1–A11 platform status, artifact/reproducibility checks,
  install/upgrade/rollback, documentation, tag and post-release steps. It
  records the current code version (`0.3.0`) and leaves the version bump,
  `docs/release-notes/0.4.0.md` and the tag as NOT RUN until a release-cut
  branch executes them.

On this build host the combined smoke records Windows W1–W6/W8 PASS, W7
BLOCKED, Wine SKIP; Android arm64 build/vet, test compile and AAR PASS;
A8 remains the P47 emulator PASS (P55 did not reboot the AVD) and A10 stays
BLOCKED. The P48 CHANGELOG/ROADMAP records that were dropped during an
earlier merge are restored so `TestP48WindowsSmokeReviveRecord` passes
again.

### 3.17 P56 Windows/Android acceptance records (2026-12-13)

P56 turns the P55 smoke run into reviewable acceptance records:

- `scripts/acceptance-windows.sh`, `scripts/acceptance-android.sh` and
  `scripts/acceptance-platforms.sh` (`make acceptance-platforms`) reuse the
  P55 entry points and render [acceptance-windows.md](acceptance-windows.md)
  and [acceptance-android.md](acceptance-android.md); the raw `dist/*.json`
  stays untracked.
- `scripts/render-acceptance-report.py` keeps `BLOCKED`/`SKIP` rows verbatim
  instead of upgrading them to PASS.
- The P56 run is `PASS_WITH_BLOCKED`: Windows W0–W6/W8 PASS, Wine `SKIP` and
  W7 `BLOCKED`; Android A1/A2/A5 PASS, A8 `SKIP` (emulator not requested) and
  A10 `BLOCKED`. A9 remains `NOT RUN`.
- `TestP56WinAndroidAcceptance` pins the scripts, generated records, result
  index and version alignment.

### 3.18 P57 0.4.0 release-candidate finalize (2026-12-13)

P57 prepares **0.4.0** on `p57-rc-finalize` (base `632df96`). It aligns the
daemon, mobile facade, example app (`versionName=0.4.0`, `versionCode=7`),
README, PLATFORMS, RELEASE, manual, Makefile examples and the release
checklist on 0.4.0; adds `docs/release-notes/0.4.0.md`,
`docs/migration-0.4.0.md` and the CHANGELOG `[0.4.0]` section; and records the
platform smoke and artifact verification results below. No config, CLI,
metric or wire break is introduced from 0.3.0.

#### 3.18.1 Windows / Android smoke summary

`scripts/smoke-platforms.sh` (Windows build-host + Android `arm64`
build/vet/test-compile/AAR) and the P56 acceptance entry points produce:

| Area | IDs | Result | Notes |
|---|---|---|---|
| Windows build host | W0–W6, W8 | **PASS** | Sources/Wintun pin, cross build/vet, 23 test binaries, host fake-ring/clock/contract, PE, zip, PowerShell flags |
| Windows Wine / native tests | W3/W6 | **SKIP（本机）/ CI** | Host-side tests PASS; Wine is not installed on this host, so native execution stays on `windows-latest` |
| Windows real Wintun | W7 | **BLOCKED** | Needs Windows 10/11 + administrator + matching `wintun.dll`; `scripts/e2e-windows.ps1` |
| Android build host | A1, A2, A5 | **PASS** | `arm64` build/vet, test compile, AAR `classes.jar` + `libgojni.so` |
| Android emulator | A8 | **PASS（模拟器，沿用 P47）** | x86_64 AVD eight-stage critical path; not a device PASS |
| Android performance/Doze | A9 | **NOT RUN** | Needs an arm64 device, `taskset`/Perfetto and Doze scenarios |
| Android arm64 device | A10 | **BLOCKED** | Needs an arm64 device/AVD; `scripts/e2e-android.sh --serial <arm64>` |

The records are [acceptance-windows.md](acceptance-windows.md) and
[acceptance-android.md](acceptance-android.md) (`PASS_WITH_BLOCKED`). Build-host
PASS is not promoted to target-device PASS.

#### 3.18.2 Release artifact checklist

`make dist VERSION=0.4.0` builds the same archive set as 0.3.0. Each archive
must pass the following before a tag is created:

| Artifact | Required contents | Checks |
|---|---|---|
| `tun-cake-0.4.0-linux-amd64.tar.gz` | `bin/tun-cake`, `bin/tunbench`, docs/configs/examples/scripts | tar layout, ELF, `-version=0.4.0`, SHA-256 |
| `tun-cake-0.4.0-linux-arm64.tar.gz` | same | tar layout, ELF arm64 metadata, SHA-256 |
| `tun-cake-0.4.0-darwin-amd64.tar.gz` | same | Mach-O, CLI start (no TUN), SHA-256 |
| `tun-cake-0.4.0-darwin-arm64.tar.gz` | same | Mach-O arm64, CLI start, SHA-256 |
| `tun-cake-0.4.0-windows-amd64.zip` | both `.exe`, `WINDOWS.txt`; **no** `wintun.dll` | PE32+ amd64, embedded `0.4.0`, zip layout, SHA-256 |
| `tun-cake-0.4.0-android-arm64.aar` | `classes.jar`, `jni/arm64-v8a/libgojni.so` | AAR member check, ABI |
| `SHA256SUMS` | every archive above | `sha256sum -c` |
| `release-manifest.txt` | `version=0.4.0`, commit, Go version, per-file SHA | manifest/version consistency |

Command sequence:

```bash
make dist VERSION=0.4.0 ANDROID=1 OUT=/tmp/tun-cake-0.4.0
(cd /tmp/tun-cake-0.4.0 && sha256sum -c SHA256SUMS)
cat /tmp/tun-cake-0.4.0/release-manifest.txt
scripts/build-desktop.sh --check --out /tmp/tun-cake-0.4.0
CHECKLIST_STRICT=1 scripts/release-checklist.sh
```

The host-runnable `bin/tun-cake -version` must print `0.4.0`; Windows/Android
targets are verified through embedded `GOOS/GOARCH`/PE/ABI metadata plus the
target-device checklist. Linux/macOS/Windows archives are byte-reproducible
across two builds of the same tree; the gomobile AAR is verified by member
layout and ABI because its archive metadata is not byte-stable. The concrete
byte sizes and SHA-256 values from a run belong to the release PR /
`dist/release-checklist-report.md`, not this document, because the archive
embeds the docs and therefore changes with the release commit.

### 3.19 P58 0.4.0 formal release verification (2026-12-13)

P58 runs the formal 0.4.0 gate on `p58-release-040` (base `082203b`) without
changing the data plane:

- `scripts/verify-release-version.sh` (also `make verify-version`) checks the
  daemon/mobile/Android versions, README/RELEASE/release-notes/checklist
  links, the `## [0.4.0] - 2026-12-13` CHANGELOG heading and — when `--dir`
  is supplied — `release-manifest.txt`, the packaged `bin/tun-cake -version`
  and `scripts/verify-release-artifacts.sh`.
- `make dist VERSION=0.4.0` rebuilt the six archives. The version check —
  including the strict independent artifact verifier — reports `0.4.0`; the
  Windows PE daemon embeds `0.4.0` and `SHA256SUMS` passes for all archives.
- `scripts/acceptance-windows.sh` regenerated
  [acceptance-windows.md](acceptance-windows.md): W0–W6/W8 PASS, W7 `BLOCKED`,
  Wine `SKIP`, result `PASS_WITH_BLOCKED`. Every build-host Windows check was
  re-run; W7 still needs a real Windows 10/11 host, administrator rights and a
  matching `wintun.dll`.
- The Windows checklist and the 19-row matrix now carry the 0.4.0 status in
  [platform-smoke.md](platform-smoke.md) and
  [platform-smoke-matrix.md](platform-smoke-matrix.md). A9 remains `NOT RUN`
  and A10 remains `BLOCKED`; P58 does not claim target-device GA.
- The run record is [acceptance/p58-release-040.md](acceptance/p58-release-040.md).
  `TestP58ReleaseVerificationContract` pins the script, record and status
  vocabulary.

### 3.20 P61 0.4.0 release regression (2026-12-13)

P61 re-ran the 0.4.0 release gate on `p61-release-regression` (base
`7368519`, after P58/P59/P60 merged) without changing the data plane, CLI
defaults or version:

- `go build ./...`, `go vet ./...` and `gofmt -l .` are clean; `go test
  -count=1 ./...` passes all 24 test packages (439 test functions repo-wide,
  including the Windows/Android build-tagged cases) with 0 FAIL.
- `go test ./tests/contract -count=1 -v` is 115/115 PASS, 0 FAIL, 0 SKIP;
  after adding `TestP61ReleaseRegressionContract` the suite is 116/116 PASS.
  The P58, P59 and both P60 contract files all pass.
- `make verify-version` (`scripts/verify-release-version.sh` without `--dir`)
  reports `0 failed of 15 checks`: daemon/mobile/Android versions, docs and
  release-notes links, the `## [0.4.0]` heading and its date. The artifact
  check is the expected `SKIP` because P61 does not rebuild `dist/`.
- `scripts/smoke-windows-build.sh --no-release` is PASS: W0–W6/W8 PASS,
  Wine/W5 `SKIP`, W7 `BLOCKED`, 23 windows/amd64 test binaries compiled.
  `scripts/smoke-platforms.sh --no-android-aar --no-release` is
  `PASS_WITH_BLOCKED`: A1/A2 PASS, A5/A8 `SKIP`, A9 `NOT RUN`, A10 `BLOCKED`.
- `docs/known-issues.md` is the consolidated KI-01…KI-14 list (target-device
  blockers, data-plane design limits, verification gaps, release caveats)
  with close rules; §5 links to it. The run record is
  [acceptance/p61-release-regression.md](acceptance/p61-release-regression.md);
  `TestP61ReleaseRegressionContract` pins the records and index links.

### 3.21 P66 release iteration (2026-12-14)

P66 re-ran the 0.4.0 release gate on `p66-release-iter` (base `9a58bd9`,
after P65 merged) and reworked the README entry without changing the data
plane, CLI defaults, metrics or version:

- `gofmt -l .` and `bash -n scripts/*.sh` are clean; `go build ./...` and
  `go vet ./...` PASS; `go test -count=1 ./...` passes all 24 test packages
  with 0 FAIL.
- `go test ./tests/contract -count=1 -v` is 120/120 PASS before the new
  record test; after adding `TestP66ReleaseIterContract` it is 121/121 PASS.
- `make verify-version` reports `PASS (0 failed of 15 checks)`; the artifact
  check stays the expected `SKIP` because P66 does not rebuild `dist/`.
- `scripts/smoke-windows-build.sh --no-release` is PASS (W0–W4/W6/W8 PASS,
  Wine/W5 `SKIP`, W7 `BLOCKED`); `scripts/smoke-platforms.sh
  --no-android-aar --no-release` is `PASS_WITH_BLOCKED` (A1/A2 PASS, A5/A8
  `SKIP`, A9 `NOT RUN`, A10 `BLOCKED`). Target-device status is unchanged.
- README keeps the P63 install → first-run → scenarios → platforms →
  troubleshooting → release → docs-map order and adds `### 2.1 命令速查`
  with copy-paste commands for version, config dry-run, daemon start,
  `status`/`flows`, HTTP metrics/health, and the acceptance/soak/release
  scripts. Former 2.1–2.5 sub-sections move to 2.2–2.6; all anchors stay.
- The version remains `0.4.0` in `cmd/tun-cake/main.go`, `mobile/tuncake`
  and the Android manifest. The run record is
  [acceptance/p66-release-iter.md](acceptance/p66-release-iter.md);
  `TestP66ReleaseIterContract` pins the record, README journey order and
  quick reference.

### 3.22 P67 mainline iteration (2026-12-14)

P67 continues on `p67-mainline-iter` from `origin/main` `b3a4f60` (after P66
merged). It hardens the P64 Wintun adapter identity with boundary tests and
audits the README CLI quick reference; no data-plane, CLI-default, metric or
version change:

- Four host-side GUID boundaries: ASCII and Unicode case folding, eight near
  names (including the empty name) that must not collide, exact RFC 4122
  version/variant bits for boundary inputs, and pinned canonical UUIDs for
  `tun-cake0` (`eb41fa0b-168b-54e9-8f8f-f8d71f528b11`) and the empty name
  (`ffb50fe7-4c05-5612-85c7-f64a6ae91be8`).
- A Windows-only layout test pins `Data1=0x0bfa41eb`, `Data2=0x168b`,
  `Data3=0x54e9`, `Data4=8f8ff8d71f528b11` and verifies that
  `wintunRequestedGUID("TUN-CAKE0")` equals the default vector.
- README audit: the soak/release row was wrong because
  `scripts/soak-tun.sh` defaults to `quick` (~2 minutes) and the 24-hour gate
  requires `SOAK_PROFILE=full`; `scripts/release-checklist.sh` only runs the
  full host gate with `--full`. The quick reference now lists quick, full and
  `--full` explicitly.
- `gofmt -l .` and `bash -n scripts/*.sh` are clean; `go build ./...` and
  `go vet ./...` PASS; `go test -count=1 ./...` passes all 24 test packages
  with 0 FAIL; contract tests are 121/121 PASS before the new record test and
  122/122 after; `make verify-version` reports `PASS (0 failed of 15 checks)`.
- Windows build-host smoke is rerun on the branch; cross-build, cross-vet and
  test-compile PASS, while real Wintun remains `BLOCKED`. W7 stays `BLOCKED`,
  A9 `NOT RUN`, A10 `BLOCKED`, and the version stays `0.4.0`. The run record
  is [acceptance/p67-mainline-iter.md](acceptance/p67-mainline-iter.md);
  `TestP67MainlineIterContract` pins the record, boundary tests and README
  correction.

### 3.23 P68 new-user docs walkthrough (2026-12-14)

P68 walked the documented onboarding path (README → quickstart → install →
CLI) on `p68-docs` (base `cd1cf6e`, after P67 merged) in a clean worktree:
built the daemon, ran the config dry-run with `examples/` and `configs/`,
ran `scripts/e2e-tun.sh acceptance`, exercised `status`/`flows`/`/healthz`/
`/metrics` against a manual TUN, and built/unpacked a `linux/amd64` release
tarball. Docs were corrected where they disagreed with the 0.4.0 code and
artifacts:

- `docs/install.md` pins `0.4.0` in every example, reads
  `release-manifest.txt` from the `dist/` top level (it is not duplicated
  inside the archive), adds `-metrics-listen 127.0.0.1:9090` to the Windows
  start command, and replaces the non-existent
  `tun-cake-<v>-android-arm64.apk` with
  `(cd android && ./gradlew :app:assembleDebug)` +
  `android/app/build/outputs/apk/debug/app-debug.apk`, using the real
  `com.medivhc.tuncake.demo` package for `appops`/`am start`/`uninstall`.
- `docs/manual/cli.md` documents the full `status` table (`snapshot`,
  `cobalt`, `conn timeout`, `ecn marks`) and the
  `queue_depth_packets`/`queue_depth_bytes`/`rtt_histogram`/`tun_frames`
  JSON fields, linking `docs/contract.md` §3.2.
- Quickstart/manual status lines cover P58–P67 plus the P68 walk; README
  §6.3, the docs map and known-issues §4 point at P67/P68 and the CLI/HTTP
  contract.
- No runtime, config, CLI-default, metric or tracekit change; `gofmt`,
  `bash -n`, `go build/vet/test` pass (24 packages, 0 FAIL). The baseline
  `cd1cf6e` had two red contract-documentation tests because
  `docs/contract.md` lacked the `GET /status`, `tun-cake help`/`version`,
  `-min-qlen` and `Cache-Control: no-store` tokens; P68 adds them, so the
  contract suite is 150/150 PASS (including
  `TestP68DocsOnboardingContract`) and `make verify-version` stays `0 failed
  of 15 checks`. W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED` and the version
  stays `0.4.0`. The record is
  [acceptance/p68-docs-onboarding.md](acceptance/p68-docs-onboarding.md);
  `TestP68DocsOnboardingContract` pins the fixes.

### 3.24 Deepen-11 platform acceptance and data-plane regression (2026-12-14)

Deepen-11 runs on `deepen-11-platform-release` from `origin/main` `cd1cf6e`
(after P67 merged). It fixes the P67 external-contract doc drift, regenerates
the Windows/Android acceptance records, and re-runs the TUN data-plane gates;
no data-plane, config, CLI-default, metric or version change:

- `docs/contract.md` was missing `cli_surface_contract_test.go`,
  `http_surface_contract_test.go` and the `GET /metrics`, `GET /healthz`,
  `GET /status` routes, so `TestContractDocCoversSurface` and
  `TestP67ContractDocumented` failed on `cd1cf6e`. The page now carries the
  subcommand list, `-min-qlen`/`-sort` rules, the HTTP method/`HEAD`/`no-store`
  index and both surface-test links; both tests pass.
- `scripts/acceptance-windows.sh` is `PASS_WITH_BLOCKED`: W0–W6/W8 PASS,
  Wine/W5 `SKIP`, W7 `BLOCKED`, 23 `windows/amd64` test binaries, and
  `tun-cake-0.4.0-windows-amd64.zip` packaging PASS.
- `scripts/acceptance-android.sh --emulator` is `PASS_WITH_BLOCKED`: A1/A2/A5
  PASS (AAR 2,155,631 B, 6 entries), A8 PASS on Google ATD x86_64 / Android 15
  / SDK 35 with the 8-stage path and `traffic_packets=1998` /
  `reconnect_traffic_packets=1998`, A10 `BLOCKED`.
- `scripts/e2e-tun.sh acceptance` passes `shape` (1,003,861 B/s, +0.4%,
  `drops=0`), `rtt`, `ecn` (124 CE marks, 0 drops) and `buffer` (`-limit 100`,
  1,758 buffer drops, then drain). The 114 s quick soak passes with 4
  generations, 147 reconnects, 43,600 KiB RSS growth (budget 65,536 KiB),
  0 fd growth and no queue anomaly.
- The generated records are [`acceptance-windows.md`](acceptance-windows.md)
  and [`acceptance-android.md`](acceptance-android.md); the iteration record is
  [acceptance/deepen-11-platform-release.md](acceptance/deepen-11-platform-release.md).
  The 0.4.0 release notes gain a post-release verification note; the version
  stays `0.4.0` and W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`.
  `TestDeepen11PlatformReleaseContract` pins the record and status vocabulary.

### 3.25 TC benchmark rerun: throughput / RTT / AQM (2026-12-14)

TC-iter(A) re-ran the release acceptance set (`shape`/`rtt`/`ecn` from
`scripts/e2e-tun.sh`) five times each on `main` `d3abb86` and recorded the
median in `docs/benchmarks.md` §25. No runtime code changed:

- `shape`: 1,000,754–1,004,812 B/s across five runs (configured 1,000,000
  B/s, +0.1%–+0.5%); median **1,004,065 B/s (+0.4%)**, backlog 1,485,600 B,
  `drops=0` and `ingress_drops=0`.
- `rtt`: all five runs are bit-identical; tin1 keeps a 36 ms target and a
  131→72 ms interval when `-interval` moves from 100 ms to 40 ms.
- `ecn`: 124 CE marks and 0 drops in every run, queue drained, no ingress
  overflow.
- `TestPerfRegressionBudget` passes all six cases with 0 allocs/op; measured
  13.2–325.1 ns/op against 250–3500 ns/op budgets.
- The branch also restores the P68 onboarding entries that the deepen-11
  merge resolution dropped from CHANGELOG/RELEASE/ROADMAP and the contract
  index; deepen-11 is renumbered to 3.24/1.34 so
  `TestP68DocsOnboardingContract` and
  `TestDeepen11PlatformReleaseContract` both pass. Version stays `0.4.0`.

### 3.26 P69 benchmark iteration (2026-12-14)

P69 re-ran the data-plane benchmark on `main` `371def4` (P67/P68/deepen-11/
tc-next merged) with five repeats per scenario and refreshed the v0.5
known-issues index. The data-plane diff versus §24 (`632df96`) is empty for
`internal/engine internal/queue internal/shaper scripts/tunbench
scripts/bench-tun.sh`; `internal/tunio` only changed the Android fd and
Windows Wintun identity paths. No runtime code changed:

- Real TUN, UDP 1200 B, 6 s, mean of five runs (8 P-core `taskset` +
  `chrt -f 10`): 9.700 / 96.948 / 484.288 / 965.274 Mbit for the
  10/100/500/1000 Mbit shaper and 1962.798 Mbit unshaped — **-0.69% to
  +0.14%** versus §24.3. Drop rates stay within 0.06 pp; backlog ≤6.20 MB;
  peak RSS 18.8–39.6 MiB.
- Latency: overload p50/p99 1492.1/1607.9 ms (10 Mbit) and 6.36/276.7 ms
  (100 Mbit), within 1.5% of §24.4. Only the light-load p99 moves
  (0.05–14.11 ms, mean 6.20 ms) while p50/delivery/drops are unchanged; it
  is the documented SCHED_FIFO tail, now called out in `known-issues.md` §4.
- `scripts/e2e-tun.sh` `shape`/`rtt`/`ecn` × 5: `shape` mean
  **1,003,394 B/s (+0.34%)**, `rtt` bit-identical (tin1 36 ms; 131→72 ms),
  `ecn` 124 CE marks / 0 drops. `TestPerfRegressionBudget` passes all six
  cases at 12.9–305.5 ns/op (2–8% faster than §25.4), still 0 allocs/op.
- `docs/known-issues.md` keeps KI-01…KI-14 and every status; it now pins the
  `371def4` baseline, adds the benchmark re-run commands/caveats, and maps
  KI-01…KI-14 to V05-01…V05-08 in a new §5. W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`, version stays `0.4.0`.
- Record: `docs/acceptance/p69-bench-iter.md`, pinned by
  `TestP69BenchIterContract`.

### 3.27 P70 install-to-first-capture product walkthrough (2026-12-14)

P70 walked Windows and Android from "user has the artifact" to "first batch of
packets is counted by the engine", and wrote down the screenshot checklist.
No runtime code, config schema, CLI default, metric name or version changed:

- Windows: `scripts/acceptance-windows.sh` on `main` `d09da8e` is
  `PASS_WITH_BLOCKED` — cross build/vet, 23 windows/amd64 test binaries, host
  fake-ring/clock/contract tests, scripts, PE headers, `release.sh` packaging,
  zip layout and artifact copy PASS; real Wintun (W7) `BLOCKED`, Wine `SKIP`.
  The smoke zip is 4,227,769 B
  (`c7ddf333…f7af08`) with `commit=d09da8e7140d+dirty`, so it is a smoke
  artifact, not a release hash. The product-side capture point is
  `scripts/e2e-windows.ps1` (200 UDP to `10.99.0.2:9999`) plus Wireshark on
  `tun-cake0` with `udp.port == 9999` (W-P1…W-P8, all `BLOCKED` this round).
- Android x86_64 emulator (Google ATD / Android 15 / SDK 35): the scripted
  8-stage E2E is `PASS` with `traffic_packets=1998` and
  `reconnect_traffic_packets=1998`; a separate manual UI run showed
  `running=false` on first screen, `running=true mtu=1500` after Start,
  `packets` 2000→2001 after Traffic, and `running=false` after Stop.
- Screenshots stay `BLOCKED`. Four capture setups (`-gpu
  swiftshader_indirect` headless, `-gpu off`, Xvfb with
  `swiftshader_indirect`, Xvfb with `-gpu guest`) returned an all-black PNG;
  `screenrecord` failed and the console screenshot reported a 0x0
  framebuffer. uiautomator still read the full view tree, so the report uses
  visible text + logcat and commits no black image.
- `docs/install.md` §3.4/§4.6 add the first-capture steps for Windows and
  Android; `docs/acceptance/p70-product-flow.md` records the walkthrough.
  W7 `BLOCKED`, A9 `NOT RUN`, A10 `BLOCKED`, version `0.4.0` — unchanged.
- Record: `docs/acceptance/p70-product-flow.md`, pinned by
  `TestP70ProductFlowContract`.
### 3.27 P70 platform closure (2026-12-14)

P70 is the platform-closure pass on `main` `d09da8e` (P69 merged). It only
refreshes acceptance evidence and docs; runtime code, CLI defaults, metrics
and the version stay unchanged.

- GitHub issues #10/#11 are already `closed`/`completed` (2026-12-12). The
  repository keeps the evidence distinction: W7 `BLOCKED`, A9 `NOT RUN`,
  A10 `BLOCKED`; a GitHub close is not a target-device PASS.
- Windows build host: `scripts/acceptance-windows.sh` is
  `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 23 test
  binaries, zip 4,225,500 B,
  SHA-256 `f65b28d082282180c9cfee292030d142fa39a48609bd20d1f19770fc80368cfd`).
- Android: `scripts/acceptance-android.sh --emulator` is
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS with
  `traffic_packets=1998` / `reconnect_traffic_packets=1998`, A10 `BLOCKED`;
  AAR 4,393,360 B, APK 8,623,457 B, `versionCode=7`).
- TUN: `scripts/e2e-tun.sh acceptance` passes `shape` at 1,003,390 B/s
  (+0.3%), identical `rtt` (tin1 36 ms; 131→72 ms), `ecn` 124 marks / 0
  drops and the `-limit 100` buffer scenario. The 600 s quick soak passes
  (RSS growth 44,548 KiB inside the 65,536 KiB budget, 0 fd growth).
- Record: `docs/acceptance/p70-platform-closure.md`, pinned by
  `TestP70PlatformClosureContract`.

### 3.28 P71 release regression (2026-12-14)

P71 re-ran the release gates on `origin/main` `04b26a1` (P70 platform closure
and product-flow walkthrough merged). It refreshes evidence only; runtime
code, CLI defaults, metrics, configuration schema and the version stay
unchanged.

- Windows build host: `scripts/acceptance-windows.sh` is
  `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 23 test
  binaries, zip 4,244,838 B,
  SHA-256 `ebf1aee1cb30ac06454254b2ac56aa2dfafffb3eda7fde1b269039e3609fb910`).
- Android: `scripts/acceptance-android.sh --emulator` is
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS with
  `traffic_packets=1998` / `reconnect_traffic_packets=1998`, A10 `BLOCKED`,
  A9 `NOT RUN`; AAR 4,393,406 B, APK 8,623,553 B, `versionCode=7`).
- TUN: `scripts/e2e-tun.sh acceptance` passes `shape` at 1,004,361 B/s
  (+0.4%), identical `rtt` (tin1 36 ms; 131→72 ms), `ecn` 124 marks / 0
  drops and the `-limit 100` buffer scenario. The 600 s quick soak passes
  (RSS growth 45,076 KiB inside the 65,536 KiB budget, 0 fd growth).
- Versus P70: `traffic_packets`/`reconnect_traffic_packets` (1998/1998),
  reconnect count (772), `ecn` marks (124) and fd growth (0) are unchanged;
  zip/AAR/APK byte deltas come from rebuild metadata, and `shape`/RSS stay
  within their existing tolerances/budgets.
- Record: `docs/acceptance/p71-release-regression.md`, pinned by
  `TestP71ReleaseRegressionContract`.

### 3.28 W-I5 network family bucket, tun-cake side (2026-12-14)

W-I5 (issue #14) adds the tun-cake fleet surface on branch `i5-netlink`:
JSON `/healthz`, `/health`, `/version`, three projected metrics
(`requests_total`, `errors_total`, `latency_ms_p99`), `PLTN_*` trace
propagation and `tun-cake netlink check|demo`. `internal/netlink` probes the
six-hop registry (`quicktunnel -> tun-cake -> certwarden/certmesh -> logboat
-> gopaste`) and the demo drives the real engine/HTTP handler plus five
clearly labelled contract doubles. Build/vet/tests and the contract suite
pass; the version stays `0.4.0`. Real cross-repository E2E and platoon G-INT
fault injection remain `BLOCKED` because those repositories are design-only
or lack a watchtower implementation. Record:
`docs/acceptance/i5-netlink.md`; guide: `docs/integration/i5-netlink.md`.

### 3.29 P72 Windows/Android cross-platform acceptance (2026-12-19)

P72 re-ran the Windows build-host/package smoke and the Android x86_64
emulator path on `origin/main` `f0d824f` (P71/P70 records restored plus W-I5
`i5-netlink`). It refreshes acceptance evidence only; runtime code, CLI
defaults, metrics, configuration schema and the version stay unchanged.

- Windows: `scripts/acceptance-windows.sh` is `PASS_WITH_BLOCKED`
  (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 24 `windows/amd64` test
  binaries, zip 4,535,452 B, SHA-256
  `9de754eaf63c698da701a68f7c1c511b3dffef3e1969bff89f94b24f8708a140`).
- Android: `scripts/acceptance-android.sh --emulator` is `PASS_WITH_BLOCKED`
  (A1/A2/A5 PASS, A8 8-stage PASS with `traffic_packets=1996` /
  `reconnect_traffic_packets=1998`, A10 `BLOCKED`, A9 `NOT RUN`; AAR
  4,393,846 B, APK 8,623,721 B, `versionCode=7`).
- Versus P71 (`04b26a1`): the 23→24 test binaries, 102→108 zip entries and
  Windows zip/executable growth follow the W-I5 `internal/netlink`/CLI
  addition; APK/AAR byte deltas come from rebuild metadata, while
  `reconnect_traffic_packets` (1998), `versionCode=7` and dual ABI are
  unchanged. The first `traffic_packets` window reads 1996 because the probe
  starts with `before_packets=5` (`send_errors=0`, `forwarded=true`).
- Record: `docs/acceptance/p72-par-win-android-acceptance.md`, pinned by
  `TestP72WinAndroidAcceptanceContract`; the generated acceptance records
  were refreshed and the P71 contract now checks stable vocabulary there
  while keeping P71's branch/commit in its historical record.

### 3.30 P73 V05-01 trace cache configuration (2026-12-19)

P73 implements the v0.5 M0 V05-01 cache configuration surface on top of
`origin/main` `e144388` (P72 merged). The daemon exposes
`-trace-capacity` (default `32768`, `0`=32768, max `1048576`, positive
values rounded up to a power of two by tracekit) and `-trace-flush`
(default `100ms`, `0`=100ms, valid `1ms…10s`, non-zero sub-millisecond
values clamped to `1ms` with a warning). Invalid values fail with exit code
`1` before opening the TUN device, in both dry-run and `-run`; environment
overrides use `PLTN_TUNCAKE_TRACE_CAPACITY` / `PLTN_TUNCAKE_TRACE_FLUSH`
with CLI precedence.

`-trace-dir ""` stays memory-only (no directory, file, or flush goroutine);
a non-empty directory retains tracekit's default 8 MiB rotation, Close
flush, and non-deleting segments. The data plane, event vocabulary, NDJSON
fields, runtime JSONL schema, metrics, dry-run output, version `0.4.0` and
W7/A9/A10 statuses are unchanged. Record:
`docs/acceptance/p73-v05-01-trace-cache-config.md`, pinned by
`TestP73V0501TraceCacheConfigContract`.

### 3.31 P73 Windows/Android contract and benchmark baseline (2026-12-19)

P73 re-ran the Windows build-host/package smoke and the Android x86_64
emulator critical path on `origin/main` `e144388` (P72 v0.5 M0 design and
P72 acceptance merged) and recorded the reproducible acceptance baseline
(artifact sizes/entries, test binaries, single-run wall-clock timings and
emulator stage counts) as `docs/benchmarks.md` §27. It is explicitly an
acceptance baseline, not a throughput benchmark; runtime code, CLI defaults,
metrics, configuration schema and the version stay unchanged.

- Windows: `scripts/acceptance-windows.sh` is `PASS_WITH_BLOCKED`
  (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 24 `windows/amd64` test
  binaries, 12.872 s single-run wall clock, zip 4,551,689 B / 111 entries /
  SHA-256 `718d724c2933b11ea77efad5e0f0eafcff567eff150beac042d827441eeec9c2`,
  `tun-cake.exe` 6,846,976 B and `tunbench.exe` 2,497,024 B unchanged).
- Android: `scripts/acceptance-android.sh --emulator` is `PASS_WITH_BLOCKED`
  (A1/A2/A5 PASS, A8 8-stage PASS with `traffic_packets=1998` /
  `reconnect_traffic_packets=1998` and fd 112→114→120, 96.666 s single-run
  wall clock, A10 `BLOCKED`, A9 `NOT RUN`; AAR 7 entries / 4,393,718 B on
  disk / 4,393,685 B in the script report, APK 8,623,713 B / SHA-256
  `2bb7848356e314c4def335a1f5f9e74053953e8f99e62af644c8a6b7eb77c585`,
  `versionCode=7`, `versionName=0.4.0`, package
  `com.medivhc.tuncake.demo`).
- Versus P72 (`f0d824f`): the zip grows 4,535,452→4,551,689 B (+0.36%) and
  108→111 entries because of the packaged M0/P72 docs while both exe byte
  counts are unchanged; test binaries stay 24; APK shrinks 8 B and AAR/APK
  deltas come from rebuild metadata with dual ABI and 7 AAR entries intact;
  the first `traffic_packets` window reads 1998 because the probe starts with
  `before_packets=0` (P72 read 1996 with `before_packets=5`).
- Record: `docs/acceptance/p73-par-win-android-contract-bench.md`, pinned by
  `TestP73PlatformContractsBenchContract`; generated acceptance records only
  keep stable status vocabulary, and W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`.

### 3.32 P74 V05-02 trace cache observability (2026-12-19)

P74 implements v0.5 V05-02 on top of `origin/main` `51fb7b0` (P73 platform
baseline merged): trace ring and persistence counters exposed in `status`
JSON and `/metrics`. `status` gains a `trace` object sourced from
`tracekit.Stats()` (`capacity`, `emitted`, `dropped`, `truncated`,
`written`, `write_errors`, `rejected`, `ring_len`, `segments`, `persist`,
`closed`) plus read-only host-side directory scan values `segment_files`
and `segment_bytes`; `/metrics` adds `tun_cake_trace_capacity`,
`tun_cake_trace_ring_len`, `tun_cake_trace_emitted_total`,
`tun_cake_trace_dropped_total`, `tun_cake_trace_truncated_total`,
`tun_cake_trace_written_total`, `tun_cake_trace_write_errors_total`,
`tun_cake_trace_rejected_total`, `tun_cake_trace_segments_total`,
`tun_cake_trace_persist`, `tun_cake_trace_closed`,
`tun_cake_trace_segment_files` and `tun_cake_trace_segment_bytes`.

Counters reconcile with `tracekit.Stats()` and `write_errors` includes both
`WriteLine` and `Flush` failures. Disk gauges scan `tracekit-*.ndjson`
regular files in `-trace-dir`; they stay `0` in memory-only mode
(`-trace-dir ""`) or on scan failure and never block the data plane. No
trace metric family appears before the first snapshot. Existing metrics,
status keys, CLI dry-run output, event vocabulary, NDJSON/runtime JSONL
fields, defaults (`32768`/`100ms`/`./out`), 8 MiB rotation without automatic
deletion (KI-09), version `0.4.0` and W7/A9/A10
`BLOCKED`/`NOT RUN`/`BLOCKED` stay unchanged. Record:
`docs/acceptance/p74-v05-02-trace-cache-observability.md`, pinned by
`TestP74V0502TraceCacheObservabilityContract`.

### 3.33 P74 Windows/Android contract and acceptance baseline (2026-12-19)

P74 first restored the V05-01 documentation entries clobbered by the P73
squash merge (commit `42274b1`): CHANGELOG/RELEASE/ROADMAP/known-issues,
acceptance and contract indexes plus the P73 heading assertions. V05-01 keeps
`RELEASE` §3.30 / `ROADMAP` §1.40 and P73 moves to §3.31 / §1.41. It then
re-ran the Windows build-host/package smoke and Android x86_64 emulator
critical path on clean commit `42274b1` atop `main` `51fb7b0` (V05-01 + P73),
refreshing the generated records and adding `docs/benchmarks.md` §28. It is
an acceptance baseline, not a throughput benchmark; runtime code, CLI
defaults, metrics, configuration schema and the version stay unchanged.

- Windows: `scripts/acceptance-windows.sh` is `PASS_WITH_BLOCKED`
  (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 24 `windows/amd64` test
  binaries, 13.840 s single-run wall clock, zip 4,574,057 B / 113 entries /
  SHA-256 `92f6b190500ec8cfd447172100e72277db13025d727ee30ebaa69440247bd989`,
  `tun-cake.exe` 6,849,536 B, `tunbench.exe` 2,497,024 B).
- Android: `scripts/acceptance-android.sh --emulator` is `PASS_WITH_BLOCKED`
  (A1/A2/A5 PASS, A8 8-stage PASS with `traffic_packets=1998` /
  `reconnect_traffic_packets=1997` and fd 112→117→120, 96.828 s single-run
  wall clock, A10 `BLOCKED`, A9 `NOT RUN`; AAR 7 entries / 4,393,713 B on
  disk / 4,393,721 B in the script report, APK 8,623,705 B / SHA-256
  `3310e5afa2a094cf023c6a6f786325ff482efb7a9b2ce600ca84906e55aa18e4`,
  `versionCode=7`, `versionName=0.4.0`, package
  `com.medivhc.tuncake.demo`).
- Versus P73 (`e144388`): the zip grows 4,551,689→4,574,057 B (+0.49%) and
  111→113 entries (the two new packaged acceptance records); `tun-cake.exe`
  grows 2,560 B for the V05-01 trace configuration code while `tunbench.exe`
  stays unchanged; APK shrinks 8 B and AAR on-disk -5 B from rebuild metadata
  with dual ABI and 7 AAR entries intact; first `traffic_packets` stays 1998
  and `reconnect_traffic_packets` reads 1997 (-1 packet, `send_errors=0`,
  `forwarded=true`, all 8 stages PASS).
- Record: `docs/acceptance/p74-par-win-android-contract-docs.md`, pinned by
  `TestP74ParWinAndroidContractDocs`; generated acceptance records only keep
  stable status vocabulary, and W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`.

### 3.34 P75 V05-03 trace export (2026-12-19)

P75 implements v0.5 V05-03 on top of `origin/main` `2993d45`: the read-only
`tun-cake trace export` subcommand with single-pass streaming
`tracekit.Scan`, `QueryFilter`/`Files` selection semantics, time/ID/KV
filters, `json-array|csv|logfmt` output, `--limit`, `--skip-bad` and `-o`.
Usage errors exit `2`, runtime/IO/decode errors exit `1`; inputs are never
modified and `-o` refuses to overwrite a selected segment. Existing defaults,
data plane, event vocabulary, NDJSON/runtime JSONL schema, version `0.4.0`
and W7/A9/A10 `BLOCKED`/`NOT RUN`/`BLOCKED` stay unchanged. Record:
`docs/acceptance/p75-v05-03-trace-export.md`, pinned by
`TestP75V0503TraceExportContract`.

### 3.35 P75 Windows/Android contract and benchmark baseline (2026-12-19)

P75 first restored the V05-02 documentation entries clobbered by the P74
squash merge (commit `b38242b`): CHANGELOG/RELEASE/ROADMAP/known-issues,
acceptance and contract indexes plus the P74 heading assertions. V05-02
returns to `RELEASE` §3.32 / `ROADMAP` §1.42 after V05-01 (§3.30/§1.40) and
P73 (§3.31/§1.41), while P74 moves to §3.33 / §1.43. It then re-ran the
Windows build-host/package smoke and Android x86_64 emulator critical path on
clean commit `b38242b` atop `main` `2993d45` (V05-02 + P74), refreshing the
generated records and adding `docs/benchmarks.md` §29. It is an acceptance
baseline, not a throughput benchmark; runtime code, CLI defaults, metrics,
configuration schema and the version stay unchanged.

- Windows: `scripts/acceptance-windows.sh` is `PASS_WITH_BLOCKED`
  (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 24 `windows/amd64` test
  binaries, 14.360 s single-run wall clock, zip 4,599,906 B / 115 entries /
  SHA-256 `544d00a953410c348f7a8bf22f53f663f93b8c48b4429b14b79ac0e17f13b902`,
  `tun-cake.exe` 6,870,528 B, `tunbench.exe` 2,497,024 B).
- Android: `scripts/acceptance-android.sh --emulator` is `PASS_WITH_BLOCKED`
  (A1/A2/A5 PASS, A8 8-stage PASS with `traffic_packets=561` /
  `reconnect_traffic_packets=1998` and fd 110→110→119, 113.277 s single-run
  wall clock, A10 `BLOCKED`, A9 `NOT RUN`; AAR 7 entries / 4,393,689 B on
  disk / 4,393,768 B in the script report, APK 8,623,721 B / SHA-256
  `b634bccd2273908967045f28b0992422a4aeaddb3c86678dd71d9aed430e5c3e`,
  `versionCode=7`, `versionName=0.4.0`, package
  `com.medivhc.tuncake.demo`). The first traffic probe snapshot read 561
  packets while the stream-loss step recorded `before_packets=1953`; all 8
  stages PASS with `send_errors=0`.
- Versus P74 (`51fb7b0` + restoration `42274b1`): the zip grows
  4,574,057→4,599,906 B (+0.57%) and 113→115 entries (the two new packaged
  acceptance records); `tun-cake.exe` grows 20,992 B for the V05-02 trace
  observability code while `tunbench.exe` stays unchanged; APK grows 16 B and
  AAR on-disk -24 B from rebuild metadata with dual ABI and 7 AAR entries
  intact; `reconnect_traffic_packets` reads 1998 (+1 packet).
- Record: `docs/acceptance/p75-par-win-android-contract-bench.md`, pinned by
  `TestP75ParWinAndroidContractBench`; generated acceptance records only keep
  stable status vocabulary, and W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`.

### 3.36 P76 Windows/Android contract and benchmark baseline (2026-12-19)

P76 first restored the V05-03 documentation entries clobbered by the P75
squash merge (commit `1e4d520`): CHANGELOG/RELEASE/ROADMAP/known-issues and
acceptance index. V05-03 returns to `RELEASE` §3.34 / `ROADMAP` §1.44 after
V05-01 (§3.30/§1.40), P73 (§3.31/§1.41), V05-02 (§3.32/§1.42) and P74
(§3.33/§1.43), while P75 platform moves to §3.35 / §1.45 and P76 uses
§3.36 / §1.46. It then re-ran the Windows build-host/package smoke and
Android x86_64 emulator critical path on clean commit `1e4d520` atop `main`
`ce25132` (V05-03 + P75), refreshing the generated records and adding
`docs/benchmarks.md` §30. It is an acceptance baseline, not a throughput
benchmark; runtime code, CLI defaults, metrics, configuration schema and the
version stay unchanged.

- Windows: `scripts/acceptance-windows.sh` is `PASS_WITH_BLOCKED`
  (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 25 `windows/amd64` test
  binaries, 11.242 s single-run wall clock, zip 4,655,909 B / 117 entries /
  SHA-256 `be3ee64bd16cb336cf66b5059479758e4078946a6bc7cf4b4eef8b4210ee779f`,
  `tun-cake.exe` 6,955,008 B, `tunbench.exe` 2,497,024 B).
- Android: `scripts/acceptance-android.sh --emulator` is `PASS_WITH_BLOCKED`
  (A1/A2/A5 PASS, A8 8-stage PASS with `traffic_packets=1718` /
  `reconnect_traffic_packets=1957` and fd 110→117→120, 72.522 s single-run
  wall clock, A10 `BLOCKED`, A9 `NOT RUN`; AAR 7 entries / 4,393,446 B on
  disk / 4,393,409 B in the script report, APK 8,623,497 B / SHA-256
  `e6c06ba7dd53616998d803c4882590168287fc57bb8ae85fd69a11b4c685b766`,
  `versionCode=7`, `versionName=0.4.0`, package
  `com.medivhc.tuncake.demo`). All 8 stages PASS with `send_errors=0` and
  `forwarded=true`.
- Versus P75 (`2993d45` + restoration `b38242b`): the zip grows
  4,599,906→4,655,909 B (+1.22%) and 115→117 entries (the two new packaged
  acceptance records for P75 V05-03 and P75 platform); `tun-cake.exe` grows
  84,480 B for the V05-03 trace export code while `tunbench.exe` stays
  unchanged; the 25th test binary is the new `internal/traceexport` test
  package; APK shrinks 224 B and AAR on-disk 243 B / script 359 B from
  rebuild metadata with dual ABI and 7 AAR entries intact;
  `reconnect_traffic_packets` reads 1957 (-41 packets) and fd is
  110→117→120.
- Record: `docs/acceptance/p76-par-win-android-contract-bench.md`, pinned by
  `TestP76ParWinAndroidContractBench`; generated acceptance records only keep
  stable status vocabulary, and W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`.

### 3.37 P77 Windows/Android platform acceptance and contract refresh (2026-12-19)

P77 re-ran the Windows build-host/package smoke and Android x86_64 emulator
critical path on clean `main` `7ea2803` (P76 platform baseline plus V05-04
aggregated export/golden merged), refreshing the generated acceptance
records and adding `docs/benchmarks.md` §31. It is an acceptance baseline,
not a throughput benchmark; no runtime code, CLI defaults, metrics,
configuration schema or version changed. It also refreshed the platform
matrix in `docs/design/v05-m0.md` §6 to cover V05-01/V05-03/V05-04 pure-Go
effects, clarify that the AAR ships the VpnService data-plane library without
the CLI/export subcommand, and add explicit Android x86_64 emulator,
Linux/arm64, macOS and unverified-ABI boundaries.

- Windows: `scripts/acceptance-windows.sh` is `PASS_WITH_BLOCKED`
  (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 25 `windows/amd64` test
  binaries, 15.221 s single-run wall clock, zip 4,689,220 B / 119 entries /
  SHA-256 `fe660253d2db35ec8fb3c8b528c4676bccccf956726fd7e01c2485970d71408f`,
  `tun-cake.exe` 6,997,504 B, `tunbench.exe` 2,497,024 B).
- Android: `scripts/acceptance-android.sh --emulator` is `PASS_WITH_BLOCKED`
  (A1/A2/A5 PASS, A8 8-stage PASS with `traffic_packets=2096` /
  `reconnect_traffic_packets=1998` and fd 110→110→119, 64.688 s single-run
  wall clock, A10 `BLOCKED`, A9 `NOT RUN`; AAR 7 entries / 4,393,790 B on
  disk / 4,393,652 B in the script report, APK 8,623,465 B / SHA-256
  `04ef2952809fd1153c552f28ab41236f02ba8c690b7eb9248874d0d7ca58f565`,
  `versionCode=7`, `versionName=0.4.0`, package
  `com.medivhc.tuncake.demo`). Stream-loss probe recorded `send_errors=2000`
  on the failed interface while `packets` stayed 2096 and `forwarded=false`;
  all 8 stages PASS, and reconnect/rebuild probes had `send_errors=0`.
- Versus P76 (`ce25132` + restoration `1e4d520`): the zip grows
  4,655,909→4,689,220 B (+0.72%) and 117→119 entries (the two new packaged
  P76 acceptance records); `tun-cake.exe` grows 42,496 B for the V05-04
  aggregation/golden code while `tunbench.exe` stays unchanged; the 25 test
  binaries are unchanged; APK shrinks 32 B and AAR on-disk grows 344 B /
  script 243 B from rebuild metadata with dual ABI and 7 AAR entries intact;
  `reconnect_traffic_packets` reads 1998 (+41 packets), first
  `traffic_packets` reads 2096, and fd is 110→110→119.
- Record: `docs/acceptance/p77-par-platform.md`, pinned by
  `TestP77ParPlatformContract`; generated acceptance records only keep stable
  status vocabulary, and W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`.
- Restored here after the P77 V05-05 squash merge clobbered this section;
  P77 platform keeps §3.37, P77 V05-05 moves to §3.38, P78 platform
  moves to §3.39 and P78 V05-06 uses §3.40.

### 3.38 P77 V05-05 runtime JSONL (2026-12-19)

P77 implements v0.5 V05-05 (`docs/design/v05-m0.md` §3.4/§5) on `origin/main`
`7ea2803`: `tun-cake trace export --runtime FILE` selects the
`tun-cake.runtime/v1` JSONL schema as a separate read-only input, never mixed
with tracekit `.ndjson` scans. It streams files in one pass, keeps
`counter_reset`, annotates `sequence_gap`/`sequence_missing` per `trace_id`,
aligns rows by `--trace` and time windows, reuses V05-03/V05-04 filters,
formats and aggregation, and fixes field order/CSV header in the
`tests/contract/testdata/v05/golden-runtime/` corpus. Runtime aggregation
defaults to `global.packets`, accepts dotted paths (for example
`queue.depth_bytes`) and groups by `trace|sequence|version|schema|kv:KEY`.

- CLI/behavior: `--runtime` is repeatable/comma-separated and rejects
  `--dir`/`--file` mixing, stdin `-`, `--event`, `--level`, `--span` and
  `--kv` with exit `2`; missing files/directories, bad lines (unless
  `--skip-bad`) and schema mismatches exit `1`; `-h` exits `0`. `-o` refuses
  to overwrite any input runtime file and inputs stay read-only.
- Golden/contract: `tests/contract/testdata/v05/golden-runtime/` covers
  `json-array`/`csv`/`logfmt`, empty results, trace/time filtering and runtime
  aggregation, with input SHA-256 guards. Pinned by
  `TestP77V0505RuntimeJSONLContract` and
  `TestP77LocalV0505RuntimeGoldenCorpus`.
- Docs/boundaries: added `docs/acceptance/p77-v05-05-runtime-jsonl.md` and
  synced CLI/observability/troubleshooting/RUNBOOK/contract/README plus
  CHANGELOG/ROADMAP/known-issues/acceptance and contract indexes. No runtime
  data plane, event vocabulary, NDJSON/runtime schema, default trace behavior
  or CLI default changed; version stays `0.4.0`, Android `versionCode=7`, and
  W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`.

### 3.39 P78 Windows/Android platform acceptance and contract refresh (2026-12-19)

P78 re-ran the Windows build-host/package smoke and Android x86_64 emulator
critical path on `origin/main` `57fbf0e` (P77 platform baseline plus V05-05
runtime JSONL merged) after commit `a10c467` restored the P77 platform
documentation/index entries clobbered by the V05-05 squash merge (P77 platform
returns to §3.37 / `ROADMAP` §1.47; V05-05 moves to §3.38 / §1.48). It
refreshed the generated acceptance records, added `docs/benchmarks.md` §32 and
refreshed the platform matrix in `docs/design/v05-m0.md` §6 for V05-02
observability and V05-05 `--runtime FILE` / `tun-cake.runtime/v1` /
`counter_reset` / `sequence_gap` / `sequence_missing` / golden-runtime,
including the AAR/APK versus CLI/export boundary. It is an acceptance
baseline, not a throughput benchmark; no runtime code, CLI defaults, metrics,
configuration schema or version changed.

- Windows: `scripts/acceptance-windows.sh` is `PASS_WITH_BLOCKED`
  (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 25 `windows/amd64` test
  binaries, 13.452 s single-run wall clock, zip 4,721,813 B / 121 entries /
  SHA-256 `a1e1a09d4af0b52365731d441167f47402d79db8526f9176d6f4b186eabd061d`,
  `tun-cake.exe` 7,035,904 B, `tunbench.exe` 2,497,024 B).
- Android: `scripts/acceptance-android.sh --emulator` is `PASS_WITH_BLOCKED`
  (A1/A2/A5 PASS, A8 8-stage PASS with `traffic_packets=1998` /
  `reconnect_traffic_packets=1998` and fd 112→114→119, 82.042 s single-run
  wall clock after clearing `android/app/build`, A10 `BLOCKED`, A9 `NOT RUN`;
  AAR 7 entries / 4,393,614 B final on disk / 4,393,704 B in the script
  report, APK 8,623,417 B / SHA-256
  `203f7d22f1a43241aa033c66ad60bcbe32d7c89f8aa51bf452b73afa7a3ecc9c`,
  `versionCode=7`, `versionName=0.4.0`, package
  `com.medivhc.tuncake.demo`). Stream-loss probe recorded `send_errors=2000`
  on the failed interface while `packets` stayed 1998 and `forwarded=false`;
  all 8 stages PASS, and reconnect/rebuild probes had `send_errors=0`.
- Versus P77 (`7ea2803`): the zip grows 4,689,220→4,721,813 B (+0.69%) and
  119→121 entries; `tun-cake.exe` grows 38,400 B for the V05-05 runtime JSONL
  CLI code while `tunbench.exe` stays unchanged; the 25 test binaries are
  unchanged; APK shrinks 48 B and AAR on-disk shrinks 176 B / script grows
  52 B from rebuild metadata with dual ABI and 7 AAR entries intact;
  `traffic_packets` reads 1998 with `reconnect_traffic_packets=1998`, and fd
  is 112→114→119.
- Record: `docs/acceptance/p78-par-platform.md`, pinned by
  `TestP78ParPlatformContract`; generated acceptance records only keep stable
  status vocabulary, and W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`.
- Restored here after the P78 V05-06 squash merge clobbered this section;
  P78 platform keeps §3.39 and P78 V05-06 moves to §3.40.

### 3.40 P78 V05-06 performance and capacity guard (2026-12-19)

P78 implements v0.5 V05-06 (`docs/design/v05-m0.md` §2.5/§5) on
`origin/main` `57fbf0e` (P77 V05-05 merged): added `BenchmarkTraceHotPath`
for trace off/on at capacities 32768 and 65536 plus a persist=true
discard-sink flush variant, extended `TestPerfRegressionBudget` with
32768/65536 trace cases (budget 6000 ns/op) and added
`TestTraceCapacityGuard`. All budget and trace hot-path cases keep
0 allocs/op; the six existing §26 budget cases stay within +7.8% (no >10%
regression). The change removes hot-path allocations in `KitObserver`
(inlined connection fields, zero-allocation `addrText` for synchronously
consumed strings) and the engine connection snapshot (`Engine.connScratch`
+ `emitWithConn`), while `Recorder` clones `ConnInfo` for value semantics.

- Capacity/memory: vendored tracekit fixed `ringSlot` is 360 B on
  linux/amd64; 32768 preallocates 11,796,480 B (11.25 MiB), 65536
  23,592,960 B (22.5 MiB), and the `1<<20` startup cap 377,487,360 B
  (360 MiB). `-trace-dir ""` stays memory-only with zero disk usage and no
  flush goroutine; `-trace-dir DIR` opens the sink and drains in the
  background. Ring slots are preallocated and never grow on the hot path.
- Docs/contract: documented the bounds in `docs/manual/observability.md`
  §5, added `docs/benchmarks.md` §33 and
  `docs/acceptance/p78-v05-06-performance-capacity.md`, and synced
  CHANGELOG/ROADMAP/known-issues/acceptance and contract indexes. Pinned by
  `TestP78V0506PerformanceCapacityContract`.
- Boundaries: no runtime data-plane classification/queue/shaping/ACK
  filter/RTT behavior, event vocabulary, NDJSON/runtime JSONL schema,
  default trace behavior or CLI default changed; version stays `0.4.0`,
  Android `versionCode=7`, and W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`.

### 3.41 P79 Windows/Android platform acceptance and contract refresh (2026-12-19)

P79 restored the P78 platform documentation/index entries clobbered by the
P78 V05-06 squash merge in commit `2d6ae38` (P78 platform returns to §3.39 /
`ROADMAP` §1.49 / `docs/benchmarks.md` §32; P78 V05-06 moves to §3.40 /
§1.50 / §33), then re-ran the Windows build-host/package smoke and Android
x86_64 emulator critical path on `origin/main` `2f58f0c` (P78 V05-06 merged)
with a clean working tree. It refreshed the generated acceptance records,
added `docs/benchmarks.md` §34 and refreshed `docs/design/v05-m0.md` §6 for
delivered V05-06 (zero-alloc `KitObserver`/engine snapshot, capacity/flush
bounds, memory-only mode, host-only §33 benchmark boundary, AAR compiles
engine/trace but excludes CLI flags/export/runtime/golden) and the open
V05-08 platform track. It is an acceptance baseline, not a throughput
benchmark; no runtime code, CLI defaults, metrics, configuration schema or
version changed.

- Windows: `scripts/acceptance-windows.sh` is `PASS_WITH_BLOCKED`
  (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 25 `windows/amd64` test
  binaries, 19.380 s single-run wall clock, zip 4,744,420 B / 123 entries /
  SHA-256 `99bcacd40b847ceab85051a522c55302cbf246ef1e0a95d6bdd96d9fe66a9535`,
  `tun-cake.exe` 7,035,904 B, `tunbench.exe` 2,497,024 B).
- Android: `scripts/acceptance-android.sh --emulator` is `PASS_WITH_BLOCKED`
  (A1/A2/A5 PASS, A8 8-stage PASS with `traffic_packets=1998` /
  `reconnect_traffic_packets=1998` and fd 112→115→121, 108.323 s single-run
  wall clock after clearing `android/app/build`, A10 `BLOCKED`, A9 `NOT RUN`;
  AAR 7 entries / 4,394,374 B final on disk / 4,394,413 B in the script
  report, APK 8,624,161 B / SHA-256
  `3433989ccad583629de4222b4d85351fec7c53a8ee6c4b5c8b683e9d3767c85a`,
  `versionCode=7`, `versionName=0.4.0`, package
  `com.medivhc.tuncake.demo`). Stream-loss probe recorded `send_errors=0`
  while `packets` stayed 1998 and `forwarded=false`; all 8 stages PASS, and
  reconnect/rebuild probes had `send_errors=0`.
- Versus P78 (`57fbf0e` + restoration `a10c467`): the zip grows
  4,721,813→4,744,420 B (+0.48%) and 121→123 entries; `tun-cake.exe` and
  `tunbench.exe` byte sizes are unchanged while content includes the V05-06
  trace/engine refactor; the 25 test binaries are unchanged; APK grows 744 B
  and AAR on-disk grows 760 B / script 709 B with dual ABI and 7 AAR entries
  intact; `traffic_packets` reads 1998 with `reconnect_traffic_packets=1998`,
  and fd is 112→115→121.
- Record: `docs/acceptance/p79-par-platform.md`, pinned by
  `TestP79ParPlatformContract`; generated acceptance records only keep stable
  status vocabulary, and W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`.
- Renumbering (P80/P81, 2026-12-19): this P79 platform record keeps
  `RELEASE` §3.41 / `ROADMAP` §1.51 / `docs/benchmarks.md` §34; P79 V05-07 is
  `RELEASE` §3.42 / `ROADMAP` §1.52; P80 V05-08 tooling is §3.43 / §1.53 and
  P80 platform is §3.44 / §1.54. `docs/benchmarks.md` §34 is unchanged.

### 3.42 P79 V05-07 docs, migration, release and tracekit re-pin (2026-12-19)

P79 completes v0.5 V05-07 (`docs/design/v05-m0.md` §5, `docs/ROADMAP.md` §3.1)
on `origin/main` `2f58f0c` (V05-01…V05-06 merged): synchronized the user-facing
trace documentation, cut the **0.5.0** release notes/migration page and
re-pinned `third_party/tracekit` from the pre-tag `0.3.0` library snapshot to
upstream tag `v0.5.0` (`2b84863672e6506101ecdc40b175b30f8fccb9f3`).

- Docs: `README.md`, `docs/manual/observability.md`,
  `docs/manual/troubleshooting.md`, `docs/manual/cli.md`,
  `docs/manual/README.md`, `docs/PLATFORMS.md` and
  `docs/platform-install-smoke.md` now describe the V05-01…V05-06 surface as
  one consistent story: `-trace-capacity`/`-trace-flush`, `status.trace` /
  `tun_cake_trace_*`, `trace export` with `--runtime`, capacity/memory bounds,
  tracekit v0.5.0 being an additive library-only snapshot, and 0.x version
  ordering/rollback.
- Release: added `docs/release-notes/0.5.0.md` and
  `docs/migration-0.5.0.md`, wired them into the release-notes index,
  README/RELEASE/manual, CHANGELOG `[0.5.0] - 2026-12-19` and the 0.5.0
  release checklist (`versionName=0.5.0`, `versionCode=8`). The daemon,
  mobile facade and Android app all report `0.5.0`.
- tracekit: vendored library snapshot matches upstream `v0.5.0`
  (`third_party/tracekit/VERSION`, `UPSTREAM`, `README.tun-cake.md`); the
  existing V05-04 golden outputs still match byte-for-byte and
  `scripts/check-vendored-tracekit.sh` reports
  `OK: third_party/tracekit matches tracekit v0.5.0`.
- Record: `docs/acceptance/p79-v05-07-docs-migration-release.md`, pinned by
  `TestP79V0507DocsMigrationReleaseContract`.
- Boundaries: no data-plane classification/queue/shaping/ACK-filter/RTT
  behavior, event vocabulary or NDJSON/runtime schema changed. Linux stays GA;
  Windows/Wintun and Android VpnService stay preview, and W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED` — 0.5.0 makes no real-device GA claim.

### 3.43 P80 V05-08 Windows/Android platform closure evidence tooling (2026-12-19)

P80 restores the P79 V05-07 records clobbered by the P79 platform squash
merge in `0b579d3` and adds the V05-08 evidence pipeline without claiming
target-machine execution on the Linux build host. P79 platform keeps
`RELEASE` §3.41 / `ROADMAP` §1.51, P79 V05-07 is restored at `RELEASE` §3.42
/ `ROADMAP` §1.52 (and `CHANGELOG` `[0.5.0]`), and `docs/benchmarks.md` §34
stays unchanged.

- Tooling: `scripts/v05-platform-evidence.sh` wraps
  `scripts/v05-platform-evidence.py`. `preflight [--json PATH]` inspects the
  host (Windows + elevated + `wintun.dll`, arm64 adb device) and reports
  READY/BLOCKED/NOT RUN while keeping repository status
  W7=BLOCKED / A9=NOT RUN / A10=BLOCKED. `validate --file BUNDLE.json`
  validates a target-machine evidence bundle against
  `docs/acceptance/v05-platform-evidence-schema.md`; PASS requires machine,
  artifact version `0.5.0` + 64-hex SHA-256, command, ISO timestamp and raw
  log tokens for W7 (e2e-windows PASS/adapter/packets/mtu/Wintun), A10
  (start/tunnel/traffic PASS, forwarded=true, rebuild fd, stopped
  running=false, arm64) or A9 (taskset/Perfetto/Doze/p50/p99, arm64).
  Synthetic PASS bundles are rejected unless `--allow-synthetic` is explicit.
- Record: `docs/acceptance/p80-v05-08-platform-evidence.md` and
  `docs/acceptance/v05-platform-evidence-schema.md`, pinned by
  `TestP80V0508PlatformEvidenceContract`.
- Boundaries: no runtime, CLI, metrics, schema, version (`0.5.0`,
  `versionCode=8`) or target status change; W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED` until raw target-machine logs pass
  validation and are reconciled with the coverage ledger. Linux stays GA;
  Windows/Wintun and Android VpnService stay preview.

### 3.44 P80 Windows/Android platform acceptance and contract refresh (2026-12-19)

P80 starts from `origin/main` `0b579d3` (P79 platform squash merged; P79
V05-07 merged in `776100f`). The P79 platform squash clobbered the P79 V05-07
documentation/index entries, so restoration commit `15a5bb3` restores the
P79 V05-07 record at `RELEASE` §3.42 / `ROADMAP` §1.52, the
`[0.5.0] - 2026-12-19` CHANGELOG heading, known-issues, design §5 progress
note and acceptance/contract indexes while P79 platform keeps §3.41 / §1.51 /
`docs/benchmarks.md` §34.

- Windows (`scripts/acceptance-windows.sh`, clean `commit=15a5bb3f05fa`):
  `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`), 25
  `windows/amd64` test binaries, 15.791 s single-run wall clock, zip
  4,776,464 B / 127 entries /
  `b955b34bd798511e8bbb4a819ac1b308476d6390967b2d7c83aaad3201bd836c`,
  `tun-cake.exe` 7,046,656 B, `tunbench.exe` 2,497,024 B, daemon embeds
  `0.5.0`.
- Android (`scripts/acceptance-android.sh --emulator`, clean `dirty=false`
  after clearing `android/app/build`, `0.5.0` / `versionCode=8`):
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS, A9 `NOT RUN`, A10
  `BLOCKED`), AAR 7 entries / 4,435,613 B final on disk / 4,435,746 B in the
  script report, APK 8,693,077 B /
  `02c79a58ddc3fe0b87c06ac8a88db4f3f0640898606d7836cda3c5e08808a322`,
  `traffic_packets=3969` / `reconnect_traffic_packets=1998`, fd 110→117→119
  and 78.137 s single-run wall clock.
- Docs: refreshed `docs/acceptance-windows.md` / `docs/acceptance-android.md`,
  added `docs/acceptance/p80-par-platform.md` and `docs/benchmarks.md` §35
  (acceptance baseline observations, not throughput benchmarks), and closed
  V05 design platform-matrix gaps in `docs/design/v05-m0.md` §5/§6 for
  delivered V05-07 (0.5.0 release notes/migration/checklist, tracekit v0.5.0
  library-only snapshot, Linux GA vs Windows/Android preview) and the open
  V05-08 track.
- Record: `docs/acceptance/p80-par-platform.md`, pinned by
  `TestP80ParPlatformContract`; generated acceptance records only keep stable
  status/version vocabulary, and W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`. Version stays `0.5.0` / `versionCode=8`; no
  runtime, CLI default, metric or schema changes.

- P81 renumbering (2026-12-19): the upstream merge left duplicate P79/P80
  headings; P81 restores the canonical order: P79 platform §3.41 / §1.51,
  P79 V05-07 §3.42 / §1.52, P80 V05-08 tooling §3.43 / §1.53, and moves this
  P80 platform record from the duplicated §3.43 / §1.53 to §3.44 / §1.54.
  `docs/benchmarks.md` §35 and the P80 measurements are unchanged.

### 3.45 P81 V05-08 target-machine evidence capture integration (2026-12-19)

P81 cleans up the duplicate P79/P80 documentation sections left by the merge
of `392fa90` and `131ce62` (restoring the canonical numbering: P79 platform
§3.41/§1.51, P79 V05-07 §3.42/§1.52, P80 V05-08 tooling §3.43/§1.53, P80
platform §3.44/§1.54), restores the P80 V05-08 records clobbered by the P80
platform squash merge, and wires the P80 evidence validator into the
target-machine runners so they can emit bundles directly.

- `scripts/v05-platform-evidence.py` adds the `emit` subcommand: builds a
  `tun-cake.v05-platform-evidence/v1` JSON bundle from machine/artifact/command/
  raw-log inputs, then the existing `validate` checks it. `validate` still
  refuses synthetic PASS and missing raw-log tokens.
- `scripts/e2e-windows.ps1` adds `-EvidenceJson PATH`: on PASS it writes the W7
  bundle with Windows OS/arch, `tun-cake.exe` SHA-256/version, command,
  timestamp and raw log tokens (`e2e-windows: PASS`, `adapter=`, `packets=`,
  `mtu=`, `wintun.dll`, `tun_cake_packets_total`).
- `scripts/e2e-android.sh` adds `--evidence-json PATH`: on PASS it writes the
  A10 bundle with model/Android version/arm64 ABI, APK SHA-256 and the
  start/tunnel/traffic/forwarded=true/rebuilt/stopped raw logs. Incomplete
  runs may write a bundle that `validate` correctly rejects until all required
  tokens are present.
- Record: `docs/acceptance/p81-v05-08-evidence-capture.md`, pinned by
  `TestP81V0508EvidenceCaptureContract`.
- Boundaries: no runtime, CLI, metrics, schema, version (`0.5.0`,
  `versionCode=8`) or platform-status change; W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`, Linux stays GA and Windows/Android remain
  preview. Target-machine raw logs are still required before any status
  upgrade; this Linux host ran no target-machine acceptance.

### 3.46 P81 Windows/Android platform acceptance and contract refresh (2026-12-19)

P81 starts from `origin/main` `131ce62` (P80 platform squash merged on top of
V05-08 `392fa90`) and reconciles the squash-merge documentation conflict in
commit `069d913`: restores the V05-08 records/indexes clobbered by the P80
platform squash and reconciles the duplicate numbering to the canonical order: P79
platform §3.41 / `ROADMAP` §1.51, P79 V05-07 §3.42 / §1.52, P80 V05-08
§3.43 / §1.53, P80 platform §3.44 / §1.54, P81 V05-08 §3.45 / §1.55 and
this P81 platform record §3.46 / §1.56 (the P82 restoration keeps this order).

- Windows (`scripts/acceptance-windows.sh`, clean `commit=069d91383288`):
  `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`), 25
  `windows/amd64` test binaries, 16.236 s single-run wall clock, zip
  4,796,409 B / 130 entries /
  `44b104681459d0961cea3f4f14bb0eeeca680faa478b85a0c558514bb94c24a7`,
  `tun-cake.exe` 7,046,656 B, `tunbench.exe` 2,497,024 B, daemon embeds
  `0.5.0`.
- Android (`scripts/acceptance-android.sh --emulator`, clean `dirty=false`
  after clearing `android/app/build`, `0.5.0` / `versionCode=8`):
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS, A9 `NOT RUN`, A10
  `BLOCKED`), AAR 7 entries / 4,435,653 B final on disk / 4,435,587 B in the
  script report, APK 8,693,085 B /
  `0f76e9a9b4a0a7521274936d2a454d2812f476822b1557a8f002a7bc15ee8cc3`,
  `traffic_packets=1998` / `reconnect_traffic_packets=1998`, fd 112→111→119
  and 98.818 s single-run wall clock.
- Docs: refreshed `docs/acceptance-windows.md` / `docs/acceptance-android.md`,
  added `docs/acceptance/p81-par-platform.md` and `docs/benchmarks.md` §36
  (acceptance baseline observations, not throughput benchmarks), and closed
  V05 design platform-matrix gaps in `docs/design/v05-m0.md` §5/§6 for the
  V05-08 evidence preflight/validator (READY/BLOCKED/NOT RUN only, never
  PASS; synthetic PASS rejected by default; tooling stays outside AAR/CLI)
  and the host-only §33/§34/§35/§36 boundary.
- Record: `docs/acceptance/p81-par-platform.md`, pinned by
  `TestP81ParPlatformContract`; W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`. Version stays `0.5.0` / `versionCode=8`; no
  runtime, CLI default, metric or schema changes.


### 3.47 P82 V05-08 evidence bundle aggregation and closure report (2026-12-19)

P82 restores the canonical P79/P80/P81 records clobbered by the P81 platform
squash merge (`5970d31`) and adds the next V05-08 evidence increment: a
`report` subcommand that validates multiple target-machine bundles and
aggregates a closure report without upgrading repository platform status.
Canonical numbering: P79 platform §3.41 / `ROADMAP` §1.51, P79 V05-07 §3.42 /
§1.52, P80 V05-08 §3.43 / §1.53, P80 platform §3.44 / §1.54, P81 V05-08
§3.45 / §1.55, P81 platform §3.46 / §1.56 and this P82 record §3.47 / §1.57.

- Tooling: `scripts/v05-platform-evidence.py report` validates
  `--bundle FILE` inputs (repeatable, plus optional `--directory DIR` of
  `*.json`) with the same `validate_bundle` rules as `validate`, then emits
  `tun-cake.v05-platform-evidence-report/v1` JSON (`--json PATH`) and/or
  Markdown (`--markdown PATH`). The report keeps `platform_status` fixed at
  W7=BLOCKED / A9=NOT RUN / A10=BLOCKED and `upgrades_status=false`;
  `evidence_status` marks an ID PASS only when its supplied non-synthetic PASS
  bundle validates, and `closure_ready` is true only when all three IDs do so
  without errors. Invalid, duplicate, unknown or synthetic PASS bundles keep
  the affected ID at baseline, print `FAIL`, and exit 1; `--allow-synthetic`
  remains tests/drills only.
- Docs: restored P79 V05-07, P80 V05-08, P80 platform, P81 V05-08 and P81
  platform records/links at the canonical headings and updated
  `docs/acceptance/v05-platform-evidence-schema.md`,
  `docs/platform-closure.md` §5, `docs/design/v05-m0.md` §5/§6,
  CHANGELOG/ROADMAP/known-issues/acceptance/contract indexes. Added
  `docs/acceptance/p82-v05-08-evidence-aggregation.md`, pinned by
  `TestP82V0508EvidenceAggregationContract`.
- Boundaries: no runtime data plane, CLI, metric, config schema or version
  change (`0.5.0`, Android `versionCode=8`); no target-machine evidence was
  produced on this Linux build host. Linux stays GA; Windows/Wintun and
  Android VpnService stay preview; W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`
  until raw target-machine bundles validate and are backfilled into
  `platform-smoke-matrix.md` / `platform-coverage-ledger.md` through review.


### 3.48 P82 Windows/Android platform acceptance and contract refresh (2026-12-19)

P82 starts from `origin/main` `5970d31` (P81 platform squash merged on top of
P81 V05-08 evidence capture `bb9b4cb`) and reconciles the squash-merge
documentation conflict in commit `ebfb4a2`: restores the P81 V05-08 capture
record/indexes clobbered by the P81 platform squash (`CHANGELOG`, `RELEASE`
§3.45, `ROADMAP` §1.55, known-issues, acceptance/contract indexes and
`docs/design/v05-m0.md` §5/§6) and keeps the canonical numbering (P79 platform
`RELEASE` §3.41 / `ROADMAP` §1.51, P79 V05-07 §3.42 / §1.52, P80 V05-08
tooling §3.43 / §1.53, P80 platform §3.44 / §1.54, P81 V05-08 capture §3.45 /
§1.55, P81 platform §3.46 / §1.56, P82 V05-08 aggregation §3.47 / §1.57 and
this P82 platform record §3.48 / §1.58 as restored by P83).

- Windows (`scripts/acceptance-windows.sh`, clean `commit=ebfb4a2adcc6`):
  `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`), 25
  `windows/amd64` test binaries, 12.910 s single-run wall clock, zip
  4,815,060 B / 132 entries / 11,506,262 B /
  `d2790a707791a531b0a6e5770cfec56806bb0e899add462212dfc6916be1cd11`,
  `tun-cake.exe` 7,046,656 B, `tunbench.exe` 2,497,024 B, daemon embeds
  `0.5.0`.
- Android (`scripts/acceptance-android.sh --emulator`, clean `dirty=false`
  after clearing `android/app/build`, `0.5.0` / `versionCode=8`):
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS, A9 `NOT RUN`, A10
  `BLOCKED`), AAR 7 entries / 4,435,624 B final on disk / 4,435,638 B in the
  script report / SHA-256
  `d5ae7f4d3a7e5b38777bbe86fa48e58ae08bea068a6fb64c3d52d92424d6df8a`, APK
  8,693,085 B / SHA-256
  `12bbcd98f601e3c0045bdeff0f9924c8e52fa2cb1bdfce7a4fdbff2276be7ac5`,
  `traffic_packets=1998` / `reconnect_traffic_packets=1998`, stream-loss
  `send_errors=0`, fd 112→117→120 and 230.350 s single-run wall clock.
- Docs: refreshed `docs/acceptance-windows.md` / `docs/acceptance-android.md`,
  added `docs/acceptance/p82-par-platform.md` and `docs/benchmarks.md` §37
  (acceptance baseline observations, not throughput benchmarks), and closed
  V05 design platform-matrix gaps in `docs/design/v05-m0.md` §5/§6 for the
  restored V05-08 evidence capture wiring (`emit` + e2e
  `-EvidenceJson`/`--evidence-json`, bundles still validated before any status
  change, tooling stays outside AAR/CLI) and the host-only
  §33/§34/§35/§36/§37 boundary.
- Record: `docs/acceptance/p82-par-platform.md`, pinned by
  `TestP82ParPlatformContract`; W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`. Version stays `0.5.0` / `versionCode=8`; no
  runtime, CLI default, metric or schema changes.

### 3.49 P83 V05-08 evidence backfill review packet (2026-12-19)

P83 restores the P82 V05-08 aggregation record/canonical numbering clobbered
by the P82 platform squash merge (`e38ebc3`) and adds the next V05-08 evidence
increment: `scripts/v05-platform-evidence.py backfill` turns an existing
`tun-cake.v05-platform-evidence-report/v1` report into a manual review packet
without applying any platform status change.

- Tooling: `scripts/v05-platform-evidence.sh backfill --report REPORT.json
  [--json PATH] [--markdown PATH]` validates that the source report keeps
  `platform_status`/`baseline_status` at W7=BLOCKED / A9=NOT RUN / A10=BLOCKED
  and `upgrades_status=false` (unsafe reports exit 2), then writes
  `tun-cake.v05-platform-evidence-backfill/v1` JSON and Markdown with
  per-ID current/evidence/proposed status, bundle paths/SHA-256, a manual
  checklist, `review_required=true`, `applied=false` and
  `upgrades_status=false`. It returns 0 only when the source report is
  `closure_ready` without errors; incomplete reports still write an
  `INCOMPLETE` packet for review and exit 1.
- Docs: restored P82 V05-08 aggregation and canonical headings (P79 platform
  §3.41 / `ROADMAP` §1.51 through P82 aggregation §3.47 / §1.57), moved the
  P82 platform record to §3.48 / §1.58, appended this P83 record at §3.49 /
  §1.59, updated `docs/acceptance/v05-platform-evidence-schema.md`,
  `docs/platform-closure.md` §5, `docs/design/v05-m0.md` §5/§6,
  CHANGELOG/ROADMAP/known-issues/acceptance/contract indexes, and added
  `docs/acceptance/p83-v05-08-evidence-backfill.md`, pinned by
  `TestP83V0508EvidenceBackfillContract`.
- Boundaries: no runtime data plane, CLI, metric, config schema or version
  change (`0.5.0`, Android `versionCode=8`); no target-machine evidence was
  produced on this Linux build host. Linux stays GA; Windows/Wintun and
  Android VpnService stay preview; W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`
  until raw target-machine bundles validate, are collected into a closure
  report and are manually reviewed/backfilled into
  `platform-smoke-matrix.md` / `platform-coverage-ledger.md`.

### 3.50 P84 Windows/Android platform acceptance and contract refresh (2026-12-19)

P84 starts directly from latest `origin/main` `4190752` (P83-next V05-08
evidence backfill review packet squash, with P82 platform `e38ebc3` and P82
evidence aggregation `62e036e` already on main) and follows an append-only
docs rule: existing `RELEASE` §3.41–§3.49, `ROADMAP` §1.51–§1.59,
`CHANGELOG` existing entry order, V05 design §5/§6 and canonical numbering
are not rewritten; P84 appends only this §3.50, `ROADMAP` §1.60,
`docs/benchmarks.md` §38 and a new `docs/design/v05-m0.md` §8.

- Windows (`scripts/acceptance-windows.sh`, clean `commit=4190752838e2`):
  `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`), 25
  `windows/amd64` test binaries, 27.09 s single-run wall clock, zip 4,839,133 B
  / 135 entries / 11,591,194 B /
  `85ab47b2da7347934475255d3bd710840c255f2a0552bcb0ed95870370877dab`,
  `tun-cake.exe` 7,046,656 B, `tunbench.exe` 2,497,024 B, daemon embeds
  `0.5.0`.
- Android (`scripts/acceptance-android.sh --emulator`, clean `dirty=false`
  after clearing `android/app/build`, `0.5.0` / `versionCode=8`):
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS, A9 `NOT RUN`, A10
  `BLOCKED`), AAR 7 entries / 4,435,664 B final on disk / 4,435,672 B in the
  script report / SHA-256
  `489275311395228f59b1855bac01248edfcec1114c0852917699015d79af5c16`, APK
  8,693,077 B / SHA-256
  `2dd59957b4b18e06885f9e4de48b94035742f68c581899d68cbe3b9293417514`,
  `traffic_packets=530` / `reconnect_traffic_packets=1998`, stream-loss
  `send_errors=0`, fd 112→117→121 and 199.14 s single-run wall clock.
- Docs: refreshed generated `docs/acceptance-windows.md` /
  `docs/acceptance-android.md`, added `docs/acceptance/p84-par-platform.md`
  and `docs/benchmarks.md` §38 (acceptance baseline observations, not
  throughput benchmarks), and appended V05 design §8 platform-matrix notes
  for the P83 `backfill` review packet boundary (`review_required=true`,
  `applied=false`, `upgrades_status=false`, fixed `platform_status`, no auto
  ledger backfill, tooling stays outside AAR/CLI) and the host-only
  §33/§34/§35/§36/§37/§38 boundary without rewriting §5/§6.
- Record: `docs/acceptance/p84-par-platform.md`, pinned by
  `TestP84ParPlatformContract`; W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`. Version stays `0.5.0` / `versionCode=8`; no
  runtime, CLI default, metric or schema changes.

## 4. Problems found during clean-room testing (and fixes)

1. **Tarball had dangling docs/script references.** `README.md` links to
   `docs/RUNBOOK.md` and `scripts/bench-tun.sh`, but the first package shipped
   only `docs/manual` and `scripts/e2e-tun.sh`. Fixed by copying the full
   `docs/` tree and both scripts into every tarball.
2. **Benchmark needed a Go toolchain even with a packaged daemon.**
   `bench-tun.sh` always rebuilt `scripts/tunbench`. Fixed by shipping
   `bin/tunbench` and adding `TUNBENCH_BIN`; `TUNCAKE_BIN` + `TUNBENCH_BIN`
   now run the benchmark on a host without Go.
3. **Version references were stale.** `quickstart.md`, `RUNBOOK.md`, `cli.md`
   and `main.go` still said `0.13.0` / `main@9f392aa`. P7 moved them to
   `1.0.0`; P10 now keeps them on the `main.go` version (1.1.0) and removes
   commit-hash pinning from user-facing docs.
4. **Benchmark output lacked memory.** P5 reported throughput/latency/drops
   only. `bench-tun.sh` now samples `/proc/<pid>/status` (`VmRSS`, `VmHWM`)
   and reports idle/peak/end RSS plus the daemon binary size.
5. **Release artifacts could be silently `+dirty`.** The manifest records
   `commit=<sha>+dirty` when built from a dirty tree; always build releases
   from a clean checkout (the clean-room run shows a clean SHA).
6. **The acceptance script grew informal scenarios.** P10 made
   `shape`/`rtt`/`ecn` the explicit `acceptance` set; W-16 added `buffer`
   (P11 limit enforcement) and documented the per-scenario env vars in
   `docs/manual/deployment.md`.
7. **The RUNBOOK drill and release checklist were manual.** W-16 scripts them
   (`runbook-drill.sh`, `release-checklist.sh`) and ships both in the tarball.
8. **Acceptance was still module-level.** P16 adds user-story acceptance
   (`user-acceptance.sh`: `call`/`fair`/`bloat`) with a generated markdown
   report, documented in `docs/acceptance/`, and ships the script in the
   tarball.
9. **The darwin cross build failed to link.** `wireguard/tun` pulls the 2021
   `golang.org/x/net/ipv6`, whose `syscall.recvmsg` linkname no longer resolves
   on current Go/macOS. The wireguard adapter and its unit tests are now built
   only for `linux || windows`, so darwin packages contain the CLI and tunbench
   and keep the explicit `ErrUnsupported` TUN path. CI cross-compiles
   `darwin/arm64`; `make dist` checks both darwin archives.

<a name="5-known-limitations-in-021"></a>
<a name="5-known-limitations-in-022"></a>

<a name="5-known-limitations-in-030"></a>

## 5. Known limitations in 0.5.0

See `CHANGELOG.md` and [benchmarks.md §13.5](benchmarks.md#135-结论与残留).
The consolidated, current list — KI-01…KI-14, including the W7/A9/A10 target
blockers and the verification gaps left by a Linux build host — is
[known-issues.md](known-issues.md); update it when a status changes.
The important ones for operators:

- Single Engine goroutine, single-direction shaping; not a full forwarding
  gateway.
- From P11, `-limit` and the rate×interval byte budget are enforced: when the
  queue exceeds either bound the engine drops from the longest queue
  (`buffer_drops`). Size `-limit`/`-interval` for the intended backlog; an
  undersized budget now drops instead of growing RSS.
- The DRR selector caps the per-packet deficit scan (resident flows + 1) so a
  noisy host with many bulk flows cannot pin a core. In that extreme case
  service remains round-robin but per-host fairness is approximate.
- tracekit NDJSON segments rotate at 8 MiB but are not deleted automatically.
  Keep `-trace-dir ""` for soak/benchmarks, or add external retention before
  enabling tracing on a high-pps production link.
- macOS packages are build/start verification only: `tun-cake -version` works,
  but `tunio.Open` returns `ErrUnsupported` until a utun backend lands.
- W-15 has been merged since 1.1.0: the steady-state packet path is
  allocation-free and the §13 numbers supersede the pre-W-15 §12 memory
  figures. The unshaped userspace ceiling and RSS still depend on CPU, packet
  size and direction.
