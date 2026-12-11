package integration_test

import (
	"math"
	"net/netip"
	"testing"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/testgen"
)

// TestMultiClientConcurrency simulates several independent clients sharing one
// shaped server. Each client owns a different number of connections, so
// per-flow fairness alone would let the client with the most connections
// dominate. dual-src host isolation must give every client roughly the same
// aggregate bytes, while every connection still makes progress and stays FIFO.
func TestMultiClientConcurrency(t *testing.T) {
	const (
		packetSize = 512
		perFlow    = 1200 // enough that every client stays backlogged for the run
		deliver    = 2700 // ~900 packets per client
	)
	// Client fan-out is deliberately uneven: one connection versus four.
	clients := []struct {
		host  byte
		conns int
	}{
		{host: 1, conns: 1},
		{host: 2, conns: 4},
		{host: 3, conns: 2},
	}
	totalFlows := 0
	for _, c := range clients {
		totalFlows += c.conns
	}

	packets := make([]testgen.Packet, 0, totalFlows*perFlow)
	flowClient := make(map[int]int, totalFlows)
	seq := 1
	flow := 0
	for ci, c := range clients {
		for k := 0; k < c.conns; k++ {
			fs := testgen.FlowSpec{
				Src:   netip.AddrFrom4([4]byte{10, 60, c.host, 1}),
				Dst:   netip.AddrFrom4([4]byte{172, 16, 0, 1}),
				SPort: uint16(20000 + flow),
				DPort: 443,
				Proto: 6,
				ECT:   true,
			}
			for i := 0; i < perFlow; i++ {
				data := testgen.BuildIPv4(fs, packetSize, seq)
				packets = append(packets, testgen.Packet{
					At: 0, Flow: flow, Len: len(data), Data: data,
				})
				seq++
			}
			flowClient[flow] = ci
			flow++
		}
	}
	p := testgen.Profile{
		Name:    "multi-client",
		Packets: len(packets),
		Flows:   totalFlows,
		Sizes:   []int{packetSize},
		Seed:    1,
		ECT:     true,
	}
	cfg := unlimited()
	cfg.FlowMode = config.FlowDualSrc // share one source host's quantum across its flows
	res := runPacketsN(t, p, packets, cfg, deliver)

	if res.Dropped != 0 {
		t.Fatalf("dropped = %d, want 0", res.Dropped)
	}
	if got, want := len(res.Delivered), deliver; got != want {
		t.Fatalf("delivered = %d, want %d", got, want)
	}
	if res.BadOrder != 0 || res.DupIDs != 0 {
		t.Fatalf("per-flow ordering broken: bad_order=%d dup_ids=%d", res.BadOrder, res.DupIDs)
	}
	if got := res.Snapshot.Global.Packets; got != uint64(deliver) {
		t.Fatalf("snapshot packets = %d, want %d", got, deliver)
	}
	if got := res.Snapshot.ActiveQueues; got != totalFlows {
		t.Fatalf("active queues = %d, want %d (all clients should stay backlogged)", got, totalFlows)
	}

	perClient := make([]uint64, len(clients))
	for f := 0; f < totalFlows; f++ {
		if res.FlowDelivered[f] == 0 {
			t.Errorf("connection %d (client %d) was starved", f, flowClient[f])
		}
		perClient[flowClient[f]] += res.FlowBytes[f]
	}
	mean := float64(res.Bytes) / float64(len(clients))
	for ci := range clients {
		if got := float64(perClient[ci]); math.Abs(got-mean) > mean*0.10 {
			t.Errorf("client %d got %d bytes, want %.0f +/- 10%% (all=%v)",
				ci, perClient[ci], mean, perClient)
		}
	}
}
