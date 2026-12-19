package contract_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var updateP77RuntimeGolden = flag.Bool("update-v05-runtime-golden", false, "rewrite tests/contract/testdata/v05/golden-runtime/*.golden")

type p77RuntimeManifest struct {
	Schema string            `json:"schema"`
	Inputs map[string]string `json:"inputs"`
	Cases  []struct {
		Name   string `json:"name"`
		Format string `json:"format"`
		Golden string `json:"golden"`
		Cmd    string `json:"cmd"`
	} `json:"cases"`
}

func normalizeP77RuntimeGolden(b []byte) []byte {
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	b = bytes.ReplaceAll(b, []byte("\r"), []byte("\n"))
	return []byte(strings.TrimSuffix(string(b), "\n"))
}

func TestP77LocalV0505RuntimeGoldenCorpus(t *testing.T) {
	work, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	goldenDir := filepath.Join(work, "tests", "contract", "testdata", "v05", "golden-runtime")
	raw, err := os.ReadFile(filepath.Join(goldenDir, "manifest.json"))
	if err != nil {
		t.Fatalf("read runtime manifest: %v", err)
	}
	var m p77RuntimeManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("parse runtime manifest: %v", err)
	}
	if m.Schema != "tun-cake.runtime/v1" {
		t.Fatalf("manifest schema = %q, want tun-cake.runtime/v1", m.Schema)
	}
	for rel, want := range m.Inputs {
		data, err := os.ReadFile(filepath.Join(work, rel))
		if err != nil {
			t.Fatalf("read runtime input %s: %v", rel, err)
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Fatalf("runtime input %s sha256 = %s, want %s", rel, got, want)
		}
	}
	if len(m.Cases) < 8 {
		t.Fatalf("runtime golden cases = %d, want >= 8", len(m.Cases))
	}

	bin := buildP76Binary(t, work)
	update := *updateP77RuntimeGolden || os.Getenv("V05_RUNTIME_GOLDEN_UPDATE") == "1"
	for _, tc := range m.Cases {
		t.Run(tc.Name+"."+tc.Format, func(t *testing.T) {
			cmdText, err := os.ReadFile(filepath.Join(goldenDir, tc.Cmd))
			if err != nil {
				t.Fatalf("read cmd: %v", err)
			}
			fields := strings.Fields(string(cmdText))
			if len(fields) < 4 || fields[0] != "trace" || fields[1] != "export" || fields[2] != "--runtime" {
				t.Fatalf("bad runtime cmd file: %q", cmdText)
			}
			cmd := exec.Command(bin, fields...)
			cmd.Dir = work
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("run %v: %v\nstderr=%s", fields, err, stderr.String())
			}
			if stderr.Len() != 0 {
				t.Fatalf("unexpected stderr: %s", stderr.String())
			}
			goldenPath := filepath.Join(goldenDir, tc.Golden)
			if update {
				if err := os.WriteFile(goldenPath, stdout.Bytes(), 0o644); err != nil {
					t.Fatalf("update runtime golden: %v", err)
				}
				return
			}
			want, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("read runtime golden: %v", err)
			}
			if !bytes.Equal(normalizeP77RuntimeGolden(stdout.Bytes()), normalizeP77RuntimeGolden(want)) {
				t.Fatalf("runtime golden mismatch for %s\n--- got ---\n%s\n--- want ---\n%s", tc.Golden, stdout.Bytes(), want)
			}
		})
	}
}

func p77RuntimeFixture(t *testing.T, work string) string {
	t.Helper()
	return filepath.Join(work, "tests", "contract", "testdata", "v05", "runtime", "input", "runtime-1.jsonl")
}

func p77WriteRuntimeLines(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "runtime.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func p77RuntimeLine(ts time.Time, seq uint64, traceID string, packets uint64) string {
	traceField := ""
	if traceID != "" {
		traceField = fmt.Sprintf(`"trace_id":%q,`, traceID)
	}
	return fmt.Sprintf(`{"schema":"tun-cake.runtime/v1","ts":%q,"sequence":%d,"version":"0.4.0",%s"export_interval_ns":1000000000,"global":{"packets":%d,"bytes":%d},"queue":{"depth_bytes":%d}}`,
		ts.UTC().Format(time.RFC3339Nano), seq, traceField, packets, packets*64, packets*10)
}

