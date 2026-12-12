package engine_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
)

// TestBufferLimitBoundsQueue is the regression test for the P11 hardening
// item: before it, Limit/bufferLimit were only accounted and sustained
// overload grew the flow FIFOs (and RSS) without bound. Enqueue enough packets
// without draining and assert the engine drops from the longest queue instead
// of growing past the configured caps.
func TestBufferLimitBoundsQueue(t *testing.T) {
	cfg := config.Default()
	cfg.MTU = 100
	cfg.Limit = 10 // bufferLimit = min(4MiB, 10*100) = 1000 B
	cfg.RateBits = 0
	cfg.ECN = false
	cfg.ConnTimeout = 0
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := e.BufferLimit(); got != 1000 {
		t.Fatalf("BufferLimit = %d, want 1000", got)
	}

	const packetLen = 100
	var droppedSelf int
	for i := 0; i < 50; i++ {
		// Four flows keep the heap non-trivial; the cap still holds.
		b := aqmPacket(packetLen, uint16(2000+i%4), 0)
		b.Data[4], b.Data[5], b.Data[6], b.Data[7] = byte(i>>24), byte(i>>16), byte(i>>8), byte(i)
		res, err := e.Enqueue(b, clock.Timestamp(i*1000))
		if err != nil {
			t.Fatal(err)
		}
		if res.DroppedSelf {
			droppedSelf++
			if res.Queued || !res.Dropped {
				t.Fatalf("dropped-self result = %+v", res)
			}
		}
	}

	if got := e.QueueLen(); got > cfg.Limit {
		t.Fatalf("queue length %d exceeds packet limit %d", got, cfg.Limit)
	}
	snap := e.Snapshot()
	backlog := 0
	for _, tin := range snap.Tins {
		backlog += tin.BacklogBytes
	}
	if backlog > e.BufferLimit() {
		t.Fatalf("backlog %d exceeds buffer limit %d", backlog, e.BufferLimit())
	}
	if snap.Global.BufferDrops == 0 {
		t.Fatal("overload produced no buffer-limit drops")
	}
	if snap.Global.Drops != snap.Global.BufferDrops {
		t.Fatalf("drops=%d buffer=%d; unexpected other drop reasons",
			snap.Global.Drops, snap.Global.BufferDrops)
	}
	if droppedSelf > int(snap.Global.BufferDrops) {
		t.Fatalf("dropped-self %d > buffer drops %d", droppedSelf, snap.Global.BufferDrops)
	}

	// The queue is still FIFO after dropping from the middle of the run.
	var prev uint32
	first := true
	for {
		b, err := e.Dequeue(clock.Timestamp(1 << 40))
		if err != nil {
			t.Fatal(err)
		}
		if b == nil {
			break
		}
		id := uint32(b.Data[4])<<24 | uint32(b.Data[5])<<16 | uint32(b.Data[6])<<8 | uint32(b.Data[7])
		if !first && id < prev {
			t.Fatalf("IP id went backwards: %d -> %d", prev, id)
		}
		prev, first = id, false
	}
	if got := e.QueueLen(); got != 0 {
		t.Fatalf("queue did not drain: %d", got)
	}
}
