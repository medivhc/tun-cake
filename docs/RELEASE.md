# Release and verification

> Current release: **1.0.0** (`main` `d5e1c7d`, P7 packaging).
> Feature list and known limitations: [../CHANGELOG.md](../CHANGELOG.md).

This page documents how tun-cake is versioned and packaged, and records the
clean-room verification performed for 1.0.0.

## 1. Versioning

- Releases follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
  The first production-oriented release is **1.0.0**.
- The version lives in `cmd/tun-cake/main.go` (`var version`) and can be
  overridden at build time:

  ```bash
  go build -trimpath -ldflags "-X main.version=1.0.1" ./cmd/tun-cake
  ```

- `tun-cake -version` and the control-plane `status` report the injected value.
- Every user-visible change is recorded in `CHANGELOG.md` under
  `Added` / `Changed` / `Fixed` / `Known limitations`.

## 2. Release artifacts

`scripts/release.sh` builds static, reproducible tarballs:

```bash
scripts/release.sh                          # linux/amd64 + linux/arm64
VERSION=1.0.1 scripts/release.sh            # explicit version
TARGETS="linux/amd64" scripts/release.sh    # one target
OUT=/tmp/release scripts/release.sh         # alternate output directory
```

Output in `dist/` (not committed):

```text
tun-cake-<version>-linux-amd64.tar.gz
tun-cake-<version>-linux-arm64.tar.gz
SHA256SUMS
release-manifest.txt
```

Each tarball contains:

```text
bin/tun-cake             static daemon (-trimpath, CGO_ENABLED=0, stripped)
bin/tunbench             one-way latency generator used by bench-tun.sh
README.md, CHANGELOG.md
docs/                    full docs tree (manual, RUNBOOK, benchmarks, DESIGN)
configs/                 example JSON config
scripts/e2e-tun.sh       real-TUN smoke test
scripts/bench-tun.sh     real-TUN throughput/latency/drop/RSS benchmark
```

Verification:

```bash
cd dist
sha256sum -c SHA256SUMS
cat release-manifest.txt
```

`release-manifest.txt` records the version, source commit, Go version, build
time, host and the size/SHA-256 of every tarball, so an artifact can be traced
back to an exact commit without keeping the tarballs in git.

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
   and `main.go` still said `0.13.0` / `main@9f392aa`. Updated to `1.0.0` /
   `main@d5e1c7d` and made the version injectable.
4. **Benchmark output lacked memory.** P5 reported throughput/latency/drops
   only. `bench-tun.sh` now samples `/proc/<pid>/status` (`VmRSS`, `VmHWM`)
   and reports idle/peak/end RSS plus the daemon binary size.
5. **Release artifacts could be silently `+dirty`.** The manifest records
   `commit=<sha>+dirty` when built from a dirty tree; always build releases
   from a clean checkout (the clean-room run shows a clean SHA).

## 5. Known limitations in 1.0.0

See `CHANGELOG.md` and [benchmarks.md §12.5](benchmarks.md#125-结论与限制).
The important ones for operators:

- Single Engine goroutine, single-direction shaping; not a full forwarding
  gateway.
- `-limit` is accounted but not enforced, so sustained overload grows backlog
  and p99. Size memory for the backlog budget.
- W-15 (0-alloc data plane and tuned benchmarks) is implemented on
  `w15-bench-tuning` but **not merged** into the 1.0.0 baseline; the RSS
  numbers in §12.4 reflect the pre-W-15 per-packet allocations.
