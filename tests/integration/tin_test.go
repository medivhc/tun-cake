package integration_test

import (
	"net/netip"
	"testing"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/testgen"
)

// TestMultiTinDiffservConcurrency sends three concurrent DSCP classes through
// diffserv4 and checks that classification lands in distinct tins while every
// packet is still delivered.
func TestMultiTinDiffservConcurrency(t *testing.T) {
	cfg := unlimited()
	cfg.TinMode = config.TinDiffserv4

	const perFlow = 200
	dscps := []uint8{0, 4, 32} // diffserv4 tins 0, 2, 3
	wantTins := []int{0, 2, 3}
	packets := make([]testgen.Packet, 0, perFlow*len(dscps))
	seq := 0
	for i := 0; i < perFlow*len(dscps); i++ {
		flow := i % len(dscps)
		fs := testgen.FlowSpec{
			Src:   netip.AddrFrom4([4]byte{10, 1, 0, byte(flow + 1)}),
			Dst:   netip.AddrFrom4([4]byte{172, 16, 0, 1}),
			SPort: uint16(2000 + flow),
			DPort: 443,
			Proto: 6,
			DSCP:  dscps[flow],
			ECT:   true,
		}
		data := testgen.BuildIPv4(fs, 512, seq)
		packets = append(packets, testgen.Packet{At: 0, Flow: flow, Len: len(data), Data: data})
		seq++
	}
	p := testgen.Profile{
		Name:    "diffserv4-concurrent",
		Packets: len(packets),
		Flows:   len(dscps),
		Sizes:   []int{512},
		Seed:    1,
		ECT:     true,
	}
	res := runPackets(t, p, packets, cfg)

	if got, want := len(res.Delivered), len(packets); got != want {
		t.Fatalf("delivered = %d, want %d (dropped=%d)", got, want, res.Dropped)
	}
	for flow, tin := range wantTins {
		if res.FlowDelivered[flow] != perFlow {
			t.Errorf("flow %d delivered %d, want %d", flow, res.FlowDelivered[flow], perFlow)
		}
		if got := res.Snapshot.Tins[tin].SentPackets; got != perFlow {
			t.Errorf("tin %d SentPackets = %d, want %d", tin, got, perFlow)
		}
	}
	if got := res.Snapshot.Tins[1].SentPackets; got != 0 {
		t.Errorf("tin 1 SentPackets = %d, want 0 (no DSCP mapped there)", got)
	}
	if res.Snapshot.ActiveQueues != 0 {
		t.Errorf("ActiveQueues = %d after drain, want 0", res.Snapshot.ActiveQueues)
	}
}
