package bench

import (
	"fmt"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/trace"
)

// noopWorkload is the empty baseline: pool get + copy + put with no
// classifier, queue, AQM or shaper. It bounds what the harness itself costs.
type noopWorkload struct {
	pool *pkt.Pool
	data []byte
}

func newNoopWorkload(size int) *noopWorkload {
	return &noopWorkload{
		pool: pkt.NewPool(65535),
		data: BuildIPv4(FlowSpec{SPort: 1024, DPort: 443, Proto: 6, ECT: true}, size, 0),
	}
}

func (w *noopWorkload) step() error {
	buf := w.pool.Get()
	buf.SetData(w.data)
	w.pool.Put(buf)
	return nil
}

// BenchmarkBaselineNoop is the empty baseline: pool get + copy + put with no
// classifier, queue, AQM or shaper. It bounds what the harness itself costs.
func BenchmarkBaselineNoop(b *testing.B) {
	for _, size := range []int{64, 512, 1500} {
		b.Run(fmt.Sprintf("%dB", size), func(b *testing.B) {
			w := newNoopWorkload(size)
			b.SetBytes(int64(size))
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

// engineWorkload is the full in-memory packet path:
// classify -> flowset hash/queue -> DRR -> shaper, with unlimited rate. It is
// shared by the benchmarks and the regression budget test.
type engineWorkload struct {
	clk  *clock.VirtualClock
	eng  *engine.Engine
	pool *pkt.Pool
	pkts [][]byte
	next int
}

func newEngineWorkload(flows, size int) (*engineWorkload, error) {
	return newEngineWorkloadWithObserver(flows, size, trace.Noop{})
}

func newEngineWorkloadWithObserver(flows, size int, observer trace.Observer) (*engineWorkload, error) {
	cfg := config.Default()
	cfg.Seed = 1
	cfg.MTU = 1500
	clk := clock.NewVirtualClock(0)
	eng, err := engine.New(cfg, clk, observer)
	if err != nil {
		return nil, err
	}
	p := Profile{Flows: flows, MixedProto: true, ECT: true}
	pkts := make([][]byte, flows)
	for i := range pkts {
		pkts[i] = BuildIPv4(p.FlowFor(i%flows), size, i)
	}
	return &engineWorkload{
		clk:  clk,
		eng:  eng,
		pool: pkt.NewPool(65535),
		pkts: pkts,
	}, nil
}

func (w *engineWorkload) step() error {
	w.clk.Advance(time.Microsecond)
	now := w.clk.Now()
	buf := w.pool.Get()
	buf.SetData(w.pkts[w.next%len(w.pkts)])
	w.next++
	res, err := w.eng.Enqueue(buf, now)
	if err != nil {
		return err
	}
	if !res.Queued {
		return fmt.Errorf("enqueue not queued: %+v", res)
	}
	out, err := w.eng.Dequeue(now)
	if err != nil {
		return err
	}
	if out == nil {
		return fmt.Errorf("dequeue returned nil at op %d", w.next)
	}
	w.pool.Put(out)
	return nil
}

func benchmarkEngineWorkload(b *testing.B, flows, size int) {
	w, err := newEngineWorkload(flows, size)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(size))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := w.step(); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "pps")
}

// BenchmarkEngineEnqueueDequeue measures the full in-memory packet path:
// classify -> flowset hash/queue -> DRR -> shaper, with unlimited rate.
func BenchmarkEngineEnqueueDequeue(b *testing.B) {
	for _, flows := range []int{1, 100} {
		for _, size := range []int{64, 1500} {
			name := fmt.Sprintf("flows=%d/size=%d", flows, size)
			b.Run(name, func(b *testing.B) { benchmarkEngineWorkload(b, flows, size) })
		}
	}
}

// BenchmarkEngineFlowScale keeps one Engine alive and cycles packets across a
// connection gradient. It isolates per-packet flow-table/DRR cost from the
// traffic generator and from the wall-clock sweep in -mode=connsweep.
func BenchmarkEngineFlowScale(b *testing.B) {
	for _, flows := range []int{1, 8, 64, 256} {
		for _, size := range []int{64, 512, 1500} {
			name := fmt.Sprintf("conns=%d/size=%d", flows, size)
			b.Run(name, func(b *testing.B) { benchmarkEngineWorkload(b, flows, size) })
		}
	}
}

// classifyWorkload isolates header parsing + flow/host hashing.
type classifyWorkload struct {
	c   classify.Classifier
	buf *pkt.Buffer
}

func newClassifyWorkload() *classifyWorkload {
	p := Profile{Flows: 1, MixedProto: true, ECT: true}
	data := BuildIPv4(p.FlowFor(0), 1500, 0)
	cfg := config.Default()
	cfg.Seed = 1
	buf := &pkt.Buffer{}
	buf.SetData(data)
	return &classifyWorkload{c: classify.New(cfg), buf: buf}
}

func (w *classifyWorkload) step() error {
	_, err := w.c.Classify(w.buf)
	return err
}

// BenchmarkParseClassify isolates header parsing + flow/host hashing.
func BenchmarkParseClassify(b *testing.B) {
	w := newClassifyWorkload()
	b.SetBytes(int64(len(w.buf.Data)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := w.step(); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "pps")
}

// BenchmarkGenerate measures synthetic packet construction only.
func BenchmarkGenerate(b *testing.B) {
	p := Profile{
		Packets:    1000,
		Flows:      100,
		Sizes:      []int{64, 512, 1500},
		Pattern:    CBR,
		Interval:   100 * time.Microsecond,
		Seed:       1,
		MixedProto: true,
		ECT:        true,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := p.Generate(); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(b.N*p.Packets)/b.Elapsed().Seconds(), "gen-pps")
}
