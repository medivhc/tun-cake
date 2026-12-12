package bench

import (
	"net/netip"
	"sort"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/testgen"
	"github.com/medivhc/tun-cake/internal/trace"
)

// RTTAdaptiveObservation is the deterministic static-vs-adaptive comparison
// for the smoothed-RTT target controller.
type RTTAdaptiveObservation struct {
	Mode             string        `json:"mode"`
	Adaptive         bool          `json:"adaptive"`
	Flows            int           `json:"flows"`
	Bursts           int           `json:"bursts"`
	PacketsPerBurst  int           `json:"packets_per_burst"`
	OfferedBytes     uint64        `json:"offered_bytes"`
	DeliveredBytes   uint64        `json:"delivered_bytes"`
	DeliveredPackets uint64        `json:"delivered_packets"`
	Drops            uint64        `json:"drops"`
	BufferDrops      uint64        `json:"buffer_drops"`
	BaseDelay        time.Duration `json:"base_delay_ns"`
	Target           time.Duration `json:"target_ns"`
	Interval         time.Duration `json:"interval_ns"`
	AvgSojourn       time.Duration `json:"avg_sojourn_ns"`
	P50Sojourn       time.Duration `json:"p50_sojourn_ns"`
	P99Sojourn       time.Duration `json:"p99_sojourn_ns"`
	PeakSojourn      time.Duration `json:"peak_sojourn_ns"`
	VirtualSpan      time.Duration `json:"virtual_span_ns"`
	Wall             time.Duration `json:"wall_ns"`
}

// RunRTTAdaptiveScenario drives a bursty overload through the real engine. Each
// burst enqueues PacketsPerBurst 1500-byte packets per flow at once; the link
// drains at rateBits. The static and adaptive runs use the same seed, arrival
// pattern and packet order, so the only difference is cfg.RTTAuto.
//
// ECN is left off deliberately: with marking enabled the queue can grow to the
// buffer limit, which would hide the CoDel target controller.
func RunRTTAdaptiveScenario(adaptive bool, flows, packetsPerBurst, bursts, size int, rateBits uint64, period, horizon time.Duration) (RTTAdaptiveObservation, error) {
	obs := RTTAdaptiveObservation{
		Mode:            "static",
		Adaptive:        adaptive,
		Flows:           flows,
		Bursts:          bursts,
		PacketsPerBurst: packetsPerBurst,
	}
	if adaptive {
		obs.Mode = "adaptive"
	}
	if flows < 1 {
		flows = 1
	}
	cfg := config.Default()
	cfg.RateBits = rateBits
	cfg.MTU = 1500
	cfg.Interval = 100 * time.Millisecond
	cfg.Target = 5 * time.Millisecond
	cfg.Seed = 1
	cfg.ECN = false
	cfg.RTTAuto = adaptive
	clk := clock.NewVirtualClock(0)
	eng, err := engine.New(cfg, clk, trace.Noop{})
	if err != nil {
		return obs, err
	}

	type arrival struct {
		at clock.Timestamp
		b  *pkt.Buffer
	}
	specs := make([]testgen.FlowSpec, flows)
	for i := range specs {
		specs[i] = testgen.FlowSpec{
			Src:   netip.AddrFrom4([4]byte{10, 1, 0, byte(1 + i)}),
			Dst:   netip.AddrFrom4([4]byte{10, 2, 0, 1}),
			SPort: uint16(40000 + i),
			DPort: 9000,
			Proto: 17,
		}
	}
	arrivals := make([]arrival, 0, flows*packetsPerBurst*bursts)
	seq := 0
	for burst := 0; burst < bursts; burst++ {
		at := clock.Timestamp(time.Duration(burst) * period)
		for i := 0; i < packetsPerBurst; i++ {
			for f := range specs {
				b := &pkt.Buffer{}
				b.SetData(testgen.BuildIPv4(specs[f], size, seq))
				seq++
				arrivals = append(arrivals, arrival{at: at, b: b})
				obs.OfferedBytes += uint64(size)
			}
		}
	}
	sort.SliceStable(arrivals, func(i, j int) bool { return arrivals[i].at < arrivals[j].at })

	start := time.Now()
	now := clock.Timestamp(0)
	deadline := clock.Timestamp(horizon)
	var sojourns []time.Duration
	idx := 0
	for i := 0; i < 50_000_000; i++ {
		for idx < len(arrivals) && arrivals[idx].at <= now {
			if _, err := eng.Enqueue(arrivals[idx].b, arrivals[idx].at); err != nil {
				return obs, err
			}
			idx++
		}
		for {
			b, err := eng.Dequeue(now)
			if err != nil {
				return obs, err
			}
			if b == nil {
				break
			}
			obs.DeliveredPackets++
			obs.DeliveredBytes += uint64(b.Len)
			sojourns = append(sojourns, time.Duration(now-b.EnqueueTS))
		}
		if idx >= len(arrivals) && eng.QueueLen() == 0 {
			break
		}
		next := deadline
		if idx < len(arrivals) && arrivals[idx].at < next {
			next = arrivals[idx].at
		}
		if dl, ok := eng.NextDeadline(now); ok && dl > now && dl < next {
			next = dl
		}
		if next <= now {
			next = now + 1
		}
		now = next
		if now > deadline {
			break
		}
	}
	obs.Wall = time.Since(start)
	obs.VirtualSpan = time.Duration(now)
	obs.AvgSojourn = tuneMean(sojourns)
	obs.P50Sojourn = tunePercentile(sojourns, 0.50)
	obs.P99Sojourn = tunePercentile(sojourns, 0.99)
	obs.PeakSojourn = tunePeak(sojourns)
	snap := eng.SnapshotAt(now)
	obs.Drops = snap.Global.Drops
	obs.BufferDrops = snap.Global.BufferDrops
	if len(snap.Tins) > 0 {
		obs.BaseDelay = snap.Tins[0].BaseDelay
		obs.Target = snap.Tins[0].Target
		obs.Interval = snap.Tins[0].Interval
	}
	return obs, nil
}

func tuneMean(v []time.Duration) time.Duration {
	if len(v) == 0 {
		return 0
	}
	var sum int64
	for _, d := range v {
		sum += int64(d)
	}
	return time.Duration(sum / int64(len(v)))
}

func tunePeak(v []time.Duration) time.Duration {
	var peak time.Duration
	for _, d := range v {
		if d > peak {
			peak = d
		}
	}
	return peak
}
