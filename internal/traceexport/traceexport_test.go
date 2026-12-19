package traceexport

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tk "medivhc/tracekit"
)

const (
	line1 = `{"v":1,"ts":"2026-12-19T10:00:00Z","ts_ns":1797674400000000000,"level":"info","trace":"0x10","span":"0x20","parent":"0","event":"queue.enqueue","kv":{"dur":12000000,"len":64,"queue":"inbound"}}`
	line2 = `{"v":1,"ts":"2026-12-19T10:00:01Z","ts_ns":1797674401000000000,"level":"warn","trace":"16","span":"34","parent":"32","event":"queue.drop","kv":{"len":1500,"reason":"over limit"}}`
	line3 = `{"v":1,"ts":"2026-12-19T10:00:02Z","ts_ns":1797674402000000000,"level":"error","trace":"0","span":"0","parent":"0","event":"flow.ack","kv":{"bytes":42,"ok":true,"path":"/a"},"trunc_kv":true}`
	line4 = `{"v":1,"ts":"2026-12-19T10:00:03Z","ts_ns":1797674403000000000,"level":"debug","trace":"0x30","span":"0x40","parent":"0","event":"runtime.export"}`
)

var (
	line2Out = `{"v":1,"ts":"2026-12-19T10:00:01Z","ts_ns":1797674401000000000,"level":"warn","trace":"0x10","span":"0x22","parent":"0x20","event":"queue.drop","kv":{"len":1500,"reason":"over limit"}}`
	line3Out = `{"v":1,"ts":"2026-12-19T10:00:02Z","ts_ns":1797674402000000000,"level":"error","trace":"0","span":"0","parent":"0","event":"flow.ack","kv":{"bytes":42,"ok":true,"path":"/a"},"trunc":true}`
)

func writeFixture(t *testing.T, lines ...string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "tracekit-0001-1.ndjson")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func fixedNow() time.Time {
	return time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
}

func TestBuildValidation(t *testing.T) {
	now := fixedNow()
	clock := func() time.Time { return now }

	valid := Options{Dir: "./out", Now: clock}
	p, err := Build(valid)
	if err != nil {
		t.Fatalf("default build: %v", err)
	}
	if p.Format != FormatJSONArray || p.Filter.Dir != "./out" || p.Filter.Limit != 0 || p.Filter.SkipBad {
		t.Fatalf("default plan = %+v", p)
	}

	p, err = Build(Options{Files: []string{" a.ndjson , b.ndjson ", "b.ndjson", ", c.ndjson ,"}, Format: " csv "})
	if err != nil {
		t.Fatalf("files build: %v", err)
	}
	wantFiles := []string{"a.ndjson", "b.ndjson", "b.ndjson", "c.ndjson"}
	if strings.Join(p.Filter.Files, ",") != strings.Join(wantFiles, ",") {
		t.Fatalf("files = %v, want %v", p.Filter.Files, wantFiles)
	}
	if p.Filter.Dir != "" || p.Format != FormatCSV {
		t.Fatalf("files plan = %+v", p)
	}

	cases := []struct {
		name string
		opts Options
		want string
	}{
		{"unknown format", Options{Dir: ".", Format: "xlsx"}, "--format: unknown format"},
		{"negative limit", Options{Dir: ".", Limit: -1}, "--limit must be >= 0"},
		{"stdin disabled", Options{Files: []string{"-"}}, `--file "-" is not supported`},
		{"no source", Options{}, "provide --dir DIR or --file FILE"},
		{"bad event glob", Options{Dir: ".", Event: "queue.["}, "--event"},
		{"bad trace id", Options{Dir: ".", Trace: "nope"}, "--trace:"},
		{"bad span id", Options{Dir: ".", Span: "0xzz"}, "--span:"},
		{"last with from", Options{Dir: ".", Last: "5m", From: "10m"}, "--last cannot be combined"},
		{"last with to", Options{Dir: ".", Last: "5m", To: "now"}, "--last cannot be combined"},
		{"bad from", Options{Dir: ".", From: "not-a-time"}, "--from:"},
		{"bad to", Options{Dir: ".", To: "not-a-time"}, "--to:"},
		{"negative relative from", Options{Dir: ".", From: "-5m"}, "must be positive"},
		{"from after to", Options{Dir: ".", From: "2026-12-19T11:00:00Z", To: "2026-12-19T10:00:00Z"}, "--from"},
		{"bad level", Options{Dir: ".", Level: "bogus"}, `unknown level "bogus"`},
		{"empty kv", Options{Dir: ".", KV: []string{""}}, "--kv"},
		{"kv missing key", Options{Dir: ".", KV: []string{"=v"}}, `missing key before "="`},
		{"kv empty substring", Options{Dir: ".", KV: []string{"k~"}}, "substring filter needs a value"},
		{"bad last", Options{Dir: ".", Last: "later"}, `invalid duration "later"`},
		{"negative last", Options{Dir: ".", Last: "-5m"}, "duration must be positive"},
		{"nan last", Options{Dir: ".", Last: "NaN"}, "duration must be positive"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.opts.Now == nil {
				tc.opts.Now = clock
			}
			_, err := Build(tc.opts)
			if err == nil {
				t.Fatalf("Build(%+v) succeeded, want error", tc.opts)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, want %q", err, tc.want)
			}
		})
	}
}

