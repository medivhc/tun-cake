# V05-05 runtime JSONL golden corpus

Fixed v0.5 runtime JSONL batch-export fixtures for
`tun-cake trace export --runtime`. Design baseline:
[`docs/design/v05-m0.md`](../../../../../docs/design/v05-m0.md) §3.4/§4/§5.
Contract record:
[`docs/acceptance/p77-v05-05-runtime-jsonl.md`](../../../../../docs/acceptance/p77-v05-05-runtime-jsonl.md).

## Layout and update

- Input: `../runtime/input/runtime-1.jsonl` (`tun-cake.runtime/v1` lines with
  ordinary rows, a `counter_reset` + `sequence_gap` row, and a new `trace_id`
  session restarting at `sequence=1`).
- Each case has `<case>.<format>.golden` and `<case>.<format>.cmd` recording
  the fixed arguments (`trace export --runtime ...`).
- `manifest.json` records the schema (`tun-cake.runtime/v1`) and the SHA-256 of
  every input file. CI fails before golden comparison if the digest drifts.
- Ordinary `go test` is read-only. Regenerate explicitly only:
  `V05_RUNTIME_GOLDEN_UPDATE=1 go test ./tests/contract -run TestP77LocalV0505RuntimeGoldenCorpus -count=1`
  or `go test ./tests/contract -run TestP77LocalV0505RuntimeGoldenCorpus -update-v05-runtime-golden`
  from the repository root. Both rewrite `.golden` files from the freshly
  built binary; review the diff before committing.

## Normalization rules (explicit allow-list)

Comparison is byte-for-byte by default. The harness only applies the same
allow-list as the V05-04 corpus:

1. **Newlines**: normalize CRLF/CR to LF only for fixtures rewritten by
   Windows Git `core.autocrlf`; the export itself always emits LF.
2. **Trailing newline**: normalize exactly one trailing `\n` at the end of
   the comparison. Interior blank lines are never ignored.
3. **Timestamps**: no timezone relaxation; `ts` is compared as emitted (UTC
   RFC3339Nano) and `ts_ns` must match exactly. Fixture `ts` values are fixed.
4. **File order**: no sorting in the harness; filename-sorted runtime input
   order and line order are already reflected in the golden bytes.
5. **Empty result**: only `json-array` empty output may treat `[]` and `[]\n`
   as the single trailing-newline rule above; `csv` still has its header and
   `logfmt` is empty.
6. **Test paths**: stderr/temp paths are not part of golden comparison;
   only stdout is compared.

Disallowed: dropping or reordering fields, changing the CSV header, reordering
nested JSON object keys, rounding numbers, dropping `counter_reset`,
`sequence_gap` or `sequence_missing`, ignoring bad-line differences, or
ignoring `--limit` truncation. Aggregation output fixes
`agg,field,group_by,group,value,events,samples,skipped`, nearest-rank `p95`,
value-desc/group-asc order and `--top` truncation.
