# V05-04 trace export golden corpus

Fixed v0.5 format and aggregation fixtures for `tun-cake trace export`.
Design baseline: [`docs/design/v05-m0.md`](../../../../../docs/design/v05-m0.md)
§4.2–§4.4. Contract record:
[`docs/acceptance/p76-v05-04-trace-export-golden.md`](../../../../../docs/acceptance/p76-v05-04-trace-export-golden.md).

## Layout and update

- Inputs: `../input/tracekit-1.ndjson`, `../input/tracekit-2.ndjson` (traced
  in filename order of `tracekit.Files`).
- Each case has `<case>.<format>.golden` and `<case>.<format>.cmd` recording
  the fixed arguments (`trace export ...`).
- `manifest.json` records the vendored tracekit version (`0.5.0`) and the
  SHA-256 of every input file. CI fails before golden comparison if the
  version or input digest drifts.
- Ordinary `go test` is read-only. Regenerate explicitly only:
  `V05_GOLDEN_UPDATE=1 go test ./tests/contract -run TestP76LocalV0504GoldenCorpus -count=1`
  or `go test ./tests/contract -run TestP76LocalV0504GoldenCorpus -update-v05-golden`
  from the repository root. Both rewrite `.golden` files from the freshly
  built binary; review the diff before committing.

## Normalization rules (explicit allow-list)

Comparison is byte-for-byte by default. The harness only applies the
allow-list from design §4.3, and documents every rule here:

1. **Newlines**: normalize CRLF/CR to LF only for fixtures rewritten by
   Windows Git `core.autocrlf`; the export itself always emits LF.
2. **Trailing newline**: normalize exactly one trailing `\n` at the end of
   the comparison. Interior blank lines are never ignored.
3. **Timestamps**: no renaming or timezone relaxation; `ts` is compared as
   emitted (UTC RFC3339Nano) and `ts_ns` must match exactly. Fixture `ts`
   values are fixed, not generated at runtime.
4. **File order**: no sorting in the harness; `tracekit.Files` filename order
   and line order are already reflected in the golden bytes.
5. **Empty result**: only `json-array` empty output may treat `[]` and
   `[]\n` as the single trailing-newline rule above; `csv` still has its
   header and `logfmt` is empty.
6. **Test paths**: stderr/temp paths are not part of golden comparison;
   only stdout is compared.

Disallowed: dropping fields, sorting kv/`group` order differently from
tracekit, rounding numbers, dropping `parent`, case-folding `level`,
ignoring bad-line differences, or ignoring `--limit` truncation.
Aggregation output fixes `agg,field,group_by,group,value,events,samples,skipped`,
nearest-rank `p95`, value-desc/group-asc order and `--top` truncation.
