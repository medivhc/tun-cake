package integration_test

import (
	"encoding/binary"
	"net/netip"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/testgen"
)

// TestClientReconnect covers the connection-table lifecycle from the data
// plane: a client goes idle, is retained until ConnTimeout, reconnects on the
// same five-tuple (reusing its queue and counters), then expires and later
// returns on a new socket (a fresh connection). A second client keeps working
// throughout, so the reconnect happens under real concurrent scheduling.
func TestClientReconnect(t *testing.T) {
	const (
		packetSize = 256
		connTTL    = time.Second
	)
	cfg := unlimited()
	cfg.ConnTimeout = connTTL
	clk := clock.NewVirtualClock(0)
	e, err := engine.New(cfg, clk, nil)
	if err != nil {
		t.Fatal(err)
	}

	clientA := testgen.FlowSpec{
		Src:   netip.AddrFrom4([4]byte{10, 7, 0, 1}),
		Dst:   netip.AddrFrom4([4]byte{172, 16, 0, 1}),
		SPort: 40100,
		DPort: 443,
		Proto: 6,
		ECT:   true,
	}
	clientB := testgen.FlowSpec{
		Src:   netip.AddrFrom4([4]byte{10, 7, 0, 2}),
		Dst:   netip.AddrFrom4([4]byte{172, 16, 0, 1}),
		SPort: 40101,
		DPort: 443,
		Proto: 6,
		ECT:   true,
	}
	clientANew := clientA
	clientANew.SPort = 40199 // a new socket after the old one expired

	lastSeq := make(map[uint16]int)
	delivered := 0
	drain := func(now clock.Timestamp) {
		t.Helper()
		for _, b := range p6DrainAll(t, e, now) {
			sp := b.Info.SPort
			id := int(binary.BigEndian.Uint16(b.Data[4:6]))
			if prev, ok := lastSeq[sp]; ok && id < prev {
				t.Fatalf("flow %d IP ID went backwards: %d after %d", sp, id, prev)
			}
			lastSeq[sp] = id
			delivered++
		}
	}

	// Phase 1: both clients transfer concurrently, then A goes away.
	seqA := p6EnqueueBatch(t, e, clientA, packetSize, 1, 200, 0)
	seqB := p6EnqueueBatch(t, e, clientB, packetSize, 1, 200, 0)
	drain(0)

	snap := e.SnapshotAt(clock.Timestamp(10 * time.Millisecond))
	if got := len(snap.Flows); got != 2 {
		t.Fatalf("after phase 1: %d connection rows, want 2", got)
	}
	if snap.ActiveQueues != 0 {
		t.Fatalf("after drain: %d active queues, want 0", snap.ActiveQueues)
	}
	rowA := p6FlowByPort(snap, clientA.SPort)
	rowB := p6FlowByPort(snap, clientB.SPort)
	if rowA == nil || rowB == nil {
		t.Fatalf("missing connection row: %+v", snap.Flows)
	}
	hashA := rowA.Hash
	if rowA.Active || rowA.QLen != 0 || rowA.State != "idle" {
		t.Fatalf("A should be idle after drain: %+v", *rowA)
	}
	if rowA.Packets != 200 || rowB.Packets != 200 {
		t.Fatalf("packets A/B = %d/%d, want 200/200", rowA.Packets, rowB.Packets)
	}

	// Phase 2: A is disconnected while B keeps sending. A's row must survive
	// until ConnTimeout and must not be charged with B's traffic.
	now := clock.Timestamp(100 * time.Millisecond)
	seqB = p6EnqueueBatch(t, e, clientB, packetSize, seqB, 300, now)
	drain(now)
	snap = e.SnapshotAt(now)
	rowA = p6FlowByPort(snap, clientA.SPort)
	rowB = p6FlowByPort(snap, clientB.SPort)
	if rowA == nil {
		t.Fatal("idle connection A disappeared before ConnTimeout")
	}
	if rowA.Active || rowA.Packets != 200 || rowA.IdleNS != int64(now) {
		t.Fatalf("idle A changed during B's traffic: %+v", *rowA)
	}
	if rowB == nil || rowB.Packets != 500 {
		t.Fatalf("B row = %+v, want 500 packets", rowB)
	}

	// Phase 3: A reconnects on the same five-tuple. The old queue entry must be
	// reused (counters stay cumulative) and both directions keep flowing.
	now = clock.Timestamp(200 * time.Millisecond)
	seqA = p6EnqueueBatch(t, e, clientA, packetSize, seqA, 300, now)
	seqB = p6EnqueueBatch(t, e, clientB, packetSize, seqB, 100, now)
	drain(now)
	snap = e.SnapshotAt(now + clock.Timestamp(10*time.Millisecond))
	rowA = p6FlowByPort(snap, clientA.SPort)
	rowB = p6FlowByPort(snap, clientB.SPort)
	if rowA == nil || rowB == nil {
		t.Fatalf("connection rows missing after reconnect: %+v", snap.Flows)
	}
	if rowA.Hash != hashA {
		t.Fatalf("same five-tuple changed hash: %#x -> %#x", hashA, rowA.Hash)
	}
	if rowA.Packets != 500 || rowB.Packets != 600 {
		t.Fatalf("cumulative packets A/B = %d/%d, want 500/600", rowA.Packets, rowB.Packets)
	}
	if rowA.Active || rowB.Active {
		t.Fatalf("flows should be idle after drain: A=%+v B=%+v", *rowA, *rowB)
	}

	// Phase 4: both connections have now been idle past ConnTimeout, so the
	// connection table must forget them.
	snap = e.SnapshotAt(now + clock.Timestamp(2*time.Second))
	if got := len(snap.Flows); got != 0 {
		t.Fatalf("expired connections still visible: %+v", snap.Flows)
	}

	// Phase 5: A comes back on a new socket. It must be a fresh connection, not
	// an inherited row from the expired one.
	now = clock.Timestamp(3 * time.Second)
	p6EnqueueBatch(t, e, clientANew, packetSize, 1, 100, now)
	drain(now)
	snap = e.SnapshotAt(now + clock.Timestamp(10*time.Millisecond))
	if got := len(snap.Flows); got != 1 {
		t.Fatalf("after fresh reconnect: %d rows, want 1: %+v", got, snap.Flows)
	}
	fresh := p6FlowByPort(snap, clientANew.SPort)
	if fresh == nil {
		t.Fatalf("new connection row missing: %+v", snap.Flows)
	}
	if fresh.Hash == hashA {
		t.Fatalf("new socket reused expired hash %#x", hashA)
	}
	if fresh.Packets != 100 || fresh.Bytes != 100*packetSize {
		t.Fatalf("new connection counters = %d pkts/%d B, want 100/%d",
			fresh.Packets, fresh.Bytes, 100*packetSize)
	}

	const totalDelivered = 200 + 200 + 300 + 300 + 100 + 100
	if delivered != totalDelivered {
		t.Fatalf("delivered %d packets, want %d", delivered, totalDelivered)
	}
	snap = e.SnapshotAt(now + clock.Timestamp(10*time.Millisecond))
	if got := snap.Global.Packets; got != totalDelivered {
		t.Fatalf("global packets = %d, want %d", got, totalDelivered)
	}
	if snap.Global.Drops != 0 {
		t.Fatalf("global drops = %d, want 0", snap.Global.Drops)
	}
	// Three distinct connections were created (A, B, A-new); every other
	// packet reused an existing queue entry.
	if got := snap.Global.ClassifyMisses; got != 3 {
		t.Fatalf("classify misses = %d, want 3", got)
	}
	if got := snap.Global.ClassifyHits; got != totalDelivered-3 {
		t.Fatalf("classify hits = %d, want %d", got, totalDelivered-3)
	}
}
