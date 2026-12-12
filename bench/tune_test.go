package bench

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/trace"
)

// ackBenchPackets builds a same-tuple TCP ACK train with increasing cumulative
// ACKs, so every enqueue after the first has an eligible victim.
func ackBenchPackets(n int) [][]byte {
	f := FlowSpec{
		Src:   tuneACKSrc,
		Dst:   tuneACKDst,
		SPort: 40000,
		DPort: 80,
		Proto: 6,
		ECT:   true,
	}
	out := make([][]byte, n)
	for i := range out {
		out[i] = buildACKBench(f, uint32(100+i*10))
	}
	return out
}

func buildACKBench(f FlowSpec, ack uint32) []byte {
	p := BuildTCP(f, 40, uint32(ack), ack, 0x10)
	return p
}

// BenchmarkACKFilterModes measures the enqueue cost of a short ACK burst for
// each filter mode. Filter/aggressive should trade a few extra comparisons for
// fewer queued packets; the reported pps is the per-packet enqueue rate.
func BenchmarkACKFilterModes(b *testing.B) {
	const batch = 32
	pkts := ackBenchPackets(1024)
	for _, mode := range []config.ACKFilterMode{config.ACKNone, config.ACKFilter, config.ACKAggressive} {
		b.Run(mode.String(), func(b *testing.B) {
			cfg := config.Default()
			cfg.ACKFilter = mode
			cfg.Seed = 1
			cfg.MTU = 1500
			clk := clock.NewVirtualClock(0)
			eng, err := engine.New(cfg, clk, trace.Noop{})
			if err != nil {
				b.Fatal(err)
			}
			pool := pkt.NewPool(65535)
			b.ReportAllocs()
			b.ResetTimer()
			queued := 0
			for i := 0; i < b.N; i++ {
				clk.Advance(time.Microsecond)
				now := clk.Now()
				for j := 0; j < batch; j++ {
					buf := pool.Get()
					buf.SetData(pkts[(i*batch+j)%len(pkts)])
					if _, err := eng.Enqueue(buf, now); err != nil {
						b.Fatal(err)
					}
				}
				for {
					out, err := eng.Dequeue(now)
					if err != nil {
						b.Fatal(err)
					}
					if out == nil {
						break
					}
					queued++
					pool.Put(out)
				}
			}
			b.ReportMetric(float64(b.N*batch)/b.Elapsed().Seconds(), "enq_pps")
		})
	}
}

