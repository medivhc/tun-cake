package engine_test

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/trace"
)

// ackPacket builds a pure IPv4/TCP ACK for the ACK-filter tests.
func ackPacket(sport, dport uint16, ack uint32) *pkt.Buffer {
	p := make([]byte, 40)
	p[0] = 0x45
	binary.BigEndian.PutUint16(p[2:4], 40)
	p[8] = 64
	p[9] = 6
	copy(p[12:16], []byte{10, 0, 0, 1})
	copy(p[16:20], []byte{10, 0, 0, 2})
	binary.BigEndian.PutUint16(p[20:22], sport)
	binary.BigEndian.PutUint16(p[22:24], dport)
	binary.BigEndian.PutUint32(p[24:28], 1)
	binary.BigEndian.PutUint32(p[28:32], ack)
	p[32] = 0x50
	p[33] = 0x10 // ACK
	binary.BigEndian.PutUint16(p[34:36], 65535)
	b := &pkt.Buffer{}
	b.SetData(p)
	return b
}

// TestW14RTTDerivedParams verifies that target/interval are derived per tin
// from the rtt parameter and that Diffserv rates use the correct scaling.
func TestW14RTTDerivedParams(t *testing.T) {
	cfg := config.Default()
	cfg.TinMode = config.TinDiffserv4
	cfg.RateBits = 8_000_000 // 1,000,000 B/s
	cfg.MTU = 1500
	cfg.Interval = 200 * time.Millisecond // CLI alias: rtt
	cfg.Target = 5 * time.Millisecond
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}

	// tin rate / mtu_time / target / interval, computed from cake_set_rate:
	//   target   = max(mtu_time*3/2, cfgTarget)
	//   interval = max(cfgInterval + target - cfgTarget, 2*target)
	want := []struct {
		rate     time.Duration // mtu_time
		target   time.Duration
		interval time.Duration
		quantum  uint16
	}{
		{1500 * time.Microsecond, 5 * time.Millisecond, 200 * time.Millisecond, 1024},
		{24 * time.Millisecond, 36 * time.Millisecond, 231 * time.Millisecond, 64},
		{3 * time.Millisecond, 5 * time.Millisecond, 200 * time.Millisecond, 512},
		{6 * time.Millisecond, 9 * time.Millisecond, 204 * time.Millisecond, 256},
	}
	for i, w := range want {
		tin := e.Table().Tin(uint8(i))
		if tin == nil {
			t.Fatalf("tin %d missing", i)
		}
		if got := time.Duration(tin.CParams.MTUTime); got != w.rate {
			t.Errorf("tin %d mtu_time = %v, want %v", i, got, w.rate)
		}
		if got := time.Duration(tin.CParams.Target); got != w.target {
			t.Errorf("tin %d target = %v, want %v", i, got, w.target)
		}
		if got := time.Duration(tin.CParams.Interval); got != w.interval {
			t.Errorf("tin %d interval = %v, want %v", i, got, w.interval)
		}
		if tin.TinQuantum != w.quantum {
			t.Errorf("tin %d tin_quantum = %d, want %d", i, tin.TinQuantum, w.quantum)
		}
		if tin.FlowMode != config.FlowTriple {
			t.Errorf("tin %d flow mode = %v", i, tin.FlowMode)
		}
	}

	// Reconfigure must re-derive every tin, not share one Params.
	cfg.Interval = 400 * time.Millisecond
	if err := e.Reconfigure(cfg); err != nil {
		t.Fatal(err)
	}
	if got := time.Duration(e.Table().Tin(1).CParams.Interval); got != 431*time.Millisecond {
		t.Fatalf("after reconfigure tin 1 interval = %v, want 431ms", got)
	}
	if got := time.Duration(e.Table().Tin(0).CParams.Interval); got != 400*time.Millisecond {
		t.Fatalf("after reconfigure tin 0 interval = %v, want 400ms", got)
	}

	snap := e.SnapshotAt(0)
	if got := snap.Tins[1].Interval; got != 431*time.Millisecond {
		t.Fatalf("snapshot tin 1 interval = %v", got)
	}
	if got := snap.Tins[1].Target; got != 36*time.Millisecond {
		t.Fatalf("snapshot tin 1 target = %v", got)
	}
}

