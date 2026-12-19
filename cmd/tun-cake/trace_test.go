package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const traceTestLine1 = `{"v":1,"ts":"2026-12-19T10:00:00Z","ts_ns":1797674400000000000,"level":"info","trace":"0x10","span":"0x20","parent":"0","event":"queue.enqueue","kv":{"len":64,"queue":"inbound"}}`
const traceTestLine2 = `{"v":1,"ts":"2026-12-19T10:00:01Z","ts_ns":1797674401000000000,"level":"warn","trace":"0x10","span":"0x22","parent":"0x20","event":"queue.drop","kv":{"len":1500,"reason":"over limit"}}`
const traceTestLine3 = `{"v":1,"ts":"2026-12-19T10:00:02Z","ts_ns":1797674402000000000,"level":"error","trace":"0x30","span":"0x40","parent":"0","event":"flow.ack"}`

func writeTraceFixture(t *testing.T, lines ...string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "tracekit-0001-1.ndjson")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTraceHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := traceCommandTo(nil, &out, &errOut); code != 2 {
		t.Fatalf("trace no subcommand exit = %d, want 2", code)
	}
	if out.Len() != 0 || !strings.Contains(errOut.String(), "Usage:") {
		t.Fatalf("trace no subcommand stdout=%q stderr=%q", out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := traceCommandTo([]string{"frobnicate"}, &out, &errOut); code != 2 {
		t.Fatalf("trace unknown exit = %d, want 2", code)
	}
	if !strings.HasPrefix(errOut.String(), `tun-cake trace: unknown subcommand "frobnicate"`) {
		t.Fatalf("trace unknown stderr = %q", errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := traceCommandTo([]string{"export", "-h"}, &out, &errOut); code != 0 {
		t.Fatalf("trace export -h exit = %d, want 0", code)
	}
	if out.Len() != 0 {
		t.Errorf("trace export -h stdout = %q, want empty (usage on stderr)", out.String())
	}
	for _, want := range []string{
		"Usage: tun-cake trace export [flags]", "-dir", "-file", "-event", "-level",
		"-last", "-from", "-to", "-trace", "-span", "-kv", "-format", "-limit",
		"-skip-bad", "-o", `"./out"`, `"json-array"`,
	} {
		if !strings.Contains(errOut.String(), want) {
			t.Errorf("trace export help missing %q:\n%s", want, errOut.String())
		}
	}

	out.Reset()
	errOut.Reset()
	if code := traceCommandTo([]string{"-h"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "tun-cake trace export") {
		t.Fatalf("trace -h exit=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := helpCommandTo([]string{"trace"}, &out, &errOut); code != 0 {
		t.Fatalf("help trace exit=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "tun-cake trace export [flags]") || !strings.Contains(out.String(), "tun-cake trace export -h") {
		t.Fatalf("help trace stdout:\n%s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := helpCommandTo([]string{"trace", "export"}, &out, &errOut); code != 0 {
		t.Fatalf("help trace export exit=%d stderr=%q", code, errOut.String())
	}
	if !strings.Contains(out.String(), "Usage: tun-cake trace export [flags]") || !strings.Contains(out.String(), "-format") {
		t.Fatalf("help trace export stdout:\n%s", out.String())
	}

	// Existing exact help error contracts stay untouched.
	out.Reset()
	errOut.Reset()
	if code := helpCommandTo([]string{"bogus"}, &out, &errOut); code != 2 ||
		!strings.Contains(errOut.String(), `tun-cake help: unknown command "bogus" (want status|flows|version)`) {
		t.Fatalf("help bogus exit=%d stderr=%q", code, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	if code := helpCommandTo([]string{"status", "extra"}, &out, &errOut); code != 2 ||
		!strings.Contains(errOut.String(), `unexpected argument "extra"`) {
		t.Fatalf("help status extra exit=%d stderr=%q", code, errOut.String())
	}
}

func TestTraceExportCommandFormatsAndFilters(t *testing.T) {
	path := writeTraceFixture(t, traceTestLine1, traceTestLine2, traceTestLine3)
	dir := filepath.Dir(path)

	// Default format json-array to stdout.
	var out, errOut bytes.Buffer
	if code := traceCommandTo([]string{"export", "--dir", dir}, &out, &errOut); code != 0 {
		t.Fatalf("export dir exit=%d stderr=%q", code, errOut.String())
	}
	if errOut.Len() != 0 {
		t.Errorf("stderr = %q", errOut.String())
	}
	var events []map[string]any
	if err := json.Unmarshal(out.Bytes(), &events); err != nil {
		t.Fatalf("json-array invalid: %v\n%s", err, out.String())
	}
	if len(events) != 3 || events[0]["event"] != "queue.enqueue" || events[2]["event"] != "flow.ack" {
		t.Fatalf("json-array events = %+v", events)
	}
	if !strings.HasSuffix(out.String(), "]\n") {
		t.Errorf("json-array must end with ]\\n: %q", out.String())
	}

	// --file alone must not implicitly scan ./out.
	out.Reset()
	errOut.Reset()
	if code := traceCommandTo([]string{"export", "--file", path, "--format", "logfmt"}, &out, &errOut); code != 0 {
		t.Fatalf("file-only export exit=%d stderr=%q", code, errOut.String())
	}
	if got := strings.Count(out.String(), "\n"); got != 3 {
		t.Fatalf("logfmt lines = %d:\n%s", got, out.String())
	}
	if !strings.Contains(out.String(), `event=queue.drop trace=0x10 span=0x22 parent=0x20 len=1500 reason="over limit"`) {
		t.Fatalf("logfmt line mismatch:\n%s", out.String())
	}

	// csv header and rows.
	out.Reset()
	errOut.Reset()
	if code := traceCommandTo([]string{"export", "--dir", dir, "--format", "csv"}, &out, &errOut); code != 0 {
		t.Fatalf("csv export exit=%d stderr=%q", code, errOut.String())
	}
	records, err := csv.NewReader(strings.NewReader(out.String())).ReadAll()
	if err != nil {
		t.Fatalf("csv parse: %v\n%s", err, out.String())
	}
	if len(records) != 4 || strings.Join(records[0], ",") != "ts,ts_ns,level,event,trace,span,parent,kv" {
		t.Fatalf("csv records = %v", records)
	}

	// Filters combine: event glob + level + time window + kv + limit.
	out.Reset()
	errOut.Reset()
	if code := traceCommandTo([]string{
		"export", "--dir", dir,
		"--event", "queue.*", "--level", "warn",
		"--from", "2026-12-19T10:00:00Z", "--to", "2026-12-19T10:00:01Z",
		"--kv", "len>=1000",
	}, &out, &errOut); code != 0 {
		t.Fatalf("filtered export exit=%d stderr=%q", code, errOut.String())
	}
	events = nil
	if err := json.Unmarshal(out.Bytes(), &events); err != nil {
		t.Fatalf("filtered json: %v\n%s", err, out.String())
	}
	if len(events) != 1 || events[0]["event"] != "queue.drop" {
		t.Fatalf("filtered events = %+v", events)
	}

	out.Reset()
	errOut.Reset()
	if code := traceCommandTo([]string{"export", "--dir", dir, "--limit", "1"}, &out, &errOut); code != 0 {
		t.Fatalf("limit export exit=%d stderr=%q", code, errOut.String())
	}
	events = nil
	if err := json.Unmarshal(out.Bytes(), &events); err != nil || len(events) != 1 {
		t.Fatalf("limit events = %v err=%v", events, err)
	}

	// Multiple --file and comma-separated values, plus dedupe.
	f1 := filepath.Join(t.TempDir(), "a.ndjson")
	f2 := filepath.Join(filepath.Dir(f1), "b.ndjson")
	if err := os.WriteFile(f1, []byte(traceTestLine1+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte(traceTestLine2+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := traceCommandTo([]string{
		"export", "--file", f1 + "," + f2, "--file", f1, "--format", "logfmt",
	}, &out, &errOut); code != 0 {
		t.Fatalf("multi-file export exit=%d stderr=%q", code, errOut.String())
	}
	if got := strings.Count(out.String(), "\n"); got != 2 {
		t.Fatalf("multi-file lines = %d:\n%s", got, out.String())
	}
}

func TestTraceExportBadLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tracekit-0001-1.ndjson")
	body := traceTestLine1 + "\n{not-json}\n" + traceTestLine2 + "\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if code := traceCommandTo([]string{"export", "--dir", dir}, &out, &errOut); code != 1 {
		t.Fatalf("bad line exit = %d, want 1; stderr=%q", code, errOut.String())
	}
	if !strings.HasPrefix(errOut.String(), "tun-cake trace export: ") || !strings.Contains(errOut.String(), "tracekit-0001-1.ndjson:2") {
		t.Fatalf("bad line stderr = %q", errOut.String())
	}

	out.Reset()
	errOut.Reset()
	if code := traceCommandTo([]string{"export", "--dir", dir, "--skip-bad"}, &out, &errOut); code != 0 {
		t.Fatalf("skip-bad exit = %d, want 0; stderr=%q", code, errOut.String())
	}
	var events []map[string]any
	if err := json.Unmarshal(out.Bytes(), &events); err != nil {
		t.Fatalf("skip-bad json: %v\n%s", err, out.String())
	}
	if len(events) != 2 {
		t.Fatalf("skip-bad events = %d, want 2", len(events))
	}
}

func TestTraceExportOutputFile(t *testing.T) {
	path := writeTraceFixture(t, traceTestLine1, traceTestLine2)
	dir := filepath.Dir(path)
	outPath := filepath.Join(t.TempDir(), "export.json")

	var stdout, errOut bytes.Buffer
	if code := traceCommandTo([]string{"export", "--dir", dir, "-o", outPath}, &stdout, &errOut); code != 0 {
		t.Fatalf("export -o exit=%d stderr=%q", code, errOut.String())
	}
	if stdout.Len() != 0 {
		t.Errorf("-o wrote to stdout: %q", stdout.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	var events []map[string]any
	if err := json.Unmarshal(data, &events); err != nil || len(events) != 2 {
		t.Fatalf("file output = %q err=%v", data, err)
	}
	if strings.Contains(errOut.String(), outPath) {
		t.Errorf("stderr should be empty on success: %q", errOut.String())
	}

	// An output file created inside the scanned directory is not swept back
	// into the input selection.
	nested := filepath.Join(dir, "export.ndjson")
	stdout.Reset()
	errOut.Reset()
	if code := traceCommandTo([]string{"export", "--dir", dir, "-o", nested}, &stdout, &errOut); code != 0 {
		t.Fatalf("nested -o exit=%d stderr=%q", code, errOut.String())
	}
	nestedData, err := os.ReadFile(nested)
	if err != nil {
		t.Fatal(err)
	}
	var nestedEvents []map[string]any
	if err := json.Unmarshal(nestedData, &nestedEvents); err != nil || len(nestedEvents) != 2 {
		t.Fatalf("nested output = %q err=%v", nestedData, err)
	}
	if err := os.Remove(nested); err != nil {
		t.Fatal(err)
	}

	// The -o target may not overwrite an input segment (read-only boundary).
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	errOut.Reset()
	if code := traceCommandTo([]string{"export", "--dir", dir, "-o", path}, &stdout, &errOut); code != 1 {
		t.Fatalf("self -o exit=%d, want 1; stderr=%q", code, errOut.String())
	}
	if !strings.HasPrefix(errOut.String(), "tun-cake trace export: -o ") || !strings.Contains(errOut.String(), "input segment") {
		t.Fatalf("self -o stderr = %q", errOut.String())
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("self -o modified the input segment")
	}

	// Bad output path (a directory) is a runtime error with exit 1.
	stdout.Reset()
	errOut.Reset()
	if code := traceCommandTo([]string{"export", "--dir", dir, "-o", t.TempDir()}, &stdout, &errOut); code != 1 {
		t.Fatalf("-o directory exit = %d, want 1; stderr=%q", code, errOut.String())
	}
	if !strings.HasPrefix(errOut.String(), "tun-cake trace export: -o ") {
		t.Fatalf("-o directory stderr = %q", errOut.String())
	}
}

func TestTraceExportErrors(t *testing.T) {
	path := writeTraceFixture(t, traceTestLine1)
	dir := filepath.Dir(path)
	missingDir := filepath.Join(t.TempDir(), "missing")
	missingFile := filepath.Join(t.TempDir(), "missing.ndjson")

	usageCases := []struct {
		name string
		args []string
		want string
	}{
		{"format", []string{"export", "--dir", dir, "--format", "xlsx"}, "--format: unknown format"},
		{"level", []string{"export", "--dir", dir, "--level", "bogus"}, "unknown level"},
		{"trace", []string{"export", "--dir", dir, "--trace", "zzz"}, "--trace:"},
		{"span", []string{"export", "--dir", dir, "--span", "0xzz"}, "--span:"},
		{"kv", []string{"export", "--dir", dir, "--kv", "=x"}, "--kv"},
		{"last and from", []string{"export", "--dir", dir, "--last", "5m", "--from", "10m"}, "--last cannot be combined"},
		{"from after to", []string{"export", "--dir", dir, "--from", "2026-12-19T11:00:00Z", "--to", "2026-12-19T10:00:00Z"}, "--from"},
		{"negative limit", []string{"export", "--dir", dir, "--limit", "-1"}, "--limit must be >= 0"},
		{"stdin", []string{"export", "--file", "-"}, "stdin is disabled"},
		{"empty dir", []string{"export", "--dir", ""}, "provide --dir DIR or --file FILE"},
		{"extra arg", []string{"export", "--dir", dir, "extra"}, `unexpected argument "extra"`},
		{"unknown flag", []string{"export", "--bogus"}, "bogus"},
	}
	for _, tc := range usageCases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := traceCommandTo(tc.args, &out, &errOut); code != 2 {
				t.Fatalf("exit = %d, want 2; stderr=%q", code, errOut.String())
			}
			if out.Len() != 0 {
				t.Errorf("stdout = %q, want empty", out.String())
			}
			if !strings.HasPrefix(errOut.String(), "tun-cake trace export: ") || !strings.Contains(errOut.String(), tc.want) {
				t.Errorf("stderr = %q, want prefix and %q", errOut.String(), tc.want)
			}
		})
	}

	runtimeCases := []struct {
		name string
		args []string
		want string
	}{
		{"missing dir", []string{"export", "--dir", missingDir}, "--dir"},
		{"dir is file", []string{"export", "--dir", path}, "is not a directory"},
		{"missing file", []string{"export", "--file", missingFile}, "--file"},
	}
	for _, tc := range runtimeCases {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := traceCommandTo(tc.args, &out, &errOut); code != 1 {
				t.Fatalf("exit = %d, want 1; stderr=%q", code, errOut.String())
			}
			if out.Len() != 0 {
				t.Errorf("stdout = %q, want empty", out.String())
			}
			if !strings.HasPrefix(errOut.String(), "tun-cake trace export: ") || !strings.Contains(errOut.String(), tc.want) {
				t.Errorf("stderr = %q, want prefix and %q", errOut.String(), tc.want)
			}
		})
	}

	// An empty directory is a valid source and produces format-specific empty
	// output.
	empty := t.TempDir()
	for _, tc := range []struct {
		format string
		want   string
	}{
		{"json-array", "[]\n"},
		{"csv", "ts,ts_ns,level,event,trace,span,parent,kv\n"},
		{"logfmt", ""},
	} {
		var out, errOut bytes.Buffer
		if code := traceCommandTo([]string{"export", "--dir", empty, "--format", tc.format}, &out, &errOut); code != 0 {
			t.Fatalf("empty %s exit=%d stderr=%q", tc.format, code, errOut.String())
		}
		if out.String() != tc.want {
			t.Errorf("empty %s = %q, want %q", tc.format, out.String(), tc.want)
		}
	}
}

func TestTraceExportReadOnly(t *testing.T) {
	path := writeTraceFixture(t, traceTestLine1, traceTestLine2)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	modBefore := info.ModTime()

	var out, errOut bytes.Buffer
	if code := traceCommandTo([]string{"export", "--dir", filepath.Dir(path), "--format", "csv"}, &out, &errOut); code != 0 {
		t.Fatalf("export exit=%d stderr=%q", code, errOut.String())
	}
	infoAfter, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) || !infoAfter.ModTime().Equal(modBefore) {
		t.Fatalf("export modified input file")
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("export created files in input dir: %v", entries)
	}
}
