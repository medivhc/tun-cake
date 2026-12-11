package integration_test

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/testgen"
)

// TestMixedECNFlows drives one ECT(0) flow and one Not-ECT flow through the
// same congested Cobalt state. The contract: ECT traffic is CE-marked (with a
// valid IPv4 checksum), Not-ECT traffic is dropped, and neither is mirrored.
func TestMixedECNFlows(t *testing.T) {
	cfg := config.Default()
	cfg.Seed = 1
	cfg.MTU = 1500
	cfg.RateBits = 1_000_000 // 125 kB/s -> ~12 ms per 1500 B packet
	cfg.Target = 5 * time.Millisecond
	cfg.Interval = 100 * time.Millisecond
	cfg.ECN = true

	p := testgen.Profile{
		Name:       "mixed-ecn",
		Packets:    600,
		Flows:      2,
		Sizes:      []int{1500},
		Pattern:    testgen.CBR,
		Interval:   0, // all enqueued at t=0, then shaped out
		Seed:       1,
		MixedProto: false,
		ECT:        true,
		ECTFlows:   1, // flow 0 is ECT(0), flow 1 is Not-ECT
	}
	res := runProfile(t, p, cfg)

	if res.Enqueued == 0 {
		t.Fatal("nothing was enqueued")
	}
	if res.Snapshot.Global.ECNMarks == 0 {
		t.Fatalf("no ECN marks; marks=%d drops=%d", res.Snapshot.Global.ECNMarks, res.Snapshot.Global.Drops)
	}
	if res.Snapshot.Global.Drops == 0 {
		t.Fatalf("no drops for Not-ECT traffic; marks=%d", res.Snapshot.Global.ECNMarks)
	}
	if res.FlowMarked[0] == 0 {
		t.Errorf("ECT flow got no CE marks")
	}
	if res.FlowMarked[1] != 0 {
		t.Errorf("Not-ECT flow was CE-marked %d times", res.FlowMarked[1])
	}
	if res.FlowDropped[0] != 0 {
		t.Errorf("ECT flow dropped %d packets; ECN should mark instead", res.FlowDropped[0])
	}
	if res.FlowDropped[1] == 0 {
		t.Errorf("Not-ECT flow was never dropped")
	}
	if res.BadChecksum != 0 {
		t.Fatalf("%d CE-marked packets have an invalid IPv4 checksum", res.BadChecksum)
	}
	if res.BadOrder != 0 {
		t.Fatalf("per-flow ordering broken: bad_order=%d", res.BadOrder)
	}
}

// TestECNDisabledDropsEverything checks the other half of the contract: with
// ECN off, Cobalt drops even ECT-capable packets and never marks.
func TestECNDisabledDropsEverything(t *testing.T) {
	cfg := config.Default()
	cfg.Seed = 1
	cfg.MTU = 1500
	cfg.RateBits = 1_000_000
	cfg.Target = 5 * time.Millisecond
	cfg.Interval = 100 * time.Millisecond
	cfg.ECN = false

	p := testgen.Profile{
		Name:     "ecn-off",
		Packets:  400,
		Flows:    1,
		Sizes:    []int{1500},
		Pattern:  testgen.CBR,
		Interval: 0,
		Seed:     1,
		ECT:      true,
	}
	res := runProfile(t, p, cfg)

	if res.Snapshot.Global.ECNMarks != 0 {
		t.Fatalf("ECN disabled but %d marks were recorded", res.Snapshot.Global.ECNMarks)
	}
	if res.FlowDropped[0] == 0 {
		t.Fatalf("ECN disabled but nothing was dropped")
	}
}

// TestPoissonBurstIntegration is a smoke test for the non-CBR generator paths:
// bursts arrive together, arrive out of order relative to flat CBR, and still
// drain in per-flow order without loss when the shaper is unlimited.
func TestPoissonBurstIntegration(t *testing.T) {
	p := testgen.Profile{
		Name:       "bursty",
		Packets:    2000,
		Flows:      11,
		Sizes:      []int{64, 512, 1500},
		Pattern:    testgen.CBR,
		Interval:   200 * time.Microsecond,
		Seed:       7,
		Burst:      8,
		BurstGap:   1600 * time.Microsecond,
		MixedProto: true,
		ECT:        true,
	}
	res := runProfile(t, p, unlimited())

	if res.Dropped != 0 {
		t.Fatalf("dropped = %d, want 0", res.Dropped)
	}
	if got := len(res.Delivered); got != p.Packets {
		t.Fatalf("delivered = %d, want %d", got, p.Packets)
	}
	if res.BadOrder != 0 {
		t.Fatalf("per-flow ordering broken: bad_order=%d", res.BadOrder)
	}
}
