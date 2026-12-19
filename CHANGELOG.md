# Changelog

All notable changes to tun-cake are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **P84 Windows/Android platform acceptance and contract refresh (2026-12-19)**:
  started directly from latest `origin/main` `4190752` (after the P83-next
  V05-08 evidence backfill review packet squash, with P82 platform `e38ebc3`
  and P82 evidence aggregation `62e036e` already on main) and followed an
  append-only docs rule: existing `RELEASE` §3.41–§3.49, `ROADMAP`
  §1.51–§1.59, `CHANGELOG` entry order, V05 design §5/§6 and all canonical
  headings were left untouched; P84 appends `RELEASE` §3.50, `ROADMAP`
  §1.60, `docs/benchmarks.md` §38 and a new `docs/design/v05-m0.md` §8.
  Acceptance ran on clean `commit=4190752838e2` (`branch=p84-par-platform`,
  Android `dirty=false`) at `0.5.0` / Android `versionCode=8`: Windows is
  `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 25
  `windows/amd64` test binaries, 27.09 s single-run wall clock, zip
  4,839,133 B / 135 entries / 11,591,194 B /
  `85ab47b2da7347934475255d3bd710840c255f2a0552bcb0ed95870370877dab`,
  `tun-cake.exe` 7,046,656 B, `tunbench.exe` 2,497,024 B); Android is
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS with
  `traffic_packets=530` / `reconnect_traffic_packets=1998`, stream-loss
  `send_errors=0`, fd 112→117→121, 199.14 s single-run wall clock after
  clearing `android/app/build`, AAR 7 entries / 4,435,664 B final on disk /
  4,435,672 B in the script report / SHA-256
  `489275311395228f59b1855bac01248edfcec1114c0852917699015d79af5c16`, APK
  8,693,077 B / SHA-256
  `2dd59957b4b18e06885f9e4de48b94035742f68c581899d68cbe3b9293417514`,
  `versionCode=8`, A10 `BLOCKED`, A9 `NOT RUN`). Refreshed generated
  `docs/acceptance-windows.md` / `docs/acceptance-android.md`, added
  `docs/acceptance/p84-par-platform.md` and `docs/benchmarks.md` §38, and
  appended V05 design §8 platform-matrix notes for the P83 `backfill` review
  packet boundary (`review_required=true`, `applied=false`,
  `upgrades_status=false`, fixed `platform_status`, no auto ledger backfill,
  tooling stays outside AAR/CLI) and the host-only §33–§38 boundary;
  `TestP84ParPlatformContract` pins the record, §38, §8 refresh, appended
  indexes and stable status/version invariants. W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`; wall-clock timings are single-run acceptance
  observations, not throughput benchmarks; version stays `0.5.0`,
  `versionCode=8`, with no runtime/CLI/schema changes.

- **P83 V05-08 evidence backfill review packet (2026-12-19)**:
  on `origin/main` `e38ebc3` (P82 platform squash merged on top of P82 V05-08
  aggregation `62e036e`), first restored the P82 V05-08 aggregation record,
  canonical numbering and indexes clobbered by the P82 platform squash
  (P79 platform `RELEASE` §3.41 / `ROADMAP` §1.51, P79 V05-07 §3.42 / §1.52,
  P80 V05-08 §3.43 / §1.53, P80 platform §3.44 / §1.54, P81 V05-08 §3.45 /
  §1.55, P81 platform §3.46 / §1.56, P82 V05-08 aggregation §3.47 / §1.57,
  P82 platform moved to §3.48 / §1.58, P83 §3.49 / §1.59), and added the next
  V05-08 evidence increment: `scripts/v05-platform-evidence.py backfill`
  (`scripts/v05-platform-evidence.sh backfill`) turns an existing
  `tun-cake.v05-platform-evidence-report/v1` report into a manual review
  packet `tun-cake.v05-platform-evidence-backfill/v1` JSON
  (`--json PATH`) and Markdown (`--markdown PATH`). The packet lists per-ID
  current/evidence/proposed status, bundle paths and SHA-256, a manual
  checklist, `review_required=true`, `applied=false` and
  `upgrades_status=false`; `platform_status` stays W7=BLOCKED / A9=NOT RUN /
  A10=BLOCKED. It refuses unsafe reports (`upgrades_status != false` or
  non-baseline `platform_status`/`baseline_status`, exit 2) and returns 0 only
  when the source report is `closure_ready` without errors; incomplete
  reports still emit an `INCOMPLETE` packet and exit 1. Updated
  `docs/acceptance/v05-platform-evidence-schema.md`,
  `docs/platform-closure.md` §5, `docs/design/v05-m0.md` §5/§6,
  CHANGELOG/RELEASE/ROADMAP/known-issues/acceptance/contract indexes, and
  added `docs/acceptance/p83-v05-08-evidence-backfill.md`, pinned by
  `TestP83V0508EvidenceBackfillContract`. No runtime, CLI, metric, config
  schema or version change: `0.5.0`, Android `versionCode=8`, Linux GA,
  Windows/Android preview, W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`; no
  target-machine evidence was produced on this Linux build host.

- **P82 V05-08 evidence bundle aggregation and closure report (2026-12-19)**:
  on `origin/main` `5970d31`, restored the P81 V05-08 and P79/P80 records and
  canonical numbering clobbered by the P81 platform squash merge (P79 platform
  `RELEASE` §3.41 / `ROADMAP` §1.51, P79 V05-07 §3.42 / §1.52, P80 V05-08
  §3.43 / §1.53, P80 platform §3.44 / §1.54, P81 V05-08 §3.45 / §1.55, P81
  platform §3.46 / §1.56, P82 §3.47 / §1.57), and added the next V05-08
  evidence increment: `scripts/v05-platform-evidence.py report`
  (`scripts/v05-platform-evidence.sh report`) validates `--bundle FILE`
  (repeatable) and `--directory DIR` `*.json` bundles with the existing
  `validate_bundle` rules, writes `tun-cake.v05-platform-evidence-report/v1`
  JSON (`--json PATH`) and Markdown (`--markdown PATH`), derives
  `evidence_status`/`closure_ready` (true only for three valid non-synthetic
  PASS bundles), and keeps `platform_status` fixed at W7=BLOCKED / A9=NOT RUN
  / A10=BLOCKED with `upgrades_status=false`; invalid, duplicate, unknown or
  synthetic PASS bundles keep the affected ID at baseline, print `FAIL` and
  exit 1 while `--allow-synthetic` remains tests/drills only. Updated
  `docs/acceptance/v05-platform-evidence-schema.md`,
  `docs/platform-closure.md` §5, `docs/design/v05-m0.md` §5/§6,
  CHANGELOG/RELEASE/ROADMAP/known-issues/acceptance/contract indexes, and
  added `docs/acceptance/p82-v05-08-evidence-aggregation.md`, pinned by
  `TestP82V0508EvidenceAggregationContract`. No runtime, CLI, metric, config
  schema or version change: `0.5.0`, Android `versionCode=8`, Linux GA,
  Windows/Android preview, W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`; no
  target-machine evidence was produced on this Linux build host.

- **P82 Windows/Android platform acceptance and contract refresh (2026-12-19)**:
  on `origin/main` `5970d31` (P81 platform squash merged; P81 V05-08 evidence
  capture merged in `bb9b4cb`), first reconciled the squash-merge documentation
  conflict in commit `ebfb4a2`: restored the P81 V05-08 capture record/indexes
  clobbered by the P81 platform squash (`CHANGELOG`, `RELEASE` §3.45,
  `ROADMAP` §1.55, known-issues, acceptance/contract indexes and
  `docs/design/v05-m0.md` §5/§6) and unified the canonical numbering to P79
  platform `RELEASE` §3.41 / `ROADMAP` §1.51, P79 V05-07 §3.42 / §1.52, P80
  V05-08 tooling §3.43 / §1.53, P80 platform §3.44 / §1.54, P81 V05-08
  capture §3.45 / §1.55 and P81 platform §3.46 / §1.56 (P83 restores P82
  aggregation §3.47 / §1.57 and moves this platform record to §3.48 / §1.58).
  Then re-ran Windows build-host/package smoke and the Android x86_64 emulator
  critical path on the clean reconciled tree (`commit=ebfb4a2adcc6`,
  `dirty=false`) at `0.5.0` / Android `versionCode=8`. Windows is
  `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 25
  `windows/amd64` test binaries, 12.910 s single-run wall clock, zip
  4,815,060 B / 132 entries / 11,506,262 B /
  `d2790a707791a531b0a6e5770cfec56806bb0e899add462212dfc6916be1cd11`,
  `tun-cake.exe` 7,046,656 B, `tunbench.exe` 2,497,024 B); Android is
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS with
  `traffic_packets=1998` / `reconnect_traffic_packets=1998`, stream-loss
  `send_errors=0`, fd 112→117→120, 230.350 s single-run wall clock after
  clearing `android/app/build`, AAR 7 entries / 4,435,624 B final on disk /
  4,435,638 B in the script report / SHA-256
  `d5ae7f4d3a7e5b38777bbe86fa48e58ae08bea068a6fb64c3d52d92424d6df8a`, APK
  8,693,085 B / SHA-256
  `12bbcd98f601e3c0045bdeff0f9924c8e52fa2cb1bdfce7a4fdbff2276be7ac5`,
  `versionCode=8`, A10 `BLOCKED`, A9 `NOT RUN`). Refreshed
  `docs/acceptance-windows.md` / `docs/acceptance-android.md`, added
  `docs/acceptance/p82-par-platform.md` and `docs/benchmarks.md` §37, and
  closed V05 design platform-matrix gaps in `docs/design/v05-m0.md` §5/§6 for
  the restored V05-08 evidence capture wiring (`emit` + e2e
  `-EvidenceJson`/`--evidence-json`, bundles still validated before any status
  change, tooling stays outside AAR/CLI) and the host-only
  §33/§34/§35/§36/§37 boundary; `TestP82ParPlatformContract` pins the record,
  §37, matrix refresh and stable status/version invariants. W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`; wall-clock timings are single-run acceptance
  observations, not throughput benchmarks; version stays `0.5.0`,
  `versionCode=8`.

- **P81 Windows/Android platform acceptance and contract refresh (2026-12-19)**:
  on `origin/main` `131ce62` (P80 platform squash merged; V05-08 merged in
  `392fa90`), first reconciled the squash-merge documentation conflict in
  commit `069d913`: restored the V05-08 records/indexes clobbered by the P80
  platform squash (`CHANGELOG`, `RELEASE` §3.43, `ROADMAP` §1.53,
  known-issues, acceptance/contract indexes and `docs/design/v05-m0.md`
  §5/§6) and unified the duplicate numbering to the canonical order later
  kept by P82: P79 platform `RELEASE` §3.41 / `ROADMAP` §1.51, P79 V05-07
  §3.42 / §1.52, P80 V05-08 §3.43 / §1.53, P80 platform §3.44 / §1.54, P81
  V05-08 §3.45 / §1.55 and this P81 platform record §3.46 / §1.56 (the P81
  platform squash `5970d31` clobbered and renumbered these records; P82
  restored the canonical order). Then re-ran Windows build-host/package smoke
  and the Android x86_64 emulator critical path on the clean reconciled tree
  (`commit=069d91383288`, `dirty=false`) at `0.5.0` / Android `versionCode=8`.
  Windows is `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`,
  25 `windows/amd64` test binaries, 16.236 s single-run wall clock, zip
  4,796,409 B / 130 entries /
  `44b104681459d0961cea3f4f14bb0eeeca680faa478b85a0c558514bb94c24a7`,
  `tun-cake.exe` 7,046,656 B, `tunbench.exe` 2,497,024 B); Android is
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS with
  `traffic_packets=1998` / `reconnect_traffic_packets=1998` and fd
  112→111→119, 98.818 s single-run wall clock after clearing
  `android/app/build`, AAR 7 entries / 4,435,653 B final on disk /
  4,435,587 B in the script report, APK 8,693,085 B /
  `0f76e9a9b4a0a7521274936d2a454d2812f476822b1557a8f002a7bc15ee8cc3`,
  `versionCode=8`, A10 `BLOCKED`, A9 `NOT RUN`). Refreshed
  `docs/acceptance-windows.md` / `docs/acceptance-android.md`, added
  `docs/acceptance/p81-par-platform.md` and `docs/benchmarks.md` §36, and
  closed V05 design platform-matrix gaps in `docs/design/v05-m0.md` §5/§6 for
  the V05-08 evidence preflight/validator (READY/BLOCKED/NOT RUN only, never
  PASS; synthetic PASS rejected by default; tooling stays outside AAR/CLI)
  and the host-only §33/§34/§35/§36 boundary;
  `TestP81ParPlatformContract` pins the record, §36, matrix refresh and
  stable status/version invariants. W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`; wall-clock timings are single-run acceptance
  observations, not throughput benchmarks; version stays `0.5.0`,
  `versionCode=8`.

- **P81 V05-08 target-machine evidence capture integration (2026-12-19)**:
  on `origin/main` `131ce62`, cleaned up duplicated P79/P80 sections left by
  the merge of `392fa90` and `131ce62` and restoring canonical numbering
  (P79 platform `RELEASE` §3.41 / `ROADMAP` §1.51, P79 V05-07 §3.42 / §1.52,
  P80 V05-08 tooling §3.43 / §1.53, P80 platform moves from the duplicated
  §3.43 / §1.53 to §3.44 / §1.54; `docs/benchmarks.md` §35 unchanged),
  restored the P80 V05-08 records clobbered by the P80 platform
  squash merge, and wired evidence capture into the target-machine runners:
  `scripts/v05-platform-evidence.py emit` builds a
  `tun-cake.v05-platform-evidence/v1` bundle; `scripts/e2e-windows.ps1
  -EvidenceJson PATH` emits the W7 bundle with exe SHA-256/version and
  adapter/packets/mtu/wintun/tun_cake_packets_total raw tokens;
  `scripts/e2e-android.sh --evidence-json PATH` emits the A10 bundle with
  model/Android/arm64 ABI, APK SHA-256 and start/tunnel/traffic/forwarded/
  rebuild/stop raw logs. Added
  `docs/acceptance/p81-v05-08-evidence-capture.md`, pinned by
  `TestP81V0508EvidenceCaptureContract`. No runtime/CLI/schema/version change:
  `0.5.0`, `versionCode=8`, Linux GA, Windows/Android preview, W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`.

