# tun-cake 0.5.0 migration notes

- **From**: 0.4.0
- **To**: 0.5.0
- **Breaking changes**: none in configuration, existing CLI defaults, control
  socket, metric names, trace event vocabulary or tracekit NDJSON schema.
- **Release notes**: [release-notes/0.5.0.md](release-notes/0.5.0.md)
- **Install / upgrade / rollback**: [platform-install-smoke.md](platform-install-smoke.md)
- **Version-ordering background**: [migration-0.3.0.md](migration-0.3.0.md)

## What changes

0.5.0 completes the v0.5 trace work packages. Existing 0.4.0 deployments keep
the same data-plane behavior, default trace behavior, configuration schema and
NDJSON event vocabulary; the new surface is additive and opt-in.

| Item | 0.4.0 | 0.5.0 | Action |
|---|---|---|---|
| Daemon version | `0.4.0` | `0.5.0` | Replace the binary and restart |
| Android `versionCode` | 7 | 8 | `adb install -r` upgrades in place |
| Android `versionName` | `0.4.0` | `0.5.0` | Rebuild/consume the 0.5.0 AAR |
| Config schema | — | — | No change |
| Existing CLI defaults | trace capacity `32768`, flush `100ms` | unchanged | No action |
| New CLI flags | — | `-trace-capacity`, `-trace-flush` (opt-in tuning) | Defaults preserve 0.4.0 behavior |
| New subcommand | — | `tun-cake trace export` (`--dir`/`--file`/`--runtime`, formats, aggregation) | Read-only, no daemon restart required |
| Metrics / event vocabulary | `tun_cake_*` / 16 trace events | same plus add-only `tun_cake_trace_*` | Update dashboards only if you want trace cache panels |
| Vendored tracekit | pre-tag `0.3.0` library snapshot | upstream tag `v0.5.0` library snapshot | No external CLI dependency; no wire schema change |

### New trace flags and observability

- `-trace-capacity` default `32768` (`0`=default, `1…1048576`, rounded up to a
  power of two). 32768 preallocates about 11.25 MiB, 65536 about 22.5 MiB and
  the `1<<20` startup cap about 360 MiB on linux/amd64 (fixed 360 B slots).
- `-trace-flush` default `100ms` (`1ms…10s`; non-zero values below `1ms` clamp
  to `1ms` with a warning).
- Environment overrides `PLTN_TUNCAKE_TRACE_CAPACITY` /
  `PLTN_TUNCAKE_TRACE_FLUSH` remain available and explicit CLI values win.
- `status` gains a `trace` object and `/metrics` gains `tun_cake_trace_*`
  counters/gauges. `-trace-dir ""` is memory-only: zero disk usage and no
  background flush goroutine.

### Read-only export

`tun-cake trace export` reads files without modifying them:

```bash
tun-cake trace export --dir ./out --last 10m --level warn
tun-cake trace export --dir ./out --event 'queue.*' --format csv -o queue.csv
tun-cake trace export --dir ./out --agg p95 --agg-field dur --group-by event --top 5
tun-cake trace export --runtime ./runtime.jsonl --trace 0x10 --last 10m --format csv
```

`--runtime FILE` is a separate `tun-cake.runtime/v1` JSONL input and is never
mixed with tracekit `.ndjson` scans. Existing `.ndjson` consumers are
unaffected.

## Upgrade steps

1. Verify the artifact against `SHA256SUMS` and `release-manifest.txt`.
2. Linux/macOS: replace `bin/tun-cake` and `bin/tunbench`, restart the daemon,
   then run `tun-cake -version` (expected `0.5.0`).
3. Windows: stop the daemon, replace `bin\tun-cake.exe` and
   `bin\tunbench.exe`, keep the matching `wintun.dll`, then run
   `tun-cake.exe -version`.
4. Android: consume the 0.5.0 AAR, rebuild the demo APK, and install with
   `adb install -r`; the `versionCode` bump (7 → 8) allows an in-place upgrade.
5. Optional: add `-trace-capacity`/`-trace-flush` only if the defaults do not
   fit the event rate or disk budget; update dashboards to consume the new
   `tun_cake_trace_*` metrics.

## Rollback

Keep the previous 0.4.0 binaries/AAR before upgrading. Linux/macOS restore the
old binaries and restart. Windows restores the old `.exe` files. Android
requires `adb install -d` for the older APK because `versionCode` decreases
(8 → 7). VPN consent may need to be granted again after a rollback or data
clear. Trace flags absent from 0.4.0 are simply ignored when reverting the
binary; NDJSON written by 0.5.0 remains readable because the event vocabulary
and schema are unchanged.

## Version ordering

The 0.x rule still applies: `0.5.0` is the next release after `0.4.0` by date
but sorts below the historical `1.2.0` / `1.3.0` train as a plain
semantic-version number. Use tags, release dates or an explicit allow-list;
do not sort versions numerically. See
[migration-0.3.0.md](migration-0.3.0.md) for the full explanation.

## tracekit re-pin

`third_party/tracekit` moves from the pre-tag `0.3.0` library snapshot to the
upstream tag `v0.5.0` commit `2b84863672e6506101ecdc40b175b30f8fccb9f3`.
The vendored copy remains **library-only** (no `cmd/tracekit`); tun-cake's
`trace export` subcommand is the supported read path. The change is additive
for tun-cake: existing V05-04 golden outputs and V05-05 golden-runtime outputs
match byte-for-byte, and `scripts/check-vendored-tracekit.sh` is the drift
gate.

## Platform blockers

0.5.0 does not change target-device status: W7 (Windows real Wintun), A9
(Android performance/Doze) and A10 (Android arm64 device) remain
`BLOCKED`/`NOT RUN`/`BLOCKED`. Linux remains GA; Windows/Wintun and Android
VpnService are preview deliverables. See
[release-checklist.md](release-checklist.md),
[acceptance-windows.md](acceptance-windows.md) and
[acceptance-android.md](acceptance-android.md).
