# tun-cake
Userspace CAKE qdisc (fq_codel+DRR shaper) implemented at the TUN layer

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
| `-trace-level` | `info` | minimum level (`trace`/`debug`/`info`/`warn`/`error`) |

Every line carries `trace`, `span` and `parent` ids. The session root span id is
printed at startup as `tun-cake: trace 0x...`. Emitted categories:

| event | level | source |
| --- | --- | --- |
| `session.start`, `session.stop` | info | daemon lifecycle |
| `queue.enqueue` | info | engine ingress |
| `queue.dequeue` | info | engine egress (with sojourn) |
| `queue.drop` | warn | Cobalt/BLUE drop (with reason) |
| `queue.mark` | info | ECN CE marking |
| `queue.empty` | info | flow drained / Cobalt state transition |
| `runner.error` | error | TUN source read, sink write or dequeue failures |

Query the stream with the tracekit CLI (from the tracekit repository):

```bash
go build -o /tmp/tracekit ./cmd/tracekit
/tmp/tracekit query --dir ./out --event 'queue.*' --level warn
/tmp/tracekit stats --dir ./out --by event --top 10
```

`tracekit.Emit` uses a pre-allocated ring and a background writer, so emitting
an event never blocks the engine goroutine; when the ring is full events are
dropped and counted by `Tracer.Stats()`.
