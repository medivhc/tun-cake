package integration_test

import (
	"net/netip"
	"testing"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/testgen"
)

// TestACKFilterWithDRR combines the two P6 mechanisms. One flow floods the
// queue with redundant pure ACKs while two bulk flows compete for the same DRR
// rotation. Filtering must remove the redundant ACKs from the queue *and* from
// the scheduler's byte budget, so the bulk flows receive more service while
// staying byte-fair to each other. The unfiltered run is the control.
func TestACKFilterWithDRR(t *testing.T) {
	const (
		acks     = 1000
		dataPkts = 200
		dataSize = 300
		deliver  = 300 // stop mid-run so every flow is still backlogged
		ackSize  = 40
	)
	run := func(mode config.ACKFilterMode) *runResult {
		cfg := unlimited()
		cfg.ACKFilter = mode
		cfg.Seed = 1

		ackFS := testgen.FlowSpec{
			Src:   netip.AddrFrom4([4]byte{10, 2, 0, 1}),
			Dst:   netip.AddrFrom4([4]byte{172, 16, 1, 1}),
			SPort: 40000,
			DPort: 80,
			Proto: 6,
			ECT:   true,
		}
		dataFS := []testgen.FlowSpec{
			{
				Src:   netip.AddrFrom4([4]byte{10, 2, 0, 2}),
				Dst:   netip.AddrFrom4([4]byte{172, 16, 1, 1}),
				SPort: 41000,
				DPort: 9000,
				Proto: 6,
				ECT:   true,
			},
			{
				Src:   netip.AddrFrom4([4]byte{10, 2, 0, 3}),
				Dst:   netip.AddrFrom4([4]byte{172, 16, 1, 1}),
				SPort: 41001,
				DPort: 9001,
				Proto: 6,
				ECT:   true,
			},
		}

		packets := make([]testgen.Packet, 0, acks+len(dataFS)*dataPkts)
		seq := 1
		for i := 0; i < acks; i++ {
			data := p6TCPPacket(ackFS, ackSize, seq, 0x10 /* ACK */, uint32(100+i))
			packets = append(packets, testgen.Packet{At: 0, Flow: 0, Len: len(data), Data: data})
			seq++
		}
		for f, fs := range dataFS {
			for i := 0; i < dataPkts; i++ {
				data := p6TCPPacket(fs, dataSize, seq, 0x18 /* ACK|PSH */, 1)
				packets = append(packets, testgen.Packet{At: 0, Flow: f + 1, Len: len(data), Data: data})
				seq++
			}
		}
		profile := testgen.Profile{
			Name:    "ack-filter-drr",
			Packets: len(packets),
			Flows:   len(dataFS) + 1,
			Sizes:   []int{ackSize, dataSize},
			Seed:    1,
		}
		return runPacketsN(t, profile, packets, cfg, deliver)
	}

	base := run(config.ACKNone)
	filtered := run(config.ACKFilter)

	if got := base.Snapshot.Global.AckDrops; got != 0 {
		t.Fatalf("ACKNone ack drops = %d, want 0", got)
	}
	if got := filtered.Snapshot.Global.AckDrops; got != acks-2 {
		t.Fatalf("filtered ack drops = %d, want %d", got, acks-2)
	}
	if got := filtered.Snapshot.Global.Drops; got != acks-2 {
		t.Fatalf("filtered total drops = %d, want %d ACK drops and no AQM drops",
			got, acks-2)
	}
	if got := base.Snapshot.Global.Drops; got != 0 {
		t.Fatalf("ACKNone total drops = %d, want 0", got)
	}
	if base.BadOrder != 0 || base.DupIDs != 0 {
		t.Fatalf("ACKNone ordering broken: bad_order=%d dup_ids=%d", base.BadOrder, base.DupIDs)
	}
	if filtered.BadOrder != 0 || filtered.DupIDs != 0 {
		t.Fatalf("filtered ordering broken: bad_order=%d dup_ids=%d", filtered.BadOrder, filtered.DupIDs)
	}

	// Only the two newest ACKs remain in the queue, and both are delivered.
	if got := filtered.FlowDelivered[0]; got != 2 {
		t.Fatalf("filtered delivered %d ACKs, want 2", got)
	}
	if got := base.FlowDelivered[0]; got < deliver/2 {
		t.Fatalf("ACKNone delivered only %d ACKs; the control run is not ACK-heavy", got)
	}

	baseData := base.FlowDelivered[1] + base.FlowDelivered[2]
	filteredData := filtered.FlowDelivered[1] + filtered.FlowDelivered[2]
	if filteredData <= baseData+100 {
		t.Fatalf("filtering freed too little DRR service: data packets base=%d filtered=%d",
			baseData, filteredData)
	}
	for _, f := range []int{1, 2} {
		if filtered.FlowDelivered[f] <= base.FlowDelivered[f]+30 {
			t.Errorf("data flow %d: base=%d filtered=%d, want > +30",
				f, base.FlowDelivered[f], filtered.FlowDelivered[f])
		}
	}

	// With most ACK bytes gone, DRR must split the remaining service evenly
	// between the equal-sized data flows. The run stops mid-round, and a
	// newly activated flow holds one 1514 B quantum before rotation, so allow
	// the ceil(1514/300)=5 packet intra-round skew rather than a fixed 2.
	diff := filtered.FlowDelivered[1] - filtered.FlowDelivered[2]
	if diff < 0 {
		diff = -diff
	}
	if diff > 5 {
		t.Fatalf("filtered data not DRR-fair: flows delivered %d/%d (diff %d)",
			filtered.FlowDelivered[1], filtered.FlowDelivered[2], diff)
	}

	// Accounting must stay per-flow: the ACK flow owns every ACK drop and the
	// data flows own none.
	ackRow := p6FlowByPort(filtered.Snapshot, 40000)
	if ackRow == nil {
		t.Fatalf("ACK flow row missing: %+v", filtered.Snapshot.Flows)
	}
	if got := ackRow.AckDropped; got != acks-2 {
		t.Fatalf("ACK flow ack drops = %d, want %d", got, acks-2)
	}
	if got := filtered.Snapshot.Tins[0].AckDrops; got != acks-2 {
		t.Fatalf("tin ack drops = %d, want %d", got, acks-2)
	}
	for _, fs := range []testgen.FlowSpec{
		{
			Src: netip.AddrFrom4([4]byte{10, 2, 0, 2}),
			Dst: netip.AddrFrom4([4]byte{172, 16, 1, 1}), SPort: 41000, DPort: 9000,
		},
		{
			Src: netip.AddrFrom4([4]byte{10, 2, 0, 3}),
			Dst: netip.AddrFrom4([4]byte{172, 16, 1, 1}), SPort: 41001, DPort: 9001,
		},
	} {
		if row := p6FlowByPort(filtered.Snapshot, fs.SPort); row != nil && row.AckDropped != 0 {
			t.Errorf("data flow %d had %d ACK drops", fs.SPort, row.AckDropped)
		}
	}
}
