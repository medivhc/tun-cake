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

func packet(n int) []byte {
	if n < 40 {
		n = 40
	}
	p := make([]byte, n)
	p[0] = 0x45
	binary.BigEndian.PutUint16(p[2:4], uint16(n))
	p[8] = 64
	p[9] = 6
	copy(p[12:16], []byte{10, 0, 0, 1})
	copy(p[16:20], []byte{10, 0, 0, 2})
	binary.BigEndian.PutUint16(p[20:22], 1000)
	binary.BigEndian.PutUint16(p[22:24], 80)
	p[32] = 0x50
	return p
}

func buffer(n int) *pkt.Buffer {
	b := &pkt.Buffer{}
	b.SetData(packet(n))
	return b
}

func TestEnqueueDequeueUnlimited(t *testing.T) {
	clk := clock.NewVirtualClock(0)
	var rec trace.Recorder
	e, err := engine.New(config.Default(), clk, &rec)
	if err != nil {
		t.Fatal(err)
	}
	b := buffer(64)
	res, err := e.Enqueue(b, 0)
	if err != nil || !res.Queued {
		t.Fatalf("enqueue: %+v %v", res, err)
	}
	out, err := e.Dequeue(0)
	if err != nil || out != b {
		t.Fatalf("dequeue: %p %v", out, err)
	}
	kinds := []trace.EventKind{
		trace.EvFlowNew, trace.EvEnqueue, trace.EvDeliver,
		trace.EvFlowClose, trace.EvQueueEmpty,
	}
	if len(rec.Events) != len(kinds) {
		t.Fatalf("events: %+v", rec.Events)
	}
	for i, want := range kinds {
		if rec.Events[i].Kind != want {
			t.Fatalf("event %d = %v, want %v", i, rec.Events[i].Kind, want)
		}
	}
	if got := e.Snapshot().Global.Packets; got != 1 {
		t.Fatalf("packets = %d", got)
	}
	if _, ok := e.NextDeadline(0); ok {
		t.Fatal("empty engine must not request a timer")
	}
}

func TestShaperDelaysSecondPacket(t *testing.T) {
	cfg := config.Default()
	cfg.RateBits = 8000 // 1000 B/s, 1ms per byte
	clk := clock.NewVirtualClock(0)
	e, err := engine.New(cfg, clk, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Enqueue(buffer(500), 0); err != nil {
		t.Fatal(err)
	}
	if out, _ := e.Dequeue(0); out == nil {
		t.Fatal("first packet should be due")
	}
	if _, err := e.Enqueue(buffer(500), 0); err != nil {
		t.Fatal(err)
	}
	if out, _ := e.Dequeue(0); out != nil {
		t.Fatal("second packet must wait for the shaper")
	}
	deadline, ok := e.NextDeadline(0)
	if !ok || deadline != clock.Timestamp(500*time.Millisecond) {
		t.Fatalf("deadline = %v ok=%v", deadline, ok)
	}
	if out, _ := e.Dequeue(deadline); out == nil {
		t.Fatal("second packet should be due at the deadline")
	}
}

func TestQueueDepthAndRTTHistogram(t *testing.T) {
	clk := clock.NewVirtualClock(0)
	e, err := engine.New(config.Default(), clk, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Enqueue(buffer(64), 0); err != nil {
		t.Fatal(err)
	}
	snap := e.SnapshotAt(clock.Timestamp(0))
	if snap.QueueDepthPackets != 1 || snap.QueueDepthBytes <= 0 {
		t.Fatalf("queue depth before dequeue = packets %d bytes %d", snap.QueueDepthPackets, snap.QueueDepthBytes)
	}
	if snap.Tins[0].QueuedPackets != 1 {
		t.Fatalf("tin queued packets = %d", snap.Tins[0].QueuedPackets)
	}
	if snap.RTT.Count != 0 {
		t.Fatalf("rtt count before dequeue = %d", snap.RTT.Count)
	}
	out, err := e.Dequeue(clock.Timestamp(5 * time.Millisecond))
	if err != nil || out == nil {
		t.Fatalf("dequeue: %p %v", out, err)
	}
	snap = e.SnapshotAt(clock.Timestamp(5 * time.Millisecond))
	if snap.QueueDepthPackets != 0 || snap.QueueDepthBytes != 0 {
		t.Fatalf("queue depth after dequeue = packets %d bytes %d", snap.QueueDepthPackets, snap.QueueDepthBytes)
	}
	if snap.RTT.Count != 1 {
		t.Fatalf("rtt count = %d, want 1", snap.RTT.Count)
	}
	if snap.RTT.Average() != 5*time.Millisecond {
		t.Fatalf("rtt average = %s, want 5ms", snap.RTT.Average())
	}
	if len(snap.Tins[0].RTT.Buckets) == 0 || snap.Tins[0].RTT.Count != 1 {
		t.Fatalf("tin rtt = %+v", snap.Tins[0].RTT)
	}
}

func TestAdjustedLen(t *testing.T) {
	cfg := config.Default()
	cfg.Overhead = 4
	cfg.MPU = 128
	clk := clock.NewVirtualClock(0)
	e, err := engine.New(cfg, clk, nil)
	if err != nil {
		t.Fatal(err)
	}
	b := buffer(64)
	if _, err := e.Enqueue(b, 0); err != nil {
		t.Fatal(err)
	}
	if b.AdjustedLen != 128 {
		t.Fatalf("AdjustedLen = %d, want MPU 128", b.AdjustedLen)
	}
}
