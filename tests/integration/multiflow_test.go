package integration_test

import (
	"math"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/testgen"
)

// unlimited returns a config with no shaper and an AQM so permissive that it
// never drops; the multi-flow scheduling tests are about DRR/queueing, not AQM.
func unlimited() config.Config {
	cfg := config.Default()
	cfg.Seed = 1
	cfg.MTU = 1500
	cfg.RateBits = 0
	cfg.Target = 24 * time.Hour
	cfg.Interval = 24 * time.Hour
	return cfg
}

// TestMultiFlowDRRFairness pins the multi-flow contract: when N flows are
// backlogged at the same instant, DRR serves them round-robin with equal packet
// counts and no starvation.
func TestMultiFlowDRRFairness(t *testing.T) {
	const (
		flows      = 8
		perFlow    = 250
		packetSize = 512
	)
	p := testgen.Profile{
		Name:       "fairness",
		Packets:    flows * perFlow,
		Flows:      flows,
		Sizes:      []int{packetSize},
		Pattern:    testgen.CBR,
		Interval:   0, // everything arrives at t=0: maximum contention
		Seed:       1,
		MixedProto: true,
		ECT:        true,
	}
	res := runProfile(t, p, unlimited())

	if got, want := int(res.Enqueued), flows*perFlow; got != want {
		t.Fatalf("enqueued = %d, want %d", got, want)
	}
	if res.Dropped != 0 {
		t.Fatalf("dropped = %d, want 0 with unlimited shaper", res.Dropped)
	}
	if got, want := len(res.Delivered), flows*perFlow; got != want {
		t.Fatalf("delivered = %d, want %d", got, want)
	}
	if res.BadOrder != 0 || res.DupIDs != 0 {
		t.Fatalf("per-flow ordering broken: bad_order=%d dup_ids=%d", res.BadOrder, res.DupIDs)
	}

	for flow := 0; flow < flows; flow++ {
		if got := res.FlowDelivered[flow]; got != perFlow {
			t.Errorf("flow %d delivered %d packets, want %d", flow, got, perFlow)
		}
	}
}

// TestMultiFlowByteFairness verifies that flows with different packet sizes are
// charged bytes, not packets: DRR gives each flow roughly the same wire bytes
// even though the small-packet flow sends far more packets.
func TestMultiFlowByteFairness(t *testing.T) {
	const flows = 3
	const supply = 5000
	p := testgen.Profile{
		Name:       "byte-fairness",
		Packets:    flows * supply,
		Flows:      flows,
		Sizes:      []int{64, 512, 1500}, // flow 0 -> 64 B, flow 1 -> 512 B, flow 2 -> 1500 B
		Pattern:    testgen.CBR,
		Interval:   0,
		Seed:       1,
		MixedProto: true,
		ECT:        true,
	}
	// Stop mid-run so every flow is still backlogged; otherwise a completed run
	// just reflects the input size mix.
	res := runProfileN(t, p, unlimited(), 900)

	if res.Dropped != 0 {
		t.Fatalf("dropped = %d, want 0", res.Dropped)
	}
	if got, want := len(res.Delivered), 900; got != want {
		t.Fatalf("delivered = %d, want %d", got, want)
	}
	want := float64(res.Bytes) / flows
	// DRR refills in 1514 B quanta and overshoots by at most one packet; allow
	// four quanta so the test catches packet-count fairness, not rounding.
	const slack = 4 * 1514
	for flow := 0; flow < flows; flow++ {
		got := float64(res.FlowBytes[flow])
		if got == 0 {
			t.Errorf("flow %d starved", flow)
			continue
		}
		if math.Abs(got-want) > slack {
			t.Errorf("flow %d bytes = %.0f, want %.0f +/- %d (packet counts %v)",
				flow, got, want, slack, res.FlowDelivered)
		}
	}
	if res.FlowDelivered[0] <= res.FlowDelivered[2] {
		t.Errorf("DRR looks packet-fair, not byte-fair: 64 B flow sent %d packets, 1500 B flow sent %d",
			res.FlowDelivered[0], res.FlowDelivered[2])
	}
}

