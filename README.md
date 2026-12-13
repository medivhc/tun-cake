# tun-cake
Userspace CAKE qdisc (fq_codel+DRR shaper) implemented at the TUN layer

> 第一次使用？先看 [docs/manual/quickstart.md](docs/manual/quickstart.md)。

## Platforms

The shaping/AQM/scheduling code is platform-independent. Platform differences
live in `internal/tunio` (device backend), `internal/clock` (monotonic clock)
and the process that creates the TUN interface.

| Platform | Arch | Status | TUN backend | Build / entry point |
|---|---|---|---|---|
| Linux | amd64 / arm64 | GA (0.2.1) | `wireguard/tun` + `/dev/net/tun` | `go build ./cmd/tun-cake` |
| macOS | amd64 / arm64 | W-32 package only | `tunio.Open` returns `ErrUnsupported` | `make dist` (cross-compiled) |
| Windows | amd64 | W-30 preview | Wintun session via `wintun.dll` | `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o bin/tun-cake.exe ./cmd/tun-cake` |
| Android | arm64 | W-31 preview | `VpnService.establish()` fd + `tunio.OpenFD` | `scripts/build-android-aar.sh` then `(cd android && ./gradlew :app:assembleDebug)` |
| Android | armv7 / x86 | unverified | same fd path | cross-compile only |
| Other | — | unsupported | `tunio.Open` returns `ErrUnsupported` | — |

- **Windows (W-30 preview)**: native Wintun packet session
  (`internal/tunio/wintun.go`) and a QueryPerformanceCounter-based monotonic
  clock. Needs an elevated process and a `wintun.dll` matching the binary
  architecture next to `tun-cake.exe`.
- **Android (W-31 preview)**: attaches to the fd returned by
  `VpnService.establish()` through `tunio.OpenFD`; the fd path has no
  packet-info header and no vnet header. `internal/session` rebuilds the
  engine when Android replaces the fd.
- **macOS (W-32 package)**: `make dist` cross-compiles `darwin/amd64` and
  `darwin/arm64` archives so the CLI and tunbench can be built and started on
  macOS. There is still no macOS TUN backend (`tunio.Open` returns
  `ErrUnsupported`), so the daemon cannot pass traffic until a utun backend
  lands.

See [docs/PLATFORMS.md](docs/PLATFORMS.md) for the support matrix, framing,
MTU, lifecycle/rebuild, cross-compile CI, Windows installation and the
fwdstack composition interface. [android/README.md](android/README.md) covers
the minimal demo app; real Windows/Android acceptance steps and the evidence
template live in
[docs/acceptance/platform-acceptance.md](docs/acceptance/platform-acceptance.md).
The Android critical path (service start → tunnel → traffic forwarding →
stream loss → reconnect → rebuild → stop), host-side equivalent tests and the
current device-environment blocker are in
[docs/acceptance/android-e2e.md](docs/acceptance/android-e2e.md).


## Status and connection tracking

With `-run`, the daemon publishes an immutable engine snapshot over a Unix
socket once per second. Query commands read that snapshot, so they never block
or race the packet path:

```bash
# terminal 1
sudo ./tun-cake -run -tun cake0 -rate 100000000 -socket ./out/tun-cake.sock

# terminal 2
./tun-cake status
./tun-cake status -json
./tun-cake flows -active -sort qlen -limit 20
./tun-cake flows -state bulk -json
./tun-cake flows -hash 0x89abcdef
```

Run `./tun-cake help` for the subcommand overview and daemon flags, or
`./tun-cake status -h` / `./tun-cake flows -h` for query flags.
`./tun-cake version` prints the version.

`status` reports global/tin counters, queue drops, ECN marks and the
classification hit rate. The hit rate is
`classify_hits / (classify_hits + classify_misses)`, where a hit means a packet
reused an existing flow-table entry and a miss allocated a new one.