func TestW14BestEffortRTTScalesInterval(t *testing.T) {
	cfg := config.Default()
	cfg.Interval = 200 * time.Millisecond
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	tin := e.Table().Tin(0)
	if got := time.Duration(tin.CParams.Interval); got != 200*time.Millisecond {
		t.Fatalf("interval = %v, want rtt 200ms", got)
	}
	if got := time.Duration(tin.CParams.Target); got != 5*time.Millisecond {
		t.Fatalf("target = %v, want 5ms", got)
	}
}

func TestW14ACKFilterAccountingAndTrace(t *testing.T) {
	cfg := config.Default()
	cfg.ACKFilter = config.ACKFilter
	cfg.Seed = 1
	clk := clock.NewVirtualClock(0)
	var rec trace.Recorder
	e, err := engine.New(cfg, clk, &rec)
	if err != nil {
		t.Fatal(err)
	}
	var hash uint32
	for i := 0; i < 3; i++ {
		res, err := e.Enqueue(ackPacket(40000, 80, uint32(100+i*50)), 0)
		if err != nil {
			t.Fatal(err)
		}
		hash = res.FlowHash
	}

	if got := e.QueueLen(); got != 2 {
		t.Fatalf("queue length = %d, want 2 after one ACK drop", got)
	}
	if got := e.Table().Tin(0).TinBacklog; got != 80 {
		t.Fatalf("tin backlog = %d, want 80", got)
	}
	snap := e.SnapshotAt(0)
	if snap.Global.AckDrops != 1 || snap.Global.Drops != 1 {
		t.Fatalf("global ack/drops = %d/%d, want 1/1", snap.Global.AckDrops, snap.Global.Drops)
	}
	if snap.Global.AckDropBytes != 40 {
		t.Fatalf("global ack bytes = %d, want 40", snap.Global.AckDropBytes)
	}
	if snap.Tins[0].AckDrops != 1 || snap.Tins[0].AckDropBytes != 40 {
		t.Fatalf("tin ack drops/bytes = %d/%d, want 1/40", snap.Tins[0].AckDrops, snap.Tins[0].AckDropBytes)
	}
	found := false
	for _, f := range snap.Flows {
		if f.Hash == hash {
			found = true
			if f.AckDropped != 1 || f.AckDropBytes != 40 {
				t.Fatalf("flow ack drops/bytes = %d/%d, want 1/40", f.AckDropped, f.AckDropBytes)
			}
		}
	}
	if !found {
		t.Fatal("ACK flow missing from snapshot")
	}

	var newEvents, closeEvents, ackEvents int
	for _, ev := range rec.Events {
		switch ev.Kind {
		case trace.EvFlowNew:
			newEvents++
			if ev.Conn == nil || ev.Conn.SPort != 40000 || ev.Conn.Proto != 6 {
				t.Fatalf("flow.new conn = %+v", ev.Conn)
			}
		case trace.EvFlowClose:
			closeEvents++
		case trace.EvAckDrop:
			ackEvents++
			if ev.Conn == nil || ev.Conn.State != "ack_filter" {
				t.Fatalf("ack.filter conn = %+v", ev.Conn)
			}
		}
	}
	if newEvents != 1 || closeEvents != 0 || ackEvents != 1 {
		t.Fatalf("connection events: new=%d close=%d ack=%d", newEvents, closeEvents, ackEvents)
	}

	for {
		b, err := e.Dequeue(0)
		if err != nil {
			t.Fatal(err)
		}
		if b == nil {
			break
		}
	}
	if rec.Events[len(rec.Events)-2].Kind != trace.EvFlowClose {
		t.Fatalf("last events: %+v", rec.Events[len(rec.Events)-2:])
	}
}