// TestP77V0505RuntimeJSONLContract pins the V05-05 runtime JSONL batch
// export surface from docs/design/v05-m0.md §3.4 and ROADMAP §3.1 V05-05:
//
//   - `tun-cake trace export --runtime FILE` selects the
//     tun-cake.runtime/v1 schema without mixing it into tracekit NDJSON scans;
//   - trace_id/time-window filters, --limit, --skip-bad and -o follow the
//     read-only export contract; reset and sequence-gap records are preserved
//     and annotated;
//   - json-array/csv/logfmt field order/header and aggregation are fixed by
//     the golden-runtime corpus;
//   - usage errors exit 2, runtime/IO/schema errors exit 1, and the version,
//     platform statuses and docs indexes stay unchanged.
func TestP77V0505RuntimeJSONLContract(t *testing.T) {
	work, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	fixture := p77RuntimeFixture(t, work)

	t.Run("help and runtime schema selection", func(t *testing.T) {
		stdout, stderr, code := runP75(t, work, "trace", "export", "-h")
		if code != 0 || stdout != "" {
			t.Fatalf("trace export -h exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		for _, want := range []string{"-runtime", "tun-cake.runtime/v1", "Usage: tun-cake trace export [flags]"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("trace export -h missing %q:\n%s", want, stderr)
			}
		}
		stdout, stderr, code = runP75(t, work, "help", "trace")
		if code != 0 || stderr != "" || !strings.Contains(stdout, "runtime JSONL") {
			t.Fatalf("help trace exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
	})

	t.Run("json-array preserves reset and sequence gap", func(t *testing.T) {
		stdout, stderr, code := runP75(t, work, "trace", "export", "--runtime", fixture)
		if code != 0 || stderr != "" {
			t.Fatalf("runtime export exit=%d stderr=%q", code, stderr)
		}
		if !strings.HasPrefix(stdout, "[") || !strings.HasSuffix(stdout, "]\n") || strings.Count(stdout, "\n") != 1 {
			t.Fatalf("runtime json-array framing = %q", stdout)
		}
		var rows []struct {
			Schema          string `json:"schema"`
			TS              string `json:"ts"`
			TimeNS          int64  `json:"ts_ns"`
			Sequence        uint64 `json:"sequence"`
			Version         string `json:"version"`
			TraceID         string `json:"trace_id"`
			CounterReset    bool   `json:"counter_reset"`
			SequenceGap     bool   `json:"sequence_gap"`
			SequenceMissing uint64 `json:"sequence_missing"`
			Global          struct {
				Packets uint64 `json:"packets"`
			} `json:"global"`
		}
		if err := json.Unmarshal([]byte(stdout), &rows); err != nil {
			t.Fatalf("parse runtime json-array: %v\n%s", err, stdout)
		}
		if len(rows) != 5 {
			t.Fatalf("runtime rows = %d, want 5", len(rows))
		}
		if rows[0].Schema != "tun-cake.runtime/v1" || rows[0].TS != "2026-12-19T10:00:00Z" ||
			rows[0].TimeNS != 1797674400000000000 || rows[0].TraceID != "0x10" || rows[0].Global.Packets != 100 {
			t.Fatalf("row 0 = %+v", rows[0])
		}
		if rows[2].Sequence != 4 || !rows[2].CounterReset || !rows[2].SequenceGap || rows[2].SequenceMissing != 1 {
			t.Fatalf("reset/gap row = %+v", rows[2])
		}
		if rows[3].TraceID != "0x20" || rows[3].Sequence != 1 || rows[3].SequenceGap ||
			rows[4].TraceID != "0x20" || rows[4].Sequence != 2 || rows[4].SequenceGap {
			t.Fatalf("new trace session rows = %+v / %+v", rows[3], rows[4])
		}
		if !strings.Contains(stdout, `"schema":"tun-cake.runtime/v1","ts":"2026-12-19T10:00:00Z","ts_ns":1797674400000000000,"sequence":1`) {
			t.Fatalf("runtime JSON field order changed:\n%s", stdout)
		}
	})

	t.Run("csv and logfmt fixed order", func(t *testing.T) {
		stdout, stderr, code := runP75(t, work, "trace", "export", "--runtime", fixture, "--format", "csv")
		if code != 0 || stderr != "" {
			t.Fatalf("runtime csv exit=%d stderr=%q", code, stderr)
		}
		records, err := csv.NewReader(strings.NewReader(stdout)).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		wantHeader := "schema,ts,ts_ns,sequence,version,trace_id,export_interval_ns,counter_reset,sequence_gap,sequence_missing,global,delta,queue,latency,drops,conntrack,drr,tins"
		if len(records) != 6 || strings.Join(records[0], ",") != wantHeader {
			t.Fatalf("runtime csv header/rows = %d/%v", len(records), records[0])
		}
		if strings.Join(records[3][:10], "|") != "tun-cake.runtime/v1|2026-12-19T10:00:02Z|1797674402000000000|4|0.4.0|0x10|1000000000|true|true|1" {
			t.Fatalf("runtime csv reset/gap row = %v", records[3][:10])
		}
		if !strings.HasPrefix(records[1][10], `{"packets":100,`) {
			t.Fatalf("runtime csv global column = %q", records[1][10])
		}

		stdout, stderr, code = runP75(t, work, "trace", "export", "--runtime", fixture, "--format", "logfmt")
		if code != 0 || stderr != "" {
			t.Fatalf("runtime logfmt exit=%d stderr=%q", code, stderr)
		}
		lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
		if len(lines) != 5 {
			t.Fatalf("runtime logfmt lines = %d", len(lines))
		}
		if !strings.HasPrefix(lines[0], "schema=tun-cake.runtime/v1 ts=2026-12-19T10:00:00Z ts_ns=1797674400000000000 sequence=1 version=0.4.0 trace_id=0x10 export_interval_ns=1000000000 counter_reset=false sequence_gap=false sequence_missing=0 global=") {
			t.Fatalf("runtime logfmt order = %q", lines[0])
		}
		if !strings.Contains(lines[2], " sequence=4 ") || !strings.Contains(lines[2], " counter_reset=true sequence_gap=true sequence_missing=1 ") {
			t.Fatalf("runtime logfmt reset/gap line = %q", lines[2])
		}
	})

	t.Run("trace_id time window and last align with trace export", func(t *testing.T) {
		stdout, stderr, code := runP75(t, work, "trace", "export", "--runtime", fixture,
			"--trace", "16", "--from", "2026-12-19T10:00:01Z", "--to", "2026-12-19T10:00:02Z", "--format", "logfmt")
		if code != 0 || stderr != "" {
			t.Fatalf("runtime trace/time filter exit=%d stderr=%q", code, stderr)
		}
		lines := strings.Split(strings.TrimSuffix(stdout, "\n"), "\n")
		if len(lines) != 2 || !strings.Contains(lines[0], " sequence=2 ") || !strings.Contains(lines[1], " sequence=4 ") {
			t.Fatalf("runtime trace/time rows = %q", stdout)
		}
		// Decimal trace ID is accepted through the same parser as tracekit IDs.
		stdout, stderr, code = runP75(t, work, "trace", "export", "--runtime", fixture,
			"--trace", "16", "--format", "csv")
		if code != 0 || stderr != "" {
			t.Fatalf("runtime decimal trace filter exit=%d stderr=%q", code, stderr)
		}
		records, err := csv.NewReader(strings.NewReader(stdout)).ReadAll()
		if err != nil || len(records) != 4 {
			t.Fatalf("runtime decimal trace rows=%d err=%v", len(records), err)
		}

		now := time.Now().UTC()
		lastFile := p77WriteRuntimeLines(t,
			p77RuntimeLine(now.Add(-2*time.Hour), 1, "0x30", 10),
			p77RuntimeLine(now.Add(-2*time.Minute), 2, "0x30", 20),
		)
		stdout, stderr, code = runP75(t, work, "trace", "export", "--runtime", lastFile, "--last", "10m")
		if code != 0 || stderr != "" {
			t.Fatalf("runtime --last exit=%d stderr=%q", code, stderr)
		}
		var rows []struct {
			Sequence uint64 `json:"sequence"`
		}
		if err := json.Unmarshal([]byte(stdout), &rows); err != nil || len(rows) != 1 || rows[0].Sequence != 2 {
			t.Fatalf("runtime --last rows=%+v err=%v stdout=%s", rows, err, stdout)
		}
	})

	t.Run("limit skip-bad schema and malformed lines", func(t *testing.T) {
		base := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
		bad := p77WriteRuntimeLines(t,
			p77RuntimeLine(base, 1, "0x10", 10),
			p77RuntimeLine(base.Add(time.Second), 2, "0x10", 20),
			`{"schema":"tun-cake.runtime/v1","ts":"2026-12-19T10:00:02Z","sequence":3,"global":`+"{"+"bad}",
		)
		stdout, stderr, code := runP75(t, work, "trace", "export", "--runtime", bad, "--limit", "2")
		if code != 0 || stderr != "" {
			t.Fatalf("runtime limit exit=%d stderr=%q", code, stderr)
		}
		var rows []struct {
			Sequence uint64 `json:"sequence"`
		}
		if err := json.Unmarshal([]byte(stdout), &rows); err != nil || len(rows) != 2 {
			t.Fatalf("runtime limit rows=%+v err=%v", rows, err)
		}

		stdout, stderr, code = runP75(t, work, "trace", "export", "--runtime", bad)
		if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "tun-cake trace export: ") ||
			!strings.Contains(stderr, "runtime.jsonl:3") {
			t.Fatalf("runtime malformed exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		stdout, stderr, code = runP75(t, work, "trace", "export", "--runtime", bad, "--skip-bad")
		if code != 0 || stderr != "" {
			t.Fatalf("runtime skip-bad exit=%d stderr=%q", code, stderr)
		}
		if err := json.Unmarshal([]byte(stdout), &rows); err != nil || len(rows) != 2 {
			t.Fatalf("runtime skip-bad rows=%+v err=%v", rows, err)
		}

		wrongSchema := p77WriteRuntimeLines(t, `{"schema":"tun-cake.runtime/v2","ts":"2026-12-19T10:00:00Z","sequence":1}`)
		stdout, stderr, code = runP75(t, work, "trace", "export", "--runtime", wrongSchema)
		if code != 1 || stdout != "" || !strings.Contains(stderr, "schema") {
			t.Fatalf("runtime wrong schema exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
	})

	t.Run("aggregation over runtime fields", func(t *testing.T) {
		stdout, stderr, code := runP75(t, work, "trace", "export", "--runtime", fixture,
			"--agg", "sum", "--agg-field", "queue.depth_bytes", "--group-by", "trace", "--format", "csv")
		if code != 0 || stderr != "" {
			t.Fatalf("runtime agg sum exit=%d stderr=%q", code, stderr)
		}
		records, err := csv.NewReader(strings.NewReader(stdout)).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		if len(records) != 3 || strings.Join(records[1], ",") != "sum,queue.depth_bytes,trace,0x10,1700,3,3,0" ||
			strings.Join(records[2], ",") != "sum,queue.depth_bytes,trace,0x20,500,2,2,0" {
			t.Fatalf("runtime agg sum rows = %v", records)
		}

		stdout, stderr, code = runP75(t, work, "trace", "export", "--runtime", fixture,
			"--agg", "p95", "--group-by", "kv:counter_reset", "--format", "logfmt")
		if code != 0 || stderr != "" {
			t.Fatalf("runtime agg p95 exit=%d stderr=%q", code, stderr)
		}
		want := "agg=p95 field=global.packets group_by=kv:counter_reset group=false value=150 events=4 samples=4 skipped=0\n" +
			"agg=p95 field=global.packets group_by=kv:counter_reset group=true value=10 events=1 samples=1 skipped=0\n"
		if stdout != want {
			t.Fatalf("runtime agg p95:\n got %q\nwant %q", stdout, want)
		}

		stdout, stderr, code = runP75(t, work, "trace", "export", "--runtime", fixture,
			"--agg", "avg", "--agg-field", "delta.delivered_bytes", "--group-by", "version", "--format", "logfmt")
		if code != 0 || stderr != "" || !strings.Contains(stdout, "agg=avg field=delta.delivered_bytes group_by=version group=0.4.0 value=820 events=5 samples=5 skipped=0") {
			t.Fatalf("runtime agg avg exit=%d stderr=%q stdout=%q", code, stderr, stdout)
		}
	})

	t.Run("usage runtime and IO exits", func(t *testing.T) {
		usage := []struct {
			name string
			args []string
			want string
		}{
			{"mixed dir", []string{"export", "--dir", work, "--runtime", fixture}, "--runtime cannot be combined"},
			{"mixed file", []string{"export", "--file", fixture, "--runtime", fixture}, "--runtime cannot be combined"},
			{"empty runtime", []string{"export", "--runtime", ""}, "--runtime: file path must not be empty"},
			{"stdin", []string{"export", "--runtime", "-"}, "stdin is disabled"},
			{"event", []string{"export", "--runtime", fixture, "--event", "queue.*"}, "--event is not supported with --runtime"},
			{"level", []string{"export", "--runtime", fixture, "--level", "warn"}, "--level is not supported with --runtime"},
			{"span", []string{"export", "--runtime", fixture, "--span", "0x1"}, "--span is not supported with --runtime"},
			{"kv", []string{"export", "--runtime", fixture, "--kv", "k=v"}, "--kv is not supported with --runtime"},
			{"group", []string{"export", "--runtime", fixture, "--agg", "count", "--group-by", "level"}, "--group-by: unknown"},
		}
		for _, tc := range usage {
			t.Run(tc.name, func(t *testing.T) {
				stdout, stderr, code := runP75(t, work, append([]string{"trace"}, tc.args...)...)
				if code != 2 || stdout != "" || !strings.HasPrefix(stderr, "tun-cake trace export: ") || !strings.Contains(stderr, tc.want) {
					t.Fatalf("exit=%d stdout=%q stderr=%q, want code 2 prefix and %q", code, stdout, stderr, tc.want)
				}
			})
		}

		missing := filepath.Join(t.TempDir(), "missing.jsonl")
		dir := t.TempDir()
		runtime := []struct {
			name string
			path string
			want string
		}{
			{"missing", missing, "--runtime"},
			{"directory", dir, "is a directory"},
		}
		for _, tc := range runtime {
			t.Run(tc.name, func(t *testing.T) {
				stdout, stderr, code := runP75(t, work, "trace", "export", "--runtime", tc.path)
				if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "tun-cake trace export: ") || !strings.Contains(stderr, tc.want) {
					t.Fatalf("exit=%d stdout=%q stderr=%q, want code 1 prefix and %q", code, stdout, stderr, tc.want)
				}
			})
		}
	})

	t.Run("read-only input and output overlap", func(t *testing.T) {
		roDir := t.TempDir()
		roFile := filepath.Join(roDir, "runtime.jsonl")
		data, err := os.ReadFile(fixture)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(roFile, data, 0o644); err != nil {
			t.Fatal(err)
		}
		base := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		if err := os.Chtimes(roFile, base, base); err != nil {
			t.Fatal(err)
		}
		beforeInfo, err := os.Stat(roFile)
		if err != nil {
			t.Fatal(err)
		}

		outPath := filepath.Join(t.TempDir(), "runtime-export.csv")
		stdout, stderr, code := runP75(t, work, "trace", "export", "--runtime", roFile, "--format", "csv", "-o", outPath)
		if code != 0 || stdout != "" || stderr != "" {
			t.Fatalf("runtime -o exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		outData, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatal(err)
		}
		records, err := csv.NewReader(bytes.NewReader(outData)).ReadAll()
		if err != nil || len(records) != 6 {
			t.Fatalf("runtime -o rows=%d err=%v", len(records), err)
		}

		stdout, stderr, code = runP75(t, work, "trace", "export", "--runtime", roFile, "-o", roFile)
		if code != 1 || stdout != "" || !strings.HasPrefix(stderr, "tun-cake trace export: -o ") ||
			!strings.Contains(stderr, "input runtime file") {
			t.Fatalf("runtime self -o exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		afterInfo, err := os.Stat(roFile)
		if err != nil {
			t.Fatal(err)
		}
		afterData, err := os.ReadFile(roFile)
		if err != nil {
			t.Fatal(err)
		}
		if !afterInfo.ModTime().Equal(beforeInfo.ModTime()) || !bytes.Equal(afterData, data) {
			t.Fatalf("runtime input changed: mtime %v -> %v", beforeInfo.ModTime(), afterInfo.ModTime())
		}
	})

	t.Run("version platform and docs indexes stay aligned", func(t *testing.T) {
		stdout, stderr, code := runP75(t, work, "version")
		if code != 0 || stderr != "" || stdout != "0.4.0\n" {
			t.Fatalf("version exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}

		recordRel := filepath.Join("docs", "acceptance", "p77-v05-05-runtime-jsonl.md")
		record := readContractText(t, recordRel)
		for _, want := range []string{
			"P77", "V05-05", "p77-v05-05-runtime-jsonl", "p77-next", "7ea2803", "0.4.0",
			"TestP77V0505RuntimeJSONLContract", "TestP77LocalV0505RuntimeGoldenCorpus",
			"--runtime", "tun-cake.runtime/v1", "trace_id", "sequence_gap", "sequence_missing",
			"counter_reset", "json-array", "csv", "logfmt", "只读", "W7/A9/A10",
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
		for _, want := range []string{"--runtime", "tun-cake.runtime/v1", "sequence_gap", "sequence_missing", "global.packets"} {
			if !strings.Contains(cli, want) {
				t.Errorf("docs/manual/cli.md is missing %q", want)
			}
		}
		contract := readContractText(t, "docs/contract.md")
		for _, want := range []string{"--runtime", "tun-cake.runtime/v1", "sequence_gap", "runtime JSONL"} {
			if !strings.Contains(contract, want) {
				t.Errorf("docs/contract.md is missing %q", want)
			}
		}
		obs := readContractText(t, filepath.Join("docs", "manual", "observability.md"))
		for _, want := range []string{"--runtime", "tun-cake.runtime/v1", "sequence_gap"} {
			if !strings.Contains(obs, want) {
				t.Errorf("docs/manual/observability.md is missing %q", want)
			}
		}
		trouble := readContractText(t, filepath.Join("docs", "manual", "troubleshooting.md"))
		for _, want := range []string{"--runtime", "tun-cake.runtime/v1"} {
			if !strings.Contains(trouble, want) {
				t.Errorf("docs/manual/troubleshooting.md is missing %q", want)
			}
		}
		runbook := readContractText(t, "docs/RUNBOOK.md")
		for _, want := range []string{"--runtime", "tun-cake.runtime/v1"} {
			if !strings.Contains(runbook, want) {
				t.Errorf("docs/RUNBOOK.md is missing %q", want)
			}
		}
		readme := readContractText(t, "README.md")
		for _, want := range []string{"--runtime", "tun-cake.runtime/v1"} {
			if !strings.Contains(readme, want) {
				t.Errorf("README.md is missing %q", want)
			}
		}
		index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
		for _, want := range []string{"P77", "p77-v05-05-runtime-jsonl.md"} {
			if !strings.Contains(index, want) {
				t.Errorf("docs/acceptance/README.md is missing %q", want)
			}
		}
		testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
		if !strings.Contains(testIndex, "p77_v05_05_runtime_jsonl_contract_test.go") {
			t.Errorf("tests/contract/README.md is missing the P77 row")
		}
		changelog := readContractText(t, "CHANGELOG.md")
		if !strings.Contains(changelog, "P77 V05-05 runtime JSONL batch export") {
			t.Errorf("CHANGELOG.md is missing the P77 entry")
		}
		roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
		if !strings.Contains(roadmap, "## 1.47 当前迭代：P77 V05-05 runtime JSONL") {
			t.Errorf("docs/ROADMAP.md is missing the P77 iteration")
		}
		release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
		if !strings.Contains(release, "### 3.37 P77 V05-05 runtime JSONL") {
			t.Errorf("docs/RELEASE.md is missing the P77 entry")
		}
		issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
		if !strings.Contains(issues, "V05-05 已由 P77 实现") {
			t.Errorf("docs/known-issues.md is missing the V05-05 update")
		}
	})
}
