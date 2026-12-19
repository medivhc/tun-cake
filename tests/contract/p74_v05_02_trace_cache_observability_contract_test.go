package contract_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
	"github.com/medivhc/tun-cake/internal/stats"
	tkc "medivhc/tracekit"
)

var p74TraceMetricTypes = map[string]string{
	"tun_cake_trace_capacity":           "gauge",
	"tun_cake_trace_ring_len":           "gauge",
	"tun_cake_trace_emitted_total":      "counter",
	"tun_cake_trace_dropped_total":      "counter",
	"tun_cake_trace_truncated_total":    "counter",
	"tun_cake_trace_written_total":      "counter",
	"tun_cake_trace_write_errors_total": "counter",
	"tun_cake_trace_rejected_total":     "counter",
	"tun_cake_trace_segments_total":     "counter",
	"tun_cake_trace_persist":            "gauge",
	"tun_cake_trace_closed":             "gauge",
	"tun_cake_trace_segment_files":      "gauge",
	"tun_cake_trace_segment_bytes":      "gauge",
}

func p74ExpectedTrace(st tkc.Stats, files int, bytes int64) control.TraceStatus {
	return control.TraceStatus{
		Capacity:     st.Capacity,
		Emitted:      st.Emitted,
		Dropped:      st.Dropped,
		Truncated:    st.Truncated,
		Written:      st.Written,
		WriteErrors:  st.WriteErrors,
		Rejected:     st.Rejected,
		RingLen:      st.RingLen,
		Segments:     st.Segments,
		Persist:      st.Persist,
		Closed:       st.Closed,
		SegmentFiles: files,
		SegmentBytes: bytes,
	}
}

func p74Publisher(tr control.TraceStatus, withProvider bool) *control.Publisher {
	pub := control.NewPublisher(config.Default(), "/tmp/p74-contract.sock", "0.4.0", 4242)
	if withProvider {
		pub.SetTraceProvider(func() control.TraceStatus { return tr })
	}
	pub.PublishAt(stats.Snapshot{
		Global: stats.CounterSnapshot{
			Packets: 90, Bytes: 5400, Drops: 3, IngressDrops: 1,
			ClassifyHits: 90, ClassifyMisses: 10,
		},
		Connections:  stats.ConnectionSnapshot{New: 2, Closed: 1, Abnormal: 0},
		ActiveQueues: 1,
		Tins:         []stats.TinSnapshot{{SentPackets: 90, SentBytes: 5400}},
	}, time.Now())
	return pub
}

