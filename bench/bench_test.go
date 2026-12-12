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

// BenchmarkBaselineNoop is the empty baseline: pool get + copy + put with no
// classifier, queue, AQM or shaper. It bounds what the harness itself costs.
func BenchmarkBaselineNoop(b *testing.B) {
	for _, size := range []int{64, 512, 1500} {
		b.Run(fmt.Sprintf("%dB", size), func(b *testing.B) {
			data := BuildIPv4(FlowSpec{
				SPort: 1024, DPort: 443, Proto: 6, ECT: true,
			}, size, 0)
			pool := pkt.NewPool(65535)
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				buf := pool.Get()
				buf.SetData(data)
				pool.Put(buf)
			}
			b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "pps")
		})
	}
}

// BenchmarkEngineEnqueueDequeue measures the full in-memory packet path:
// classify -> flowset hash/queue -> DRR -> shaper, with unlimited rate.
func BenchmarkEngineEnqueueDequeue(b *testing.B) {
	for _, flows := range []int{1, 100} {
		for _, size := range []int{64, 1500} {
			name := fmt.Sprintf("flows=%d/size=%d", flows, size)
			b.Run(name, func(b *testing.B) {
				cfg := config.Default()
				cfg.Seed = 1
				cfg.MTU = 1500
				clk := clock.NewVirtualClock(0)
				eng, err := engine.New(cfg, clk, trace.Noop{})
				if err != nil {
					b.Fatal(err)
				}
				p := Profile{Flows: flows, MixedProto: true, ECT: true}
				pkts := make([][]byte, flows)
				for i := range pkts {
					pkts[i] = BuildIPv4(p.FlowFor(i%flows), size, i)
				}
				pool := pkt.NewPool(65535)
				b.SetBytes(int64(size))
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					clk.Advance(time.Microsecond)
					now := clk.Now()
					buf := pool.Get()
					buf.SetData(pkts[i%flows])
					res, err := eng.Enqueue(buf, now)
					if err != nil || !res.Queued {
						b.Fatalf("enqueue: %+v %v", res, err)
					}
					out, err := eng.Dequeue(now)
					if err != nil {
						b.Fatal(err)
					}
					if out == nil {
						b.Fatalf("dequeue returned nil at op %d", i)
					}
					pool.Put(out)
				}
				b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "pps")
			})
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
			b.Run(name, func(b *testing.B) {
				cfg := config.Default()
				cfg.Seed = 1
				cfg.MTU = 1500
				clk := clock.NewVirtualClock(0)
				eng, err := engine.New(cfg, clk, trace.Noop{})
				if err != nil {
					b.Fatal(err)
				}
				p := Profile{Flows: flows, MixedProto: true, ECT: true}
				pkts := make([][]byte, flows)
				for i := range pkts {
					pkts[i] = BuildIPv4(p.FlowFor(i%flows), size, i)
				}
				pool := pkt.NewPool(65535)
				b.SetBytes(int64(size))
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					clk.Advance(time.Microsecond)
					now := clk.Now()
					buf := pool.Get()
					buf.SetData(pkts[i%flows])
					res, err := eng.Enqueue(buf, now)
					if err != nil || !res.Queued {
						b.Fatalf("enqueue: %+v %v", res, err)
					}
					out, err := eng.Dequeue(now)
					if err != nil {
						b.Fatal(err)
					}
					if out == nil {
						b.Fatalf("dequeue returned nil at op %d", i)
					}
					pool.Put(out)
				}
				b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "pps")
			})
		}
	}
}

// BenchmarkParseClassify isolates header parsing + flow/host hashing.
func BenchmarkParseClassify(b *testing.B) {
	p := Profile{Flows: 1, MixedProto: true, ECT: true}
	data := BuildIPv4(p.FlowFor(0), 1500, 0)
	cfg := config.Default()
	cfg.Seed = 1
	c := classify.New(cfg)
	buf := &pkt.Buffer{}
	buf.SetData(data)
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := c.Classify(buf); err != nil {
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