// TestMultiFlowShapedAggregate checks the shaped aggregate contract: with the
// AQM disabled, the number of bytes delivered per virtual second equals the
// configured rate.
func TestMultiFlowShapedAggregate(t *testing.T) {
	const (
		flows   = 16
		perFlow = 200
	)
	const rateBits = 8_000_000 // 1 MB/s
	cfg := unlimited()
	cfg.RateBits = rateBits

	p := testgen.Profile{
		Name:       "shaped-aggregate",
		Packets:    flows * perFlow,
		Flows:      flows,
		Sizes:      []int{1500},
		Pattern:    testgen.CBR,
		Interval:   0,
		Seed:       1,
		MixedProto: true,
		ECT:        true,
	}
	res := runProfile(t, p, cfg)

	if got, want := len(res.Delivered), flows*perFlow; got != want {
		t.Fatalf("delivered = %d, want %d (drops=%d)", got, want, res.Dropped)
	}
	wantBytes := float64(res.Bytes)
	wantSpan := wantBytes / (rateBits / 8.0)
	gotSpan := res.Span.Seconds()
	// The virtual clock is exact modulo fixed-point rounding; allow 1% so the
	// assertion catches a broken shaper rather than nanosecond noise.
	if math.Abs(gotSpan-wantSpan)/wantSpan > 0.01 {
		t.Fatalf("virtual span = %.6fs, want %.6fs (delivered %.0f B at %d bit/s)",
			gotSpan, wantSpan, wantBytes, rateBits)
	}
	gotRate := wantBytes / gotSpan
	if math.Abs(gotRate-(rateBits/8.0))/(rateBits/8.0) > 0.01 {
		t.Fatalf("aggregate rate = %.0f B/s, want %.0f B/s", gotRate, rateBits/8.0)
	}
	for flow := 0; flow < flows; flow++ {
		if res.FlowDelivered[flow] == 0 {
			t.Errorf("flow %d starved under shaping", flow)
		}
	}
	if res.BadOrder != 0 {
		t.Fatalf("per-flow ordering broken: bad_order=%d", res.BadOrder)
	}
}

// TestMultiFlowDepartureJitter checks scheduler stability: for a shaped
// backlog the inter-departure interval stays close to the serialization time,
// even though packets come from several flows.
func TestMultiFlowDepartureJitter(t *testing.T) {
	const flows = 4
	const packetSize = 1500
	const rateBits = 8_000_000 // 1 MB/s -> 1.5 ms per 1500 B packet
	p := testgen.Profile{
		Name:       "shaped-jitter",
		Packets:    800,
		Flows:      flows,
		Sizes:      []int{packetSize},
		Pattern:    testgen.CBR,
		Interval:   0,
		Seed:       1,
		MixedProto: true,
		ECT:        true,
	}
	cfg := unlimited()
	cfg.RateBits = rateBits
	res := runProfile(t, p, cfg)

	if len(res.Delivered) < 2 {
		t.Fatalf("delivered = %d, want >= 2", len(res.Delivered))
	}
	intervals := make([]time.Duration, 0, len(res.Delivered)-1)
	for i := 1; i < len(res.Delivered); i++ {
		intervals = append(intervals, time.Duration(res.Delivered[i].At-res.Delivered[i-1].At))
	}
	want := time.Duration(packetSize) * time.Second / time.Duration(rateBits/8)
	p50 := percentile(intervals, 0.50)
	p99 := percentile(intervals, 0.99)
	if p50 != want {
		t.Fatalf("median inter-departure = %s, want %s", p50, want)
	}
	// Fixed-point rate math may be off by a few ns per packet on the last
	// packet; 1% keeps the test meaningful.
	tolerance := want / 100
	if p99 < want-tolerance || p99 > want+tolerance {
		t.Fatalf("p99 inter-departure = %s, want %s +/- %s", p99, want, tolerance)
	}
}