- **P80 Windows/Android platform acceptance and contract refresh (2026-12-19)**:
  on `origin/main` `0b579d3` (P79 platform squash merged; P79 V05-07 merged in
  `776100f`), first restored the P79 V05-07 documentation/index entries
  clobbered by the P79 platform squash in commit `15a5bb3` (P79 platform keeps
  `RELEASE` §3.41 / `ROADMAP` §1.51 / `docs/benchmarks.md` §34 while P79
  V05-07 is renumbered to §3.42 / §1.52 and the `[0.5.0] - 2026-12-19`
  CHANGELOG heading returns), then re-ran Windows build-host/package smoke and
  the Android x86_64 emulator critical path on the clean restored tree at
  `0.5.0` / Android `versionCode=8`. Windows is `PASS_WITH_BLOCKED` (W0–W6/W8
  PASS, W7 `BLOCKED`, Wine `SKIP`, 25 `windows/amd64` test binaries, 15.791 s
  single-run wall clock, zip 4,776,464 B / 127 entries /
  `b955b34bd798511e8bbb4a819ac1b308476d6390967b2d7c83aaad3201bd836c`,
  `tun-cake.exe` 7,046,656 B, `tunbench.exe` 2,497,024 B); Android is
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS with
  `traffic_packets=3969` / `reconnect_traffic_packets=1998` and fd
  110→117→119, 78.137 s single-run wall clock after clearing
  `android/app/build` on a `dirty=false` tree, AAR 7 entries / 4,435,613 B
  final on disk / 4,435,746 B in the script report, APK 8,693,077 B /
  `02c79a58ddc3fe0b87c06ac8a88db4f3f0640898606d7836cda3c5e08808a322`,
  `versionCode=8`, A10 `BLOCKED`, A9 `NOT RUN`). Refreshed
  `docs/acceptance-windows.md` / `docs/acceptance-android.md`, added
  `docs/acceptance/p80-par-platform.md` and `docs/benchmarks.md` §35, and
  closed V05 design platform-matrix gaps in `docs/design/v05-m0.md` §5/§6 for
  delivered V05-07 (0.5.0 release notes/migration/release checklist, tracekit
  v0.5.0 library-only snapshot, Linux GA vs Windows/Android preview) and the
  open V05-08 track; `TestP80ParPlatformContract` pins the record, §35, matrix
  refresh and stable status/version invariants. W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`; wall-clock timings are single-run acceptance
  observations, not throughput benchmarks, and version stays `0.5.0`.

- **P79 Windows/Android platform acceptance and contract refresh (2026-12-19)**:
  on `origin/main` `2f58f0c` (P78 V05-06 performance/capacity guard merged),
  restored the P78 platform documentation/index entries clobbered by the
  P78 V05-06 squash merge in commit `2d6ae38` (P78 platform returns to
  `RELEASE` §3.39 / `ROADMAP` §1.49 / `docs/benchmarks.md` §32 while P78
  V05-06 moves to §3.40 / §1.50 / §33), then re-ran the Windows
  build-host/package smoke and Android x86_64 emulator critical path on a
  clean working tree. Windows is `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7
  `BLOCKED`, Wine `SKIP`, 25 `windows/amd64` test binaries, 19.380 s
  single-run wall clock, zip 4,744,420 B / 123 entries /
  `99bcacd40b847ceab85051a522c55302cbf246ef1e0a95d6bdd96d9fe66a9535`,
  `tun-cake.exe` 7,035,904 B, `tunbench.exe` 2,497,024 B); Android is
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS with
  `traffic_packets=1998` / `reconnect_traffic_packets=1998` and fd
  112→115→121, 108.323 s single-run wall clock after clearing
  `android/app/build`, AAR 7 entries / 4,394,374 B final on disk / 4,394,413 B
  in the script report, APK 8,624,161 B /
  `3433989ccad583629de4222b4d85351fec7c53a8ee6c4b5c8b683e9d3767c85a`,
  `versionCode=7`, A10 `BLOCKED`, A9 `NOT RUN`). Refreshed
  `docs/acceptance-windows.md` / `docs/acceptance-android.md`, added
  `docs/acceptance/p79-par-platform.md` and `docs/benchmarks.md` §34, and
  closed V05 design platform-matrix gaps in `docs/design/v05-m0.md` §6 for
  delivered V05-06 (zero-alloc `KitObserver`/engine snapshot, `-trace-capacity`
  / `-trace-flush`, 32768≈11.25 MiB / 65536≈22.5 MiB / cap `1<<20`≈360 MiB,
  `-trace-dir ""` memory-only, §33 host-only benchmark boundary, AAR compiles
  engine/trace but excludes CLI flags/export/runtime/golden) and the open
  V05-08 platform track (W7/A9/A10); `TestP79ParPlatformContract` pins the
  record, §34, matrix refresh and stable status/reset invariants.
  W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`; wall-clock timings are
  single-run acceptance observations, not throughput benchmarks, and version
  stays `0.4.0`.

## [0.5.0] - 2026-12-19

### Added

- **P80 V05-08 Windows/Android platform closure evidence tooling (2026-12-19)**:
  on `origin/main` `0b579d3`, restored the P79 V05-07 `CHANGELOG` `[0.5.0]`
  section / `RELEASE` §3.42 / `ROADMAP` §1.52 / known-issues / acceptance
  and design entries clobbered by the P79 platform squash merge (P79 platform
  keeps `RELEASE` §3.41 / `ROADMAP` §1.51 while `docs/benchmarks.md` §34
  stays unchanged), then added the V05-08 target-machine evidence pipeline:
  `scripts/v05-platform-evidence.sh` (`scripts/v05-platform-evidence.py`)
  with `preflight` (host/device readiness -> READY/BLOCKED/NOT RUN, never
  PASS) and `validate` (JSON evidence bundle schema checks: machine, artifact
  `0.5.0` + SHA-256, command, timestamp and raw-log tokens for W7 Windows
  Wintun, A10 Android arm64 device and A9 performance/Doze; synthetic PASS
  bundles are rejected by default). Added
  `docs/acceptance/v05-platform-evidence-schema.md` and
  `docs/acceptance/p80-v05-08-platform-evidence.md`, pinned by
  `TestP80V0508PlatformEvidenceContract`. No runtime, CLI, schema or version
  change; W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`, and Linux stays GA
  while Windows/Android remain preview.

- **P79 Windows/Android platform acceptance and contract refresh (2026-12-19)**:
  on `origin/main` `2f58f0c` (P78 V05-06 performance/capacity guard merged),
  restored the P78 platform documentation/index entries clobbered by the
  P78 V05-06 squash merge in commit `2d6ae38` (P78 platform returns to
  `RELEASE` §3.39 / `ROADMAP` §1.49 / `docs/benchmarks.md` §32 while P78
  V05-06 moves to §3.40 / §1.50 / §33), then re-ran the Windows
  build-host/package smoke and Android x86_64 emulator critical path on a
  clean working tree. Windows is `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7
  `BLOCKED`, Wine `SKIP`, 25 `windows/amd64` test binaries, 19.380 s
  single-run wall clock, zip 4,744,420 B / 123 entries /
  `99bcacd40b847ceab85051a522c55302cbf246ef1e0a95d6bdd96d9fe66a9535`,
  `tun-cake.exe` 7,035,904 B, `tunbench.exe` 2,497,024 B); Android is
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS with
  `traffic_packets=1998` / `reconnect_traffic_packets=1998` and fd
  112→115→121, 108.323 s single-run wall clock after clearing
  `android/app/build`, AAR 7 entries / 4,394,374 B final on disk / 4,394,413 B
  in the script report, APK 8,624,161 B /
  `3433989ccad583629de4222b4d85351fec7c53a8ee6c4b5c8b683e9d3767c85a`,
  `versionCode=7` recorded on the pre-P79-V05-07 tree, A10 `BLOCKED`,
  A9 `NOT RUN`). Refreshed `docs/acceptance-windows.md` /
  `docs/acceptance-android.md`, added `docs/acceptance/p79-par-platform.md`
  and `docs/benchmarks.md` §34, and closed V05 design platform-matrix gaps
  in `docs/design/v05-m0.md` §6 for delivered V05-06 and the open V05-08
  platform track; `TestP79ParPlatformContract` pins the record, §34, matrix
  refresh and stable status/reset invariants. W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`; wall-clock timings are single-run acceptance
  observations, not throughput benchmarks. P80 restored this entry's
  numbering to `RELEASE` §3.41 / `ROADMAP` §1.51 and P79 V05-07 to
  §3.42 / §1.52 after the P79 V05-07 squash merge clobbered the 0.5.0
  records.

- (no unreleased changes; 0.5.0 was cut on 2026-12-19)

- **P79 V05-07 docs, migration, release and tracekit v0.5.0 re-pin (2026-12-19)**:
  on `origin/main` `2f58f0c` (V05-01…V05-06 merged) synchronized the v0.5 trace
  story across `README.md`, `docs/manual/observability.md`,
  `docs/manual/troubleshooting.md`, `docs/manual/cli.md`,
  `docs/manual/README.md`, `docs/PLATFORMS.md` and
  `docs/platform-install-smoke.md`: `-trace-capacity`/`-trace-flush`,
  `status.trace` / `tun_cake_trace_*`, `trace export` with `--runtime`,
  capacity/memory bounds and the tracekit v0.5.0 library-only snapshot are
  documented with one consistent vocabulary. Added
  `docs/release-notes/0.5.0.md` and `docs/migration-0.5.0.md`, wired them into
  the release-notes index and README/RELEASE/manual links, added
  `## [0.5.0] - 2026-12-19`, and moved the source/mobile/Android version to
  `0.5.0` (`versionCode=8`). Re-pinned `third_party/tracekit` from the pre-tag
  `0.3.0` snapshot to upstream tag `v0.5.0`
  (`2b84863672e6506101ecdc40b175b30f8fccb9f3`); existing V05-04 golden
  outputs still match and `scripts/check-vendored-tracekit.sh` passes. Added
  `docs/acceptance/p79-v05-07-docs-migration-release.md`, pinned by
  `TestP79V0507DocsMigrationReleaseContract`. No data-plane classification/
  queue/shaping/ACK-filter/RTT behavior, event vocabulary or
  NDJSON/runtime schema changed; Linux stays GA, Windows/Wintun and Android
  VpnService stay preview, and W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED` (no real-device GA claim).

- **P78 Windows/Android platform acceptance and contract refresh (2026-12-19)**:
  on `origin/main` `57fbf0e` (P77 platform baseline plus V05-05 runtime JSONL
  merged), restored the P77 platform documentation/index entries clobbered by
  the V05-05 squash merge in commit `a10c467` (P77 platform returns to
  `RELEASE` §3.37 / `ROADMAP` §1.47 while V05-05 moves to §3.38 / §1.48), then
  re-ran the Windows build-host/package smoke and Android x86_64 emulator
  critical path on a clean working tree. Windows is `PASS_WITH_BLOCKED`
  (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 25 `windows/amd64` test binaries,
  13.452 s single-run wall clock, zip 4,721,813 B / 121 entries /
  `a1e1a09d4af0b52365731d441167f47402d79db8526f9176d6f4b186eabd061d`,
  `tun-cake.exe` 7,035,904 B, `tunbench.exe` 2,497,024 B); Android is
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS with
  `traffic_packets=1998` / `reconnect_traffic_packets=1998` and fd
  112→114→119, 82.042 s single-run wall clock after clearing
  `android/app/build`, AAR 7 entries / 4,393,614 B final on disk / 4,393,704 B
  in the script report, APK 8,623,417 B /
  `203f7d22f1a43241aa033c66ad60bcbe32d7c89f8aa51bf452b73afa7a3ecc9c`,
  `versionCode=7`, A10 `BLOCKED`, A9 `NOT RUN`). Refreshed
  `docs/acceptance-windows.md` / `docs/acceptance-android.md`, added
  `docs/acceptance/p78-par-platform.md` and `docs/benchmarks.md` §32, and
  closed V05 design platform-matrix gaps in `docs/design/v05-m0.md` §6
  (V05-02 observability, V05-05 `--runtime FILE` / `tun-cake.runtime/v1` /
  `counter_reset` / `sequence_gap` / `sequence_missing` / golden-runtime,
  AAR/APK excluding the CLI export and runtime JSONL paths, A8 not standing in
  for device-side export); `TestP78ParPlatformContract` pins the record, §32,
  matrix refresh and stable status/reset invariants. W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`; wall-clock timings are single-run acceptance
  observations, not throughput benchmarks, and version stays `0.4.0`.

- **P78 V05-06 performance and capacity guard (2026-12-19)**: on
  `origin/main` `57fbf0e` (P77 V05-05 merged), added trace-off/on
  `BenchmarkTraceHotPath` cases at 32768/65536 capacities plus a
  persist=true discard-sink flush variant, extended
  `TestPerfRegressionBudget` with trace 32768/65536 cases (budget
  6000 ns/op, 0 allocs/op), and added `TestTraceCapacityGuard` covering
  pre/post-wrap zero allocations, stats reconciliation and memory-only
  segments=0. Removed the remaining trace hot-path allocations in
  `KitObserver` (inlined connection fields and zero-allocation `addrText`
  formatting via `unsafe.String` for synchronously consumed strings) and the
  engine connection snapshot (`Engine.connScratch` + `emitWithConn`), with
  `Recorder` cloning `ConnInfo` to preserve value semantics. Documented
  capacity/memory bounds (`ringSlot` 360 B: 32768≈11.25 MiB, 65536≈22.5 MiB,
  cap `1<<20`≈360 MiB; `-trace-dir ""` memory-only/zero-disk/no flush
  goroutine) in `docs/manual/observability.md` §5, added
  `docs/benchmarks.md` §33 and
  `docs/acceptance/p78-v05-06-performance-capacity.md`, and synced
  CHANGELOG/RELEASE/ROADMAP/known-issues/acceptance and contract indexes.
  §26's six existing budget cases stay within +7.8% (no >10% regression) and
  all hot-path budget/benchmark cases remain 0 allocs/op. Pinned by
  `TestP78V0506PerformanceCapacityContract`. No data-plane classification/
  queue/shaping/ACK-filter/RTT behavior, event vocabulary, NDJSON/runtime
  schema, default trace behavior, CLI defaults, version (`0.4.0`) or Android
  `versionCode=7` changed; W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`.
- **P77 V05-05 runtime JSONL batch export (2026-12-19)**: on `origin/main`
  `7ea2803`, extended the read-only `tun-cake trace export` pipeline with the
  separate `--runtime FILE` input schema for `tun-cake.runtime/v1` JSONL
  snapshots (repeatable/comma-separated files, sorted; never mixed with
  tracekit `.ndjson` scans, `--dir` or `--file`). Runtime export streams files
  in one pass, preserves `counter_reset`, derives `sequence_gap` /
  `sequence_missing` per `trace_id` across files before filtering, and reuses
  the V05-03/V05-04 filters (`--trace`, `--from`/`--to`/`--last`, `--limit`,
  `--skip-bad`), read-only `-o` overlap protection, and three output formats
  (`json-array`/`csv`/`logfmt`) with a fixed field order and CSV header. Adds
  runtime aggregation (`--agg count|sum|avg|p95`, field paths such as
  `queue.depth_bytes`, default field `global.packets`, `--group-by
  trace|sequence|version|schema|kv:KEY`, `--top`) and the
  `tests/contract/testdata/v05/golden-runtime/` golden corpus with input
  SHA-256 guards (`TestP77V0505RuntimeJSONLContract`,
  `TestP77LocalV0505RuntimeGoldenCorpus`). Added
  `docs/acceptance/p77-v05-05-runtime-jsonl.md` and synced CLI/observability/
  troubleshooting/RUNBOOK/contract/README docs. No runtime data-plane, event
  vocabulary, NDJSON/runtime schema, default trace behavior, CLI defaults,
  version (`0.4.0`), Android `versionCode=7` or platform status changed;
  W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`.
