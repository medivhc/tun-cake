package integration_test

import (
	"net/netip"
	"sort"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/testgen"
)

// TestW15MixedBulkSparseEndToEnd is the issue #8 acceptance scenario: N
// congestion (bulk) flows and M sparse flows, mixing TCP and UDP, traverse the
// complete engine/shaper pipeline in one virtual-clock run.
//
// The bulk flows offer several times the shaped rate and keep a deep backlog;
// the sparse flows send a small packet every few milliseconds. CAKE's
// sparse/bulk state machine must serve a newly arriving sparse packet ahead of
// the bulk rotation, so sparse sojourn stays near one serialization time while
// bulk sojourn grows with the backlog. The shaper must still deliver the
// aggregate at the configured rate, and every drop counter must account for
// itself: this profile is sized to fit the buffer/AQM budget, so a non-zero
// drop is a failure rather than "unexplained loss".
func TestW15MixedBulkSparseEndToEnd(t *testing.T) {
	const (
		bulkFlows     = 8
		bulkPerFlow   = 240
		bulkSize      = 1500
		sparseFlows   = 4
		sparsePerFlow = 80
		sparseSize    = 120
		sparseGap     = 25 * time.Millisecond
		rateBits      = 8_000_000 // 1 MB/s; bulk offers ~2.9 MB
	)

	cfg := config.Default()
	cfg.Seed = 1
	cfg.MTU = 1500
	cfg.RateBits = rateBits
	cfg.ECN = false
	cfg.ACKFilter = config.ACKNone
	// Disable CoDel so every drop would be a real limit violation, and give
	// the queue enough room for the whole bulk burst (the derived byte limit
	// is capped by Limit*MTU).
	cfg.Target = time.Hour
	cfg.Interval = time.Hour
	cfg.Limit = 4096 // 4096 * 1500 B = 6.1 MB > the ~2.9 MB offered burst

	flow := func(prefix [3]byte, host byte, sport uint16, proto uint8) testgen.FlowSpec {
		dport := uint16(443)
		if proto == 17 {
			dport = 53
		}
		return testgen.FlowSpec{
			Src:   netip.AddrFrom4([4]byte{prefix[0], prefix[1], prefix[2], host}),
			Dst:   netip.AddrFrom4([4]byte{172, 16, 1, 1}),
			SPort: sport,
			DPort: dport,
			Proto: proto,
		}
	}

	packets := make([]testgen.Packet, 0,
		bulkFlows*bulkPerFlow+sparseFlows*sparsePerFlow)
	id := 1
	for f := 0; f < bulkFlows; f++ {
		proto := uint8(6)
		if f%2 == 1 {
			proto = 17
		}
		fs := flow([3]byte{10, 1, 0}, byte(f+1), uint16(20000+f), proto)
		for i := 0; i < bulkPerFlow; i++ {
			data := testgen.BuildIPv4(fs, bulkSize, id)
			id++
			packets = append(packets, testgen.Packet{
				At: 0, Flow: f, Len: len(data), Data: data,
			})
		}
	}
	for f := 0; f < sparseFlows; f++ {
		proto := uint8(6)
		if f%2 == 1 {
			proto = 17
		}
		fs := flow([3]byte{10, 2, 0}, byte(f+1), uint16(30000+f), proto)
		for i := 0; i < sparsePerFlow; i++ {
			at := clock.Timestamp(10*time.Millisecond +
				time.Duration(i)*sparseGap + time.Duration(f)*3*time.Millisecond)
			data := testgen.BuildIPv4(fs, sparseSize, id)
			id++
			packets = append(packets, testgen.Packet{
				At: at, Flow: bulkFlows + f, Len: len(data), Data: data,
			})
		}
	}
	sort.SliceStable(packets, func(i, j int) bool { return packets[i].At < packets[j].At })

	profile := testgen.Profile{
		Name:    "w15-mixed-bulk-sparse",
		Packets: len(packets),
		Flows:   bulkFlows + sparseFlows,
		Sizes:   []int{bulkSize, sparseSize},
		Seed:    1,
	}
	res := runPackets(t, profile, packets, cfg)

	if res.Dropped != 0 {
		t.Fatalf("enqueue dropped %d packets; buffer/AQM budget should fit this profile", res.Dropped)
	}
	wantPackets := bulkFlows*bulkPerFlow + sparseFlows*sparsePerFlow
	if got := len(res.Delivered); got != wantPackets {
		t.Fatalf("delivered %d packets, want %d", got, wantPackets)
	}
	snap := res.Snapshot
	for name, got := range map[string]uint64{
		"drops":         snap.Global.Drops,
		"buffer_drops":  snap.Global.BufferDrops,
		"ack_drops":     snap.Global.AckDrops,
		"ingress_drops": snap.Global.IngressDrops,
	} {
		if got != 0 {
			t.Fatalf("%s = %d, want 0 for this no-loss profile", name, got)
		}
	}
	if res.BadOrder != 0 || res.DupIDs != 0 {
		t.Fatalf("per-flow ordering broken: bad_order=%d dup_ids=%d", res.BadOrder, res.DupIDs)
	}

	for f := 0; f < bulkFlows; f++ {
		if got := res.FlowDelivered[f]; got != bulkPerFlow {
			t.Errorf("bulk flow %d delivered %d packets, want %d", f, got, bulkPerFlow)
		}
	}
	for f := bulkFlows; f < bulkFlows+sparseFlows; f++ {
		if got := res.FlowDelivered[f]; got != sparsePerFlow {
			t.Errorf("sparse flow %d delivered %d packets, want %d", f, got, sparsePerFlow)
		}
	}

	// Aggregate throughput must follow the configured shaper, not the offered
	// burst: delivered bytes / virtual span = rate +/- 2%.
	wantRate := float64(rateBits / 8)
	gotRate := float64(res.Bytes) / res.Span.Seconds()
	if diff := (gotRate - wantRate) / wantRate; diff > 0.02 || diff < -0.02 {
		t.Fatalf("aggregate rate = %.0f B/s over %s, want %.0f B/s (+/-2%%)",
			gotRate, res.Span, wantRate)
	}

	// Sparse latency priority: sparse packets arrive into a deep bulk backlog,
	// so their sojourn must stay near one packet serialization while the bulk
	// median grows with the queue. The 10x margin is intentionally loose: it
	// catches a broken sparse/bulk classification without depending on the
	// exact DRR quantum.
	bulkSojourn := make([]time.Duration, 0, bulkFlows*bulkPerFlow)
	sparseSojourn := make([]time.Duration, 0, sparseFlows*sparsePerFlow)
	for _, d := range res.Delivered {
		if d.Flow < bulkFlows {
			bulkSojourn = append(bulkSojourn, time.Duration(d.Sojourn))
		} else {
			sparseSojourn = append(sparseSojourn, time.Duration(d.Sojourn))
		}
	}
	bulkP50 := percentile(bulkSojourn, 0.50)
	bulkP10 := percentile(bulkSojourn, 0.10)
	sparseP50 := percentile(sparseSojourn, 0.50)
	sparseP99 := percentile(sparseSojourn, 0.99)
	t.Logf("sojourn: bulk p10=%s p50=%s; sparse p50=%s p99=%s; span=%s rate=%.0f B/s",
		bulkP10, bulkP50, sparseP50, sparseP99, res.Span, gotRate)
	if bulkP50 < 500*time.Millisecond {
		t.Fatalf("bulk p50 sojourn = %s; the test did not create a deep backlog", bulkP50)
	}
	if sparseP50 >= bulkP50/10 {
		t.Fatalf("sparse p50 sojourn %s is not at least 10x below bulk p50 %s",
			sparseP50, bulkP50)
	}
	if sparseP99 >= bulkP50 {
		t.Fatalf("sparse p99 sojourn %s >= bulk p50 %s", sparseP99, bulkP50)
	}
}
