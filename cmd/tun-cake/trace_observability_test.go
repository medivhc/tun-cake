package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/control"
	tk "medivhc/tracekit"
)

func assertTraceMatchesStats(t *testing.T, view control.TraceStatus, stats tk.Stats) {
	t.Helper()
	if view.Capacity != stats.Capacity ||
		view.Emitted != stats.Emitted ||
		view.Dropped != stats.Dropped ||
		view.Truncated != stats.Truncated ||
		view.Written != stats.Written ||
		view.WriteErrors != stats.WriteErrors ||
		view.Rejected != stats.Rejected ||
		view.RingLen != stats.RingLen ||
		view.Segments != stats.Segments ||
		view.Persist != stats.Persist ||
		view.Closed != stats.Closed {
		t.Fatalf("trace view = %+v, does not match tracekit.Stats() = %+v", view, stats)
	}
}

func TestTraceStatusMemoryOnlyReconciles(t *testing.T) {
	cfg, _, err := resolveTraceConfig("", "info", 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	tr, err := initTraceConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10; i++ {
		tr.Emit(tk.LevelInfo, "queue.enqueue", tk.Str("case", "memory"))
	}
	stats := tr.Stats()
	view := control.TraceStatusFromStats(stats, cfg.Dir)
	assertTraceMatchesStats(t, view, stats)
	if view.Capacity != 4 || view.Persist || view.Segments != 0 ||
		view.Emitted != 10 || view.Dropped == 0 || view.RingLen != 4 {
		t.Fatalf("memory-only view = %+v, want capacity=4 persist=false segments=0 emitted=10 dropped>0 ring_len=4", view)
	}
	if view.SegmentFiles != 0 || view.SegmentBytes != 0 {
		t.Fatalf("memory-only disk counts = %d/%d, want 0/0", view.SegmentFiles, view.SegmentBytes)
	}
	if err := tr.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	tr.Emit(tk.LevelInfo, "queue.enqueue", tk.Str("case", "after-close"))
	stats = tr.Stats()
	view = control.TraceStatusFromStats(stats, cfg.Dir)
	assertTraceMatchesStats(t, view, stats)
	if !view.Closed || view.Rejected == 0 {
		t.Fatalf("closed memory view = %+v, want closed=true rejected>0", view)
	}
	if view.SegmentFiles != 0 || view.SegmentBytes != 0 {
		t.Fatalf("closed memory disk counts = %d/%d, want 0/0", view.SegmentFiles, view.SegmentBytes)
	}
}

func TestTraceStatusPersistentScanReconciles(t *testing.T) {
	dir := t.TempDir()
	tr, err := tk.Init(tk.Config{
		Capacity:      64,
		Dir:           dir,
		SegmentBytes:  256,
		FlushInterval: time.Millisecond,
		MinLevel:      tk.LevelTrace,
	})
	if err != nil {
		t.Fatal(err)
	}
	payload := strings.Repeat("x", 80)
	const events = 12
	for i := 0; i < events; i++ {
		tr.Emit(tk.LevelInfo, "queue.enqueue", tk.Str("payload", payload))
	}
	if err := tr.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	stats := tr.Stats()
	view := control.TraceStatusFromStats(stats, dir)
	assertTraceMatchesStats(t, view, stats)
	if !view.Persist || !view.Closed || view.Written != events {
		t.Fatalf("persistent view = %+v, want persist/closed/written=%d", view, events)
	}
	if view.Segments < 2 {
		t.Fatalf("segments = %d, want >= 2 with 256 B rotation", view.Segments)
	}
	files, err := filepath.Glob(filepath.Join(dir, "tracekit-*.ndjson"))
	if err != nil {
		t.Fatal(err)
	}
	if view.SegmentFiles != len(files) || view.SegmentFiles == 0 {
		t.Fatalf("segment_files = %d, glob = %d (%v)", view.SegmentFiles, len(files), files)
	}
	var total int64
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil {
			t.Fatal(err)
		}
		total += info.Size()
	}
	if view.SegmentBytes != total || view.SegmentBytes <= 0 {
		t.Fatalf("segment_bytes = %d, want %d", view.SegmentBytes, total)
	}

	// The scan counts every tracekit-*.ndjson regular file in the directory,
	// not only the files created by this tracer, and ignores other names.
	if err := os.WriteFile(filepath.Join(dir, "tracekit-extra.ndjson"), []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "other.ndjson"), []byte("ignored"), 0o644); err != nil {
		t.Fatal(err)
	}
	extra := control.TraceStatusFromStats(stats, dir)
	if extra.SegmentFiles != view.SegmentFiles+1 || extra.SegmentBytes != view.SegmentBytes+3 {
		t.Fatalf("scan with extra file = files %d bytes %d, want %d/%d",
			extra.SegmentFiles, extra.SegmentBytes, view.SegmentFiles+1, view.SegmentBytes+3)
	}
}