func TestBuildTimeAndIDs(t *testing.T) {
	now := fixedNow()
	clock := func() time.Time { return now }

	// RFC3339 bounds and IDs.
	p, err := Build(Options{
		Dir:   ".",
		From:  "2026-12-19T10:00:00Z",
		To:    "2026-12-19T11:00:00Z",
		Trace: "0x10",
		Span:  "34",
		Level: "WARN",
		Event: "queue.*",
		KV:    []string{"queue=inbound"},
		Now:   clock,
	})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	f := p.Filter
	if !f.Since.Equal(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)) ||
		!f.Until.Equal(time.Date(2026, 12, 19, 11, 0, 0, 0, time.UTC)) {
		t.Fatalf("window = %v .. %v", f.Since, f.Until)
	}
	if f.Trace == nil || *f.Trace != 0x10 || f.Span == nil || *f.Span != 34 {
		t.Fatalf("ids = %v/%v", f.Trace, f.Span)
	}
	if f.MinLevel == nil || *f.MinLevel != tk.LevelWarn {
		t.Fatalf("min level = %v", f.MinLevel)
	}
	if len(f.KV) != 1 || f.KV[0] != (tk.KVFilter{Key: "queue", Value: "inbound"}) {
		t.Fatalf("kv = %+v", f.KV)
	}

	// Relative forms, keywords and bare Unix values.
	rel, err := Build(Options{Dir: ".", From: "10m", To: "now", Now: clock})
	if err != nil {
		t.Fatalf("relative: %v", err)
	}
	if !rel.Filter.Since.Equal(now.Add(-10*time.Minute)) || !rel.Filter.Until.Equal(now) {
		t.Fatalf("relative window = %v .. %v", rel.Filter.Since, rel.Filter.Until)
	}
	today, err := Build(Options{Dir: ".", From: "today", Now: clock})
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	if want := time.Date(2026, 12, 19, 0, 0, 0, 0, now.Location()); !today.Filter.Since.Equal(want) {
		t.Fatalf("today = %v, want %v", today.Filter.Since, want)
	}
	unixSec, err := Build(Options{Dir: ".", From: "1797674400", Now: clock})
	if err != nil {
		t.Fatalf("unix sec: %v", err)
	}
	if unixSec.Filter.Since.Unix() != 1797674400 {
		t.Fatalf("unix sec = %v", unixSec.Filter.Since)
	}
	unixNS, err := Build(Options{Dir: ".", From: "1797674400000000123", Now: clock})
	if err != nil {
		t.Fatalf("unix ns: %v", err)
	}
	if unixNS.Filter.Since.UnixNano() != 1797674400000000123 {
		t.Fatalf("unix ns = %v", unixNS.Filter.Since)
	}

	// --last accepts durations and float seconds.
	last, err := Build(Options{Dir: ".", Last: "1.5", Now: clock})
	if err != nil {
		t.Fatalf("last float: %v", err)
	}
	if !last.Filter.Since.Equal(now.Add(-1500*time.Millisecond)) || !last.Filter.Until.Equal(now) {
		t.Fatalf("last window = %v .. %v", last.Filter.Since, last.Filter.Until)
	}
	lastDur, err := Build(Options{Dir: ".", Last: "1h30m", Now: clock})
	if err != nil {
		t.Fatalf("last duration: %v", err)
	}
	if !lastDur.Filter.Since.Equal(now.Add(-90 * time.Minute)) {
		t.Fatalf("last duration since = %v", lastDur.Filter.Since)
	}
}

