package control

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"medivhc/tracekit"
)

func nilConfigForTest() config.Config { return config.Default() }

func TestTraceStatusFromStats(t *testing.T) {
	dir := t.TempDir()
	writeFile := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeFile("tracekit-000001-000001.ndjson", "12345")
	writeFile("tracekit-000002-000000.ndjson", "123")
	writeFile("other.ndjson", "ignored")
	writeFile("tracekit-notes.txt", "ignored")
	if err := os.Mkdir(filepath.Join(dir, "tracekit-dir.ndjson"), 0o755); err != nil {
		t.Fatal(err)
	}

	stats := tracekit.Stats{
		Capacity: 1024, Emitted: 20, Dropped: 2, Truncated: 1, Written: 17,
		WriteErrors: 3, Rejected: 4, RingLen: 5, Segments: 2, Persist: true,
		Closed: false,
	}
	got := TraceStatusFromStats(stats, dir)
	if got.Capacity != stats.Capacity || got.Emitted != stats.Emitted ||
		got.Dropped != stats.Dropped || got.Truncated != stats.Truncated ||
		got.Written != stats.Written || got.WriteErrors != stats.WriteErrors ||
		got.Rejected != stats.Rejected || got.RingLen != stats.RingLen ||
		got.Segments != stats.Segments || got.Persist != stats.Persist ||
		got.Closed != stats.Closed {
		t.Fatalf("stats mapping = %+v, want %+v", got, stats)
	}
	if got.SegmentFiles != 2 || got.SegmentBytes != int64(len("12345")+len("123")) {
		t.Fatalf("disk scan = files=%d bytes=%d, want 2/%d", got.SegmentFiles, got.SegmentBytes, len("12345")+len("123"))
	}

	// Memory-only mode reports zero disk usage even if the directory contains
	// matching files; an empty or unreadable directory also reports zero.
	stats.Persist = false
	if mem := TraceStatusFromStats(stats, dir); mem.SegmentFiles != 0 || mem.SegmentBytes != 0 {
		t.Fatalf("memory-only disk fields = %d/%d, want 0/0", mem.SegmentFiles, mem.SegmentBytes)
	}
	stats.Persist = true
	if missing := TraceStatusFromStats(stats, filepath.Join(dir, "does-not-exist")); missing.SegmentFiles != 0 || missing.SegmentBytes != 0 {
		t.Fatalf("missing-dir disk fields = %d/%d, want 0/0", missing.SegmentFiles, missing.SegmentBytes)
	}
	if empty := TraceStatusFromStats(stats, ""); empty.SegmentFiles != 0 || empty.SegmentBytes != 0 {
		t.Fatalf("empty-dir disk fields = %d/%d, want 0/0", empty.SegmentFiles, empty.SegmentBytes)
	}
}

func TestPublisherTraceProvider(t *testing.T) {
	p := NewPublisher(nilConfigForTest(), "/tmp/trace.sock", "1.2.3", 42)
	snap := sampleSnapshot()

	// Without a provider the trace block is still present as a zero value.
	p.PublishAt(snap, p.started.Add(time.Second))
	if got := p.Status().Trace; got != (TraceStatus{}) {
		t.Fatalf("default trace status = %+v, want zero", got)
	}

	first := TraceStatus{
		Capacity: 1024, Emitted: 10, Dropped: 1, Truncated: 1, Written: 8,
		WriteErrors: 1, Rejected: 2, RingLen: 3, Segments: 2, Persist: true,
		Closed: false, SegmentFiles: 2, SegmentBytes: 4096,
	}
	p.SetTraceProvider(func() TraceStatus { return first })
	p.PublishAt(snap, p.started.Add(2*time.Second))
	st := p.Status()
	if st.Trace != first {
		t.Fatalf("published trace = %+v, want %+v", st.Trace, first)
	}

	// A later publish must not mutate the previously published immutable
	// snapshot, and clearing the provider returns to zero values.
	second := first
	second.Emitted = 99
	p.SetTraceProvider(func() TraceStatus { return second })
	p.PublishAt(snap, p.started.Add(3*time.Second))
	if st.Trace != first {
		t.Fatalf("previous snapshot mutated: %+v, want %+v", st.Trace, first)
	}
	if got := p.Status().Trace; got != second {
		t.Fatalf("latest trace = %+v, want %+v", got, second)
	}
	p.SetTraceProvider(nil)
	p.PublishAt(snap, p.started.Add(4*time.Second))
	if got := p.Status().Trace; got != (TraceStatus{}) {
		t.Fatalf("cleared provider trace = %+v, want zero", got)
	}
}

