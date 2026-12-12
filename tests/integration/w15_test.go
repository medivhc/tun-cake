package integration_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/testgen"
)

// TestW15DiffservDSCPSpread checks the W-15 per-flow DSCP cycle end to end:
// a single deterministic profile now spreads flows across the four diffserv4
// tins, and every tin must report the packets that were actually sent.
func TestW15DiffservDSCPSpread(t *testing.T) {
	cfg := config.Default()
	cfg.RateBits = 0 // unlimited: only tin classification is under test
	cfg.TinMode = config.TinDiffserv4
	cfg.FlowMode = config.FlowTriple
	cfg.Seed = 1
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}

	const rounds = 3
	p := testgen.Profile{Flows: 4, DSCPs: []uint8{0, 8, 16, 46}}
	pool := pkt.NewPool(2048)
	for r := 0; r < rounds; r++ {
		for i := 0; i < p.Flows; i++ {
			b := pool.Get()
			b.SetData(testgen.BuildIPv4(p.FlowFor(i), 128, r))
			if _, err := e.Enqueue(b, 0); err != nil {
				t.Fatal(err)
			}
		}
	}

	now := clock.Timestamp(0)
	for i := 0; i < 10_000; i++ {
		b, err := e.Dequeue(now)
		if err != nil {
			t.Fatal(err)
		}
		if b == nil {
			break
		}
		pool.Put(b)
		now++
	}
	if e.QueueLen() != 0 {
		t.Fatalf("queue did not drain: %d", e.QueueLen())
	}

	snap := e.SnapshotAt(now)
	if len(snap.Tins) != 4 {
		t.Fatalf("diffserv4 snapshot has %d tins, want 4", len(snap.Tins))
	}
	for i, tin := range snap.Tins {
		if tin.SentPackets != rounds {
			t.Fatalf("tin %d sent %d packets, want %d", i, tin.SentPackets, rounds)
		}
	}
}

// TestW15ACKFilterRecyclesDroppedBuffers drives the real engine with a pooled
// ACK train and asserts every dropped buffer is returned to the pool. Before
// W-15 the filter leaked one buffer per replaced ACK, so the pool's backing
// allocation kept growing.
func TestW15ACKFilterRecyclesDroppedBuffers(t *testing.T) {
	cfg := config.Default()
	cfg.RateBits = 16_000 // slow enough that the ACK queue is still pending
	cfg.ACKFilter = config.ACKFilter
	cfg.Seed = 1
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}

	const acks = 40
	pool := pkt.NewPool(256)
	for i := 0; i < acks; i++ {
		b := pool.Get()
		b.SetData(w14TCPBytes(40000, 80, uint32(i+1), uint32(100+i*10), 0x10, 0))
		if _, err := e.Enqueue(b, 0); err != nil {
			t.Fatal(err)
		}
	}

	snap := e.SnapshotAt(0)
	if snap.Global.AckDrops != acks-2 {
		t.Fatalf("ack drops = %d, want %d", snap.Global.AckDrops, acks-2)
	}
	if e.QueueLen() != 2 {
		t.Fatalf("queued ACKs = %d, want 2 (first + newest)", e.QueueLen())
	}

	// All dropped buffers must be reusable: a fresh Get returns a reset buffer
	// with the pool's original capacity, never a newly grown one.
	for i := 0; i < acks-2; i++ {
		b := pool.Get()
		if cap(b.Data) != 256 || b.Len != 0 || b.Info.Parsed {
			t.Fatalf("recycled buffer %d: cap=%d len=%d parsed=%v",
				i, cap(b.Data), b.Len, b.Info.Parsed)
		}
		pool.Put(b)
	}
}

// TestW15ACKFilterAggressiveIsStricter mirrors the tuning table: aggressive
// drops at least as many redundant ACKs as filter for the same train.
func TestW15ACKFilterAggressiveIsStricter(t *testing.T) {
	run := func(mode config.ACKFilterMode) (drops uint64, queued int) {
		cfg := config.Default()
		cfg.RateBits = 16_000
		cfg.ACKFilter = mode
		cfg.Seed = 1
		e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 40; i++ {
			b := &pkt.Buffer{}
			b.SetData(w14TCPBytes(40000, 80, uint32(i+1), uint32(100+i*10), 0x10, 0))
			if _, err := e.Enqueue(b, 0); err != nil {
				t.Fatal(err)
			}
		}
		return e.SnapshotAt(0).Global.AckDrops, e.QueueLen()
	}

	fd, fq := run(config.ACKFilter)
	ad, aq := run(config.ACKAggressive)
	if ad < fd {
		t.Fatalf("aggressive drops %d < filter drops %d", ad, fd)
	}
	if aq > fq {
		t.Fatalf("aggressive queue %d > filter queue %d", aq, fq)
	}
	if fd < 30 {
		t.Fatalf("filter dropped only %d ACKs", fd)
	}
}

// w14TCPBytes returns the raw IPv4/TCP packet used by the W-14 helpers as bytes,
// so callers can copy it into a pooled buffer.
func w14TCPBytes(sport, dport uint16, seq, ack uint32, flags uint8, payload int) []byte {
	b := w14TCP(sport, dport, seq, ack, flags, payload)
	return b.Bytes()
}