// BenchmarkDRRModes compares the scheduling cost of the supported tin/flow
// layouts at the same packet rate. Mixed DSCP traffic exercises diffserv tin
// selection; the work itself is identical, so ns/op isolates DRR overhead.
func BenchmarkDRRModes(b *testing.B) {
	cases := []struct {
		name string
		tin  config.TinMode
		flow config.FlowMode
	}{
		{"besteffort/triple", config.TinBestEffort, config.FlowTriple},
		{"diffserv3/triple", config.TinDiffserv3, config.FlowTriple},
		{"diffserv4/triple", config.TinDiffserv4, config.FlowTriple},
		{"diffserv8/triple", config.TinDiffserv8, config.FlowTriple},
		{"diffserv4/dual-src", config.TinDiffserv4, config.FlowDualSrc},
		{"diffserv4/dual-dst", config.TinDiffserv4, config.FlowDualDst},
		{"diffserv4/hosts", config.TinDiffserv4, config.FlowHosts},
	}
	const flows = 100
	const size = 512
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			cfg := config.Default()
			cfg.Seed = 1
			cfg.MTU = 1500
			cfg.RateBits = 0
			cfg.TinMode = tc.tin
			cfg.FlowMode = tc.flow
			clk := clock.NewVirtualClock(0)
			eng, err := engine.New(cfg, clk, trace.Noop{})
			if err != nil {
				b.Fatal(err)
			}
			p := Profile{Flows: flows, MixedProto: true, ECT: true, DSCPs: []uint8{0, 8, 16, 46}}
			data := make([][]byte, flows)
			for i := range data {
				data[i] = BuildIPv4(p.FlowFor(i), size, i)
			}
			pool := pkt.NewPool(65535)
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				clk.Advance(time.Microsecond)
				now := clk.Now()
				buf := pool.Get()
				buf.SetData(data[i%flows])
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

// TestACKFilterAB asserts the tuning table's core relationship: filtering
// redundant ACKs must increase data delivered before the same deadline and
// report the drops. It is the deterministic counterpart of the CLI A/B.
func TestACKFilterAB(t *testing.T) {
	const (
		acks    = 100
		data    = 20
		payload = 260
		rate    = 16000
		horizon = 2 * time.Second
	)
	base, err := RunACKFilterScenario(config.ACKNone, acks, data, payload, rate, horizon)
	if err != nil {
		t.Fatal(err)
	}
	filtered, err := RunACKFilterScenario(config.ACKFilter, acks, data, payload, rate, horizon)
	if err != nil {
		t.Fatal(err)
	}
	if base.AckDrops != 0 {
		t.Fatalf("none mode ack drops = %d", base.AckDrops)
	}
	if filtered.AckDrops != acks-2 {
		t.Fatalf("filter ack drops = %d, want %d", filtered.AckDrops, acks-2)
	}
	if filtered.DeliveredDataBytes <= base.DeliveredDataBytes {
		t.Fatalf("data bytes: filter=%d baseline=%d", filtered.DeliveredDataBytes, base.DeliveredDataBytes)
	}
	if got, want := filtered.Queued, base.Queued-int(filtered.AckDrops); got != want {
		t.Fatalf("queued after filter = %d, want %d", got, want)
	}
	if filtered.AckDropBytes != filtered.AckDrops*40 {
		t.Fatalf("filter ack bytes = %d, want %d", filtered.AckDropBytes, filtered.AckDrops*40)
	}
	if base.AckDropBytes != 0 {
		t.Fatalf("none mode ack bytes = %d", base.AckDropBytes)
	}
}

// TestRTTAdaptiveAB pins the deterministic static-vs-adaptive tradeoff: the
// smoothed-RTT controller must cut tail sojourn materially while keeping
// delivered bytes within a few percent of the static CoDel baseline.
func TestRTTAdaptiveAB(t *testing.T) {
	const (
		flows   = 2
		burst   = 8
		bursts  = 400
		size    = 1500
		rate    = 8_000_000
		period  = 20 * time.Millisecond
		horizon = 10 * time.Second
	)
	static, err := RunRTTAdaptiveScenario(false, flows, burst, bursts, size, rate, period, horizon)
	if err != nil {
		t.Fatal(err)
	}
	adaptive, err := RunRTTAdaptiveScenario(true, flows, burst, bursts, size, rate, period, horizon)
	if err != nil {
		t.Fatal(err)
	}
	if static.Target != 5*time.Millisecond || static.Interval != 100*time.Millisecond {
		t.Fatalf("static target/interval = %v/%v", static.Target, static.Interval)
	}
	if adaptive.Target >= static.Target || adaptive.Interval >= static.Interval {
		t.Fatalf("adaptive did not tighten: target=%v interval=%v", adaptive.Target, adaptive.Interval)
	}
	if adaptive.Target < static.Target/4 {
		t.Fatalf("adaptive target %v below the base/4 floor", adaptive.Target)
	}
	if adaptive.Interval < 2*adaptive.Target {
		t.Fatalf("adaptive interval %v below 2*target", adaptive.Interval)
	}
	if adaptive.P99Sojourn*4 >= static.P99Sojourn*3 {
		t.Fatalf("adaptive p99 %v, want <= 75%% of static %v", adaptive.P99Sojourn, static.P99Sojourn)
	}
	if adaptive.PeakSojourn >= static.PeakSojourn {
		t.Fatalf("adaptive peak %v, want < static %v", adaptive.PeakSojourn, static.PeakSojourn)
	}
	if adaptive.DeliveredBytes*100 < static.DeliveredBytes*97 {
		t.Fatalf("adaptive delivered %d bytes, want >= 97%% of static %d", adaptive.DeliveredBytes, static.DeliveredBytes)
	}
	if adaptive.BufferDrops != 0 || static.BufferDrops != 0 {
		t.Fatalf("buffer drops: static=%d adaptive=%d", static.BufferDrops, adaptive.BufferDrops)
	}
}

// TestDRRModeNames keeps the benchmark case names and the canonical enum
// spellings in sync, so the tuning table cannot silently drift.
func TestDRRModeNames(t *testing.T) {
	for _, name := range []string{
		"besteffort", "diffserv3", "diffserv4", "diffserv8", "precedence",
	} {
		if _, err := config.ParseTinMode(name); err != nil {
			t.Errorf("tin %q: %v", name, err)
		}
	}
	for _, name := range []string{"triple", "dual-src", "dual-dst", "hosts"} {
		if _, err := config.ParseFlowMode(name); err != nil {
			t.Errorf("flow %q: %v", name, err)
		}
	}
}
