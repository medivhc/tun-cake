package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tk "medivhc/tracekit"
)

func TestResolveTraceConfigDefaultsAndValidation(t *testing.T) {
	cases := []struct {
		name         string
		dir          string
		level        string
		capacity     int
		flush        time.Duration
		wantCapacity int
		wantFlush    time.Duration
		wantClamped  bool
		wantErr      string
	}{
		{
			name:         "process defaults",
			dir:          "./out",
			level:        "info",
			capacity:     defaultTraceCapacity,
			flush:        defaultTraceFlush,
			wantCapacity: 32768,
			wantFlush:    100 * time.Millisecond,
		},
		{
			name:         "zero means process defaults not sdk capacity",
			level:        "debug",
			capacity:     0,
			flush:        0,
			wantCapacity: 32768,
			wantFlush:    100 * time.Millisecond,
		},
		{
			name:         "nonzero values pass through to tracekit",
			dir:          "/var/lib/tun-cake/trace",
			level:        "warn",
			capacity:     1000,
			flush:        250 * time.Millisecond,
			wantCapacity: 1000,
			wantFlush:    250 * time.Millisecond,
		},
		{
			name:         "sdk default capacity accepted explicitly",
			level:        "info",
			capacity:     65536,
			flush:        100 * time.Millisecond,
			wantCapacity: 65536,
			wantFlush:    100 * time.Millisecond,
		},
		{
			name:         "max capacity accepted",
			level:        "info",
			capacity:     1 << 20,
			flush:        time.Second,
			wantCapacity: 1 << 20,
			wantFlush:    time.Second,
		},
		{
			name:         "sub millisecond flush clamps with warning",
			level:        "info",
			capacity:     32768,
			flush:        500 * time.Microsecond,
			wantCapacity: 32768,
			wantFlush:    minTraceFlush,
			wantClamped:  true,
		},
		{
			name:         "one millisecond flush accepted without warning",
			level:        "info",
			capacity:     32768,
			flush:        minTraceFlush,
			wantCapacity: 32768,
			wantFlush:    minTraceFlush,
		},
		{
			name:         "max flush accepted",
			level:        "info",
			capacity:     32768,
			flush:        maxTraceFlush,
			wantCapacity: 32768,
			wantFlush:    maxTraceFlush,
		},
		{
			name:     "negative capacity",
			level:    "info",
			capacity: -1,
			flush:    100 * time.Millisecond,
			wantErr:  "trace-capacity must be >= 0",
		},
		{
			name:     "capacity over max",
			level:    "info",
			capacity: 1048577,
			flush:    100 * time.Millisecond,
			wantErr:  "trace-capacity must be <= 1048576",
		},
		{
			name:     "negative flush",
			level:    "info",
			capacity: 32768,
			flush:    -time.Millisecond,
			wantErr:  "trace-flush must be >= 0",
		},
		{
			name:     "flush over max",
			level:    "info",
			capacity: 32768,
			flush:    11 * time.Second,
			wantErr:  "trace-flush must be <= 10s",
		},
		{
			name:     "invalid level",
			level:    "nonsense",
			capacity: 32768,
			flush:    100 * time.Millisecond,
			wantErr:  `tracekit: invalid level "nonsense"`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, clamped, err := resolveTraceConfig(tc.dir, tc.level, tc.capacity, tc.flush)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("resolveTraceConfig accepted invalid input")
				}
				if got := err.Error(); got != tc.wantErr {
					t.Fatalf("error = %q, want %q", got, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveTraceConfig: %v", err)
			}
			if clamped != tc.wantClamped {
				t.Errorf("clamped = %v, want %v", clamped, tc.wantClamped)
			}
			if cfg.Capacity != tc.wantCapacity {
				t.Errorf("capacity = %d, want %d", cfg.Capacity, tc.wantCapacity)
			}
			if cfg.FlushInterval != tc.wantFlush {
				t.Errorf("flush = %s, want %s", cfg.FlushInterval, tc.wantFlush)
			}
			if cfg.Dir != tc.dir {
				t.Errorf("dir = %q, want %q", cfg.Dir, tc.dir)
			}
		})
	}
}