`flows` is the connection-table query. It reuses CAKE's set-associative flow
table instead of maintaining a second conntrack map. Rows show the flow hash,
DRR state, queue length/backlog, per-flow drops and ECN marks, packet/byte
totals, idle time and the most recent five-tuple. Idle rows are retained for
`-conn-timeout` (default `30s`, `0` disables retention). In host-based flow
modes several five-tuples can share one hash, so the tuple is descriptive; use
the hash for exact queue filtering.

Both commands support `-format table|json` and `-json`. The control socket
defaults to `./out/tun-cake.sock`; an empty `-socket` disables the control
plane. See [docs/manual/cli.md](docs/manual/cli.md) for all fields, sort keys
and exit codes.

## Configuration, logging and metrics

The daemon now accepts a JSON config file. Precedence is **built-in defaults <
file < explicit flags**, so a file can hold the site defaults and a flag can
override one value for a test:

```bash
sudo ./tun-cake -run -config configs/tun-cake.example.json
sudo ./tun-cake -config /etc/tun-cake/config.json -rate 200000000
```

Unknown keys, bad types and invalid enums/durations fail at startup instead of
silently keeping a default. The example file documents every supported key.

Process logs use `log/slog` and go to stderr:

```bash
sudo ./tun-cake -run -log-level debug          # text (default)
sudo ./tun-cake -run -log-format json          # JSON for log shippers
```

Set `-metrics-listen` to expose read-only Prometheus metrics and health checks
(disabled by default):

```bash
sudo ./tun-cake -run -metrics-listen 127.0.0.1:9090
curl -s 127.0.0.1:9090/metrics | head
curl -s 127.0.0.1:9090/healthz
```

`/metrics` exports global/per-tin counters, queue depth, drop ratios and RTT
sojourn histograms; the per-tin `avg`/`peak` delay fields are fed by that
histogram (they are engine-internal sojourn, not end-to-end TCP RTT).
`-rtt-auto` additionally feeds a per-tin EWMA of that sojourn back into the
Cobalt target/interval: when the smoothed RTT proxy exceeds the static target,
the controller tightens both within `[target/4, target]` and restores them when
the delay drops. It is off by default so the kernel-parity static behaviour is
unchanged; `tun_cake_tin_base_delay_seconds` exposes the estimate.
`/healthz` returns 503 until the first engine snapshot; `/status` returns the
same JSON as `tun-cake status -json`. Details and a scrape example are in
[docs/manual/observability.md](docs/manual/observability.md); configuration
keys are in
[docs/manual/configuration.md](docs/manual/configuration.md). For metric
semantics, alert thresholds and the latency/drop/backlog decision trees, see
[docs/RUNBOOK.md](docs/RUNBOOK.md); for startup failures, log recipes and
metric interpretation, see
[docs/manual/troubleshooting.md](docs/manual/troubleshooting.md). The
day-to-day triage table, key metric caveats and upgrade/rollback steps are
collected in [docs/ops.md](docs/ops.md); TUN permission/namespace traps,
buffer-budget math and AQM tuning recipes are in
[docs/manual/ops-runbook.md](docs/manual/ops-runbook.md).

For file-based collection without Prometheus, `-export-json <path>` appends a
structured JSON object every `-export-interval` (default: `-stats-interval`):

```bash
sudo ./tun-cake -run -export-json /var/lib/tun-cake/runtime.jsonl -export-interval 5s
```

