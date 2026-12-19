package contract_test

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	p75Line1 = `{"v":1,"ts":"2026-12-19T10:00:00Z","ts_ns":1797674400000000000,"level":"info","trace":"0x10","span":"0x20","parent":"0","event":"queue.enqueue","kv":{"len":64,"queue":"inbound","tag":"a,b"}}`
	p75Line2 = `{"v":1,"ts":"2026-12-19T10:00:01Z","ts_ns":1797674401000000000,"level":"warn","trace":"16","span":"0x22","parent":"0x20","event":"queue.drop","kv":{"len":1500,"reason":"over limit"},"trunc_kv":true}`
	p75Line3 = `{"v":1,"ts":"2026-12-19T10:00:02Z","ts_ns":1797674402000000000,"level":"error","trace":"0","span":"0","parent":"0","event":"flow.ack","kv":{"bytes":42,"ok":true,"path":"/a"}}`
	p75Line4 = `{"v":1,"ts":"2026-12-19T10:00:03Z","ts_ns":1797674403000000000,"level":"debug","trace":"0x30","span":"0x40","parent":"0","event":"runtime.export"}`
)

func runP75(t *testing.T, cwd string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errb bytes.Buffer
	cmd := exec.Command(daemonBin, args...)
	if cwd != "" {
		cmd.Dir = cwd
	}
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run tun-cake %v: %v", args, err)
		}
	}
	return out.String(), errb.String(), code
}