func TestParseKVGrammar(t *testing.T) {
	cases := []struct {
		in   string
		want tk.KVFilter
	}{
		{"key", tk.KVFilter{Key: "key", Op: "exists"}},
		{"!key", tk.KVFilter{Key: "key", Op: "!exists"}},
		{"k exists", tk.KVFilter{Key: "k", Op: "exists"}},
		{"k=v", tk.KVFilter{Key: "k", Value: "v", Op: ""}},
		{"k==v", tk.KVFilter{Key: "k", Value: "v", Op: ""}},
		{"k!=v", tk.KVFilter{Key: "k", Value: "v", Op: "!="}},
		{"k~substr", tk.KVFilter{Key: "k", Value: "substr", Op: "~"}},
		{"k!~substr", tk.KVFilter{Key: "k", Value: "substr", Op: "!~"}},
		{"k>=5", tk.KVFilter{Key: "k", Value: "5", Op: ">="}},
		{"k<=5", tk.KVFilter{Key: "k", Value: "5", Op: "<="}},
		{"k>5", tk.KVFilter{Key: "k", Value: "5", Op: ">"}},
		{"k<5", tk.KVFilter{Key: "k", Value: "5", Op: "<"}},
		{" k = v ", tk.KVFilter{Key: "k", Value: " v", Op: ""}},
	}
	for _, tc := range cases {
		got, err := parseKVFilter(tc.in)
		if err != nil {
			t.Fatalf("parseKVFilter(%q): %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("parseKVFilter(%q) = %+v, want %+v", tc.in, got, tc.want)
		}
	}
}

func TestValidateSources(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.ndjson")
	if err := os.WriteFile(file, []byte(line1+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateSources(tk.QueryFilter{Dir: dir}); err != nil {
		t.Fatalf("valid dir: %v", err)
	}
	if err := ValidateSources(tk.QueryFilter{Files: []string{file}}); err != nil {
		t.Fatalf("valid file: %v", err)
	}
	if err := ValidateSources(tk.QueryFilter{Dir: filepath.Join(dir, "missing")}); err == nil || !strings.Contains(err.Error(), "--dir") {
		t.Fatalf("missing dir error = %v", err)
	}
	if err := ValidateSources(tk.QueryFilter{Dir: file}); err == nil || !strings.Contains(err.Error(), "is not a directory") {
		t.Fatalf("file as dir error = %v", err)
	}
	if err := ValidateSources(tk.QueryFilter{Files: []string{filepath.Join(dir, "missing.ndjson")}}); err == nil || !strings.Contains(err.Error(), "--file") {
		t.Fatalf("missing file error = %v", err)
	}
	// An existing empty directory is a legal source.
	if err := ValidateSources(tk.QueryFilter{Dir: t.TempDir()}); err != nil {
		t.Fatalf("empty dir: %v", err)
	}
}

func TestExportJSONArray(t *testing.T) {
	path := writeFixture(t, line1, line2, line3, line4)
	var out bytes.Buffer
	if err := Export(&out, Plan{Filter: tk.QueryFilter{Files: []string{path}}, Format: FormatJSONArray}); err != nil {
		t.Fatal(err)
	}
	want := "[" + line1 + "," + line2Out + "," + line3Out + "," + line4 + "]\n"
	if got := out.String(); got != want {
		t.Fatalf("json-array:\n got %s\nwant %s", got, want)
	}
	if strings.Contains(out.String(), "\n[") || strings.Contains(out.String(), ",\n") {
		t.Fatalf("json-array has extra whitespace: %q", out.String())
	}

	emptyDir := t.TempDir()
	out.Reset()
	if err := Export(&out, Plan{Filter: tk.QueryFilter{Dir: emptyDir}, Format: FormatJSONArray}); err != nil {
		t.Fatal(err)
	}
	if out.String() != "[]\n" {
		t.Fatalf("empty json-array = %q, want []\\n", out.String())
	}
}

func TestExportCSV(t *testing.T) {
	path := writeFixture(t, line1, line2, line3, line4)
	var out bytes.Buffer
	if err := Export(&out, Plan{Filter: tk.QueryFilter{Files: []string{path}}, Format: FormatCSV}); err != nil {
		t.Fatal(err)
	}
	raw := out.String()
	if !strings.HasPrefix(raw, "ts,ts_ns,level,event,trace,span,parent,kv\n") {
		t.Fatalf("csv header = %q", raw)
	}
	records, err := csv.NewReader(strings.NewReader(raw)).ReadAll()
	if err != nil {
		t.Fatalf("parse csv: %v\n%s", err, raw)
	}
	if len(records) != 5 {
		t.Fatalf("csv rows = %d, want 5", len(records))
	}
	wantHeader := []string{"ts", "ts_ns", "level", "event", "trace", "span", "parent", "kv"}
	for i := range wantHeader {
		if records[0][i] != wantHeader[i] {
			t.Fatalf("header = %v", records[0])
		}
	}
	wantRows := [][]string{
		{"2026-12-19T10:00:00Z", "1797674400000000000", "info", "queue.enqueue", "0x10", "0x20", "", `{"dur":12000000,"len":64,"queue":"inbound"}`},
		{"2026-12-19T10:00:01Z", "1797674401000000000", "warn", "queue.drop", "0x10", "0x22", "0x20", `{"len":1500,"reason":"over limit"}`},
		{"2026-12-19T10:00:02Z", "1797674402000000000", "error", "flow.ack", "0", "0", "", `{"bytes":42,"ok":true,"path":"/a"}`},
		{"2026-12-19T10:00:03Z", "1797674403000000000", "debug", "runtime.export", "0x30", "0x40", "", `{}`},
	}
	for i, want := range wantRows {
		got := records[i+1]
		if len(got) != len(want) {
			t.Fatalf("row %d = %v", i+1, got)
		}
		for j := range want {
			if got[j] != want[j] {
				t.Fatalf("row %d col %d = %q, want %q\nrow: %v", i+1, j, got[j], want[j], got)
			}
		}
	}
	// encoding/csv must quote fields containing commas/quotes; spaces alone do
	// not trigger quoting.
	if !strings.Contains(raw, `"{""dur"":12000000,""len"":64,""queue"":""inbound""}"`) {
		t.Fatalf("csv kv field not quoted with CSV rules:\n%s", raw)
	}

	// Empty result still writes the header.
	emptyDir := t.TempDir()
	out.Reset()
	if err := Export(&out, Plan{Filter: tk.QueryFilter{Dir: emptyDir}, Format: FormatCSV}); err != nil {
		t.Fatal(err)
	}
	if out.String() != "ts,ts_ns,level,event,trace,span,parent,kv\n" {
		t.Fatalf("empty csv = %q", out.String())
	}
}

func TestExportLogfmt(t *testing.T) {
	path := writeFixture(t, line1, line2, line3, line4)
	var out bytes.Buffer
	if err := Export(&out, Plan{Filter: tk.QueryFilter{Files: []string{path}}, Format: FormatLogfmt}); err != nil {
		t.Fatal(err)
	}
	want := strings.Join([]string{
		`ts=2026-12-19T10:00:00Z level=info event=queue.enqueue trace=0x10 span=0x20 dur=12000000 len=64 queue=inbound`,
		`ts=2026-12-19T10:00:01Z level=warn event=queue.drop trace=0x10 span=0x22 parent=0x20 len=1500 reason="over limit"`,
		`ts=2026-12-19T10:00:02Z level=error event=flow.ack trace=0 span=0 truncated=true bytes=42 ok=true path=/a`,
		`ts=2026-12-19T10:00:03Z level=debug event=runtime.export trace=0x30 span=0x40`,
	}, "\n") + "\n"
	if out.String() != want {
		t.Fatalf("logfmt:\n got %q\nwant %q", out.String(), want)
	}

	emptyDir := t.TempDir()
	out.Reset()
	if err := Export(&out, Plan{Filter: tk.QueryFilter{Dir: emptyDir}, Format: FormatLogfmt}); err != nil {
		t.Fatal(err)
	}
	if out.String() != "" {
		t.Fatalf("empty logfmt = %q, want empty", out.String())
	}
}

func TestLogfmtHelpers(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"", `""`},
		{"plain", "plain"},
		{"with space", `"with space"`},
		{`a=b`, `"a=b"`},
		{`say "hi"`, `"say \"hi\""`},
		{`back\slash`, `"back\\slash"`},
	} {
		if got := quoteIfAmbiguous(tc.in); got != tc.want {
			t.Errorf("quoteIfAmbiguous(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := formatKVValue(json.Number("1500")); got != "1500" {
		t.Errorf("json.Number = %q", got)
	}
	if got := formatKVValue(float64(1.25)); got != "1.25" {
		t.Errorf("float = %q", got)
	}
	if got := formatKVValue(int64(-7)); got != "-7" {
		t.Errorf("int64 = %q", got)
	}
	if got := formatKVValue(true); got != "true" {
		t.Errorf("bool = %q", got)
	}
	if got := formatKVValue(nil); got != "null" {
		t.Errorf("nil = %q", got)
	}
	if got := formatKVValue("a b"); got != `"a b"` {
		t.Errorf("string = %q", got)
	}
	if got := formatID(0); got != "0" {
		t.Errorf("formatID(0) = %q", got)
	}
	if got := formatID(0xAB); got != "0xab" {
		t.Errorf("formatID(0xAB) = %q", got)
	}
}

func TestExportFilters(t *testing.T) {
	path := writeFixture(t, line1, line2, line3, line4)
	now := fixedNow()
	clock := func() time.Time { return now }

	run := func(t *testing.T, opts Options) string {
		t.Helper()
		opts.Files = []string{path}
		opts.Now = clock
		plan, err := Build(opts)
		if err != nil {
			t.Fatalf("build %+v: %v", opts, err)
		}
		var out bytes.Buffer
		if err := Export(&out, plan); err != nil {
			t.Fatalf("export: %v", err)
		}
		return out.String()
	}
	countEvents := func(out string) int {
		var events []json.RawMessage
		if err := json.Unmarshal([]byte(out), &events); err != nil {
			t.Fatalf("invalid json-array: %v", err)
		}
		return len(events)
	}

	if n := countEvents(run(t, Options{Format: FormatJSONArray, Event: "queue.*"})); n != 2 {
		t.Errorf("event glob matched %d, want 2", n)
	}
	if n := countEvents(run(t, Options{Format: FormatJSONArray, Level: "warn"})); n != 2 {
		t.Errorf("level>=warn matched %d, want 2", n)
	}
	if n := countEvents(run(t, Options{Format: FormatJSONArray, Trace: "0x10"})); n != 2 {
		t.Errorf("trace matched %d, want 2", n)
	}
	if n := countEvents(run(t, Options{Format: FormatJSONArray, Span: "0x22"})); n != 1 {
		t.Errorf("span matched %d, want 1", n)
	}
	if n := countEvents(run(t, Options{Format: FormatJSONArray, KV: []string{"queue=inbound"}})); n != 1 {
		t.Errorf("kv exact matched %d, want 1", n)
	}
	if n := countEvents(run(t, Options{Format: FormatJSONArray, KV: []string{"len>=1000"}})); n != 1 {
		t.Errorf("kv numeric matched %d, want 1", n)
	}
	if n := countEvents(run(t, Options{Format: FormatJSONArray, KV: []string{"reason~over"}})); n != 1 {
		t.Errorf("kv substring matched %d, want 1", n)
	}
	if n := countEvents(run(t, Options{Format: FormatJSONArray, KV: []string{"!reason"}})); n != 3 {
		t.Errorf("kv !exists matched %d, want 3", n)
	}
	if n := countEvents(run(t, Options{Format: FormatJSONArray, KV: []string{"!reason", "path=/a"}})); n != 1 {
		t.Errorf("kv !exists + exact matched %d, want 1", n)
	}
	if n := countEvents(run(t, Options{Format: FormatJSONArray, KV: []string{"queue exists"}})); n != 1 {
		t.Errorf("kv exists phrase matched %d, want 1", n)
	}
	if n := countEvents(run(t, Options{Format: FormatJSONArray, KV: []string{"queue"}})); n != 1 {
		t.Errorf("kv exists matched %d, want 1", n)
	}

	// Inclusive bounds: both events at the exact endpoints match.
	if n := countEvents(run(t, Options{
		Format: FormatJSONArray,
		From:   "2026-12-19T10:00:00Z",
		To:     "2026-12-19T10:00:01Z",
	})); n != 2 {
		t.Errorf("inclusive time window matched %d, want 2", n)
	}
	// --last uses the injected clock (12:00 UTC); events at 10:00 are older.
	if n := countEvents(run(t, Options{Format: FormatJSONArray, Last: "30m"})); n != 0 {
		t.Errorf("last 30m matched %d, want 0", n)
	}
	if n := countEvents(run(t, Options{Format: FormatJSONArray, Last: "2h"})); n != 4 {
		t.Errorf("last 2h matched %d, want 4", n)
	}

	// --limit stops scanning: the second file is corrupt, but limit=1 stops
	// after the first matching file.
	dir := t.TempDir()
	good := filepath.Join(dir, "a.ndjson")
	bad := filepath.Join(dir, "b.ndjson")
	if err := os.WriteFile(good, []byte(line1+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("{corrupt\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	plan, err := Build(Options{Dir: dir, Limit: 1, Format: FormatJSONArray})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Export(&out, plan); err != nil {
		t.Fatalf("limit 1 should stop before corrupt second file: %v", err)
	}
	if n := countEvents(out.String()); n != 1 {
		t.Fatalf("limit 1 events = %d", n)
	}
	plan.Filter.Limit = 0
	out.Reset()
	if err := Export(&out, plan); err == nil || !strings.Contains(err.Error(), "b.ndjson") {
		t.Fatalf("without limit bad line error = %v", err)
	}
	// skip-bad ignores the corrupt line and keeps the valid event.
	plan.Filter.SkipBad = true
	out.Reset()
	if err := Export(&out, plan); err != nil {
		t.Fatalf("skip-bad: %v", err)
	}
	if n := countEvents(out.String()); n != 1 {
		t.Fatalf("skip-bad events = %d, want 1", n)
	}
}

func TestExportFileSelectionOrderAndReadOnly(t *testing.T) {
	dir := t.TempDir()
	// Write files out of lexical order; tracekit.Files sorts by name.
	if err := os.WriteFile(filepath.Join(dir, "tracekit-2.ndjson"), []byte(line2+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tracekit-1.ndjson"), []byte(line1+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ignore.txt"), []byte(line3+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Give files a distinct mtime so any write would be visible.
	base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, name := range []string{"tracekit-1.ndjson", "tracekit-2.ndjson", "ignore.txt"} {
		p := filepath.Join(dir, name)
		if err := os.Chtimes(p, base, base); err != nil {
			t.Fatal(err)
		}
	}

	snapshot := func() map[string]string {
		out := map[string]string{}
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			info, err := e.Info()
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			out[e.Name()] = info.ModTime().String() + "|" + info.Mode().String() + "|" + string(data)
		}
		return out
	}
	before := snapshot()

	// Directory expansion: only *.ndjson, sorted by name.
	plan, err := Build(Options{Dir: dir, Format: FormatLogfmt})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Export(&out, plan); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "event=queue.enqueue") || !strings.Contains(lines[1], "event=queue.drop") {
		t.Fatalf("dir order/filter = %q", out.String())
	}
	if strings.Contains(out.String(), "flow.ack") {
		t.Fatalf("non-ndjson file leaked into export: %q", out.String())
	}

	// Explicit files (comma + repeat + duplicate) are sorted and de-duplicated;
	// adding the directory covers the same two files without duplication.
	f1 := filepath.Join(dir, "tracekit-1.ndjson")
	f2 := filepath.Join(dir, "tracekit-2.ndjson")
	out.Reset()
	plan, err = Build(Options{
		Dir:    dir,
		Files:  []string{f2 + "," + f1, f1},
		Format: FormatLogfmt,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := Export(&out, plan); err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(out.String(), "\n"); got != 2 {
		t.Fatalf("dedupe with dir+files produced %d lines:\n%s", got, out.String())
	}

	after := snapshot()
	if len(before) != len(after) {
		t.Fatalf("file count changed: %d -> %d", len(before), len(after))
	}
	for k, v := range before {
		if after[k] != v {
			t.Fatalf("input %s changed (content/mode/mtime)\nbefore=%s\nafter=%s", k, v, after[k])
		}
	}
}

func TestExportLargeStreamWriterError(t *testing.T) {
	// A file larger than the 64 KiB streaming buffer forces a write during the
	// scan; a failing writer must abort the export promptly.
	dir := t.TempDir()
	path := filepath.Join(dir, "big.ndjson")
	body := strings.Repeat(line1+"\n", 4000)
	if len(body) < 64<<10 {
		t.Fatalf("fixture too small: %d", len(body))
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{FormatJSONArray, FormatCSV, FormatLogfmt} {
		plan, err := Build(Options{Files: []string{path}, Format: format})
		if err != nil {
			t.Fatal(err)
		}
		if err := Export(errorWriter{}, plan); err == nil {
			t.Errorf("%s: Export with failing writer returned nil", format)
		}
	}
}

func TestExportWriterErrorSurfaces(t *testing.T) {
	path := writeFixture(t, line1)
	for _, format := range []string{FormatJSONArray, FormatCSV, FormatLogfmt} {
		plan, err := Build(Options{Files: []string{path}, Format: format})
		if err != nil {
			t.Fatal(err)
		}
		if err := Export(errorWriter{}, plan); err == nil {
			t.Errorf("%s: Export with failing writer returned nil", format)
		}
	}
}

type errorWriter struct{}

func (errorWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