- **P77 Windows/Android platform acceptance and contract refresh (2026-12-19)**: on
  `origin/main` `7ea2803` (P76 platform baseline plus V05-04 merged), re-ran
  the Windows build-host/package smoke and Android x86_64 emulator critical
  path on a clean working tree. Windows is `PASS_WITH_BLOCKED` (W0–W6/W8 PASS,
  W7 `BLOCKED`, Wine `SKIP`, 25 `windows/amd64` test binaries, 15.221 s
  single-run wall clock, zip 4,689,220 B / 119 entries /
  `fe660253d2db35ec8fb3c8b528c4676bccccf956726fd7e01c2485970d71408f`,
  `tun-cake.exe` 6,997,504 B, `tunbench.exe` 2,497,024 B); Android is
  `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS with
  `traffic_packets=2096` / `reconnect_traffic_packets=1998` and fd
  110→110→119, 64.688 s single-run wall clock, AAR 7 entries / 4,393,790 B on
  disk / 4,393,652 B in the script report, APK 8,623,465 B /
  `04ef2952809fd1153c552f28ab41236f02ba8c690b7eb9248874d0d7ca58f565`,
  `versionCode=7`, A10 `BLOCKED`, A9 `NOT RUN`). Refreshed
  `docs/acceptance-windows.md` / `docs/acceptance-android.md`, added
  `docs/acceptance/p77-par-platform.md` and `docs/benchmarks.md` §31, and
  closed V05 design platform-matrix gaps in `docs/design/v05-m0.md` §6
  (V05-01/V05-03/V05-04 pure-Go coverage, AAR excludes CLI/export, Android
  x86_64 emulator row, Linux/arm64/macOS/unverified-ABI boundaries);
  `TestP77ParPlatformContract` pins the record, §31, matrix refresh and stable
  status/reset invariants. W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`;
  wall-clock timings are single-run acceptance observations, not throughput
  benchmarks, and version stays `0.4.0`. (Restored here after the P77 V05-05
  squash merge clobbered this entry; P77 platform stays `RELEASE` §3.37 /
  `ROADMAP` §1.47, P77 V05-05 moves to §3.38 / §1.48, P78 platform uses
  §3.39 / §1.49, and P78 V05-06 moves to §3.40 / §1.50.)
- **P76 Windows/Android contract and benchmark baseline (2026-12-19)**: on
  `origin/main` `ce25132` (P75 platform baseline merged), restored the
  V05-03 documentation entries clobbered by the P75 squash merge
  (`CHANGELOG`/`RELEASE`/`ROADMAP`/`known-issues`/acceptance index; V05-03
  returns to `RELEASE` §3.34 / `ROADMAP` §1.44 while P75 platform moves to
  §3.35 / §1.45) from clean commit `1e4d520`, then re-ran the Windows
  build-host/package smoke and Android x86_64 emulator path. Windows is
  `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 25
  `windows/amd64` test binaries, 11.242 s single-run wall clock, zip
  4,655,909 B / 117 entries /
  `be3ee64bd16cb336cf66b5059479758e4078946a6bc7cf4b4eef8b4210ee779f`,
  `tun-cake.exe` 6,955,008 B); Android is `PASS_WITH_BLOCKED` (A1/A2/A5 PASS,
  A8 8-stage PASS with `traffic_packets=1718` /
  `reconnect_traffic_packets=1957` and fd 110→117→120, 72.522 s single-run
  wall clock, AAR 7 entries / 4,393,446 B on disk / 4,393,409 B in the script
  report, APK 8,623,497 B /
  `e6c06ba7dd53616998d803c4882590168287fc57bb8ae85fd69a11b4c685b766`,
  `versionCode=7`, A10 `BLOCKED`, A9 `NOT RUN`). The generated
  `docs/acceptance-windows.md` / `docs/acceptance-android.md` were refreshed;
  `docs/acceptance/p76-par-win-android-contract-bench.md` records the P75
  comparison, `docs/benchmarks.md` gains §30, and
  `TestP76ParWinAndroidContractBench` pins the record, §30 and restoration
  invariants. W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`; wall-clock timings
  are single-run acceptance observations, not throughput benchmarks, and
  version stays `0.4.0`.
- **P75 Windows/Android contract and benchmark baseline (2026-12-19)**: on
  `origin/main` `2993d45` (V05-02 trace cache observability and P74
  cross-platform acceptance merged), restored the V05-02 documentation entries
  clobbered by the P74 squash merge (`CHANGELOG`/`RELEASE`/`ROADMAP`/
  `known-issues`/acceptance and contract indexes; V05-02 returns to
  `RELEASE` §3.32 / `ROADMAP` §1.42 while P74 moves to §3.33 / §1.43) from
  clean commit `b38242b`, and re-ran the Windows build-host/package smoke and
  Android x86_64 emulator path. Windows is `PASS_WITH_BLOCKED` (W0–W6/W8 PASS,
  W7 `BLOCKED`, Wine `SKIP`, 24 `windows/amd64` test binaries, 14.360 s
  single-run wall clock, zip 4,599,906 B / 115 entries /
  `544d00a953410c348f7a8bf22f53f663f93b8c48b4429b14b79ac0e17f13b902`,
  `tun-cake.exe` 6,870,528 B); Android is `PASS_WITH_BLOCKED` (A1/A2/A5 PASS,
  A8 8-stage PASS with `traffic_packets=561` /
  `reconnect_traffic_packets=1998` and fd 110→110→119, 113.277 s single-run
  wall clock, AAR 7 entries / 4,393,689 B on disk / 4,393,768 B in the script
  report, APK 8,623,721 B /
  `b634bccd2273908967045f28b0992422a4aeaddb3c86678dd71d9aed430e5c3e`,
  `versionCode=7`, A10 `BLOCKED`, A9 `NOT RUN`). The generated
  `docs/acceptance-windows.md` / `docs/acceptance-android.md` were refreshed;
  `docs/acceptance/p75-par-win-android-contract-bench.md` records the P74
  comparison, `docs/benchmarks.md` gains §29, and
  `TestP75ParWinAndroidContractBench` pins the record, §29 and restoration
  invariants. W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`; wall-clock timings
  are single-run acceptance observations, not throughput benchmarks, and
  version stays `0.4.0`.
- **P75 V05-03 trace export (2026-12-19)**: on `origin/main` `2993d45`
  (P74 Windows/Android baseline merged), added the read-only
  `tun-cake trace export` subcommand implemented in
  `internal/traceexport` and `cmd/tun-cake/trace.go` (with `trace`/`help`
  routing). It reads tracekit NDJSON segments through a single streaming
  `tracekit.Scan` pass without modifying inputs or mtimes; selection and
  filtering reuse tracekit `Files`/`QueryFilter` semantics. Flags cover
  `--dir`/`--file`, `--event`, `--level`, `--last`/`--from`/`--to`,
  `--trace`/`--span`, repeatable `--kv` (`=`, `!=`, `~`, `!~`, `<`, `<=`,
  `>`, `>=`, `exists`), `--format json-array|csv|logfmt` (default
  `json-array`), `--limit`, `--skip-bad` and `-o`. Usage/validation errors
  exit `2`, runtime/IO/decode errors exit `1`, and `-h` exits `0`; `-o`
  refuses to overwrite an input segment and is not swept back into the scan.
  The `json-array`/`csv`/`logfmt` contracts (CSV header, `parent=0` blank,
  sorted logfmt kv, UTC RFC3339Nano, lowercase `0x` IDs) are pinned by
  `TestP75V0503TraceExportContract`. Data plane, event vocabulary, NDJSON and
  runtime JSONL schemas, CLI defaults, version `0.4.0` and W7/A9/A10
  `BLOCKED`/`NOT RUN`/`BLOCKED` stay unchanged. Record:
  `docs/acceptance/p75-v05-03-trace-export.md`.
- **P74 V05-02 trace cache observability (2026-12-19)**: on
  `origin/main` `51fb7b0` (P73 platform baseline merged, P73 V05-01 records
  restored alongside), exposed the tracekit ring and persistence counters in
  `status` JSON (and HTTP `/status`) and `/metrics`. `status` gains a `trace`
  object (`capacity`, `emitted`, `dropped`, `truncated`, `written`,
  `write_errors`, `rejected`, `ring_len`, `segments`, `persist`, `closed`,
  `segment_files`, `segment_bytes`) sampled into the immutable snapshot from
  `tracekit.Stats()`; `/metrics` gains `tun_cake_trace_capacity`,
  `tun_cake_trace_ring_len`, `tun_cake_trace_emitted_total`,
  `tun_cake_trace_dropped_total`, `tun_cake_trace_truncated_total`,
  `tun_cake_trace_written_total`, `tun_cake_trace_write_errors_total`,
  `tun_cake_trace_rejected_total`, `tun_cake_trace_segments_total`,
  `tun_cake_trace_persist`, `tun_cake_trace_closed`,
  `tun_cake_trace_segment_files` and `tun_cake_trace_segment_bytes`.
  Counters reconcile field-by-field with `tracekit.Stats()` (write errors
  cover `WriteLine` and `Flush`); segment files/bytes are read-only host-side
  scans of `tracekit-*.ndjson` in `-trace-dir`, and stay `0` in memory-only
  mode (`-trace-dir ""`) or when a scan fails. The status table appends
  `trace cache`/`trace disk` rows; no existing keys, defaults, event
  vocabulary, NDJSON/runtime JSONL fields or version change. No trace metrics
  appear before the first snapshot, and 0.4.0 defaults stay
  `32768`/`100ms`/`./out` with 8 MiB rotation and no automatic deletion
  (KI-09). `TestP74V0502TraceCacheObservabilityContract` pins the surface and
  `docs/acceptance/p74-v05-02-trace-cache-observability.md` records the run;
  V05-02 occupies 3.32/1.42 after P73 V05-01 (3.30/1.40) and P73 platform
  baseline (3.31/1.41), shifting the P74 platform record to 3.33/1.43.
  W7/A9/A10 remain `BLOCKED`/`NOT RUN`/`BLOCKED`; version stays `0.4.0`.
- **P74 Windows/Android contract and acceptance baseline (2026-12-19)**:
  restored the V05-01 documentation entries clobbered by the P73 squash merge
  (`CHANGELOG`/`RELEASE`/`ROADMAP`/`known-issues`/acceptance and contract
  indexes; V05-01 stays `RELEASE` §3.30 / `ROADMAP` §1.40, P73 moves to §3.31 /
  §1.41) and then re-ran the Windows build-host/package smoke and Android
  x86_64 emulator path on `main` `51fb7b0` (V05-01 + P73) from clean commit
  `42274b1`. Windows is `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`,
  Wine `SKIP`, 24 `windows/amd64` test binaries, 13.840 s single-run wall
  clock, zip 4,574,057 B / 113 entries /
  `92f6b190500ec8cfd447172100e72277db13025d727ee30ebaa69440247bd989`,
  `tun-cake.exe` 6,849,536 B); Android is `PASS_WITH_BLOCKED` (A1/A2/A5 PASS,
  A8 8-stage PASS with `traffic_packets=1998` /
  `reconnect_traffic_packets=1997` and fd 112→117→120, 96.828 s single-run
  wall clock, AAR 7 entries / 4,393,713 B on disk, APK 8,623,705 B /
  `3310e5afa2a094cf023c6a6f786325ff482efb7a9b2ce600ca84906e55aa18e4`,
  `versionCode=7`). The generated `docs/acceptance-windows.md` /
  `docs/acceptance-android.md` were refreshed;
  `docs/acceptance/p74-par-win-android-contract-docs.md` records the P73
  comparison, `docs/benchmarks.md` gains §28, and
  `TestP74ParWinAndroidContractDocs` pins the record, §28 and restoration
  invariants. W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`; wall-clock timings
  are single-run acceptance observations, not throughput benchmarks, and
  version stays `0.4.0`.
- **P73 Windows/Android contract and benchmark baseline (2026-12-19)**: re-ran
  the Windows build-host/package smoke and the Android x86_64 emulator path on
  `origin/main` `e144388` (P72 M0 design + P72 Windows/Android acceptance) and
  recorded both as the `docs/benchmarks.md` §27 cross-platform acceptance
  baseline. Windows is `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`, Wine
  `SKIP`, 24 `windows/amd64` test binaries, 12.872 s single-run wall clock, zip
  4,551,689 B / 111 entries /
  `718d724c2933b11ea77efad5e0f0eafcff567eff150beac042d827441eeec9c2`);
  Android is `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS with
  `traffic_packets=1998` / `reconnect_traffic_packets=1998` and fd
  112→114→120, 96.666 s single-run wall clock, AAR 7 entries / 4,393,718 B on
  disk, APK 8,623,713 B /
  `2bb7848356e314c4def335a1f5f9e74053953e8f99e62af644c8a6b7eb77c585`,
  `versionCode=7`). The generated `docs/acceptance-windows.md` /
  `docs/acceptance-android.md` were refreshed;
  `docs/acceptance/p73-par-win-android-contract-bench.md` records the P72
  comparison, and `TestP73PlatformContractsBenchContract` pins the record,
  benchmarks §27 and the stable generated vocabulary. W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`; wall-clock timings are single-run acceptance
  observations, not throughput benchmarks, and version stays `0.4.0`.
- **P73 V05-01 trace cache configuration (2026-12-19)**: on `origin/main`
  `e144388` (P72 merged), implemented the v0.5 M0 `-trace-capacity` and
  `-trace-flush` daemon flags. Defaults stay
  `32768` slots and `100ms` to preserve 0.4.0 behavior; `0` selects those
  process defaults, explicit `-trace-capacity 65536` aligns with the tracekit
  SDK default, positive capacities are rounded up to a power of two by
  tracekit, and the maximum is `1048576`. Negative values, capacity above
  the cap, negative flush, or flush above `10s` fail with exit code 1 before
  the TUN device is opened (including dry-run); a non-zero flush below `1ms`
  is clamped to `1ms` with a warning. Both flags honor
  `PLTN_TUNCAKE_TRACE_CAPACITY` / `PLTN_TUNCAKE_TRACE_FLUSH` (CLI wins).
  `-trace-dir ""` remains memory-only (no directory, file, or flush
  goroutine); a non-empty directory keeps tracekit's 8 MiB rotation and
  Close flush, with no automatic deletion. Data-plane code (classification,
  queues, shaping, ACK filter, RTT), event vocabulary, NDJSON schema,
  metrics, CLI dry-run output, version `0.4.0`, and W7/A9/A10 statuses are
  unchanged. `TestP73V0501TraceCacheConfigContract` pins the surface and
  `docs/acceptance/p73-v05-01-trace-cache-config.md` records the run.