func TestTraceMetricsExposition(t *testing.T) {
	p := NewPublisher(nilConfigForTest(), "/tmp/trace.sock", "1.2.3", 1)
	p.SetTraceProvider(func() TraceStatus {
		return TraceStatus{
			Capacity: 1024, Emitted: 11, Dropped: 2, Truncated: 1, Written: 7,
			WriteErrors: 3, Rejected: 4, RingLen: 5, Segments: 2, Persist: true,
			Closed: true, SegmentFiles: 2, SegmentBytes: 4096,
		}
	})
	p.PublishAt(sampleSnapshot(), time.Now())
	rec := httptest.NewRecorder()
	NewHTTPHandler(p, "1.2.3").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := rec.Body.String()
	for _, want := range []string{
		"tun_cake_trace_capacity 1024\n",
		"tun_cake_trace_ring_len 5\n",
		"tun_cake_trace_emitted_total 11\n",
		"tun_cake_trace_dropped_total 2\n",
		"tun_cake_trace_truncated_total 1\n",
		"tun_cake_trace_written_total 7\n",
		"tun_cake_trace_write_errors_total 3\n",
		"tun_cake_trace_rejected_total 4\n",
		"tun_cake_trace_segments_total 2\n",
		"tun_cake_trace_persist 1\n",
		"tun_cake_trace_closed 1\n",
		"tun_cake_trace_segment_files 2\n",
		"tun_cake_trace_segment_bytes 4096\n",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics missing %q:\n%s", want, body)
		}
	}

	// No snapshot: even with a trace provider installed, only build_info/up are
	// advertised and no trace metric family leaks ahead of the first publish.
	empty := NewPublisher(nilConfigForTest(), "/tmp/trace.sock", "1.2.3", 1)
	empty.SetTraceProvider(func() TraceStatus { return TraceStatus{Capacity: 1024} })
	rec = httptest.NewRecorder()
	NewHTTPHandler(empty, "1.2.3").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body = rec.Body.String()
	if !strings.Contains(body, "tun_cake_up 0") {
		t.Fatalf("pre-snapshot metrics missing up 0:\n%s", body)
	}
	if strings.Contains(body, "tun_cake_trace_") {
		t.Fatalf("pre-snapshot metrics must not expose trace families:\n%s", body)
	}
}

func TestWriteStatusTraceRows(t *testing.T) {
	p := NewPublisher(nilConfigForTest(), "/tmp/trace.sock", "1.2.3", 1)
	p.SetTraceProvider(func() TraceStatus {
		return TraceStatus{
			Capacity: 1024, Emitted: 11, Dropped: 2, Truncated: 1, Written: 7,
			WriteErrors: 3, Rejected: 4, RingLen: 5, Segments: 2, Persist: true,
			SegmentFiles: 2, SegmentBytes: 4096,
		}
	})
	p.PublishAt(sampleSnapshot(), p.started.Add(time.Second))
	var buf bytes.Buffer
	if err := WriteStatus(&buf, p.Status(), FormatTable); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{
		"trace cache",
		"capacity=1024 ring_len=5 emitted=11 dropped=2 truncated=1 rejected=4 written=7 write_errors=3 segments=2",
		"trace disk",
		"persist=true closed=false segment_files=2 segment_bytes=4.0 KiB",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("status table missing %q:\n%s", want, out)
		}
	}
}