// TestInitTraceLifecycle pins the two storage modes from docs/design/v05-m0.md
// §2.3: an empty dir is memory-only, a non-empty dir persists and flushes on
// Close.
func TestInitTraceLifecycle(t *testing.T) {
	t.Run("memory only", func(t *testing.T) {
		cfg, _, err := resolveTraceConfig("", "trace", 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		tr, err := initTraceConfig(cfg)
		if err != nil {
			t.Fatal(err)
		}
		stats := tr.Stats()
		if stats.Capacity != 32768 || stats.Persist || stats.Segments != 0 {
			t.Fatalf("initial stats = %+v, want capacity=32768 persist=false segments=0", stats)
		}
		tr.Emit(tk.LevelInfo, "queue.enqueue", tk.Str("reason", "test"))
		if got := tr.Stats(); got.Emitted != 1 || got.Written != 0 || got.Persist {
			t.Fatalf("memory-only stats after emit = %+v", got)
		}
		if events := tr.Snapshot(); len(events) != 1 || events[0].Name != "queue.enqueue" {
			t.Fatalf("snapshot = %+v, want one queue.enqueue event", events)
		}
		if err := tr.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if got := tr.Stats(); !got.Closed || got.Segments != 0 || got.Written != 0 {
			t.Fatalf("memory-only stats after close = %+v", got)
		}
	})

	t.Run("disk rounds capacity and flushes on close", func(t *testing.T) {
		dir := t.TempDir()
		cfg, _, err := resolveTraceConfig(dir, "info", 1000, 5*time.Millisecond)
		if err != nil {
			t.Fatal(err)
		}
		tr, err := initTraceConfig(cfg)
		if err != nil {
			t.Fatal(err)
		}
		stats := tr.Stats()
		if stats.Capacity != 1024 || !stats.Persist {
			t.Fatalf("initial stats = %+v, want rounded capacity=1024 persist=true", stats)
		}
		tr.Emit(tk.LevelInfo, "session.test", tk.Str("case", "lifecycle"))
		if err := tr.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		stats = tr.Stats()
		if stats.Written != 1 || stats.Segments != 1 {
			t.Fatalf("stats after close = %+v, want written=1 segments=1", stats)
		}
		files, err := filepath.Glob(filepath.Join(dir, "tracekit-*.ndjson"))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) != 1 {
			t.Fatalf("segments = %v, want 1 file", files)
		}
		data, err := os.ReadFile(files[0])
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), `"event":"session.test"`) {
			t.Fatalf("segment does not contain flushed event: %s", data)
		}
	})

	t.Run("default 8MiB rotation", func(t *testing.T) {
		dir := t.TempDir()
		cfg, _, err := resolveTraceConfig(dir, "info", 40000, 100*time.Millisecond)
		if err != nil {
			t.Fatal(err)
		}
		tr, err := initTraceConfig(cfg)
		if err != nil {
			t.Fatal(err)
		}
		payload := strings.Repeat("x", 200)
		const events = 40000
		for i := 0; i < events; i++ {
			tr.Emit(tk.LevelInfo, "queue.enqueue", tk.Str("payload", payload))
		}
		if err := tr.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		stats := tr.Stats()
		if stats.Emitted != events || stats.Written != events || stats.Dropped != 0 || stats.Truncated != 0 {
			t.Fatalf("stats = %+v, want emitted/written=%d no drops/truncation", stats, events)
		}
		if stats.Segments != 2 {
			t.Fatalf("segments = %d, want 2 at default 8 MiB rotation", stats.Segments)
		}
		files, err := filepath.Glob(filepath.Join(dir, "tracekit-*.ndjson"))
		if err != nil {
			t.Fatal(err)
		}
		if len(files) != 2 {
			t.Fatalf("segment files = %v, want 2", files)
		}
	})
}