- **P72 Windows/Android cross-platform acceptance (2026-12-19)**: re-ran the
  Windows build-host/package smoke and the Android x86_64 emulator path on
  `origin/main` `f0d824f` (P71/P70 records + W-I5 `i5-netlink`). Windows is
  `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 24
  `windows/amd64` test binaries, zip 4,535,452 B /
  `9de754eaf63c698da701a68f7c1c511b3dffef3e1969bff89f94b24f8708a140`); Android
  is `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 8-stage PASS with
  `traffic_packets=1996` / `reconnect_traffic_packets=1998`, A10 `BLOCKED`,
  A9 `NOT RUN`; AAR 4,393,846 B, APK 8,623,721 B, `versionCode=7`). The
  generated `docs/acceptance-windows.md` / `docs/acceptance-android.md` were
  refreshed; `docs/acceptance/p72-par-win-android-acceptance.md` records the
  P71 comparison, and `TestP72WinAndroidAcceptanceContract` pins it. The P71
  contract now keeps its historical branch/commit in the P71 record instead
  of the regenerated acceptance docs. W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`; version stays `0.4.0`.
- **W-I5 network family bucket (tun-cake side, issue #14)**: added the fleet
  integration surface and a chain checker. `/healthz` keeps its text `ok\n`
  contract but accepts `?format=json` or `Accept: application/json`; new
  `GET /health` and `GET /version` serve the JSON health/identity shapes.
  `/metrics` gains three unlabelled projections — `tun_cake_requests_total`
  (= `packets_total`), `tun_cake_errors_total` (= drops + ingress drops + TUN
  rx/tx errors) and `tun_cake_latency_ms_p99` (RTT-proxy p99 in ms) — without
  renaming existing families. The daemon reads `PLTN_TRACE_ID`,
  `PLTN_PARENT_SPAN_ID`, `PLTN_CHAIN_ID` and `PLTN_NODE` (or the matching
  flags), rejects a parent span without a trace id, and stamps
  `service`/`node`/`chain_id` on session events; every flag can also be set as
  `PLTN_TUNCAKE_<UPPER_SNAKE_FLAG>`. New `internal/netlink` plus
  `tun-cake netlink check|demo` probe the six-hop registry and rehearse
  detect/redispatch with the real tun-cake engine and five clearly labelled
  contract doubles. Real cross-repository E2E stays `BLOCKED` because
  quicktunnel/certmesh/logboat/gopaste are design-only, and platoon G-INT
  fault injection stays `BLOCKED` (no watchtower implementation). Version
  remains `0.4.0`. See `docs/integration/i5-netlink.md` and
  `docs/acceptance/i5-netlink.md`; `TestI5HTTPFleetSurfaceContract` and
  `TestI5NetlinkCLIContract` pin the surface.
- **P71 release regression on `04b26a1` (2026-12-14)**: re-ran the release
  gates after both P70 records merged. Windows build-host/package smoke is
  `PASS_WITH_BLOCKED` (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 23 test
  binaries, zip 4,244,838 B /
  `ebf1aee1cb30ac06454254b2ac56aa2dfafffb3eda7fde1b269039e3609fb910`);
  Android x86_64 emulator 8-stage E2E is PASS with
  `traffic_packets=1998` / `reconnect_traffic_packets=1998`, AAR
  4,393,406 B, APK 8,623,553 B and `versionCode=7`, while A10 stays
  `BLOCKED`/A9 `NOT RUN`. Real TUN `shape`/`rtt`/`ecn`/`buffer` pass
  (`shape` 1,004,361 B/s, +0.4%, 0 drops; `ecn` 124 marks / 0 drops) and
  the 600 s quick soak passes (RSS growth 45,076 KiB inside the 65,536 KiB
  budget, 0 fd growth, 8 generations / 604 samples). Compared with P70,
  `traffic_packets`, fd growth, `ecn` marks and reconnects are unchanged;
  artifact byte deltas come from rebuild metadata. W7/A9/A10 remain
  `BLOCKED`/`NOT RUN`/`BLOCKED`; version stays `0.4.0`. See
  `docs/acceptance/p71-release-regression.md`;
  `TestP71ReleaseRegressionContract` pins it.
- **P70 product-flow acceptance (install → first capture)**: walked the
  Windows and Android install-to-first-packet path from the product user's
  side and recorded it in `docs/acceptance/p70-product-flow.md`. The Windows
  build-host smoke is `PASS_WITH_BLOCKED` (zip 4,235,980 B; PE32+ amd64;
  `tun-cake 0.4.0` embedded; real Wintun W7 `BLOCKED`, Wine `SKIP`). The
  Android x86_64 emulator completed install → Start → Traffic → Stop
  (8-stage E2E `traffic_packets=1998`; the separate manual UI run grew
  `packets` from 2000 to 2001 while `forwarded=true`). Screenshots remain
  `BLOCKED`: four GPU/Xvfb capture configurations all read back an all-black
  framebuffer, so the record uses uiautomator text + logcat and leaves the
  `A-P1…A-P6` files for an arm64 device. `docs/install.md` gained Windows
  §3.4 and Android §4.6 (first-capture probe + screenshot checklist);
  A10 stays `BLOCKED` and A9 stays `NOT RUN`, version stays `0.4.0`.
  `TestP70ProductFlowContract` pins the record.
- **P70 platform closure + TUN data-plane regression (issue #10/#11)**: re-ran
  the Windows build-host/package smoke on `origin/main` `d09da8e`
  (`PASS_WITH_BLOCKED`: W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, 23 test
  binaries, zip 4,225,500 B) and the Android x86_64 emulator path
  (`PASS_WITH_BLOCKED`: A1/A2/A5 PASS, A8 8-stage PASS with
  `traffic_packets=1998` / `reconnect_traffic_packets=1998`, A10 `BLOCKED`;
  AAR 4,393,360 B, APK 8,623,457 B, `versionCode=7`). Real TUN
  `shape`/`rtt`/`ecn`/`buffer` passes (`shape` 1,003,390 B/s, +0.3%, 0 drops;
  `ecn` 124 marks / 0 drops) and the 600 s quick soak passes (RSS growth
  44,548 KiB inside the 65,536 KiB budget, 0 fd growth). GitHub issues
  #10/#11 were already closed as `completed` on 2026-12-12, but W7/A9/A10
  stay `BLOCKED`/`NOT RUN`/`BLOCKED`; version stays `0.4.0`. See
  `docs/acceptance/p70-platform-closure.md`; `TestP70PlatformClosureContract`
  pins it.
- **P69 benchmark iteration**: re-ran the data-plane benchmark on `main`
  `371def4` with five repeats per scenario (mean) and refreshed the v0.5
  known-issues index. Real TUN (UDP 1200 B, 6 s, 8 P-core `taskset` +
  `chrt -f 10`) delivered 9.700 / 96.948 / 484.288 / 965.274 Mbit at
  10/100/500/1000 Mbit and 1962.798 Mbit unshaped, **-0.69% to +0.14%**
  versus `docs/benchmarks.md` §24.3; overload p50/p99 are within 1.5% of
  §24.4 and only the light-load p99 (0.05–14.11 ms) shows the documented
  SCHED_FIFO tail. `scripts/e2e-tun.sh shape rtt ecn` × 5 gives `shape`
  **1,003,394 B/s (+0.34%)**, identical `rtt` (tin1 36 ms; 131→72 ms) and
  `ecn` 124 CE marks / 0 drops; `TestPerfRegressionBudget` passes at
  12.9–305.5 ns/op (2–8% faster than §25.4), still 0 allocs/op.
  `docs/known-issues.md` keeps KI-01…KI-14 and every status, pins the
  `371def4` baseline, adds the benchmark re-run commands/caveats and maps
  the KIs to V05-01…V05-08 in a new §5. W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED`; version stays `0.4.0`. See
  `docs/acceptance/p69-bench-iter.md`; `TestP69BenchIterContract` pins it.