func p75TraceDir(t *testing.T) (dir, f1, f2 string) {
	t.Helper()
	dir = t.TempDir()
	f1 = filepath.Join(dir, "tracekit-0001-1.ndjson")
	f2 = filepath.Join(dir, "tracekit-0002-2.ndjson")
	if err := os.WriteFile(f1, []byte(strings.Join([]string{p75Line1, p75Line2, p75Line3}, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte(p75Line4+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir, f1, f2
}

func p75EventNames(t *testing.T, stdout string) []string {
	t.Helper()
	var events []struct {
		Event string `json:"event"`
	}
	if err := json.Unmarshal([]byte(stdout), &events); err != nil {
		t.Fatalf("json-array parse: %v\n%s", err, stdout)
	}
	names := make([]string, len(events))
	for i, ev := range events {
		names[i] = ev.Event
	}
	return names
}

func p75OnlyOneEventNamed(t *testing.T, stdout, want string) {
	t.Helper()
	names := p75EventNames(t, stdout)
	if len(names) != 1 || names[0] != want {
		t.Fatalf("events = %v, want [%s]", names, want)
	}
}

// TestP75V0503TraceExportContract pins the v0.5 V05-03 read-only export
// surface from docs/design/v05-m0.md §3 and §4.2:
//
//   - `tun-cake trace export` supports --dir/--file, event/level/time/ID/kv
//     filters, json-array/csv/logfmt, --limit, --skip-bad and -o;
//   - selection and streaming reuse tracekit Scan/Files semantics without
//     modifying input segments or their mtimes;
//   - the three formats follow the documented headers, field order, ID/time
//     rendering and empty-result shapes;
//   - usage/validation errors exit 2, runtime/IO/decode errors exit 1, help
//     exits 0, and the legacy help error strings/version/platform invariants
//     stay unchanged.
func TestP75V0503TraceExportContract(t *testing.T) {
	dir, f1, f2 := p75TraceDir(t)
	work := t.TempDir()

	t.Run("help routing keeps legacy wording", func(t *testing.T) {
		stdout, stderr, code := runP75(t, work, "trace", "export", "-h")
		if code != 0 || stdout != "" {
			t.Fatalf("trace export -h exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		for _, want := range []string{
			"Usage: tun-cake trace export [flags]", "json-array|csv|logfmt",
			"-dir", "-file", "-event", "-level", "-last", "-from", "-to",
			"-trace", "-span", "-kv", "-format", "-limit", "-skip-bad", "-o",
		} {
			if !strings.Contains(stderr, want) {
				t.Errorf("trace export -h missing %q:\n%s", want, stderr)
			}
		}

		stdout, stderr, code = runP75(t, work, "help", "trace", "export")
		if code != 0 || stderr != "" || !strings.Contains(stdout, "Usage: tun-cake trace export [flags]") || !strings.Contains(stdout, "-format") {
			t.Fatalf("help trace export exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		stdout, stderr, code = runP75(t, work, "help", "trace")
		if code != 0 || stderr != "" || !strings.Contains(stdout, "tun-cake trace export") {
			t.Fatalf("help trace exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}

		_, stderr, code = runP75(t, work, "help", "bogus")
		if code != 2 || !strings.Contains(stderr, `tun-cake help: unknown command "bogus" (want status|flows|version)`) {
			t.Fatalf("help bogus exit=%d stderr=%q", code, stderr)
		}
		_, stderr, code = runP75(t, work, "help", "status", "extra")
		if code != 2 || !strings.Contains(stderr, `unexpected argument "extra"`) {
			t.Fatalf("help status extra exit=%d stderr=%q", code, stderr)
		}
		_, stderr, code = runP75(t, work, "trace", "frobnicate")
		if code != 2 || !strings.HasPrefix(stderr, `tun-cake trace: unknown subcommand "frobnicate"`) {
			t.Fatalf("trace unknown exit=%d stderr=%q", code, stderr)
		}
	})

	t.Run("json-array default and filtering", func(t *testing.T) {
		stdout, stderr, code := runP75(t, work, "trace", "export", "--dir", dir)
		if code != 0 || stderr != "" {
			t.Fatalf("default export exit=%d stderr=%q", code, stderr)
		}
		if !strings.HasPrefix(stdout, "[") || !strings.HasSuffix(stdout, "]\n") {
			t.Fatalf("json-array framing = %q", stdout)
		}
		if strings.Count(stdout, "\n") != 1 {
			t.Fatalf("json-array must be compact single line: %q", stdout)
		}
		names := p75EventNames(t, stdout)
		wantNames := []string{"queue.enqueue", "queue.drop", "flow.ack", "runtime.export"}
		if strings.Join(names, ",") != strings.Join(wantNames, ",") {
			t.Fatalf("event order = %v, want %v", names, wantNames)
		}
		var events []map[string]any
		if err := json.Unmarshal([]byte(stdout), &events); err != nil {
			t.Fatal(err)
		}
		if events[0]["trace"] != "0x10" || events[1]["trace"] != "0x10" || events[1]["parent"] != "0x20" || events[1]["trunc"] != true {
			t.Fatalf("json-array event shape = %+v", events[0:2])
		}
		if events[0]["ts"] != "2026-12-19T10:00:00Z" || events[0]["ts_ns"] != float64(1797674400000000000) {
			t.Fatalf("json-array time shape = %+v", events[0])
		}

		// Event glob.
		stdout, stderr, code = runP75(t, work, "trace", "export", "--dir", dir, "--event", "queue.*")
		if code != 0 || stderr != "" || len(p75EventNames(t, stdout)) != 2 {
			t.Fatalf("event glob exit=%d stderr=%q stdout=%q", code, stderr, stdout)
		}
		// Minimum level: warn includes line2 (warn) and line3 (error).
		stdout, stderr, code = runP75(t, work, "trace", "export", "--dir", dir, "--level", "warn")
		if code != 0 || stderr != "" || len(p75EventNames(t, stdout)) != 2 {
			t.Fatalf("level filter exit=%d stderr=%q stdout=%q", code, stderr, stdout)
		}
		// Decimal trace id and 0x span id.
		stdout, stderr, code = runP75(t, work, "trace", "export", "--dir", dir, "--trace", "16", "--span", "0x22")
		if code != 0 || stderr != "" {
			t.Fatalf("id filter exit=%d stderr=%q", code, stderr)
		}
		p75OnlyOneEventNamed(t, stdout, "queue.drop")
		// Inclusive RFC3339 bounds.
		stdout, stderr, code = runP75(t, work, "trace", "export", "--dir", dir,
			"--from", "2026-12-19T10:00:00Z", "--to", "2026-12-19T10:00:01Z")
		if code != 0 || stderr != "" || len(p75EventNames(t, stdout)) != 2 {
			t.Fatalf("time window exit=%d stderr=%q stdout=%q", code, stderr, stdout)
		}

		// KV forms, including repeat and a comma taken literally.
		kvCases := []struct {
			filter string
			want   string
		}{
			{"queue=inbound", "queue.enqueue"},
			{"tag=a,b", "queue.enqueue"},
			{"len>=1000", "queue.drop"},
			{"reason~over", "queue.drop"},
			{"queue exists", "queue.enqueue"},
		}
		for _, tc := range kvCases {
			stdout, stderr, code = runP75(t, work, "trace", "export", "--dir", dir, "--kv", tc.filter)
			if code != 0 || stderr != "" {
				t.Fatalf("kv %q exit=%d stderr=%q", tc.filter, code, stderr)
			}
			p75OnlyOneEventNamed(t, stdout, tc.want)
		}
		stdout, stderr, code = runP75(t, work, "trace", "export", "--dir", dir,
			"--kv", "len exists", "--kv", "len>=1000")
		if code != 0 || stderr != "" {
			t.Fatalf("repeat kv exit=%d stderr=%q", code, stderr)
		}
		p75OnlyOneEventNamed(t, stdout, "queue.drop")

		// --last is now-relative and works on both generated durations.
		now := time.Now().UTC()
		lastDir := t.TempDir()
		old := now.Add(-2 * time.Hour)
		recent := now.Add(-2 * time.Minute)
		mk := func(ts time.Time, event string) string {
			return fmt.Sprintf(`{"v":1,"ts":%q,"ts_ns":%d,"level":"info","trace":"0","span":"0","parent":"0","event":%q}`,
				ts.Format(time.RFC3339Nano), ts.UnixNano(), event)
		}
		body := mk(old, "old.event") + "\n" + mk(recent, "recent.event") + "\n"
		if err := os.WriteFile(filepath.Join(lastDir, "tracekit-0001-1.ndjson"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		stdout, stderr, code = runP75(t, work, "trace", "export", "--dir", lastDir, "--last", "10m")
		if code != 0 || stderr != "" {
			t.Fatalf("last 10m exit=%d stderr=%q", code, stderr)
		}
		p75OnlyOneEventNamed(t, stdout, "recent.event")
		stdout, stderr, code = runP75(t, work, "trace", "export", "--dir", lastDir, "--last", "3h")
		if code != 0 || stderr != "" || len(p75EventNames(t, stdout)) != 2 {
			t.Fatalf("last 3h exit=%d stderr=%q stdout=%q", code, stderr, stdout)
		}
	})

	t.Run("csv format", func(t *testing.T) {
		stdout, stderr, code := runP75(t, work, "trace", "export", "--dir", dir, "--format", "csv")
		if code != 0 || stderr != "" {
			t.Fatalf("csv exit=%d stderr=%q", code, stderr)
		}
		records, err := csv.NewReader(strings.NewReader(stdout)).ReadAll()
		if err != nil {
			t.Fatalf("csv parse: %v\n%s", err, stdout)
		}
		if len(records) != 5 {
			t.Fatalf("csv rows = %d, want header + 4", len(records))
		}
		if strings.Join(records[0], ",") != "ts,ts_ns,level,event,trace,span,parent,kv" {
			t.Fatalf("csv header = %v", records[0])
		}
		if got := strings.Join(records[1][:7], "|"); got != "2026-12-19T10:00:00Z|1797674400000000000|info|queue.enqueue|0x10|0x20|" {
			t.Fatalf("csv row1 = %q", got)
		}
		if got := strings.Join(records[2][:7], "|"); got != "2026-12-19T10:00:01Z|1797674401000000000|warn|queue.drop|0x10|0x22|0x20" {
			t.Fatalf("csv row2 = %q", got)
		}
		if got := strings.Join(records[3][:7], "|"); got != "2026-12-19T10:00:02Z|1797674402000000000|error|flow.ack|0|0|" {
			t.Fatalf("csv row3 = %q", got)
		}
		if records[1][7] != `{"len":64,"queue":"inbound","tag":"a,b"}` {
			t.Fatalf("csv row1 kv = %q", records[1][7])
		}
		if records[2][7] != `{"len":1500,"reason":"over limit"}` {
			t.Fatalf("csv row2 kv = %q", records[2][7])
		}
		if records[4][7] != `{}` {
			t.Fatalf("csv row4 empty kv = %q, want {}", records[4][7])
		}
		if !strings.Contains(stdout, `"{""len"":64,""queue"":""inbound"",""tag"":""a,b""}"`) {
			t.Fatalf("csv kv is not quoted by encoding/csv:\n%s", stdout)
		}
	})

	t.Run("logfmt format", func(t *testing.T) {
		stdout, stderr, code := runP75(t, work, "trace", "export", "--dir", dir, "--format", "logfmt")
		if code != 0 || stderr != "" {
			t.Fatalf("logfmt exit=%d stderr=%q", code, stderr)
		}
		want := strings.Join([]string{
			`ts=2026-12-19T10:00:00Z level=info event=queue.enqueue trace=0x10 span=0x20 len=64 queue=inbound tag=a,b`,
			`ts=2026-12-19T10:00:01Z level=warn event=queue.drop trace=0x10 span=0x22 parent=0x20 truncated=true len=1500 reason="over limit"`,
			`ts=2026-12-19T10:00:02Z level=error event=flow.ack trace=0 span=0 bytes=42 ok=true path=/a`,
			`ts=2026-12-19T10:00:03Z level=debug event=runtime.export trace=0x30 span=0x40`,
		}, "\n") + "\n"
		if stdout != want {
			t.Fatalf("logfmt:\n got %q\nwant %q", stdout, want)
		}
	})

	t.Run("empty results per format", func(t *testing.T) {
		empty := t.TempDir()
		for _, tc := range []struct{ format, want string }{
			{"json-array", "[]\n"},
			{"csv", "ts,ts_ns,level,event,trace,span,parent,kv\n"},
			{"logfmt", ""},
		} {
			stdout, stderr, code := runP75(t, work, "trace", "export", "--dir", empty, "--format", tc.format)
			if code != 0 || stderr != "" || stdout != tc.want {
				t.Fatalf("empty %s exit=%d stdout=%q want=%q stderr=%q", tc.format, code, stdout, tc.want, stderr)
			}
		}
	})

	t.Run("file selection and limit skip-bad", func(t *testing.T) {
		// Explicit --file selection must not implicitly scan ./out.
		cwd := t.TempDir()
		outDir := filepath.Join(cwd, "out")
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatal(err)
		}
		extra := `{"v":1,"ts":"2026-12-19T10:00:09Z","ts_ns":1797674409000000000,"level":"info","trace":"0","span":"0","parent":"0","event":"should.not.appear"}`
		if err := os.WriteFile(filepath.Join(outDir, "tracekit-extra.ndjson"), []byte(extra+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		stdout, stderr, code := runP75(t, cwd, "trace", "export",
			"--file", f2+","+f1, "--file", f1, "--format", "logfmt")
		if code != 0 || stderr != "" {
			t.Fatalf("explicit files exit=%d stderr=%q", code, stderr)
		}
		if strings.Contains(stdout, "should.not.appear") {
			t.Fatalf("explicit --file implicitly scanned ./out:\n%s", stdout)
		}
		lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
		if len(lines) != 4 || !strings.Contains(lines[0], "queue.enqueue") || !strings.Contains(lines[1], "queue.drop") || !strings.Contains(lines[2], "flow.ack") || !strings.Contains(lines[3], "runtime.export") {
			t.Fatalf("explicit file order/dedupe = %q", stdout)
		}

		// --limit stops scanning before a corrupt later file; without it the
		// decode error exits 1, and --skip-bad drops the bad line.
		badDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(badDir, "a.ndjson"), []byte(p75Line1+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(badDir, "b.ndjson"), []byte("{not-json}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		stdout, stderr, code = runP75(t, work, "trace", "export", "--dir", badDir, "--limit", "1")
		if code != 0 || stderr != "" {
			t.Fatalf("limit stops before bad file: exit=%d stderr=%q", code, stderr)
		}
		p75OnlyOneEventNamed(t, stdout, "queue.enqueue")

		stdout, stderr, code = runP75(t, work, "trace", "export", "--dir", badDir)
		if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "tun-cake trace export: ") || !strings.Contains(stderr, "b.ndjson:1") {
			t.Fatalf("bad line exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		stdout, stderr, code = runP75(t, work, "trace", "export", "--dir", badDir, "--skip-bad")
		if code != 0 || stderr != "" {
			t.Fatalf("skip-bad exit=%d stderr=%q", code, stderr)
		}
		p75OnlyOneEventNamed(t, stdout, "queue.enqueue")
	})

	t.Run("read-only input and output file", func(t *testing.T) {
		roDir, ro1, ro2 := p75TraceDir(t)
		base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		for _, p := range []string{ro1, ro2} {
			if err := os.Chtimes(p, base, base); err != nil {
				t.Fatal(err)
			}
		}
		snapshot := func() map[string]string {
			seen := map[string]string{}
			entries, err := os.ReadDir(roDir)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				info, err := e.Info()
				if err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(filepath.Join(roDir, e.Name()))
				if err != nil {
					t.Fatal(err)
				}
				seen[e.Name()] = fmt.Sprintf("%s|%s|%s", info.ModTime().UTC().Format(time.RFC3339Nano), info.Mode(), data)
			}
			return seen
		}
		before := snapshot()

		// -o outside the input directory.
		outPath := filepath.Join(t.TempDir(), "export.json")
		stdout, stderr, code := runP75(t, work, "trace", "export", "--dir", roDir, "-o", outPath)
		if code != 0 || stdout != "" || stderr != "" {
			t.Fatalf("-o exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatal(err)
		}
		if names := p75EventNames(t, string(data)); len(names) != 4 {
			t.Fatalf("-o events = %v", names)
		}

		// -o may not overwrite an input segment.
		stdout, stderr, code = runP75(t, work, "trace", "export", "--dir", roDir, "-o", ro1)
		if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "tun-cake trace export: -o ") {
			t.Fatalf("self -o exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}

		after := snapshot()
		if len(before) != len(after) {
			t.Fatalf("input entries changed: %d -> %d", len(before), len(after))
		}
		for name, want := range before {
			if after[name] != want {
				t.Fatalf("input %s changed\nbefore=%s\nafter=%s", name, want, after[name])
			}
		}
	})

	t.Run("usage runtime and IO exits", func(t *testing.T) {
		fileAsDir := f1
		missingDir := filepath.Join(t.TempDir(), "missing")
		missingFile := filepath.Join(t.TempDir(), "missing.ndjson")
		usage := []struct {
			name string
			args []string
			want string
		}{
			{"format", []string{"export", "--dir", dir, "--format", "xlsx"}, "--format: unknown format"},
			{"level", []string{"export", "--dir", dir, "--level", "bogus"}, "unknown level"},
			{"kv", []string{"export", "--dir", dir, "--kv", "=x"}, "--kv"},
			{"last/from", []string{"export", "--dir", dir, "--last", "5m", "--from", "10m"}, "--last cannot be combined"},
			{"from after to", []string{"export", "--dir", dir, "--from", "2026-12-19T11:00:00Z", "--to", "2026-12-19T10:00:00Z"}, "--from"},
			{"trace", []string{"export", "--dir", dir, "--trace", "zzz"}, "--trace:"},
			{"span", []string{"export", "--dir", dir, "--span", "0xzz"}, "--span:"},
			{"event glob", []string{"export", "--dir", dir, "--event", "queue.["}, "--event"},
			{"limit", []string{"export", "--dir", dir, "--limit", "-1"}, "--limit must be >= 0"},
			{"stdin", []string{"export", "--file", "-"}, "stdin is disabled"},
			{"extra arg", []string{"export", "--dir", dir, "extra"}, `unexpected argument "extra"`},
			{"unknown flag", []string{"export", "--not-a-flag"}, "not-a-flag"},
		}
		for _, tc := range usage {
			t.Run(tc.name, func(t *testing.T) {
				stdout, stderr, code := runP75(t, work, append([]string{"trace"}, tc.args...)...)
				if code != 2 || stdout != "" || !strings.HasPrefix(stderr, "tun-cake trace export: ") || !strings.Contains(stderr, tc.want) {
					t.Fatalf("exit=%d stdout=%q stderr=%q, want code 2 prefix and %q", code, stdout, stderr, tc.want)
				}
			})
		}
		runtime := []struct {
			name string
			args []string
			want string
		}{
			{"missing dir", []string{"export", "--dir", missingDir}, "--dir"},
			{"dir is file", []string{"export", "--dir", fileAsDir}, "is not a directory"},
			{"missing file", []string{"export", "--file", missingFile}, "--file"},
		}
		for _, tc := range runtime {
			t.Run(tc.name, func(t *testing.T) {
				stdout, stderr, code := runP75(t, work, append([]string{"trace"}, tc.args...)...)
				if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "tun-cake trace export: ") || !strings.Contains(stderr, tc.want) {
					t.Fatalf("exit=%d stdout=%q stderr=%q, want code 1 prefix and %q", code, stdout, stderr, tc.want)
				}
			})
		}
	})

	t.Run("version and docs indexes stay aligned", func(t *testing.T) {
		stdout, stderr, code := runP75(t, work, "version")
		if code != 0 || stderr != "" || stdout != "0.5.0\n" {
			t.Fatalf("version exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}

		recordRel := filepath.Join("docs", "acceptance", "p75-v05-03-trace-export.md")
		record := readContractText(t, recordRel)
		for _, want := range []string{
			"P75", "V05-03", "p75-v05-03-trace-export", "2993d45", "0.4.0",
			"TestP75V0503TraceExportContract", "trace export", "tracekit.Scan",
			"json-array", "csv", "logfmt", "只读", "W7/A9/A10",
			"BLOCKED", "NOT RUN",
		} {
			if !strings.Contains(record, want) {
				t.Errorf("%s is missing %q", recordRel, want)
			}
		}
		if strings.Contains(record, "/home/") {
			t.Errorf("%s leaks a host-specific absolute path", recordRel)
		}

		cli := readContractText(t, filepath.Join("docs", "manual", "cli.md"))
		for _, want := range []string{
			"tun-cake trace export", "--dir", "--file", "--event", "--level",
			"--last", "--from", "--to", "--trace", "--span", "--kv",
			"--format", "--limit", "--skip-bad", "-o", "json-array", "csv",
			"logfmt", "只读",
		} {
			if !strings.Contains(cli, want) {
				t.Errorf("docs/manual/cli.md is missing %q", want)
			}
		}
		contract := readContractText(t, "docs/contract.md")
		for _, want := range []string{
			"tun-cake trace export", "json-array|csv|logfmt", "tun-cake trace export: ",
			"--limit", "--skip-bad", "只读", "退出",
		} {
			if !strings.Contains(contract, want) {
				t.Errorf("docs/contract.md is missing %q", want)
			}
		}
		obs := readContractText(t, filepath.Join("docs", "manual", "observability.md"))
		for _, want := range []string{"tun-cake trace export", "json-array", "csv", "logfmt", "tracekit.Scan", "只读"} {
			if !strings.Contains(obs, want) {
				t.Errorf("docs/manual/observability.md is missing %q", want)
			}
		}
		trouble := readContractText(t, filepath.Join("docs", "manual", "troubleshooting.md"))
		for _, want := range []string{"tun-cake trace export", "--skip-bad", "json-array", "csv", "logfmt"} {
			if !strings.Contains(trouble, want) {
				t.Errorf("docs/manual/troubleshooting.md is missing %q", want)
			}
		}
		runbook := readContractText(t, "docs/RUNBOOK.md")
		for _, want := range []string{"tun-cake trace export", "--limit", "--skip-bad", "json-array", "csv", "logfmt"} {
			if !strings.Contains(runbook, want) {
				t.Errorf("docs/RUNBOOK.md is missing %q", want)
			}
		}
		readme := readContractText(t, "README.md")
		for _, want := range []string{"tun-cake trace export", "--dir", "logfmt"} {
			if !strings.Contains(readme, want) {
				t.Errorf("README.md is missing %q", want)
			}
		}

		changelog := readContractText(t, "CHANGELOG.md")
		for _, want := range []string{
			"P75 V05-03 trace export", "2993d45", "p75-v05-03-trace-export.md",
			"TestP75V0503TraceExportContract", "tun-cake trace export",
		} {
			if !strings.Contains(changelog, want) {
				t.Errorf("CHANGELOG.md is missing %q", want)
			}
		}
		release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
		for _, want := range []string{
			"### 3.34 P75 V05-03 trace export",
			"2993d45", "p75-v05-03-trace-export.md",
		} {
			if !strings.Contains(release, want) {
				t.Errorf("docs/RELEASE.md is missing %q", want)
			}
		}
		roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
		for _, want := range []string{
			"## 1.44 当前迭代：P75 V05-03 trace export",
			"2993d45", "p75-v05-03-trace-export.md",
		} {
			if !strings.Contains(roadmap, want) {
				t.Errorf("docs/ROADMAP.md is missing %q", want)
			}
		}
		issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
		for _, want := range []string{
			"P75 V05-03 复核", "2993d45", "p75-v05-03-trace-export.md",
		} {
			if !strings.Contains(issues, want) {
				t.Errorf("docs/known-issues.md is missing %q", want)
			}
		}
		index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
		for _, want := range []string{"P75", "p75-v05-03-trace-export.md", "tun-cake trace export"} {
			if !strings.Contains(index, want) {
				t.Errorf("docs/acceptance/README.md is missing %q", want)
			}
		}
		testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
		for _, want := range []string{
			"p75_v05_03_trace_export_contract_test.go", "P75 V05-03",
		} {
			if !strings.Contains(testIndex, want) {
				t.Errorf("tests/contract/README.md is missing %q", want)
			}
		}

		main := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
		if !strings.Contains(main, `var version = "0.5.0"`) {
			t.Error("cmd/tun-cake/main.go does not keep version 0.5.0")
		}
		gradle := readContractText(t, filepath.Join("android", "app", "build.gradle.kts"))
		if !strings.Contains(gradle, "versionCode = 8") || !strings.Contains(gradle, `versionName = "0.5.0"`) {
			t.Error("android/app/build.gradle.kts does not keep versionCode=8/versionName=0.5.0")
		}
	})
}
