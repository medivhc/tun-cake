package trace_test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/aqm"
	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/trace"
	tk "medivhc/tracekit"
)

type kitLine struct {
	Trace string         `json:"trace"`
	Span  string         `json:"span"`
	Level string         `json:"level"`
	Event string         `json:"event"`
	KV    map[string]any `json:"kv"`
}

func readKitLines(t *testing.T, dir string) []kitLine {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.ndjson"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatalf("no NDJSON segments in %s", dir)
	}
	var out []kitLine
	for _, name := range files {
		f, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			var ln kitLine
			if err := json.Unmarshal(sc.Bytes(), &ln); err != nil {
				f.Close()
				t.Fatalf("%s: %v", name, err)
			}
			out = append(out, ln)
		}
		if err := sc.Err(); err != nil {
			f.Close()
			t.Fatal(err)
		}
		f.Close()
	}
	return out
}

// TestKitObserverEmitsCategories covers the bridge for every event kind and
// checks the two properties operators rely on: a shared trace id on each line
// and drop events carrying their reason at warn level.
func TestKitObserverEmitsCategories(t *testing.T) {
	dir := t.TempDir()
	tr, err := tk.Init(tk.Config{Dir: dir, Capacity: 1024, MinLevel: tk.LevelTrace})
	if err != nil {
		t.Fatal(err)
	}
	span := tr.StartSpan(tk.Span{}, "tun-cake.session")
	obs := trace.NewKitObserver(tr, span)
	if got := obs.TraceID(); got != span.TraceID {
		t.Fatalf("TraceID = %#x, want %#x", got, span.TraceID)
	}

	obs.OnEvent(trace.Event{Kind: trace.EvEnqueue, FlowHash: 0x1234, Tin: 1, Len: 100, Deficit: -7})
	obs.OnEvent(trace.Event{Kind: trace.EvDeliver, FlowHash: 0x1234, Tin: 1, Len: 100, Sojourn: clock.Timestamp(7 * time.Millisecond)})
	obs.OnEvent(trace.Event{Kind: trace.EvDrop, FlowHash: 0x1234, Tin: 1, Len: 100, Reason: aqm.ReasonCongested, Sojourn: clock.Timestamp(9 * time.Millisecond)})
	obs.OnEvent(trace.Event{Kind: trace.EvMark, FlowHash: 0x1234, Tin: 1, Len: 100, Sojourn: clock.Timestamp(8 * time.Millisecond)})
	obs.OnEvent(trace.Event{Kind: trace.EvQueueEmpty, FlowHash: 0x1234, Tin: 1})
	obs.OnEvent(trace.Event{Kind: trace.EvTinSelect, Tin: 2, Deficit: 5})

	tr.End(span)
	if err := tr.Close(); err != nil {
		t.Fatal(err)
	}

	lines := readKitLines(t, dir)
	want := []string{
		trace.EventQueueEnqueue,
		trace.EventQueueDequeue,
		trace.EventQueueDrop,
		trace.EventQueueMark,
		trace.EventQueueEmpty,
		trace.EventTinSelect,
	}
	seen := make(map[string]kitLine, len(lines))
	wantTrace := fmt.Sprintf("%#x", span.TraceID)
	for _, ln := range lines {
		if ln.Trace != wantTrace {
			t.Fatalf("event %q trace = %q, want %q", ln.Event, ln.Trace, wantTrace)
		}
		if ln.Span == "" || ln.Span == "0" {
			t.Fatalf("event %q has no span id", ln.Event)
		}
		seen[ln.Event] = ln
	}
	for _, name := range want {
		if _, ok := seen[name]; !ok {
			t.Errorf("missing %q; got %v", name, keys(seen))
		}
	}

	drop, ok := seen[trace.EventQueueDrop]
	if !ok {
		t.Fatal("drop event missing")
	}
	if drop.Level != "warn" {
		t.Fatalf("drop level = %q, want warn", drop.Level)
	}
	if got, _ := drop.KV["reason"].(string); got != "congested" {
		t.Fatalf("drop reason = %v, want congested", drop.KV["reason"])
	}
	if got, _ := drop.KV["sojourn"].(float64); got != float64(9*time.Millisecond) {
		t.Fatalf("drop sojourn = %v, want %d", drop.KV["sojourn"], 9*time.Millisecond)
	}
}

func keys(m map[string]kitLine) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