Each line carries cumulative counters plus interval deltas, queue depth,
enqueue-to-dequeue latency, drop reasons, connection-table size and per-tin DRR
allocation. Writes happen on a separate goroutine so a stalled disk drops
samples instead of blocking the packet path. The schema and rotation notes are
in [docs/manual/observability.md §3](docs/manual/observability.md#3-运行时-jsonl-导出).

## Real TUN smoke test

`scripts/e2e-tun.sh` exercises the real data plane inside throw-away network
namespaces. The release acceptance set is `shape`, `rtt`, `ecn` and `buffer`:

- `shape` — UDP overload: delivered rate matches `-rate` (±20%), the queue
  builds and drains, and ingress never overflows;
- `rtt` — diffserv4 per-tin target/interval derivation: a lower-rate tin gets a
  larger target/interval, and changing `-interval`/`-rtt` moves the whole set
  (with `-rtt-auto`, the smoothed RTT proxy tightens the pair under overload);
- `ecn` — ECT(0) overload with ECN on: CoDel CE-marks packets (`ecn_marks > 0`)
  instead of tail-dropping them;
- `buffer` — P11 `-limit` enforcement with AQM off: the queue hits buffer drops
  instead of growing without bound, stays near the packet limit, and drains;
- `ackfilter` — optional fifth scenario: crafted pure TCP ACKs are dropped as
  superseded (`ack_drops > 0`) and fewer ACKs are delivered.

```bash
go build -o bin/tun-cake ./cmd/tun-cake
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh acceptance  # shape rtt ecn buffer
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh ecn         # one scenario
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh ackfilter   # optional
```

The host routing table is untouched and everything is removed on exit. See
[docs/manual/deployment.md](docs/manual/deployment.md#71-真实-tun-冒烟--发布验收脚本) for
the assertion details and tunables.

### User-facing acceptance (P16)

`scripts/user-acceptance.sh` turns the same real-TUN path into three product
stories and writes `dist/user-acceptance-report.md`:

- `call` — a DSCP-EF voice flow keeps low sojourn while a bulk download
  saturates the uplink;
- `fair` — three client hosts sharing one uplink get comparable delivered
  bytes while all are backlogged;
- `bloat` — a 1.2× overloaded uplink with CoDel keeps engine sojourn bounded,
  with all loss attributed to AQM rather than the buffer limit.

```bash
go build -o bin/tun-cake ./cmd/tun-cake
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/user-acceptance.sh call bloat
```

Method, thresholds and measured results live in
[docs/acceptance/README.md](docs/acceptance/README.md). Latency is the in-engine
enqueue→dequeue sojourn (the RTT proxy), not end-to-end TCP RTT.
### Manual Linux TUN walkthrough

To see the same path without the script, create a throw-away network namespace
and TUN device on Linux:

```bash
go build -o bin/tun-cake ./cmd/tun-cake

sudo ip netns add cake-lab
sudo ip netns exec cake-lab ip link set lo up
sudo ip netns exec cake-lab ip tuntap add dev cake0 mode tun
sudo ip netns exec cake-lab ip link set cake0 mtu 1500 up
sudo ip netns exec cake-lab ip addr add 10.10.0.1/24 dev cake0

# terminal 1: daemon reads/writes cake0; the control socket lives on the host
sudo ip netns exec cake-lab ./bin/tun-cake -run -tun cake0 \
  -rate 8000000 -socket /tmp/tun-cake-lab.sock -trace-dir ""

# terminal 2: send synthetic UDP into the TUN, then read the counters
sudo ip netns exec cake-lab python3 - <<'PY'
import socket, time
s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
payload = b"x" * 1200
for _ in range(2000):
    s.sendto(payload, ("10.10.0.2", 9999))
    time.sleep(0.0005)
PY
./bin/tun-cake status -socket /tmp/tun-cake-lab.sock
./bin/tun-cake flows -socket /tmp/tun-cake-lab.sock -active

# cleanup: Ctrl-C terminal 1, then
sudo ip netns del cake-lab
```

The daemon is an in-place qdisc: it reads from `cake0` and writes back to the
same device (bring-up topology), so this example validates classification,
queueing, shaping and counters, not end-to-end forwarding. The script above
automates the same setup and adds throughput/RTT/ECN/limit assertions; the
mixed bulk/sparse integration test is in
[tests/integration/w15_e2e_test.go](tests/integration/w15_e2e_test.go).

For throughput, one-way p99 latency and queue-drop measurements on the same
kind of TUN + veth topology, use the benchmark script:

```bash
sudo BENCH_REPEATS=3 BENCH_DURATION=6 BENCH_LAT_DURATION=10 \
  scripts/bench-tun.sh
```

It uses iperf3 for throughput and `scripts/tunbench` for timestamped UDP
latency, and reports medians from the daemon's `/status` counters. Results and
caveats live in [docs/benchmarks.md](docs/benchmarks.md) §12.

## Long-run stability

`scripts/soak-tun.sh` runs the real TUN data plane inside a throw-away network
namespace with phased load, restart cycles and periodic RSS / fd / thread /
flow / backlog sampling. `quick` is the per-merge gate; `full` is the 24-hour
release gate:

```bash
sudo scripts/soak-tun.sh                              # ~2 min, quick
sudo SOAK_PROFILE=full SOAK_DURATION=3600 scripts/soak-tun.sh  # 1 h shortened full
sudo SOAK_PROFILE=full scripts/soak-tun.sh            # 24 h release gate
```

Pass/fail thresholds, leak triage and the release checklist are in
[docs/SOAK.md](docs/SOAK.md). `KEEP=1` keeps the summary, JSONL samples and
daemon log.

## One-click release gate

`scripts/runbook-drill.sh` runs the operational paths from
[docs/RUNBOOK.md](docs/RUNBOOK.md) in a throw-away namespace and writes a
markdown report: bad config rejection, `status`/`flows`, HTTP observability,
overload counters, stale-socket recovery, SIGTERM shutdown and restart with a
saved config.

`scripts/release-checklist.sh` automates the mechanical release checks: git
state, version/CHANGELOG/docs consistency, the vendored tracekit pin, shell
syntax, `gofmt`, build, vet, test, tarball contents/checksums/manifest, and
optionally real-TUN acceptance, the RUNBOOK drill and the quick soak. The
`vendored-tracekit` CI job runs the same byte-for-byte comparison against
upstream, so a drifted `third_party/tracekit` copy fails before merge. Both
scripts are also shipped in the release tarball.

```bash
scripts/release-checklist.sh                 # static + packaging checks
sudo scripts/release-checklist.sh --full     # acceptance + drill + tarball
sudo scripts/release-checklist.sh --all      # adds the quick soak
sudo scripts/runbook-drill.sh                # just the RUNBOOK drill
```

Reports are written to `dist/release-checklist-report.md` and
`dist/runbook-drill-report.md`.

## Release

The current release is **0.2.1**; see
[docs/release-notes/0.2.1.md](docs/release-notes/0.2.1.md) for the release
notes and upgrade steps, [CHANGELOG.md](CHANGELOG.md) for the feature list and
known limitations, and [docs/RELEASE.md](docs/RELEASE.md) for the packaging
and clean-room verification record. Build reproducible Linux, macOS, Windows
and Android artifacts with one command:

```bash
make dist
# dist/tun-cake-0.2.1-linux-amd64.tar.gz
# dist/tun-cake-0.2.1-linux-arm64.tar.gz
# dist/tun-cake-0.2.1-darwin-amd64.tar.gz
# dist/tun-cake-0.2.1-darwin-arm64.tar.gz
# dist/tun-cake-0.2.1-windows-amd64.zip
# dist/tun-cake-0.2.1-android-arm64.aar   (when ANDROID_HOME is set)
# dist/SHA256SUMS, dist/release-manifest.txt
```

`make dist` wraps `scripts/release.sh`; `make release-check` runs the
pre-release gate and `make clean` removes `dist/` and `out/`. Linux/macOS
tarballs and Windows zips contain `bin/tun-cake[.exe]`, `bin/tunbench[.exe]`,
`README.md`, `CHANGELOG.md`, the full `docs/` tree, example configs, and
`scripts/{e2e-tun,bench-tun,soak-tun,runbook-drill,release-checklist,user-acceptance}.sh`.
The Android artifact is the gomobile AAR consumed by the example app. The
packager starts the host-compatible daemon (`-version`) and validates every
cross build with `go version -m` before writing the checksums. The version is
injected at build time (`-ldflags "-X main.version=..."`) and reported by
`tun-cake -version` and the control-plane `/status`. Set `VERSION`, `TARGETS`,
`ANDROID=auto|1|0` or `OUT` to override the defaults. Release artifacts are
not committed; the manifest records the commit, Go version and SHA-256 of
every artifact. CI (`.github/workflows/release.yml`) uploads the same set on
`v*` tags and manual dispatch.

Run the packaged acceptance and benchmark scripts without a Go toolchain:

```bash
cd dist && sha256sum -c SHA256SUMS
tar -xzf tun-cake-0.2.1-linux-amd64.tar.gz
cd tun-cake-0.2.1-linux-amd64
sudo install -m 0755 bin/tun-cake /usr/local/bin/tun-cake
sudo TUNCAKE_BIN=$PWD/bin/tun-cake scripts/e2e-tun.sh acceptance
sudo TUNCAKE_BIN=$PWD/bin/tun-cake TUNBENCH_BIN=$PWD/bin/tunbench \
  BENCH_REPEATS=3 scripts/bench-tun.sh
```

## Tracing

The daemon wires the fleet-wide [`tracekit`](https://github.com/medivhc/tracekit)
library into the packet path. With `-run`, events are written as NDJSON under
`./out` by default:

```bash
sudo ./tun-cake -run -tun cake0 -rate 100000000
ls ./out/tracekit-*.ndjson
```

Flags:

| flag | default | meaning |
| --- | --- | --- |
| `-trace-dir` | `./out` | NDJSON directory; empty string keeps events in memory only |
| `-trace-level` | `info` | minimum level (`trace`/`debug`/`info`/`warn`/`error`/`fatal`) |

Every line carries `trace`, `span` and `parent` ids. The session root span id is
logged at startup as `msg="trace session started" trace_id=0x...`. Emitted
categories:

| event | level | source |
| --- | --- | --- |
| `session.start`, `session.stop` | info | daemon lifecycle |
| `queue.enqueue` | info | engine ingress |
| `queue.dequeue` | info | engine egress (with sojourn) |
| `queue.drop` | warn | Cobalt/BLUE drop (with reason) |
| `queue.mark` | info | ECN CE marking |
| `queue.empty` | info | flow drained / Cobalt state transition |
| `tin.select` | debug | DRR++ tin selection |
| `flow.new` | info | connection entered the flow table |
| `flow.close` | info | connection queue drained |
| `ack.filter` | info | redundant TCP ACK filtered (drop accounting) |
| `runner.error` | error | TUN source read, sink write or dequeue failures |
| `session.error` | error | runner stopped with a non-cancel error |
| `engine.error` | error | engine construction failed at startup |
| `control.error` | error | control-plane listen/serve failed |
| `metrics.error` | error | metrics listener failed |
| `runtime.export` | debug/warn/error | runtime JSONL record written, the write failed, or startup failed |

The full per-event field list (including `sojourn`/`age` in nanoseconds and the
`flow`/`tin` labels) is tabulated in
[docs/manual/troubleshooting.md §7](docs/manual/troubleshooting.md#7-trace-接入点核对).
Query the stream with the tracekit CLI. The copy vendored in `third_party/`
is **library-only** and pinned to tracekit **v0.3.0** (see
`third_party/tracekit/VERSION`), so build the CLI from a
[tracekit](https://github.com/medivhc/tracekit) checkout (or install a released
binary) rather than from this repository:

```bash
go build -o /tmp/tracekit ./cmd/tracekit
/tmp/tracekit query --dir ./out --event 'queue.*' --level warn
/tmp/tracekit stats --dir ./out --by event --top 10
```

`tracekit.Emit` uses a pre-allocated ring and a background writer, so emitting
an event never blocks the engine goroutine; when the ring is full events are
dropped and counted by `Tracer.Stats()`.
