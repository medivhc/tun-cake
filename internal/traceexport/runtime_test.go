package traceexport

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/runtimeexport"
	"github.com/medivhc/tun-cake/internal/stats"
	tk "medivhc/tracekit"
)

func runtimeTestRecord(seq uint64, traceID uint64, at time.Time, packets uint64) runtimeexport.Record {
	rec := runtimeexport.Record{
		Schema:           runtimeexport.Schema,
		Timestamp:        at,
		Sequence:         seq,
		Version:          "0.4.0",
		ExportIntervalNS: int64(time.Second),
		Global:           stats.CounterSnapshot{Packets: packets, Bytes: packets * 64},
		Queue:            runtimeexport.QueueRecord{DepthPackets: 2, DepthBytes: 300},
		Drops:            runtimeexport.DropRecord{Total: packets / 10},
	}
	if traceID != 0 {
		rec.TraceID = fmt.Sprintf("%#x", traceID)
	}
	return rec
}

func runtimeTestLine(t *testing.T, rec runtimeexport.Record) string {
	t.Helper()
	raw, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func writeRuntimeFixture(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "runtime.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRuntimeBuildValidation(t *testing.T) {
	clock := fixedNow
	valid := Options{Runtime: []string{" runtime.jsonl "}, Now: clock}
	p, err := Build(valid)
	if err != nil {
		t.Fatalf("runtime build: %v", err)
	}
	if len(p.RuntimeFiles) != 1 || p.RuntimeFiles[0] != "runtime.jsonl" || p.Format != FormatJSONArray || p.Filter.Dir != "" {
		t.Fatalf("runtime plan = %+v", p)
	}

	p, err = Build(Options{Runtime: []string{"b.jsonl,a.jsonl", "a.jsonl"}, Agg: "sum", Now: clock})
	if err != nil {
		t.Fatalf("runtime agg build: %v", err)
	}
	if strings.Join(p.RuntimeFiles, ",") != "a.jsonl,b.jsonl" {
		t.Fatalf("runtime files = %v", p.RuntimeFiles)
	}
	if p.AggField != RuntimeDefaultAggField {
		t.Fatalf("runtime default agg field = %q", p.AggField)
	}

	cases := []struct {
		name string
		opts Options
		want string
	}{
		{"empty runtime set", Options{RuntimeSet: true}, "--runtime: file path must not be empty"},
		{"empty runtime slice", Options{Runtime: []string{" "}}, "--runtime: file path must not be empty"},
		{"stdin", Options{Runtime: []string{"-"}}, `--runtime "-" is not supported`},
		{"mixed dir", Options{Dir: "./out", Runtime: []string{"x.jsonl"}}, "--runtime cannot be combined"},
		{"mixed file", Options{Files: []string{"x.ndjson"}, Runtime: []string{"x.jsonl"}}, "--runtime cannot be combined"},
		{"event", Options{Runtime: []string{"x.jsonl"}, Event: "queue.*"}, "--event is not supported with --runtime"},
		{"level", Options{Runtime: []string{"x.jsonl"}, Level: "warn"}, "--level is not supported with --runtime"},
		{"span", Options{Runtime: []string{"x.jsonl"}, Span: "0x1"}, "--span is not supported with --runtime"},
		{"kv", Options{Runtime: []string{"x.jsonl"}, KV: []string{"k=v"}}, "--kv is not supported with --runtime"},
		{"group by level", Options{Runtime: []string{"x.jsonl"}, Agg: "count", GroupBy: "level"}, "--group-by: unknown"},
		{"group empty kv", Options{Runtime: []string{"x.jsonl"}, Agg: "count", GroupBy: "kv:"}, "--group-by"},
		{"agg field no agg", Options{Runtime: []string{"x.jsonl"}, AggField: "x", AggFieldSet: true}, "--agg-field requires --agg"},
		{"empty agg field", Options{Runtime: []string{"x.jsonl"}, Agg: "sum", AggFieldSet: true}, "--agg-field: field name must not be empty"},
		{"top no group", Options{Runtime: []string{"x.jsonl"}, Agg: "count", Top: 1}, "--top requires --group-by"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.opts.Now == nil {
				tc.opts.Now = clock
			}
			_, err := Build(tc.opts)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Build(%+v) error = %v, want %q", tc.opts, err, tc.want)
			}
		})
	}

	p, err = Build(Options{Runtime: []string{"x.jsonl"}, Trace: "16", From: "2026-12-19T10:00:00Z", To: "2026-12-19T11:00:00Z", Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	if p.Filter.Trace == nil || *p.Filter.Trace != 16 || p.Filter.Since.IsZero() || p.Filter.Until.IsZero() {
		t.Fatalf("runtime common filters = %+v", p.Filter)
	}
}

func TestRuntimeDecodeAndSequenceContinuity(t *testing.T) {
	base := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	lines := []string{
		runtimeTestLine(t, runtimeTestRecord(1, 0x10, base, 100)),
		runtimeTestLine(t, runtimeTestRecord(2, 0x10, base.Add(time.Second), 150)),
		runtimeTestLine(t, runtimeTestRecord(4, 0x10, base.Add(2*time.Second), 10)),
		runtimeTestLine(t, runtimeTestRecord(1, 0x20, base.Add(3*time.Second), 20)),
		runtimeTestLine(t, runtimeTestRecord(2, 0x20, base.Add(4*time.Second), 35)),
	}
	// Counter reset is preserved from the source record.
	reset := runtimeTestRecord(4, 0x10, base.Add(2*time.Second), 10)
	reset.CounterReset = true
	lines[2] = runtimeTestLine(t, reset)
	path := writeRuntimeFixture(t, lines...)

	files, err := normalizeRuntimeFiles([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	var rows []*RuntimeRow
	if err := scanRuntime(files, tk.QueryFilter{}, func(row *RuntimeRow) error {
		rows = append(rows, row)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 {
		t.Fatalf("rows = %d, want 5", len(rows))
	}
	if rows[0].SequenceGap || rows[1].SequenceGap || rows[3].SequenceGap || rows[4].SequenceGap {
		t.Fatalf("unexpected gaps: %+v", []bool{rows[0].SequenceGap, rows[1].SequenceGap, rows[3].SequenceGap, rows[4].SequenceGap})
	}
	gap := rows[2]
	if !gap.SequenceGap || gap.SequenceMissing != 1 || !gap.CounterReset || gap.TimeNS != base.Add(2*time.Second).UnixNano() {
		t.Fatalf("gap/reset row = %+v", gap)
	}
	if rows[3].Sequence != 1 || rows[3].TraceID != "0x20" || rows[4].Sequence != 2 {
		t.Fatalf("new trace session = %+v / %+v", rows[3], rows[4])
	}

	for _, bad := range []struct {
		line string
		want string
	}{
		{`{not json}`, "decode runtime JSONL"},
		{`{"schema":"other","ts":"2026-12-19T10:00:00Z","sequence":1}`, "schema"},
		{`{"schema":"tun-cake.runtime/v1","sequence":1}`, "missing ts"},
		{`{"schema":"tun-cake.runtime/v1","ts":"2026-12-19T10:00:00Z"}`, "missing sequence"},
		{`{"schema":"tun-cake.runtime/v1","ts":"2026-12-19T10:00:00Z","sequence":1,"export_interval_ns":-1}`, "export_interval_ns"},
		{`{"schema":"tun-cake.runtime/v1","ts":"2026-12-19T10:00:00Z","sequence":1,"trace_id":"nope"}`, "trace_id"},
	} {
		if _, err := decodeRuntimeLine([]byte(bad.line)); err == nil || !strings.Contains(err.Error(), bad.want) {
			t.Fatalf("decodeRuntimeLine(%s) error = %v, want %q", bad.line, err, bad.want)
		}
	}
}

func TestRuntimeFormatsAndFilters(t *testing.T) {
	base := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	path := writeRuntimeFixture(t,
		runtimeTestLine(t, runtimeTestRecord(1, 0x10, base, 100)),
		runtimeTestLine(t, runtimeTestRecord(2, 0x10, base.Add(time.Second), 150)),
		"{"+"not-json}",
		runtimeTestLine(t, runtimeTestRecord(1, 0x20, base.Add(2*time.Second), 20)),
	)

	plan, err := Build(Options{Runtime: []string{path}, Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	var jsonOut bytes.Buffer
	if err := Export(&jsonOut, plan); err == nil || !strings.Contains(err.Error(), "runtime.jsonl:3") {
		t.Fatalf("bad line error = %v", err)
	}
	if jsonOut.Len() != 0 {
		// Buffered json-array header is not flushed on scan failure.
		if bytes.Contains(jsonOut.Bytes(), []byte("]")) {
			t.Fatalf("failed json-array was terminated: %q", jsonOut.String())
		}
	}

	skipPlan, _ := Build(Options{Runtime: []string{path}, SkipBad: true, Format: FormatJSONArray, Now: fixedNow})
	var out bytes.Buffer
	if err := Export(&out, skipPlan); err != nil {
		t.Fatal(err)
	}
	var rows []RuntimeRow
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
		t.Fatalf("json-array: %v\n%s", err, out.String())
	}
	if len(rows) != 3 || rows[0].Sequence != 1 || rows[1].Sequence != 2 || rows[2].TraceID != "0x20" {
		t.Fatalf("json rows = %+v", rows)
	}
	if rows[0].Global.Packets != 100 || rows[0].Schema != runtimeexport.Schema || rows[0].TimeNS != base.UnixNano() {
		t.Fatalf("row fields = %+v", rows[0])
	}
	if !strings.Contains(out.String(), `"schema":"tun-cake.runtime/v1","ts":"2026-12-19T10:00:00Z","ts_ns":1797674400000000000,"sequence":1`) {
		t.Fatalf("json field order changed:\n%s", out.String())
	}

	csvPlan, _ := Build(Options{Runtime: []string{path}, SkipBad: true, Format: FormatCSV, Now: fixedNow})
	out.Reset()
	if err := Export(&out, csvPlan); err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(strings.NewReader(out.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 4 || strings.Join(records[0], ",") != strings.Join(runtimeCSVHeader, ",") {
		t.Fatalf("csv header/rows = %v", records)
	}
	if records[1][0] != runtimeexport.Schema || records[1][1] != "2026-12-19T10:00:00Z" || records[1][3] != "1" || records[1][9] != "0" {
		t.Fatalf("csv row = %v", records[1])
	}

	logPlan, _ := Build(Options{
		Runtime: []string{path}, SkipBad: true, Format: FormatLogfmt,
		Trace: "16", From: "2026-12-19T10:00:01Z", To: "2026-12-19T10:00:01Z",
		Now: fixedNow,
	})
	out.Reset()
	if err := Export(&out, logPlan); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], " sequence=2 ") || !strings.Contains(lines[0], " trace_id=0x10 ") || !strings.Contains(lines[0], " ts=2026-12-19T10:00:01Z ") {
		t.Fatalf("filtered logfmt = %q", out.String())
	}

	limitPlan, _ := Build(Options{Runtime: []string{path}, Limit: 2, Now: fixedNow})
	out.Reset()
	if err := Export(&out, limitPlan); err != nil {
		t.Fatal(err)
	}
	var limited []RuntimeRow
	if err := json.Unmarshal(out.Bytes(), &limited); err != nil || len(limited) != 2 {
		t.Fatalf("limit rows=%d err=%v", len(limited), err)
	}

	// Empty result shapes mirror trace export.
	emptyPlan, _ := Build(Options{Runtime: []string{path}, SkipBad: true, From: "2030-01-01T00:00:00Z", Now: fixedNow})
	for _, tc := range []struct{ format, want string }{
		{FormatJSONArray, "[]\n"},
		{FormatCSV, strings.Join(runtimeCSVHeader, ",") + "\n"},
		{FormatLogfmt, ""},
	} {
		emptyPlan.Format = tc.format
		out.Reset()
		if err := Export(&out, emptyPlan); err != nil || out.String() != tc.want {
			t.Fatalf("empty %s out=%q err=%v want=%q", tc.format, out.String(), err, tc.want)
		}
	}

	if err := ValidatePlanSources(Plan{RuntimeFiles: []string{t.TempDir()}}); err == nil || !strings.Contains(err.Error(), "is a directory") {
		t.Fatalf("directory source error = %v", err)
	}
	if err := ValidatePlanSources(Plan{RuntimeFiles: []string{filepath.Join(t.TempDir(), "missing.jsonl")}}); err == nil || !strings.Contains(err.Error(), "--runtime") {
		t.Fatalf("missing source error = %v", err)
	}
}

func TestRuntimeAggregation(t *testing.T) {
	base := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	r1 := runtimeTestRecord(1, 0x10, base, 100)
	r2 := runtimeTestRecord(2, 0x10, base.Add(time.Second), 150)
	r2.Queue.DepthBytes = 900
	r3 := runtimeTestRecord(1, 0x20, base.Add(2*time.Second), 20)
	r3.TraceID = ""
	path := writeRuntimeFixture(t,
		runtimeTestLine(t, r1),
		runtimeTestLine(t, r2),
		runtimeTestLine(t, r3),
	)

	plan, err := Build(Options{
		Runtime: []string{path}, Agg: "sum", AggField: "queue.depth_bytes",
		GroupBy: "trace", Now: fixedNow,
	})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Export(&out, plan); err != nil {
		t.Fatal(err)
	}
	var results []aggResult
	if err := json.Unmarshal(out.Bytes(), &results); err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 || results[0].Group != "0x10" || results[0].Value != 1200 || results[0].Samples != 2 ||
		results[1].Group != "(missing)" || results[1].Value != 300 {
		t.Fatalf("sum by trace = %+v", results)
	}

	p95, err := Build(Options{
		Runtime: []string{path}, Agg: "p95", GroupBy: "kv:trace_id",
		Format: FormatLogfmt, Now: fixedNow,
	})
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := Export(&out, p95); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "field=global.packets") || !strings.Contains(out.String(), "group=0x10 value=150") {
		t.Fatalf("p95 default field = %q", out.String())
	}

	count, err := Build(Options{
		Runtime: []string{path}, Agg: "count", GroupBy: "trace", Top: 1,
		Format: FormatCSV, Now: fixedNow,
	})
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := Export(&out, count); err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(strings.NewReader(out.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[1][0] != "count" || records[1][1] != "" || records[1][3] != "0x10" || records[1][4] != "2" {
		t.Fatalf("count top csv = %v", records)
	}

	// A missing field counts as skipped; scalar booleans do not aggregate as numeric.
	skipped, err := Build(Options{Runtime: []string{path}, Agg: "sum", AggField: "no.such.field", Now: fixedNow})
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := Export(&out, skipped); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `"events":3,"samples":0,"skipped":3`) {
		t.Fatalf("skipped agg = %s", out.String())
	}
}

func TestRuntimeReadOnlyAndWriterErrors(t *testing.T) {
	base := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	path := writeRuntimeFixture(t, runtimeTestLine(t, runtimeTestRecord(1, 0x10, base, 100)))
	fixed := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(path, fixed, fixed); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	oldData, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	plan, _ := Build(Options{Runtime: []string{path}, Now: fixedNow})
	var out bytes.Buffer
	if err := Export(&out, plan); err != nil {
		t.Fatal(err)
	}
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	newData, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !after.ModTime().Equal(before.ModTime()) || !bytes.Equal(oldData, newData) {
		t.Fatalf("runtime input was modified: mtime %v -> %v", before.ModTime(), after.ModTime())
	}

	errWriter := &failAfterWriter{failAfter: 0}
	if err := Export(errWriter, plan); err == nil {
		t.Fatal("writer error was not surfaced")
	}
	if strings.Contains(errWriter.buf.String(), "]\n") {
		t.Fatalf("failed json-array was closed: %q", errWriter.buf.String())
	}

	if _, err := decodeRuntimeLine([]byte{}); err == nil {
		t.Fatal("empty runtime line should be rejected")
	}
}

type failAfterWriter struct {
	buf       bytes.Buffer
	writes    int
	failAfter int
}

func (w *failAfterWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.writes > w.failAfter {
		return 0, errors.New("boom")
	}
	return w.buf.Write(p)
}