// TestP74V0502TraceCacheObservabilityContract pins the V05-02 surface from
// docs/design/v05-m0.md and docs/manual/observability.md §5:
//
//   - status JSON (CLI and /status) gains a trace object with tracekit.Stats()
//     counters plus read-only host-side segment_files/segment_bytes;
//   - /metrics adds 13 unlabelled tun_cake_trace_* families after the existing
//     metrics, while no-snapshot scrapes still expose only build_info/up 0;
//   - every counter reconciles with tracekit.Stats(); WriteErrors covers
//     WriteLine and Flush; memory-only mode reports zero disk usage;
//   - existing keys, defaults, version 0.4.0 / versionCode=7 and W7/A9/A10
//     BLOCKED/NOT RUN/BLOCKED invariants stay unchanged.
func TestP74V0502TraceCacheObservabilityContract(t *testing.T) {
	t.Run("status JSON and table expose trace fields", func(t *testing.T) {
		want := control.TraceStatus{
			Capacity: 1024, Emitted: 40, Dropped: 3, Truncated: 2, Written: 30,
			WriteErrors: 4, Rejected: 5, RingLen: 6, Segments: 7,
			Persist: true, Closed: true, SegmentFiles: 7, SegmentBytes: 123456,
		}
		pub := p74Publisher(want, true)
		handler := control.NewHTTPHandler(pub, "0.4.0")

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("/status = %d, want 200", rec.Code)
		}
		var raw map[string]json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatalf("status JSON: %v", err)
		}
		traceRaw, ok := raw["trace"]
		if !ok {
			t.Fatal("status JSON is missing top-level trace")
		}
		for _, key := range []string{
			"capacity", "emitted", "dropped", "truncated", "written",
			"write_errors", "rejected", "ring_len", "segments", "persist",
			"closed", "segment_files", "segment_bytes",
		} {
			var obj map[string]json.RawMessage
			if err := json.Unmarshal(traceRaw, &obj); err != nil {
				t.Fatalf("trace JSON: %v", err)
			}
			if _, ok := obj[key]; !ok {
				t.Errorf("trace.%s missing", key)
			}
		}
		var got control.TraceStatus
		if err := json.Unmarshal(traceRaw, &got); err != nil {
			t.Fatalf("decode trace: %v", err)
		}
		if got != want {
			t.Fatalf("HTTP trace = %+v, want %+v", got, want)
		}

		var cli bytes.Buffer
		if err := control.WriteStatus(&cli, pub.Status(), control.FormatJSON); err != nil {
			t.Fatalf("WriteStatus JSON: %v", err)
		}
		var cliObj struct {
			Trace control.TraceStatus `json:"trace"`
		}
		if err := json.Unmarshal(cli.Bytes(), &cliObj); err != nil {
			t.Fatalf("CLI status JSON: %v", err)
		}
		if cliObj.Trace != want {
			t.Fatalf("CLI trace = %+v, want %+v", cliObj.Trace, want)
		}

		var table bytes.Buffer
		if err := control.WriteStatus(&table, pub.Status(), control.FormatTable); err != nil {
			t.Fatalf("WriteStatus table: %v", err)
		}
		out := table.String()
		for _, tok := range []string{
			"tun-cake status", "connections", "trace cache", "trace disk",
			"capacity=1024", "ring_len=6", "emitted=40", "truncated=2",
			"rejected=5", "written=30", "write_errors=4", "segments=7",
			"persist=true", "closed=true", "segment_files=7", "segment_bytes=",
		} {
			if !strings.Contains(out, tok) {
				t.Errorf("status table missing %q:\n%s", tok, out)
			}
		}
	})

	t.Run("no provider publishes zero trace values and zero metrics", func(t *testing.T) {
		pub := p74Publisher(control.TraceStatus{}, false)
		handler := control.NewHTTPHandler(pub, "0.4.0")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status", nil))
		var obj struct {
			Trace control.TraceStatus `json:"trace"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &obj); err != nil {
			t.Fatalf("status JSON: %v", err)
		}
		if obj.Trace != (control.TraceStatus{}) {
			t.Fatalf("trace without provider = %+v, want zero", obj.Trace)
		}
		p := parsePromText(t, scrapeMetrics(t, handler))
		for name, typ := range p74TraceMetricTypes {
			if got := p.types[name]; got != typ {
				t.Errorf("%s TYPE = %q, want %q", name, got, typ)
			}
			if p.helps[name] == "" {
				t.Errorf("%s has no HELP", name)
			}
			if got := p.mustSeries(t, name, nil); got != 0 {
				t.Errorf("%s = %v, want 0", name, got)
			}
		}
	})

	t.Run("metrics expose trace values with documented types", func(t *testing.T) {
		tr := control.TraceStatus{
			Capacity: 32768, Emitted: 100, Dropped: 11, Truncated: 2,
			Written: 87, WriteErrors: 3, Rejected: 4, RingLen: 5, Segments: 6,
			Persist: true, Closed: true, SegmentFiles: 8, SegmentBytes: 4096,
		}
		pub := p74Publisher(tr, true)
		body := scrapeMetrics(t, control.NewHTTPHandler(pub, "0.4.0"))
		p := parsePromText(t, body)
		want := map[string]float64{
			"tun_cake_trace_capacity":           32768,
			"tun_cake_trace_ring_len":           5,
			"tun_cake_trace_emitted_total":      100,
			"tun_cake_trace_dropped_total":      11,
			"tun_cake_trace_truncated_total":    2,
			"tun_cake_trace_written_total":      87,
			"tun_cake_trace_write_errors_total": 3,
			"tun_cake_trace_rejected_total":     4,
			"tun_cake_trace_segments_total":     6,
			"tun_cake_trace_persist":            1,
			"tun_cake_trace_closed":             1,
			"tun_cake_trace_segment_files":      8,
			"tun_cake_trace_segment_bytes":      4096,
		}
		for name, typ := range p74TraceMetricTypes {
			if got := p.types[name]; got != typ {
				t.Errorf("%s TYPE = %q, want %q", name, got, typ)
			}
			if p.helps[name] == "" {
				t.Errorf("%s has no HELP", name)
			}
			if _, ok := want[name]; !ok {
				t.Errorf("test missing expected value for %s", name)
				continue
			}
			if got := p.mustSeries(t, name, nil); got != want[name] {
				t.Errorf("%s = %v, want %v", name, got, want[name])
			}
		}
		for _, s := range p.samples {
			if strings.HasPrefix(s.name, "tun_cake_trace_") && len(s.labels) != 0 {
				t.Errorf("trace metric %s unexpectedly has labels %v", s.name, s.labels)
			}
		}
		// Existing families stay alongside the appended trace families.
		for _, name := range []string{"tun_cake_build_info", "tun_cake_up", "tun_cake_packets_total"} {
			if _, ok := p.types[name]; !ok {
				t.Errorf("existing metric family %s disappeared", name)
			}
		}
		// Trace families are appended after the RTT histogram families.
		if idx, traceIdx := strings.Index(body, "# TYPE tun_cake_tin_rtt_seconds"), strings.Index(body, "# TYPE tun_cake_trace_capacity"); idx < 0 || traceIdx < 0 || idx > traceIdx {
			t.Errorf("trace metrics are not appended after existing metrics: rtt=%d trace=%d", idx, traceIdx)
		}
	})

	t.Run("no snapshot keeps legacy metrics and status envelope", func(t *testing.T) {
		empty := control.NewPublisher(config.Default(), "/tmp/p74-contract.sock", "0.4.0", 4242)
		empty.SetTraceProvider(func() control.TraceStatus {
			return control.TraceStatus{Capacity: 1024, Persist: true}
		})
		handler := control.NewHTTPHandler(empty, "0.4.0")
		body := scrapeMetrics(t, handler)
		p := parsePromText(t, body)
		if got := p.mustSeries(t, "tun_cake_up", nil); got != 0 {
			t.Fatalf("pre-snapshot up = %v, want 0", got)
		}
		if strings.Contains(body, "tun_cake_trace_") {
			t.Fatalf("pre-snapshot /metrics leaked trace families:\n%s", body)
		}
		for name := range p.types {
			if name != "tun_cake_build_info" && name != "tun_cake_up" {
				t.Errorf("pre-snapshot /metrics exposed unexpected family %s", name)
			}
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status", nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("pre-snapshot /status = %d, want 503", rec.Code)
		}
	})

	t.Run("memory-only trace reconciles with Stats and keeps disk zero", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "tracekit-existing.ndjson"), []byte("ignored"), 0o644); err != nil {
			t.Fatal(err)
		}
		tr, err := tkc.Init(tkc.Config{Capacity: 4, FlushInterval: time.Hour, MinLevel: tkc.LevelTrace})
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 10; i++ {
			tr.Emit(tkc.LevelInfo, "queue.enqueue", tkc.Str("case", "memory"))
		}
		st := tr.Stats()
		got := control.TraceStatusFromStats(st, dir)
		if want := p74ExpectedTrace(st, 0, 0); got != want {
			t.Fatalf("memory trace view = %+v, want %+v", got, want)
		}
		if got.Capacity != 4 || got.Persist || got.Segments != 0 || got.Emitted != 10 || got.Dropped == 0 || got.RingLen != 4 {
			t.Fatalf("memory trace view = %+v, want capacity=4 persist=false segments=0 emitted=10 dropped>0 ring_len=4", got)
		}
		if err := tr.Close(); err != nil {
			t.Fatal(err)
		}
		tr.Emit(tkc.LevelInfo, "queue.enqueue", tkc.Str("case", "after-close"))
		st = tr.Stats()
		got = control.TraceStatusFromStats(st, dir)
		if want := p74ExpectedTrace(st, 0, 0); got != want {
			t.Fatalf("closed memory view = %+v, want %+v", got, want)
		}
		if !got.Closed || got.Rejected == 0 {
			t.Fatalf("closed memory view = %+v, want closed and rejected>0", got)
		}
	})

	t.Run("persistent trace scans segments and reconciles with Stats", func(t *testing.T) {
		dir := t.TempDir()
		tr, err := tkc.Init(tkc.Config{
			Capacity: 64, Dir: dir, SegmentBytes: 256,
			FlushInterval: time.Millisecond, MinLevel: tkc.LevelTrace,
		})
		if err != nil {
			t.Fatal(err)
		}
		payload := strings.Repeat("x", 80)
		const events = 12
		for i := 0; i < events; i++ {
			tr.Emit(tkc.LevelInfo, "queue.enqueue", tkc.Str("payload", payload))
		}
		if err := tr.Close(); err != nil {
			t.Fatal(err)
		}
		st := tr.Stats()
		files, err := filepath.Glob(filepath.Join(dir, "tracekit-*.ndjson"))
		if err != nil {
			t.Fatal(err)
		}
		var total int64
		for _, f := range files {
			info, err := os.Stat(f)
			if err != nil {
				t.Fatal(err)
			}
			total += info.Size()
		}
		if len(files) == 0 || total == 0 {
			t.Fatalf("rotated segments = files %d bytes %d, want non-zero", len(files), total)
		}
		got := control.TraceStatusFromStats(st, dir)
		if want := p74ExpectedTrace(st, len(files), total); got != want {
			t.Fatalf("persistent trace view = %+v, want %+v", got, want)
		}
		if !got.Persist || !got.Closed || got.Written != events || got.Segments < 2 {
			t.Fatalf("persistent trace view = %+v, want persist/closed/written=%d/segments>=2", got, events)
		}
		// A failed scan only zeroes the disk fields and keeps the tracekit
		// counters intact.
		missing := control.TraceStatusFromStats(st, filepath.Join(dir, "does-not-exist"))
		if want := p74ExpectedTrace(st, 0, 0); missing != want {
			t.Fatalf("failed scan view = %+v, want %+v", missing, want)
		}
	})

	recordRel := filepath.Join("docs", "acceptance", "p74-v05-02-trace-cache-observability.md")
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P74", "V05-02", "p74-v05-02-trace-cache-observability",
		"51fb7b0", "0.4.0", "tracekit.Stats()", "WriteLine", "Flush",
		"segment_files", "segment_bytes", "8 MiB", "KI-09",
		"TestP74V0502TraceCacheObservabilityContract",
		"W7/A9/A10", "BLOCKED", "NOT RUN",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	for name := range p74TraceMetricTypes {
		if !strings.Contains(record, name) {
			t.Errorf("%s is missing %q", recordRel, name)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	obs := readContractText(t, filepath.Join("docs", "manual", "observability.md"))
	trouble := readContractText(t, filepath.Join("docs", "manual", "troubleshooting.md"))
	cli := readContractText(t, filepath.Join("docs", "manual", "cli.md"))
	for name := range p74TraceMetricTypes {
		for label, doc := range map[string]string{
			"observability.md":   obs,
			"troubleshooting.md": trouble,
		} {
			if !strings.Contains(doc, name) {
				t.Errorf("%s is missing %q", label, name)
			}
		}
	}
	for _, want := range []string{
		"capacity", "emitted", "dropped", "truncated", "written",
		"write_errors", "rejected", "ring_len", "segments", "persist",
		"closed", "segment_files", "segment_bytes",
	} {
		if !strings.Contains(cli, want) {
			t.Errorf("docs/manual/cli.md is missing trace field %q", want)
		}
	}
	for _, want := range []string{"V05-02", "tracekit.Stats()", "WriteLine", "Flush", "8 MiB", "KI-09"} {
		if !strings.Contains(obs, want) {
			t.Errorf("docs/manual/observability.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P74 V05-02 trace cache observability",
		"51fb7b0",
		"p74-v05-02-trace-cache-observability.md",
		"TestP74V0502TraceCacheObservabilityContract",
		"tun_cake_trace_capacity",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}
	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.32 P74 V05-02 trace cache observability",
		"51fb7b0",
		"p74-v05-02-trace-cache-observability.md",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}
	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.42 当前迭代：P74 V05-02 trace 缓存可观测面",
		"51fb7b0",
		"p74-v05-02-trace-cache-observability.md",
		"tun_cake_trace_capacity",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}
	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{
		"P74 V05-02 复核", "51fb7b0", "p74-v05-02-trace-cache-observability.md", "KI-09",
	} {
		if !strings.Contains(issues, want) {
			t.Errorf("docs/known-issues.md is missing %q", want)
		}
	}
	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P74", "p74-v05-02-trace-cache-observability.md", "tun_cake_trace_", "-trace-dir",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}
	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{
		"p74_v05_02_trace_cache_observability_contract_test.go", "P74 V05-02",
	} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	main := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
	for _, want := range []string{
		`var version = "0.4.0"`, "SetTraceProvider", "TraceStatusFromStats",
	} {
		if !strings.Contains(main, want) {
			t.Errorf("cmd/tun-cake/main.go is missing %q", want)
		}
	}
	gradle := readContractText(t, filepath.Join("android", "app", "build.gradle.kts"))
	if !strings.Contains(gradle, "versionCode = 7") || !strings.Contains(gradle, `versionName = "0.4.0"`) {
		t.Errorf("android/app/build.gradle.kts does not keep versionCode=7/versionName=0.4.0")
	}
}
