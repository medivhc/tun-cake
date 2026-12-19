package bench

import (
	"fmt"
	"net/netip"
	"testing"

	"github.com/medivhc/tun-cake/internal/trace"
	tk "medivhc/tracekit"
)

// discardSink lets the benchmark exercise tracekit's persist=true background
// drain/flush loop without filesystem noise. An empty Backend.Open result would
// fail Init, so this backend returns a concrete no-op sink.
type discardSink struct{}

func (discardSink) WriteLine([]byte) error { return nil }
func (discardSink) Flush() error           { return nil }
func (discardSink) Close() error           { return nil }

type discardBackend struct{}

func (discardBackend) Open(tk.BackendConfig) (tk.Sink, error) { return discardSink{}, nil }

// newTracedEngineWorkload builds the same 100-flow engine path used by
// TestPerfRegressionBudget, optionally with a memory-only tracekit ring and
// KitObserver. A zero capacity keeps tracing off (trace.Noop).
func newTracedEngineWorkload(flows, size, capacity int) (*engineWorkload, *tk.Tracer, error) {
	return newTracedEngineWorkloadConfig(flows, size, capacity, false)
}

func newTracedEngineWorkloadConfig(flows, size, capacity int, flush bool) (*engineWorkload, *tk.Tracer, error) {
	if capacity <= 0 {
		w, err := newEngineWorkload(flows, size)
		return w, nil, err
	}
	cfg := tk.Config{Capacity: capacity, MinLevel: tk.LevelInfo}
	if flush {
		// persist=true starts tracekit's background drain/flush goroutine; the
		// discard sink keeps the benchmark focused on hot-path overhead.
		cfg.Backend = discardBackend{}
	}
	tr, err := tk.Init(cfg)
	if err != nil {
		return nil, nil, err
	}
	span := tr.StartSpan(tk.Span{}, "tun-cake.trace-hotpath")
	w, err := newEngineWorkloadWithObserver(flows, size, trace.NewKitObserver(tr, span))
	if err != nil {
		_ = tr.Close()
		return nil, nil, err
	}
	return w, tr, nil
}

// BenchmarkTraceHotPath compares the full in-memory packet path with tracing
// off and with tracekit enabled at the 0.4.0 default capacity (32768) and the
// SDK default capacity (65536). Both traced cases are memory-only (-trace-dir
// "") and should stay 0 B/op / 0 allocs/op.
func BenchmarkTraceHotPath(b *testing.B) {
	for _, tc := range []struct {
		name     string
		capacity int
		flush    bool
	}{
		{"off", 0, false},
		{"on/capacity=32768", 32768, false},
		{"on/capacity=65536", 65536, false},
		{"on/capacity=32768/flush", 32768, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			w, tr, err := newTracedEngineWorkloadConfig(100, 1500, tc.capacity, tc.flush)
			if err != nil {
				b.Fatal(err)
			}
			if tr != nil {
				defer tr.Close()
			}
			b.SetBytes(1500)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := w.step(); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "pps")
		})
	}
}

// TestTraceCapacityGuard pins the V05-06 capacity contract from
// docs/design/v05-m0.md §2.5: 32768 and 65536 are both preallocated fixed-size
// rings, KitObserver emits with zero allocations even after the ring wraps,
// and a memory-only tracer never creates disk segments.
func TestTraceCapacityGuard(t *testing.T) {
	conn := &trace.ConnInfo{
		IPVersion: 6, Proto: 6,
		Src: netip.MustParseAddr("10.0.0.1"), Dst: netip.MustParseAddr("2001:db8::1"),
		SPort: 1234, DPort: 443, Packets: 3, Bytes: 192, State: "sparse",
	}
	ev := trace.Event{Kind: trace.EvAckDrop, FlowHash: 0x1234, Tin: 1, Len: 1500, Deficit: -7, Conn: conn}
	for _, capacity := range []int{32768, 65536} {
		t.Run(fmt.Sprintf("capacity=%d", capacity), func(t *testing.T) {
			tr, err := tk.Init(tk.Config{Capacity: capacity, MinLevel: tk.LevelInfo})
			if err != nil {
				t.Fatal(err)
			}
			span := tr.StartSpan(tk.Span{}, "tun-cake.capacity-guard")
			obs := trace.NewKitObserver(tr, span)

			if got := tr.Stats(); got.Capacity != capacity || got.Persist || got.Segments != 0 || got.Written != 0 {
				t.Fatalf("initial stats = %+v, want memory-only capacity=%d", got, capacity)
			}

			if allocs := testing.AllocsPerRun(1000, func() { obs.OnEvent(ev) }); allocs != 0 {
				t.Fatalf("allocs/op before wrap = %.1f, want 0", allocs)
			}
			before := tr.Stats().Emitted
			extra := uint64(64)
			for i := uint64(0); i < uint64(capacity)+extra; i++ {
				obs.OnEvent(ev)
			}
			got := tr.Stats()
			if got.Emitted != before+uint64(capacity)+extra {
				t.Fatalf("emitted = %d, want %d", got.Emitted, before+uint64(capacity)+extra)
			}
			if got.RingLen != capacity {
				t.Fatalf("ring_len = %d, want capacity %d", got.RingLen, capacity)
			}
			if wantDropped := before + extra; got.Dropped != wantDropped {
				t.Fatalf("dropped = %d, want %d after wrap", got.Dropped, wantDropped)
			}
			if got.Persist || got.Segments != 0 || got.Written != 0 {
				t.Fatalf("memory-only tracer touched disk: %+v", got)
			}
			if allocs := testing.AllocsPerRun(1000, func() { obs.OnEvent(ev) }); allocs != 0 {
				t.Fatalf("allocs/op after wrap = %.1f, want 0", allocs)
			}
			if err := tr.Close(); err != nil {
				t.Fatal(err)
			}
			if closed := tr.Stats(); !closed.Closed || closed.Persist || closed.Segments != 0 {
				t.Fatalf("stats after close = %+v, want closed memory-only", closed)
			}
		})
	}
}
