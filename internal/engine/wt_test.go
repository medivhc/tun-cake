package engine_test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/trace"
	tk "medivhc/tracekit"
)

type engineTraceLine struct {
	Trace string `json:"trace"`
	Event string `json:"event"`
}

// TestTracekitEngineSmoke is the CI coverage check from tracekit's integration
// contract: a real enqueue/dequeue cycle must land the queue event categories
// in NDJSON with one shared trace id.
func TestTracekitEngineSmoke(t *testing.T) {
	dir := t.TempDir()
	tr, err := tk.Init(tk.Config{Dir: dir, Capacity: 1024, MinLevel: tk.LevelInfo})
	if err != nil {
		t.Fatal(err)
	}
	span := tr.StartSpan(tk.Span{}, "tun-cake.session")

	e, err := engine.New(config.Default(), clock.NewVirtualClock(0), trace.NewKitObserver(tr, span))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Enqueue(buffer(64), 0); err != nil {
		t.Fatal(err)
	}
	if out, err := e.Dequeue(0); err != nil || out == nil {
		t.Fatalf("dequeue: %p %v", out, err)
	}

	tr.EmitSpan(span, tk.LevelInfo, "session.stop")
	tr.End(span)
	if err := tr.Close(); err != nil {
		t.Fatal(err)
	}

	files, err := filepath.Glob(filepath.Join(dir, "*.ndjson"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no NDJSON segments: %v", err)
	}
	wantTrace := fmt.Sprintf("%#x", span.TraceID)
	seen := map[string]bool{}
	for _, name := range files {
		f, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var ln engineTraceLine
			if err := json.Unmarshal(sc.Bytes(), &ln); err != nil {
				f.Close()
				t.Fatalf("%s: %v", name, err)
			}
			if ln.Trace != wantTrace {
				f.Close()
				t.Fatalf("event %q trace = %q, want %q", ln.Event, ln.Trace, wantTrace)
			}
			seen[ln.Event] = true
		}
		if err := sc.Err(); err != nil {
			f.Close()
			t.Fatal(err)
		}
		f.Close()
	}

	for _, name := range []string{trace.EventQueueEnqueue, trace.EventQueueDequeue, trace.EventQueueEmpty} {
		if !seen[name] {
			t.Errorf("missing %q in NDJSON", name)
		}
	}
}