type failingTraceSink struct {
	writeErr error
	flushErr error
}

func (s *failingTraceSink) WriteLine([]byte) error { return s.writeErr }
func (s *failingTraceSink) Flush() error           { return s.flushErr }
func (s *failingTraceSink) Close() error           { return nil }

type failingTraceBackend struct {
	sink tk.Sink
}

func (b failingTraceBackend) Open(tk.BackendConfig) (tk.Sink, error) {
	return b.sink, nil
}

func TestTraceStatusWriteErrorsReconcile(t *testing.T) {
	writeErr := errors.New("write failed")
	flushErr := errors.New("flush failed")

	t.Run("WriteLine and Flush errors", func(t *testing.T) {
		sink := &failingTraceSink{writeErr: writeErr, flushErr: flushErr}
		tr, err := tk.Init(tk.Config{
			Capacity:      16,
			Backend:       failingTraceBackend{sink: sink},
			FlushInterval: time.Hour,
			MinLevel:      tk.LevelTrace,
		})
		if err != nil {
			t.Fatal(err)
		}
		const events = 5
		for i := 0; i < events; i++ {
			tr.Emit(tk.LevelInfo, "queue.enqueue", tk.Str("case", "errors"))
		}
		if err := tr.Flush(); !errors.Is(err, flushErr) {
			t.Fatalf("Flush error = %v, want %v", err, flushErr)
		}
		stats := tr.Stats()
		view := control.TraceStatusFromStats(stats, "")
		assertTraceMatchesStats(t, view, stats)
		if view.Written != 0 || view.WriteErrors != events+1 {
			t.Fatalf("write-error view = %+v, want written=0 write_errors=%d", view, events+1)
		}
		if !view.Persist || view.SegmentFiles != 0 || view.SegmentBytes != 0 {
			t.Fatalf("empty-dir persistent view = %+v, want persist=true disk=0/0", view)
		}
	})

	t.Run("Flush-only error still increments WriteErrors", func(t *testing.T) {
		sink := &failingTraceSink{flushErr: flushErr}
		tr, err := tk.Init(tk.Config{
			Capacity:      16,
			Backend:       failingTraceBackend{sink: sink},
			FlushInterval: time.Hour,
			MinLevel:      tk.LevelTrace,
		})
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 2; i++ {
			tr.Emit(tk.LevelInfo, "queue.enqueue", tk.Str("case", "flush-error"))
		}
		if err := tr.Flush(); !errors.Is(err, flushErr) {
			t.Fatalf("Flush error = %v, want %v", err, flushErr)
		}
		stats := tr.Stats()
		view := control.TraceStatusFromStats(stats, "")
		assertTraceMatchesStats(t, view, stats)
		if view.Written != 2 || view.WriteErrors != 1 {
			t.Fatalf("flush-error view = %+v, want written=2 write_errors=1", view)
		}
	})
}