- **Windows/Android coverage ledger (issue #10/#11)**: added
  `docs/acceptance/platform-coverage-ledger.md` mapping the 19 canonical
  smoke rows, 23 issue #10/#11 scenario rows and 17 W-I/A-I install rows to
  their command, expected assertion, evidence location, current status and
  unblock condition. `docs/platform-install-smoke.md` now carries 0.4.0
  build-host evidence (§3.5/§4.5) while keeping the 0.3.0 history (§3.2/§4.2);
  `docs/platform-closure.md` maps D5 to the concrete install rows. Refreshed
  the matrix, `platform-smoke.md`, `platform-acceptance.md`, known-issues and
  the acceptance index to `origin/main` `d3abb86`, and updated artifact
  snapshots (Windows zip 4,215,490 B; AAR 4,393,777 B; APK 12,576,385 B,
  `versionCode=7`). Reran `scripts/acceptance-windows.sh`
  (`PASS_WITH_BLOCKED`) and `scripts/acceptance-android.sh --emulator`
  (`PASS_WITH_BLOCKED`, 8-stage path, `traffic_packets=1998`,
  `reconnect_traffic_packets=3992`). No runtime, config, CLI-default, metric
  or version change; W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`. See
  `docs/acceptance/tc-next-platform.md`;
  `TestTCNextPlatformCoverageContract` pins the ledger.
- **P68 new-user docs walkthrough**: walked the documented onboarding path
  (README → quickstart → install → CLI) on `origin/main` `cd1cf6e` and fixed
  the drift between the docs and the 0.4.0 code/artifacts.
  `docs/install.md` now pins `0.4.0` everywhere, reads
  `release-manifest.txt` from the `dist/` top level instead of inside the
  archive, adds `-metrics-listen 127.0.0.1:9090` to the Windows start
  command, and replaces the non-existent
  `tun-cake-<v>-android-arm64.apk` with the real
  `android/app/build/outputs/apk/debug/app-debug.apk` build/install path
  using the `com.medivhc.tuncake.demo` package.
  `docs/manual/cli.md` adds the `snapshot`/`cobalt`/`conn timeout`/`ecn
  marks` status rows and the `queue_depth_packets`/`queue_depth_bytes`/
  `rtt_histogram`/`tun_frames` JSON fields, linking `docs/contract.md` §3.2.
  `docs/contract.md` gained the `GET /status`, `tun-cake help`/`version`,
  `-min-qlen` and `Cache-Control: no-store` tokens plus its surface-test
  references, repairing the two contract-documentation tests that were red on
  `cd1cf6e`. Quickstart/manual status lines and the README release/docs-map
  entries cover P67/P68 and the CLI/HTTP contract. No runtime, config,
  CLI-default, metric or tracekit change; the version stays `0.4.0` and
  W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`. `gofmt`, `bash -n`, `go
  build/vet/test` pass (24 packages, 0 FAIL) and the contract suite is 150/150
  PASS. See `docs/acceptance/p68-docs-onboarding.md`;
  `TestP68DocsOnboardingContract` pins the fixes.
- **Deepen-11 platform acceptance + TUN data-plane regression**: reran the
  Windows build-host/package smoke and the Android x86_64 emulator E2E on
  `origin/main` `cd1cf6e` after P67 merged. Windows is `PASS_WITH_BLOCKED`
  (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, zip packaging PASS, 23 test
  binaries); Android is `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 emulator PASS
  on Google ATD x86_64 / Android 15 / SDK 35 with `traffic_packets=1998` and
  `reconnect_traffic_packets=1998`, A10 `BLOCKED`; AAR 2,155,631 B / 6
  entries). TUN data-plane regression passes `scripts/e2e-tun.sh acceptance`
  (`shape` +0.4%, ECN 124 marks / 0 drops, `-limit 100` buffer drops then
  drain) and the 114 s quick soak (4 generations, 147 reconnects, RSS growth
  43,600 KiB within the 65,536 KiB budget, fd growth 0, no anomaly).
  Refreshed the generated acceptance records, added
  `docs/acceptance/deepen-11-platform-release.md`, and added a post-release
  verification note to the 0.4.0 release notes. W7/A9/A10 stay
  `BLOCKED`/`NOT RUN`/`BLOCKED` and `VERSION` stays `0.4.0`.
  `TestDeepen11PlatformReleaseContract` pins the record and status vocabulary.
- **P67 Wintun identity boundaries + README CLI audit**: added four
  platform-neutral boundary tests for the P64 adapter GUID (ASCII and Unicode
  case folding, eight near-name non-collisions including the empty name,
  exact RFC 4122 version/variant bits across boundary inputs, and pinned
  canonical UUIDs for `tun-cake0` and the empty name) plus a Windows-only
  exact `GUID` field-layout test and case-folded `CreateAdapter` vector. The
  README CLI quick reference was audited against `cmd/tun-cake` and
  `scripts/*.sh`; the soak gate row was corrected because
  `scripts/soak-tun.sh` defaults to `quick` (~2 minutes) while the 24-hour
  gate needs `SOAK_PROFILE=full`, and `scripts/release-checklist.sh` only runs
  the full host gate with `--full`. `gofmt`, `bash -n`, `go build`, `go vet`
  and `go test -count=1 ./...` pass (24 packages, 0 FAIL); contract tests are
  121/121 PASS before the new record test and 122/122 after;
  `make verify-version` reports `PASS (0 failed of 15 checks)`; the Windows
  build-host smoke is PASS (cross-build/cross-vet/test-compile, 23 test
  binaries; Wine/W5 `SKIP`, W7 `BLOCKED`). No runtime,
  config, metric or version change; W7 stays `BLOCKED` and A9/A10 stay
  `NOT RUN`/`BLOCKED`. See `docs/acceptance/p67-mainline-iter.md`;
  `TestP67MainlineIterContract` pins the record, boundary tests and README
  correction. Baseline: `origin/main` `b3a4f60`.
- **P66 release iteration**: reran the 0.4.0 release gate on `origin/main`
  `9a58bd9` after P65 merged. `gofmt -l .` and `bash -n scripts/*.sh` are
  clean; `go build ./...` and `go vet ./...` PASS; `go test -count=1 ./...`
  passes all 24 test packages with 0 FAIL; `go test ./tests/contract` is
  120/120 PASS (121/121 with this change); `make verify-version` reports
  `0 failed of 15 checks`; `scripts/smoke-windows-build.sh --no-release` is
  PASS (W7 `BLOCKED`, Wine/W5 `SKIP`) and `scripts/smoke-platforms.sh
  --no-android-aar --no-release` is `PASS_WITH_BLOCKED` (A1/A2 PASS, A5/A8
  `SKIP`, A9 `NOT RUN`, A10 `BLOCKED`). README keeps the P63 journey order
  and adds a copy-paste CLI quick reference (`### 2.1 命令速查`) from install
  through first run, scenarios, acceptance and release gates; the previous
  2.1–2.5 sub-sections become 2.2–2.6 and every anchor is unchanged. No
  data-plane, config, CLI-default, metric or tracekit change; the version
  stays `0.4.0` and no target-device status moves. See
  `docs/acceptance/p66-release-iter.md`; `TestP66ReleaseIterContract` pins
  the record, journey order and quick reference.
- **P65 mainline refresh**: after P64 (Wintun adapter identity) merged,
  reran the Windows build-host/package smoke and Android x86_64 emulator E2E
  on `origin/main` `6b02bff`. Windows acceptance is `PASS_WITH_BLOCKED`
  (W0–W6/W8 PASS, W7 `BLOCKED`, Wine `SKIP`, zip packaging PASS); Android
  acceptance is `PASS_WITH_BLOCKED` (A1/A2/A5 PASS, A8 emulator PASS,
  A10 `BLOCKED`). The emulator ran the 8-stage critical path on Google ATD
  x86_64 / Android 15 / SDK 35 with `traffic_packets=3196` and
  `reconnect_traffic_packets=1998`. Refreshed
  `docs/acceptance-windows.md`, `docs/acceptance-android.md`,
  `docs/release-checklist.md`, `docs/platform-smoke.md`,
  `docs/platform-acceptance.md` and `docs/platform-smoke-matrix.md`.
  W7/A9/A10 stay `BLOCKED`/`NOT RUN`/`BLOCKED`, and `VERSION` stays
  `0.4.0`. See `docs/acceptance/p65-mainline-refresh.md`;
  `TestP65MainlineRefreshContract` pins the records and status vocabulary.
- **P64 Wintun adapter identity**: Wintun now receives a deterministic
  RFC 4122 version-5 GUID derived from the adapter name (case-insensitive,
  fixed tun-cake namespace) instead of `nil`. Windows therefore reuses the
  same NLA/network profile across daemon restarts, overwrite upgrades and
  rollbacks; a name change intentionally creates a new profile. Host tests
  pin determinism, the known GUID value, GUID version/variant bits and the
  Windows field layout. This only supplies the host-side precondition for
  issue #10 `W-S3`/`W-S8`: both rows remain `BLOCKED` on a real Windows
  10/11 administrator host, W7 stays `BLOCKED`, and Android A9/A10 remain
  `NOT RUN`/`BLOCKED`. `VERSION` remains `0.4.0`. See
  `docs/acceptance/p64-platform-support.md`; `TestP64PlatformSupportContract`
  pins the code, record and status vocabulary.
- **P62 compatibility regression matrix + v0.5 breakdown**: expanded
  `docs/platform-smoke-matrix.md` from the 19 canonical W1–W8 / A1–A11 rows
  to also cover 23 issue #10/#11 scenarios (W-S1…W-S9, A-S1…A-S14): DLL
  absence, elevation, adapter lifecycle, close/wake, packet boundary and MTU,
  QPC monotonic clock, control plane, upgrade/rollback, real forwarding,
  fd ownership/CLOEXEC, buffer edges, start/stop, stream loss, reconnect,
  fd generation, appops, system revoke, Doze, arm64 device, upgrade/rollback,
  AAR/APK and the x86_64 8-stage run. W7 stays `BLOCKED`, A9 `NOT RUN`,
  A10 `BLOCKED`; host, packaging and emulator PASS rows keep their evidence
  labels. Split the v0.5 trace draft in `docs/ROADMAP.md` §3.1 into work
  packages V05-01…V05-08 with M0–M3 milestones, dependencies, exit criteria
  and explicit non-goals; planning only, `VERSION` stays `0.4.0`. Added the
  checked-in matrix/roadmap snapshot
  `tests/contract/testdata/p62_platform_compat_snapshot.json` and
  `TestP62CompatRoadmapContract`, and narrowed the P56 matrix parser to the
  19 canonical rows so scenario tables are additive. See
  `docs/acceptance/p62-compat-roadmap.md`.
- **P61 0.4.0 release regression + known-issues index**: reran the full release
  gate on `main` `7368519` after the P58/P59/P60 merges. `go build ./...`,
  `go vet ./...` and `gofmt -l .` are clean; `go test -count=1 ./...` passes
  all 24 test packages with 0 FAIL; `go test ./tests/contract` is 115/115 PASS
  (116/116 with this change); `make verify-version` reports `0 failed of 15
  checks`; `scripts/smoke-windows-build.sh --no-release` is PASS (W7
  `BLOCKED`, Wine/W5 `SKIP`) and `scripts/smoke-platforms.sh
  --no-android-aar --no-release` is `PASS_WITH_BLOCKED` (A1/A2 PASS, A5/A8
  `SKIP`, A9 `NOT RUN`, A10 `BLOCKED`). No target-device status was upgraded.
  Adds `docs/known-issues.md` (KI-01…KI-14 with close rules and re-run
  entries) and `docs/acceptance/p61-release-regression.md`;
  `TestP61ReleaseRegressionContract` pins both records and the
  CHANGELOG/RELEASE/ROADMAP/acceptance-index links.
- **P60 Windows/Android compatibility hardening**: the Wintun backend now
  rejects a zero-length receive-ring packet with `io.ErrNoProgress` (releasing
  the slot and counting `rx_errors`) and refuses a short
  `AllocateSendPacket` slot with `errWintunShortRing` instead of sending a
  truncated frame. Android `OpenFD` now duplicates the VpnService descriptor
  with `F_DUPFD_CLOEXEC`, so the engine's fd cannot leak into a host-app
  `exec`, and a zero-length write is rejected with `io.ErrShortBuffer` like
  the Wintun path. New host tests (`TestWintunReadRejectsEmptyRingPacket`,
  `TestWintunWriteRejectsShortSendRing`,
  `TestDupCloseOnExecSetsCloseOnExec`,
  `TestOpenFDDuplicateIsCloseOnExec`,
  `TestOpenFDDuplicateIsCloseOnExecContract`, `TestOpenFDRejectsEmptyWrite`)
  cover both platforms without a Windows driver or Android device. Windows
  build/test-compile/PE/zip and Android build/test-compile/AAR/APK were
  re-run; W7 stays `BLOCKED`, A9 `NOT RUN`, A10 `BLOCKED`. See
  `docs/acceptance/p60-win-android-compat.md`; `TestP60PlatformCompatContract`
  pins the guards, records and status vocabulary.
- **P59 post-release regression + v0.5 plan draft**: reran the Windows/Android
  platform contract checks on the published 0.4.0 baseline (`main` `5a0628d`).
  `go test ./tests/contract` is 109/109 PASS (110/110 with the new P59 test),
  including all 27 Windows/Android-facing cases; `scripts/smoke-windows-build.sh --no-release`
  is PASS (W0–W4/W6/W8 PASS, Wine/W5 SKIP, W7 BLOCKED) and
  `scripts/smoke-platforms.sh --no-android-aar --no-release` is
  PASS_WITH_BLOCKED (A1/A2 PASS, A5/A8 SKIP, A10 BLOCKED, A9 NOT RUN). No
  target-device item was upgraded; see `docs/acceptance/p59-post-release.md`.
  Also drafted the v0.5 increment in `docs/ROADMAP.md` §3.1: align trace cache
  configuration and stats with tracekit's SDK two-level cache, and add
  tracekit-compatible batch export (`json-array`/CSV/logfmt, aggregation and
  group-by) for trace NDJSON plus runtime JSONL. Planning only; no data-plane,
  CLI-default or version change. `TestP59PostReleaseContract` pins the record,
  roadmap draft and index entries.
- **P57 data-plane throughput recheck**: reran `scripts/tunbench` + iperf3 and
  the Go packet-path benchmarks on `main` `632df96` (after P56) and rebased
  onto the 0.4.0 release cut `d9aeffb`. Shaped TUN delivery (10/100/500/1000
  Mbit) is within 0.4% of the `d2216df` baseline in `docs/benchmarks.md` §23.5
  and unshaped delivery is 1976.51 Mbit/s (-0.38%); all eight Go core points
  stay within -7.6%…+4.2% with 0 B/op / 0 allocs/op, and
  `TestPerfRegressionBudget` still passes. A shared-host `iperf-unshaped` dip
  was reproduced as scheduling noise and rechecked with P-core + SCHED_FIFO
  isolation; no data-plane code changed and no >10% regression was found. See
  `docs/benchmarks.md` §24.

### Fixed

- **P67 external-contract doc drift**: on `origin/main` `cd1cf6e`,
  `TestContractDocCoversSurface` and `TestP67ContractDocumented` failed because
  `docs/contract.md` did not list `cli_surface_contract_test.go`,
  `http_surface_contract_test.go`, or the `GET /metrics`, `GET /healthz`,
  `GET /status` routes. The page now carries the subcommand list,
  `-min-qlen`/`-sort` query rules, the HTTP method/`HEAD`/`no-store` index and
  both surface-test links; both contract tests pass. The P65 generated-record
  assertions now pin only the regenerated version/status rows, while P65's
  branch/commit/traffic numbers stay pinned in
  `docs/acceptance/p65-mainline-refresh.md`.
- **P60 Wintun corrupt-ring responses**: `wintunDevice.Read` returned
  `(0, nil)` for an empty receive packet and `Write` could report success
  after a short send-ring allocation. Empty packets now return
  `io.ErrNoProgress`; short slots return `errWintunShortRing` and never reach
  `SendPacket`. Both paths increment the corresponding frame error counter.
- **P60 Android descriptor inheritance**: `OpenFD` used `dup` followed by
  `CloseOnExec`, leaving a short window in which a concurrent `exec` could
  inherit the VpnService fd; it now uses `F_DUPFD_CLOEXEC` atomically. Empty
  writes are rejected with `io.ErrShortBuffer` instead of reporting a
  successful no-op.

### Changed

- **P63 pre-release documentation refresh**: synced `README.md`,
  `docs/manual/quickstart.md`, `docs/manual/README.md` and `docs/PLATFORMS.md`
  to `main` `09faafc` after P59–P62. The pages now link `docs/contracts.md`,
  `docs/known-issues.md` and the 19+23-row W/A scenario matrix
  (`W-S1…W-S9`, `A-S1…A-S14`), and document the P60 guards
  (`F_DUPFD_CLOEXEC`, empty-write `io.ErrShortBuffer`, Wintun empty-ring
  `io.ErrNoProgress`, short send-slot `errWintunShortRing`). Target-device
  status stays W7 `BLOCKED`, A9 `NOT RUN`, A10 `BLOCKED`; no build-host or
  emulator PASS is promoted. Added `docs/acceptance/p63-docs.md` and
  `TestP63DocsContract`; version, data plane, CLI defaults and schemas are
  unchanged.

## [0.4.0] - 2026-12-13

0.4.0 is the minor release after 0.3.0. It turns the Windows/Android platform
smoke into reviewable acceptance records, folds the install/upgrade checks
into the release gate, and finalizes the release-candidate version without
changing the data plane. The configuration schema, CLI flags, control socket,
metric names and tracekit NDJSON schema remain compatible with 0.3.0.

### Fixed

- **P49 Android stream-loss probe survives a removed route**: rerunning the
  x86_64 emulator critical path on `main` `d2216df` reproduced a timeout after
  `Disconnect()`. Closing the VpnService fd sometimes removes the demo
  `10.8.0.0/24` route, so the negative traffic probe's `sendto` returns
  `ENETUNREACH`; the old demo logged only `traffic probe failed` and the host
  script waited forever for `traffic probe complete ... forwarded=false`. The
  demo now counts per-datagram send errors, still reads the global counters and
  always emits `traffic probe complete ... send_errors=N ... forwarded=...`;
  the script still requires `forwarded=false`. Two post-fix runs pass all
  eight stages (`traffic_packets=1494`/`1998`,
  `reconnect_traffic_packets=1998`).
  `TestAndroidStreamLossProbeReportsUnreachableRoute` pins the log contract;
  see `docs/acceptance/p49-android-e2e-refresh.md`.
- **P53 Android preflight boundaries**: reusing an attached device with
  `--serial` no longer requires the emulator binary or an AVD; the script only
  checks adb and the x86_64 APK before delegating to `scripts/e2e-android.sh`.
  An explicit `--data-image` now makes the free-disk preflight inspect the
  image's own filesystem instead of `ANDROID_AVD_HOME`, so a full `/tmp` cannot
  pass while another disk has room (or fail the wrong path). The P46/P47
  emulator PASS evidence and arm64 blocker are unchanged.
  `TestAndroidEmulatorReuseDoesNotRequireEmulatorBinary` and
  `TestAndroidEmulatorDataImageUsesItsOwnFilesystemForDiskGuard` pin both
  boundaries; see `docs/acceptance/p53-android-regression.md`.
- **P45 release artifacts are reproducible again**: two `scripts/release.sh`
  runs over the same tree produced different SHA-256 digests because zip/tar
  recorded the freshly built binaries' mtimes (and zip uid/gid extra fields).
  The script now sets `TZ=UTC`, stamps every staged file from
  `SOURCE_DATE_EPOCH` (default `315532800`), uses `zip -qrX`, and passes
  `--sort=name --mtime --owner=0 --group=0 --numeric-owner` to GNU tar.
  Two windows/amd64 + linux/amd64 runs now yield identical archives;
  `TestReleaseArtifactsAreReproducible` pins the flags.
- **P45 Android emulator boot is bounded**: `scripts/e2e-android-emulator.sh`
  used `adb wait-for-device`, which blocks forever when the emulator exits
  during startup (for example, not enough disk for the user-data partition)
  and ignores `--boot-timeout`. It now polls `adb get-state`, detects an early
  emulator exit, prints the emulator log tail and fails non-zero.
  `TestAndroidEmulatorBootIsBounded` pins the behaviour.
- **P44 Windows smoke CI regression**: the `windows/amd64 cross-compile` job
  exports `GOOS=windows` for the whole step, and the P43 `host-tests` check
  inherited it, so `go test` built Windows test binaries and failed to execute
  them on the Linux runner (`exec format error`), surfacing as a
  `tests/contract` build failure. `scripts/smoke-windows-build.sh` now derives
  `HOST_OS`/`HOST_ARCH` from `go env GOHOSTOS/GOHOSTARCH` and pins them for the
  host-side test run, and prints the failing check log instead of only its last
  line. `TestWindowsSmokeHostTestsUseHostToolchain` pins both behaviours.
- **P58 intermittent `make dist` AAR failure**: the Android post-build check
  piped `unzip -l` into `grep -q`. Under `set -o pipefail`, `grep -q` exits on
  the first match, `unzip` takes `SIGPIPE`, and the pipeline intermittently
  returned 141 even though `classes.jar` was present. The check now reads the
  full listing, so repeated 0.4.0 packaging runs are deterministic.

### Added

- **P56 Windows/Android platform closure**: `docs/platform-closure.md` defines
  D1–D8 as the Definition of Done for issue #10/#11 and keeps W7, A9 and A10
  at `BLOCKED` / `NOT RUN` / `BLOCKED`. `docs/platform-smoke-matrix.md` is the
  19-row W1–W8/A1–A11 matrix with one re-run entry per row, and
  `docs/install.md` is the unified Linux/Windows/Android/macOS install,
  verify, upgrade, rollback and uninstall guide.
  `scripts/verify-release-artifacts.sh` (also `make verify-release`) verifies
  published archives independently of the build that produced them — layout,
  `SHA256SUMS`, ELF/Mach-O/PE headers, embedded `GOOS/GOARCH`, host-runnable
  `-version`, Windows zip rules and Android AAR members — and remains
  version-agnostic so the legacy 1.2.0 packages stay auditable after the
  release-train reset. The release workflow runs it with `--strict`.
  `TestP56PlatformClosureContract` pins the script, docs, 1.x status and the
  blocked/target-device vocabulary; see
  `docs/acceptance/p56-platform-closure.md`.
- **P56 Windows/Android acceptance records**: `scripts/acceptance-windows.sh`,
  `scripts/acceptance-android.sh` and `scripts/acceptance-platforms.sh`
  (also `make acceptance-platforms`) reuse the P55 smoke entry points and
  render reviewable records at `docs/acceptance-windows.md` and
  `docs/acceptance-android.md`; the raw `dist/*.json` stays untracked.
  The current run is `PASS_WITH_BLOCKED`: Windows W0–W6/W8 PASS with Wine
  SKIP and W7 BLOCKED, Android A1/A2/A5 PASS with A8 SKIP and A10 BLOCKED.
  `scripts/render-acceptance-report.py` keeps `BLOCKED`/`SKIP` rows verbatim
  instead of upgrading them to PASS. The P56 version check confirms the
  daemon/mobile/Android/README/RELEASE/release-notes index still agree on
  `0.3.0`; `0.4.0` remains the release-checklist target and no `0.4.0`
  notes file is invented before a release cut. `TestP56WinAndroidAcceptance`
  pins the scripts, generated records, result index and version alignment.
- **P55 0.4.0 release prep**: `scripts/smoke-platforms.sh` (also
  `make smoke-platforms`) scripts the Windows/wintun build-host smoke and the
  Android `arm64` build/vet/test-compile/AAR checks from one entry point and
  writes `dist/platform-smoke-report.{md,json}`. Device items stay explicit:
  W7 and A10 are `BLOCKED`, A8 is `SKIP` unless `--android-emulator` is passed,
  and `--android-serial <serial>` delegates to `scripts/e2e-android.sh`.
  `docs/release-checklist.md` is the 0.4.0 gate covering branch/version, code
  quality, W1–W8/A1–A11 status, artifacts/reproducibility, install/upgrade/
  rollback, docs, tag and post-release steps. The current code version remains
  `0.3.0`; version alignment, release notes and the tag stay NOT RUN until a
  release-cut branch executes them. The P48 CHANGELOG/ROADMAP records dropped
  by an earlier merge are restored so the platform contract tests pass again.
  `TestP55ReleasePrepContract` pins the script, Makefile target, checklist and
  issue #10/#11 status vocabulary.
- **P54 performance baseline refresh**: `docs/benchmarks.md` §23 re-runs the
  Go packet-path matrix, the CLI throughput/RTT/AQM scenarios and the real-TUN
  benchmark on `main` `d2216df` (after P45–P53). The deterministic CLI columns
  (delivery/drop/ECN/`virtual_pps`), RTT adaptive targets and ACK-filter
  accounting are bit-identical to §22; the 8 core Go points land at -6.6% to
  +1.6%, all hot paths stay 0 B/op / 0 allocs/op, real-TUN delivery differs by
  <0.1% and unshaped throughput is 1984.10 Mbit/s. No engine/queue/shaper code
  changed in this window, so this is a no-regression baseline confirmation.
- **P48 Windows smoke revive**: re-ran `scripts/smoke-windows-build.sh` on
  `origin/main` (`d2216df`) after the standalone `p43-win-smoke-impl` /
  `p44-win-smoke-fix` branches were banned from merging. The script, contract
  tests and documentation entry points were already in main, so P48 rebuilt
  the evidence instead of duplicating code: W1–W6/W8 PASS, W7 (real Wintun)
  BLOCKED, Wine SKIP, 23 Windows test binaries, PE32+ amd64 daemon/tunbench,
  and a 4,072,394-byte `tun-cake-0.3.0-windows-amd64.zip`
  (`04c840ccce5afbb44e31719765e41e34977deeb6b0f4d05bf577877ebd1a8a7c`).
  The run and artifact are recorded in `docs/platform-smoke.md`;
  `TestP48WindowsSmokeReviveRecord` pins the branch/commit, report keys,
  artifact digest and the explicit W7 BLOCKED / Wine SKIP status.
- **P47 desktop packaging (Windows/macOS)**: `scripts/build-desktop.sh` wraps
  the reproducible `scripts/release.sh` staging path for the desktop targets
  only (`windows/amd64`, `darwin/amd64`, `darwin/arm64`) and verifies the
  resulting archives before writing `dist/desktop/desktop-manifest.txt` and
  `desktop-manifest.json`. Checks cover required members, PE32+/amd64 headers,
  Mach-O CPU type, `go version -m` readability, `WINDOWS.txt` DLL guidance,
  the absence of `wintun.dll`, and `SHA256SUMS`. `make desktop` and
  `make desktop-check` expose the same entry point; `--os windows|macos`,
  `--check`, `--out`, `--version` and `--targets` keep it usable on a build
  host without an Android SDK. Real Wintun traffic and the macOS data plane
  remain BLOCKED. `.github/workflows/release.yml` verifies the same archives
  with `--check --out dist` and uploads both manifests.
  `TestDesktopPackageContract` pins the script, Makefile, manifest keys and
  documentation.
- **P47 Android emulator E2E on a small disk**: `scripts/e2e-android-emulator.sh`
  gained `--data-image`, `--partition-size` and `--sdcard-size` (plus
  `ANDROID_EMULATOR_DATA_IMAGE`, `ANDROID_EMULATOR_PARTITION_MB`,
  `ANDROID_EMULATOR_SDCARD_MB`). An explicit data image is passed to the
  emulator as `-data`/`-partition-size`/`-sdcard`, and the default free-disk
  floor drops to `partition + 500 MB`; an explicit `--min-free-mb` still wins.
  This let a build host with ~4 GB free boot `ci35` and run the full 8-stage
  critical path (Google ATD x86_64 / Android 15 / SDK 35,
  `traffic_packets=3753`, `reconnect_traffic_packets=1998`). The post-reconnect
  traffic probe in `scripts/e2e-android.sh` now retries up to three times,
  2 s apart, so a transient `VpnService.establish()` settle is not reported as
  a regression; three failures still fail. `TestAndroidEmulatorPreflightFailsFast`
  and `TestAndroidEmulatorE2EContract` pin the options and the retry.
- **P46 Android emulator preflight**: `scripts/e2e-android-emulator.sh` now
  builds the dual-ABI AAR/APK and verifies the `lib/x86_64/libgojni.so` slice,
  then checks the AVD filesystem against a free-disk floor (default 7400 MB,
  `--min-free-mb` / `ANDROID_EMULATOR_MIN_FREE_MB`, `0` disables), **before**
  launching the emulator. A missing ABI or a full disk now fails in seconds
  with the actual free-space number instead of after a partial boot, building
  on P45's bounded `--boot-timeout`. `TestAndroidEmulatorPreflightFailsFast`
  pins the ordering and the guard.
- **P45 Android critical-path contract matrix**: `docs/android-contract.md` and
  `tests/contract/android_contract_matrix_test.go` pin the 8-stage Android
  critical path (SMOKE action → stable logcat token → host-side Go test →
  emulator/real-device status), the four status labels and every referenced
  asset, so script, test and documentation cannot drift independently.
- **P45 platform acceptance report**: `docs/platform-acceptance.md` rolls the
  Windows/wintun and Android/VpnService checks into one page with per-item
  status and evidence. It keeps real Wintun (W7), Doze (A9) and arm64 devices
  (A10) explicit as BLOCKED/NOT RUN; P47 later re-ran the x86_64 emulator (A8)
  with an explicit data image. `TestPlatformAcceptanceReportContract` pins the
  board and the links.
- **P44 Android issue #11 coverage ledger**: `docs/android-e2e.md` records what
  the x86_64 emulator critical path actually covers against issue #11, what is
  still blocked on arm64 hardware/consent/Doze/performance, and the next steps
  (real-device P0, emulator hardening/CI P1, perf + fwdstack P2). The detailed
  runbook stays in `docs/acceptance/android-e2e.md`; platform smoke, install
  smoke, PLATFORMS and the acceptance index link the ledger.
  `tests/contract/android_e2e_status_contract_test.go` keeps the ledger,
  cross-links and status vocabulary from drifting. P44 did not rerun the AVD
  (host had 4.9 GB free vs the 7.4 GB userdata requirement), so the emulator
  PASS evidence remains P42's.
- **P43 Windows automatable smoke checklist**: `scripts/smoke-windows-build.sh`
  now maps W1–W8 to concrete checks. It verifies that the windows/amd64 build
  selects `open_windows.go` + `system_windows.go` and links
  `golang.zx2c4.com/wintun`, pins the module in `go.mod`/`go.sum`, runs the
  host fake-ring/clock/contract suites, inspects both `tun-cake.exe` and
  `tunbench.exe` PE headers, statically checks the PowerShell operator flags
  and metric assertions, and validates the release zip. Results are written to
  `dist/windows-smoke-report.md` and `dist/windows-smoke-report.json`
  (`--json` overrides the path), with `real-wintun` kept explicitly BLOCKED.
  `tests/contract/windows_smoke_impl_contract_test.go` pins the checks and
  documentation.
- **P42 Android emulator critical path**: `scripts/e2e-android-emulator.sh`
  builds a dual-ABI (`android/arm64,android/amd64`) AAR/APK, boots or reuses a
  headless x86_64 AVD, grants the VPN app-op and delegates to
  `scripts/e2e-android.sh` for install → start → tunnel → traffic →
  disconnect → reconnect → fd rebuild → stop. It writes
  `dist/android-emulator-report.md` and is exposed as
  `make android-emulator-e2e`. Verified PASS on Google ATD x86_64 / Android 15
  (SDK 35) with `traffic_packets=3980` and `reconnect_traffic_packets=1997`.
  `tests/contract/android_emulator_contract_test.go` pins the script, Makefile
  entry, shared critical-path tokens and documentation references. arm64
  physical devices, the consent dialog and Doze remain BLOCKED.

### Changed

- **P57 0.4.0 release-candidate finalize**: align `cmd/tun-cake`,
  `mobile/tuncake`, the example app (`versionName=0.4.0`, `versionCode=7`),
  README, PLATFORMS, RELEASE, runbooks, manual, Makefile examples and the
  release checklist on **0.4.0**; add `docs/release-notes/0.4.0.md`, the
  CHANGELOG `[0.4.0]` section and the artifact verification checklist; and
  record the Windows/Android smoke summary in `docs/RELEASE.md`. No config,
  CLI, metric or wire break is introduced; W7 (real Wintun), A9
  (performance/Doze) and A10 (arm64 device) remain `BLOCKED`/`NOT RUN`/
  `BLOCKED`.
- **P58 0.4.0 formal release verification**: `scripts/verify-release-version.sh`
  (`make verify-version`) proves the source tree, `CHANGELOG.md` and release
  artifacts agree on `0.4.0`, then delegates layout/SHA/PE/ABI checks to
  `scripts/verify-release-artifacts.sh`. The Windows acceptance record was
  regenerated on 0.4.0 (`PASS_WITH_BLOCKED`, W7 `BLOCKED`, Wine `SKIP`), the
  Windows checklist/matrix received fresh build-host statuses, and the run is
  recorded in `docs/acceptance/p58-release-040.md`.
  `TestP58ReleaseVerificationContract` pins the script and record. Device
  items W7/A9/A10 keep their `BLOCKED`/`NOT RUN`/`BLOCKED` status.

## [0.3.0] - 2026-12-13

0.3.0 is the first minor release after the 0.2.x patch train. It turns the
Windows/Android **installation** checks into a contract, publishes the 0.3.0
release notes and migration guide, and aligns every version reference on
0.3.0. The data-plane, configuration, CLI, metric and wire contracts stay
compatible with 0.2.2; the migration notes cover the release-train and Android
`versionCode` changes.

### Added

- **P41 platform install-smoke contract**: `docs/platform-install-smoke.md`
  records the Windows zip/`wintun.dll`/elevation steps and the Android
  AAR/APK/`adb install`/VPN-consent steps with explicit PASS/BLOCKED statuses,
  commands, artifact hashes and evidence templates.
  `tests/contract/platform_install_smoke_contract_test.go` pins the document
  structure, status vocabulary, current version/`versionCode`, referenced
  scripts and links from the build smoke doc, release notes and migration
  guide. Real Windows and arm64-device installs remain BLOCKED on this host.
- **P40 platform smoke checklist contract**:
  `tests/contract/platform_smoke_contract_test.go` now guards the P38/P39
  `docs/platform-smoke.md` checklist: required sections, status legend,
  Windows/Android row counts, the W7/A8/A9 blockers, every referenced
  `scripts/...` asset and the named host-side tests must keep existing.
- **0.3.0 release notes and migration guide**:
  `docs/release-notes/0.3.0.md` covers highlights, upgrade/rollback and the
  expected artifact set; `docs/migration-0.3.0.md` documents the breaking
  release-train/version-ordering change (0.3.0 supersedes 1.2.0/1.3.0), the
  Android `versionCode` 5 → 6 bump, archive layout additions and the
  drop-in upgrade from 0.2.2.

### Changed

- **P41 0.3.0 release preparation**: align `cmd/tun-cake`, `mobile/tuncake`,
  the example app (`versionName=0.3.0`, `versionCode=6`), README, PLATFORMS,
  RELEASE, runbooks, manual, Makefile examples and contract tests on **0.3.0**.
  Rebuild and re-check the locally verifiable Windows zip and Android
  AAR/demo APK at 0.3.0, and link the install checklist from the platform
  smoke page, release notes and migration guide. The packaging contract is
  unchanged from 0.2.2.

## [0.2.2] - 2026-12-13

Release-prep patch for the P38/P39 iteration. It adds the Windows/Android
platform smoke checklist, re-runs the locally verifiable checks on 0.2.2 and
prepares the tag flow. The packaging contract is unchanged from 0.2.1.

### Added

- **P38 Windows/Android platform smoke checklist**: `docs/platform-smoke.md`
  records every W-30/W-31 acceptance check with an explicit PASS/BLOCKED
  status, evidence, locally reproducible commands and the conditions needed to
  unblock real Windows/Wintun and Android device runs. The CI branch filters
  are documented so a `p*` branch is not mistaken for a native Windows result.
- **P36 vendored dependency drift gates**: the P31 tracekit pin is now enforced
  automatically. `.github/workflows/ci.yml` gains a `vendored-tracekit` job that
  checks out `medivhc/tracekit`, prefers the `v<VERSION>` tag and falls back to
  the commit in `third_party/tracekit/UPSTREAM`, then runs
  `scripts/check-vendored-tracekit.sh` byte-for-byte (including
  `internal/tkwire`). `ci.yml` also runs on `p*-*` branches so iteration work
  cannot skip the gate. `scripts/release-checklist.sh` gains a `vendor-pin`
  check that warns on hosts without a tracekit checkout and fails on drift;
  `--strict` requires the checkout so a release cannot skip the byte compare.
  `tests/contract/vendor_gate_contract_test.go` pins the gate wiring itself.
- **P35 documentation link contract**:
  `tests/contract/docs_links_contract_test.go` walks every Markdown file and
  rejects relative links to missing files and `#fragment` links that do not
  match a GitHub-style heading anchor, including duplicate-heading `-1`/`-2`
  suffixes and explicit `<a name>`/`<a id>` anchors. Fenced code, inline code,
  HTML comments, vendored sources and build output are skipped, and external
  links are never fetched. `docs/ROADMAP.md` iteration headings were also
  reconciled with `main` (P32/P33 no longer call themselves current).

### Changed

- **P39 user-journey README and scenario examples**: reorganize the README
  around install → first run → core scenarios → Windows/Android/macOS access →
  troubleshooting, keep the platform/trace/release contracts intact, and add
  runnable configs under `examples/` for uplink shaping, low-latency voice,
  AQM-only bufferbloat control and per-host fairness. The release payload and
  its checklist now include `examples/`, so the packaged README links resolve.
  No daemon, CLI, config-schema or wire-format change.
- **P39 0.2.2 release preparation**: align `cmd/tun-cake`, `mobile/tuncake`,
  the example app (`versionName=0.2.2`, `versionCode=5`), README, release
  notes, runbooks and manual on 0.2.2; add `docs/release-notes/0.2.2.md` and a
  tag-flow rehearsal in `docs/RELEASE.md §3.12`; re-run the locally verifiable
  `docs/platform-smoke.md` items (host build/vet/test, Windows cross-build and
  zip, Android cross-build, AAR and demo APK) and record the new artifact
  versions and sizes.
- **P37 release regression**: merge the P35 docs-link contract and P36
  vendored-tracekit gate into `p37-release-iter`, then re-run the release gate
  on version **0.2.1**: `bash -n` (12 scripts), `gofmt`, `go build ./...`,
  `go vet ./...`, `go test -count=1 ./...` (24 packages) and the static
  `release-checklist.sh` tarball/SHA256/manifest checks. `vendor-pin` warns on
  this host because no tracekit checkout is present; the CI
  `vendored-tracekit` job remains the hard byte-for-byte gate. Evidence:
  `docs/RELEASE.md §3.11`.
- **P34 release documentation anchors**: fix the README, user-manual index and
  quickstart links to `deployment.md` so they point at the current
  `7.1 真实 TUN 冒烟 / 发布验收脚本` heading instead of a stale fragment that
  fell back to the top of the page. P35 turns this into a contract test.
- **P33 post-release documentation sync**: add
  `docs/release-notes/0.2.1.md` plus an index, link the notes from README,
  RELEASE and the user manual, and record the 0.2.1 upgrade/rollback steps in
  `docs/ops.md §3.1.1`. Version references were re-audited (the `1.3.0`
  strings in `docs/acceptance/p29-win-smoke.md` are historical evidence and
  are now labelled as such); the stale `1.3.1` override examples moved to
  `0.2.2`. `tests/contract/release_notes_contract_test.go` pins the notes
  file and links to the `main.go` version.

## [0.2.1] - 2026-12-13

Patch release for the P29-P31 platform and release iteration. It adds Android
stream-loss/reconnect acceptance and Windows build/packaging smoke,
re-baselines the throughput, RTT and AQM numbers on the current `main`, and
syncs the vendored tracekit to v0.3.0. The daemon, Android facade, example app
and user docs all move to 0.2.1.

### Added

- **P29 Android connection / stream-loss / reconnect E2E (issue #11)**:
  `Tuncake.disconnect()` models a lost `VpnService` fd while keeping the
  supervisor alive; `Rebuild(newFd)` recovers the data path and clears the
  outage error. `scripts/e2e-android.sh` now drives
  Start → Traffic → Disconnect → Traffic (`forwarded=false`) → Reconnect → Traffic
  (`forwarded=true`) → Rebuild → Stop, with `--no-reconnect` to skip the new
  phase. Host coverage: `mobile/tuncake.TestReconnectAfterStreamLoss` and
  `TestDisconnectReconnectLifecycle` use socketpairs instead of a device.
  Stale source/sink errors from a replaced device generation are suppressed so
  a reconnect does not surface a permanent `last_error`.
- **P28 vendored tracekit sync (issue #13)**: `third_party/tracekit` is now the
  upstream v0.2.0 library source instead of the stale v0.1.0 copy, with a
  `VERSION` pin and a matching `version.go`.
  `tests/contract/tracekit_vendored_version_test.go`
  asserts `tracekit.Version == VERSION`, keeps the local `replace` directive and
  checks the README names the same tag; `scripts/check-vendored-tracekit.sh`
  (`make vendor-check`) compares every vendored `.go` file byte-for-byte with
  the pinned upstream tag when a tracekit checkout is available.
- **P27 Android E2E acceptance (issue #11)**: `scripts/e2e-android.sh` now
  drives the exported demo smoke actions through the full critical path —
  service start, `tunnel ready`, automatic traffic generation with a
  `traffic probe complete ... forwarded=true` assertion on the engine packet
  counter, `statusJSON` readability, fd rebuild and clean stop. Only the first
  VPN consent dialog remains manual. Stable logcat tokens are pinned by
  `tests/contract/platform_contract_test.go`.
- **Host-side Android critical-path test**: `TestServiceCriticalPath` covers the
  same start → fd tunnel → frame round-trip → `statusJSON` counter → stop path
  on Linux with a socketpair standing in for the VpnService fd, so CI exercises
  the equivalent Go data path without a device.
- **Android E2E acceptance docs**: `docs/acceptance/android-e2e.md` records the
  per-phase pass criteria, evidence template, reproducible host commands and
  the current blocker (the P27 runner has no Android SDK/NDK or adb device), and
  `android/README.md` / `docs/PLATFORMS.md` link to it. Real-device execution
  is still pending and is not reported as a device PASS.
- **P29 Windows build/packaging smoke**: `scripts/smoke-windows.ps1` runs the
  native no-driver build/vet/key-test/`-version` checks and asserts that a
  missing `wintun.dll` produces the documented non-zero error.
  `scripts/smoke-windows-build.sh` cross-compiles windows/amd64, compiles every
  test binary, checks PE32+/amd64 headers, executes the tests under Wine when
  available, and verifies the Windows release zip (`SHA256SUMS`, manifest,
  scripts, `WINDOWS.txt`, no bundled DLL). The Windows zip now ships
  `scripts/smoke-windows.ps1`, `scripts/e2e-windows.ps1` and `WINDOWS.txt`; the
  release checklist and CI validate them. Evidence:
  `docs/acceptance/p29-win-smoke.md`. `make windows-smoke` exposes the
  build-host flow; `release.sh`/`release-checklist.sh`
  now use `go env GOHOSTOS/GOHOSTARCH` for the host smoke-run decision, so a
  shell with `GOOS=windows` no longer tries to execute the Windows `.exe` on
  the Linux build host.

### Changed

- **P31 tracekit v0.3.0 sync (issue #13)**: `third_party/tracekit` is now the
  upstream v0.3.0 library source (from tracekit `main`), replacing v0.2.0. The
  vendored package includes the pluggable `Backend`/`Sink` API and
  `internal/tkwire`; existing emit/query calls stay source-compatible and the
  NDJSON event schema remains `v:1`. `VERSION`, `version.go`, the vendored
  README and the operator docs (README, RUNBOOK, manual/observability) all say
  v0.3.0. `UPSTREAM` records the synced commit because the `v0.3.0` tag was not
  published yet; `scripts/check-vendored-tracekit.sh` verifies against the tag
  when present and otherwise against that commit, recursively including
  `internal/tkwire`.
- **P30 performance baseline refresh**: `docs/benchmarks.md` §22 re-runs the
  Go packet-path matrix, the CLI throughput/RTT/AQM scenarios and the real-TUN
  benchmark on `main` `f4da1b6` (W-10/W-12/P26). A same-host interleaved A/B
  against `aaee07b` shows no measurable per-packet regression (overlapping
  points are -0.1% to -11.0%). The deterministic CLI A/B records the W-12
  bulk-flow trade-off: 100 flows at 10 Mbit/s move p50 from 614.8 ms to 5.1 ms
  (p99 3.139 s to 2.941 s, delivery -3.6%), while 32 flows at 1500 B move p99
  from 454.8 ms to 1.101 s as a documented follow-up. Real-TUN delivery and RSS
  stay within 0.1% of §21.4.
- Version is now **0.2.1** across `cmd/tun-cake`, the Android facade
  (`mobile/tuncake`), the example app (`android/app/build.gradle.kts`),
  `README.md`, `docs/RELEASE.md`, the runbooks and the user manual. Android
  `versionCode` moves to 4 for the patch package.
- **P32 0.2.1 patch release drill**: align the daemon, mobile facade, example
  app and user docs on 0.2.1, then run `scripts/release-checklist.sh` with the
  Android SDK/NDK present to produce the Linux/macOS/Windows archives and the
  Android AAR. The drill verifies `SHA256SUMS`/manifest, the Windows PE32+
  headers and zip layout (no bundled `wintun.dll`), and the packaged
  `tun-cake -version`. Evidence: `docs/RELEASE.md §3.9`.

## [0.2.0] - 2026-12-13

Release-engineering release for the P26 observability cut. It unifies every
version reference on 0.2.0, turns the packager into a one-command `make dist`
flow that produces Linux, macOS, Windows and Android artifacts, verifies that
the locally runnable binaries start, and publishes the set from CI. It also
folds in the P23-P26 platform/contract/observability work and the W-10 TUN
frame statistics landed since 1.2.0.

### Added

- **W-32 publish engineering**: `make dist` now wraps `scripts/release.sh`
  and builds `linux/{amd64,arm64}`, `darwin/{amd64,arm64}` and
  `windows/amd64` archives plus an optional Android `arm64` AAR in one run.
  Every archive shares one layout (daemon, `tunbench`, README/CHANGELOG, the
  docs tree, example configs and the operator scripts). The packager
  smoke-runs the host-compatible daemon (`-version`), checks cross-built
  binaries with `go version -m`, and records `dist/SHA256SUMS` plus
  `dist/release-manifest.txt` for the whole set. `Makefile` also exposes
  `make release-check` and `make clean`.
- **P26 connection-level observability**: `stats.Snapshot` and `/status` now
  expose a `connections` object (`new`/`closed`/`abnormal`) backed by
  `tun_cake_connections_total{event=...}`. A new event is a new row or a new
  generation after `-conn-timeout` expiry; closed is a clean idle timeout or
  idle row reuse; abnormal is a row displaced while packets were still queued
  (set-associative way collision). Runtime JSONL `conntrack` rows carry the
  same three counters, and the metric/status names are pinned by contract
  tests.
- **W-15 release engineering**: `scripts/release.sh` now builds Linux
  `tar.gz`, Windows `zip` (`.exe` binaries) and an Android `arm64` AAR in one
  run, records every artifact in `SHA256SUMS`/`release-manifest.txt`, and
  supports `ANDROID=auto|1|0` plus `ANDROID_TARGETS`. `.github/workflows/release.yml`
  builds the full set on tags (`v*`) or manual dispatch and uploads it with
  `actions/upload-artifact`.
- **W-10 TUN frame statistics**: the Linux, fd (Android) and Wintun backends
  now keep lock-free rx/tx packet, byte and error counters (`tunio.FrameStats`,
  `StatsDevice`); `engine.Runner` attaches them to every published snapshot as
  `tun_frames`, and `/status` plus `/metrics`
  (`tun_cake_tun_{rx,tx}_{packets,bytes,errors}_total`) expose them without
  entering the data path. Counters are cumulative per device and reset when a
  session rebuild creates a new device.
- **P25 contract and platform acceptance prep**: added
  `tests/contract/platform_contract_test.go` (README/PLATFORMS matrix, Windows
  and Android CI jobs, backend build tags, acceptance assets), public
  `OpenFD` and Wintun/Android boundary contracts, and a
  `session.Options.Source/Sink` injection contract for the fwdstack path.
  Added `scripts/e2e-android.sh` and
  `docs/acceptance/platform-acceptance.md` with Windows/Android evidence
  templates; the runbook is linked from `docs/PLATFORMS.md`.
- **P24 ops docs**: audited `docs/manual/quickstart.md` and
  `docs/manual/deployment.md` against the real `scripts/e2e-tun.sh` flow
  (root-only preflight, `acceptance` alias, `E2E_*` defaults and measured
  output; added the missing `E2E_ECN_PACKET_BYTES`), and added
  `docs/manual/ops-runbook.md` with TUN permission/netns triage, buffer-budget
  math, and AQM/ECN/`rtt_auto` tuning recipes. The runbook is linked from
  `README.md`, the manual index, `docs/ops.md` and `docs/RUNBOOK.md`.
- **P23 cross-platform acceptance**: a platform matrix in `README.md`, a
  reviewed Windows/Android build path in `docs/PLATFORMS.md` (including the
  corrected fd-backend rationale and renumbered Windows sections), and minimal
  smoke tests for the Wintun packet loop and the Android fd→engine→fd path.
  `mobile/tuncake` is now built only for linux/android so `GOOS=windows
  go build ./...` stays green after the W-31 merge.
- **W-31 Android support (preview)**: `tunio.OpenFD` wraps a
  `VpnService.establish()` descriptor with raw IP framing (no packet-info or
  vnet header), a non-blocking duplicate so `Close` interrupts `Read`, and an
  `io.ErrShortBuffer` guard tied to the configured MTU. `internal/session`
  supervises Engine/Runner generations across `rebuild`/suspend/resume without
  losing the parsed configuration, and exposes source/sink factories for a
  future fwdstack forwarding path. `mobile/tuncake` is the gomobile facade
  (`start`/`rebuild`/`stop`/`statusJSON`) used by the minimal `android/`
  VpnService demo, and `.github/workflows/android.yml` builds and compiles all
  tests for `android/arm64`. `docs/PLATFORMS.md` documents the platform matrix,
  framing, lifecycle, performance measurement and limitations.
- `docs/manual/troubleshooting.md`: a deployment triage guide covering
  startup/permission failures, runtime throughput/loss/latency symptoms, JSON
  log recipes, a metric interpretation table, and a trace event/field
  cross-check against `internal/trace/kit.go`.
- `tests/contract/metrics_contract_test.go` (P14): freezes the `/metrics`
  family names, TYPE/HELP, enum labels, queue-depth/drop-ratio math,
  cumulative RTT histogram buckets and `/status` JSON fields.
- `configs/grafana/` and `configs/prometheus/` are now linked from the
  troubleshooting and observability guides.
- `docs/ROADMAP.md`: delivered phases, the P16 goal checklist and next-step
  candidates.
- `scripts/user-acceptance.sh` (P16): real-TUN user stories `call` (voice
  priority under bulk download), `fair` (three-client fairness) and `bloat`
  (CoDel latency bound under 1.2× overload), with automatic assertions and a
  markdown report. The script is also shipped in release tarballs.
- `docs/acceptance/`: acceptance method, thresholds, measured 1.2.0 results
  and known limitations.
- `scripts/release.sh` / `release-checklist.sh` now package and verify
  `scripts/user-acceptance.sh`.
- `docs/benchmarks.md` §20 (P20): re-ran the §1–§11 memory data-plane
  benchmarks, the §16 1/8/64/256 connection gradient, §12 real-TUN matrix and
  §17 release gate on `main` `aaee07b`, with item-by-item deltas and a root
  cause for the P11 overflow-heap cost. `bench/README.md` and
  `scripts/bench-tun.sh` now document snapshot-based drop accounting and the
  post-P11 limit-enforced overload semantics.
- **P17 RTT adaptation (opt-in `-rtt-auto` / `rtt_auto`)**: a per-tin EWMA of
  the enqueue→dequeue sojourn (alpha=1/8, first sample initialises) now drives
  Cobalt `target`/`interval`. When the smoothed RTT proxy exceeds the static
  target, `target = max(baseTarget²/BaseDelay, baseTarget/4)` and `interval`
  scales down but never below `2*target`; it restores the static pair once the
  delay drops. Default off so the kernel-parity static derivation is
  unchanged. The estimate is exposed as `base_delay_ns` in `status` and
  `tun_cake_tin_base_delay_seconds` in `/metrics`.
- ACK filter byte accounting: `ack_drop_bytes` in global/tin/flow status and
  `tun_cake_ack_dropped_bytes_total` / `tun_cake_tin_ack_dropped_bytes_total`
  in `/metrics`, reconciled against the dropped ACK lengths.
- `bench/cmd/tun-cake-bench -mode=rttadaptive` and `bench.RunRTTAdaptiveScenario`:
  deterministic static-vs-adaptive comparison; `TestRTTAdaptiveAB`,
  `TestP17RTTAdaptiveIntegration` and the extended ACK A/B test pin the
  latency/delivery tradeoff. Measured numbers are in `docs/benchmarks.md` §18.
- `internal/aqm/rtt.go`: `RTTEstimator` and `AdaptiveTarget` unit tests.
- Runtime JSONL export (`-export-json`, `-export-interval`): a non-blocking
  writer appends one structured record per interval with cumulative counters,
  interval deltas, queue depth/backlog, engine sojourn/latency, drop-reason
  attribution, connection-table size and per-tin DRR allocation. Records carry
  the tracekit session `trace_id`, and each write emits a `runtime.export`
  event so snapshots can be aligned with `queue.*`/`flow.*` traces. The writer
  is unit-tested for deltas, throttling, counter resets, queue-drop backpressure
  and option validation; schema and rotation guidance are in
  `docs/manual/observability.md` §3.

- `docs/ops.md` (P21): a day-to-day operations handbook with a five-minute
  triage table, key metric/drop-reason caveats, PromQL and alert starting
  points, plus upgrade and rollback procedures.
- **W-30 Windows/wintun data plane**: `internal/tunio/open_windows.go` creates
  or reuses a Wintun adapter, starts an 8 MiB ring session and hides it behind
  the existing `tunio.Device` interface. `internal/tunio/wintun.go` pins the
  one-IP-packet-per-read/write boundary (no `IFF_NO_PI` prefix, no GSO) and
  treats a full send ring as a silent drop. Windows `clock.SystemClock` now
  maps `QueryPerformanceCounter` to monotonic `Timestamp` nanoseconds.
  `docs/PLATFORMS.md`, `.github/workflows/ci.yml` (windows/amd64 build,
  cross-compile and VirtualClock/full tests) and the optional
  `scripts/e2e-windows.ps1` smoke script document and verify the port.
  Wall-clock benchmark tests now tolerate virtualized hosts whose QPC tick
  cannot resolve a sub-millisecond run.
- **W-12 AQM hardening**: deterministic coverage for already-CE ECN verdicts
  (AQ-05b), the full BLUE rise/fall cycle (AQ-12), the `mtu_time*bulk_flows`
  drop guard (AQ-13), and an engine-level new-flow burst test. `flowset` now
  seeds a newly active flow with one host-scaled DRR quantum (design §5.4)
  instead of zero, so it remains sparse for its initial burst instead of being
  promoted to bulk on the first dequeue.

### Changed

- `internal/tunio`'s wireguard adapter (and its unit tests) is now built only
  for `linux || windows`. Darwin release builds therefore skip the 2021-era
  `golang.org/x/net/ipv6` linked by `wireguard/tun` (which no longer links on
  current Go) and keep the explicit `ErrUnsupported` TUN path; CI cross-compiles
  `darwin/arm64` to keep this honest.
- Version is now **0.2.0** across `cmd/tun-cake`, the Android facade
  (`mobile/tuncake`), the example app (`android/app/build.gradle.kts`),
  `README.md`, `docs/RELEASE.md`, the runbooks and the user manual. The
  1.2.0 package remains the historical baseline for the benchmark and
  acceptance numbers.
- `scripts/release.sh` defaults to `linux/amd64 linux/arm64 darwin/amd64
  darwin/arm64 windows/amd64` plus an Android AAR when the SDK is available.
  macOS/Linux artifacts are `tar.gz`, Windows artifacts are zip archives with
  `.exe` binaries; `SHA256SUMS` now covers tarballs, zips and the AAR.
- The default release documentation now lists the Linux, macOS, Windows and
  Android outputs, `make dist`, and the CI artifact workflow instead of
  Linux-only tarballs.

### Fixed

- W-12: `Engine.Dequeue` now passes the resident bulk-flow count to
  `Cobalt.ShouldDrop`; previously the `sojourn > 2*mtu_time*bulk_flows` term
  was disabled by a hard-coded zero.
- Removed the stale `docs/RUNBOOK.md` claim that `limit` is only a calculated
  value; P11 enforces `limit`/`bufferLimit` on enqueue. `troubleshooting.md`
  now quotes the actual `/dev/net/tun` and MTU-permission errors and documents
  the netns-mismatch symptom (a daemon started outside the TUN's namespace
  silently creates a second device).
- README no longer claims the per-tin sojourn fields are always `0`; they are
  driven by the P13 RTT histogram.
- Corrected the trace event tables to list the actual `kv` fields, split
  enqueue vs dequeue, and document the startup/session/error events.
- Noted that `third_party/tracekit` is library-only, so the query CLI must be
  built from the tracekit repository.

## [1.2.0] - 2026-12-12

Release-engineering release. It folds P11 GA hardening (24-hour soak, limit
enforcement, leak fixes), P12's concurrent benchmark matrix and P13's
queue/loss/latency observability into one cut, and adds the W-16 one-click
release gate: a `buffer` acceptance scenario, a scripted RUNBOOK drill and an
automated pre-release checklist.

### Added

- `/metrics` now exposes `tun_cake_queue_depth_packets`,
  `tun_cake_queue_depth_bytes`, cumulative `tun_cake_drop_ratio` /
  `tun_cake_aqm_drop_ratio`, per-tin `tun_cake_tin_queued_packets` and
  `tun_cake_tin_drop_ratio`, plus the `tun_cake_rtt_seconds` /
  `tun_cake_tin_rtt_seconds` sojourn histograms with 100µs..5s buckets.
- `tun_cake_tin_avg_delay_seconds` / `peak_delay_seconds` are now wired from
  the in-engine sojourn histogram instead of being permanently zero.
- `configs/grafana/tun-cake-dashboard.json`: importable Grafana dashboard
  covering health, throughput, queue depth, RTT quantiles, drop reasons and
  per-tin views.
- `configs/prometheus/tun-cake-alerts.yml`: alerting rules for availability,
  stale snapshots, drop ratio, queue backlog, sojourn quantiles and
  classifier hit ratio.
- `internal/stats/histogram.go`: allocation-free fixed-bucket histogram with
  cumulative snapshots and per-tin merge helpers.
- **One-click RUNBOOK drill** in `scripts/runbook-drill.sh`: config rejection,
  status/flows, `/healthz` + `/metrics` + `/status`, overload observability,
  stale-socket recovery, SIGTERM shutdown and restart-with-saved-config, with
  a markdown report (`dist/runbook-drill-report.md`).
- **Automated release checklist** in `scripts/release-checklist.sh`: git state,
  version/CHANGELOG/docs consistency, shell syntax, `gofmt`, build, vet, test,
  tarball contents/checksums/manifest, and optional real-TUN acceptance,
  RUNBOOK drill and quick soak. It writes
  `dist/release-checklist-report.md`.
- `scripts/e2e-tun.sh buffer`: P11 limit enforcement under a small `-limit`
  with AQM disabled; the queue must produce buffer drops, stay near the packet
  limit and drain. `acceptance` now runs `shape rtt ecn buffer`.
- **24-hour soak automation** in `scripts/soak-tun.sh`: real TUN inside a
  throw-away network namespace, phased load (warmup / steady / overload /
  burst / buffer / idle / reconnect), `quick` (~2 min) and `full` (24 h)
  profiles, periodic RSS / VmHWM / fd / thread / flow / backlog / snapshot-age
  sampling to JSONL, restart cycles, idle-expiry and buffer-limit checks.
- **`docs/SOAK.md`**: soak methodology, pass/fail thresholds, leak triage and
  the full release checklist.
- **Accelerated integration tests** in `tests/integration/soak_test.go`:
  flow churn stays bounded and `Runner` start/stop does not leak goroutines.
- `-limit`/bufferLimit enforcement: `internal/overflow` max-heap tracks flow
  backlog; `Engine.trimBuffer` drops from the longest queue and reports
  `buffer` drops.
- `internal/control.NewHTTPServer` with `ReadHeaderTimeout`, `ReadTimeout`,
  `WriteTimeout`, `IdleTimeout` and `MaxHeaderBytes`.

### Changed

- Version is now **1.2.0**; `main.go`, `CHANGELOG.md`, `README.md`,
  `docs/RELEASE.md`, `docs/RUNBOOK.md`, `docs/manual/*` and the release
  examples share one version.
- The release acceptance set is now `shape rtt ecn buffer`; `ackfilter`
  remains an optional fifth scenario.
- Release tarballs now ship `soak-tun.sh`, `runbook-drill.sh` and
  `release-checklist.sh` in addition to the acceptance and benchmark scripts.
- `NewRunner` sizes the read-buffer pool from the configured MTU instead of
  always reserving 64 KiB per buffer; unknown MTU keeps the protocol maximum.
- Metrics HTTP server uses the hardened constructor and per-connection
  timeouts.

### Fixed

- **DRR livelock / shutdown hang**: under many bulk flows behind one host the
  per-host quantum divisor could shrink the effective quantum to ~0, so
  `SelectFlow` rotated the whole list without ever finding a positive deficit
  and a single dequeue pinned a core. The selector now caps the scan at the
  resident flow count + 1 and force-serves the head; `Charge` clamps the
  negative deficit so forced service cannot wrap int32.
- **Shutdown latency under overload**: the runner checks `ctx.Done()` per
  packet instead of per batch, so SIGTERM is honoured promptly.
- **RSS amplification**: 64 KiB per read buffer × the ingress queue dominated
  memory on a 1500-byte link; buffer sizing now follows the MTU.

### Tests

- `internal/engine/bufferlimit_test.go` (byte/packet caps),
  `internal/engine/runner_pool_test.go` (MTU-sized pool),
  `internal/drr/drr_test.go::TestSelectFlowBoundedUnderHostOverload`,
  `internal/control/http_test.go::TestHTTPServerHasConnectionTimeouts`.

## [1.1.0] - 2026-12-12

Release-engineering and end-to-end acceptance release. It merges the W-15
data-plane tuning, the P8 contract tests and the P9 engine/CLI split, and folds
the throughput / RTT-adaptive / AQM scenarios into one acceptance script.

### Added

- **One-click acceptance** in `scripts/e2e-tun.sh`:
  - `shape` measures throughput against the configured shaper.
  - `rtt` verifies diffserv4 per-tin target/interval derivation and the
    `-interval` / `-rtt` alias.
  - `ecn` verifies AQM CE marking under ECT(0) overload.
  - `acceptance` is an alias for `shape rtt ecn`; `ackfilter` remains an
    optional fourth scenario.
- **P8 contract tests** for the TUN, classify, AQM and conntrack boundaries
  (`tests/contract`).
- `tun-cake help version` and `version` in the help command list.
- Release docs now cover installing from a tarball on a host without a Go
  toolchain.

### Changed

- **W-15 merged into the mainline.** The Runner hot path is allocation-free in
  the steady state, DRR++ and the ACK filter have measured A/B results, and
  per-tin Cobalt parameters derived from rate/RTT are exposed in `status`.
- **P9 refactor.** `internal/engine` is split into accounting / derive /
  snapshot helpers and the CLI query code lives in `cmd/tun-cake/query.go`.
- Version is now **1.1.0**; `CHANGELOG.md`, `README.md`, `docs/RELEASE.md`,
  `docs/RUNBOOK.md`, `docs/manual/*` and the release examples share one
  version and no longer pin stale commit hashes.
- `scripts/e2e-tun.sh` defaults to the three-scenario acceptance set and prints
  a single `PASS [acceptance]` summary.

### Fixed

- Stale `0.13.0` / `main@...` version references in the quickstart, RUNBOOK and
  release notes.
- P9 tests adapted to W-15's intrusive flow lists and value-typed TCP info.
- Tarball documentation now points at the shipped acceptance script and the
  no-Go smoke/benchmark path.

## [1.0.0] - 2026-12-12

First production-oriented release. It consolidates the W-10…W-14 data plane,
the P1–P6 hardening/documentation/benchmark work merged into `main`, and the
release packaging added by P7.

### Added

- **Data plane**
  - TUN frame I/O with IPv4/IPv6 parsing and a pooled packet buffer.
  - CAKE set-associative flow table with triple / dual-srchost / dual-dsthost /
    hosts flow modes and 1024 queues per tin.
  - Cobalt AQM (CoDel + BLUE) with ECN CE marking and the CAKE drop state
    machine.
  - DRR++ scheduling with per-tin deficits, sparse/bulk/decaying flow rotation
    and host-load-aware quantum.
  - Diffserv `besteffort` / `diffserv3` / `diffserv4` / `diffserv8` /
    `precedence` tin layouts using the kernel DSCP tables.
  - Global + per-tin token-bucket shaper with RTT-derived target/interval and
    per-tin quantum.
  - CAKE-style TCP ACK filter (`none` / `filter` / `aggressive`) wired after
    enqueue.
- **Operations**
  - JSON configuration file with strict key/type validation; precedence is
    defaults < file < CLI flags.
  - Unix-socket control plane: `status`, `flows` and config snapshots, with
    table/JSON output.
  - Prometheus `/metrics`, `/healthz` and `/status` HTTP endpoints.
  - `log/slog` text/JSON logging and tracekit NDJSON tracing
    (`flow.new`, `flow.close`, `ack.filter`, `queue.*`, `runner.error`).
  - Connection tracking in the CAKE flow table with idle retention.
- **Testing and benchmarks**
  - Deterministic virtual-clock integration and contract tests.
  - Real-TUN end-to-end smoke test in throw-away network namespaces.
  - `scripts/bench-tun.sh`: real-TUN throughput, one-way p99 latency, queue
    drops, daemon RSS and binary size, plus a machine-readable results file.
- **Release packaging**
  - `CHANGELOG.md`, `scripts/release.sh` and `docs/RELEASE.md` (packaging,
    versioning and the clean-room verification record).
  - Static `linux/amd64` and `linux/arm64` tarballs with `SHA256SUMS` and a
    `release-manifest.txt` containing version, commit and Go version. Each
    tarball ships both `bin/tun-cake` and `bin/tunbench`, the full docs tree,
    and the `e2e-tun.sh` / `bench-tun.sh` scripts so smoke tests and benchmarks
    run without a Go toolchain.

### Changed

- Version is now overridable at build time with
  `-ldflags "-X main.version=..."`; the default is `1.0.0`.
- `docs/benchmarks.md` §12 records the P5/P7 real-TUN baseline including
  throughput, latency, daemon memory and the host specification.

### Fixed

- Release builds are reproducible with `-trimpath` and no cgo
  (`CGO_ENABLED=0`).
- Documentation cross-references for the quickstart, RUNBOOK and benchmark
  sections now match the shipped CLI and scripts.

### Known limitations

- Single Engine goroutine and primarily single-direction shaping; this is not
  a full forwarding gateway.
- `-limit` is accounted but not yet enforced, so sustained overload can grow
  the backlog. See `docs/benchmarks.md` §12.4.
- Per-tin `avg_delay` / `peak_delay` and the RTT histogram are engine-internal
  sojourn proxies, not end-to-end TCP RTT.
- The unshaped userspace ceiling on the benchmark host is about 2.0 Gbit/s at
  1200 B UDP; production capacity depends on CPU, packet size and direction.
