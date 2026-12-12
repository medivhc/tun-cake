package integration_test

import (
	"context"
	"encoding/binary"
	"io"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
)

// soakPacket builds one minimal IPv4/UDP packet with a unique flow tuple.
func soakPacket(n int, sport uint16, id uint32) *pkt.Buffer {
	if n < 40 {
		n = 40
	}
	p := make([]byte, n)
	p[0] = 0x45
	binary.BigEndian.PutUint16(p[2:4], uint16(n))
	binary.BigEndian.PutUint32(p[4:8], id)
	p[8] = 64
	p[9] = 17
	copy(p[12:16], []byte{10, 0, 0, 1})
	copy(p[16:20], []byte{10, 0, byte(sport >> 8), byte(sport)})
	binary.BigEndian.PutUint16(p[20:22], sport)
	binary.BigEndian.PutUint16(p[22:24], 9999)
	b := &pkt.Buffer{}
	b.SetData(p)
	return b
}

// TestLongRunFlowChurnStaysBounded exercises the connection table with far
// more distinct five-tuples than it has slots, then lets every idle entry
// expire. It is the deterministic (accelerated) counterpart of the 24-hour
// soak: the table, queue length and snapshot size must stay bounded, and the
// idle connection count must return to zero after ConnTimeout.
func TestLongRunFlowChurnStaysBounded(t *testing.T) {
	cfg := config.Default()
	cfg.RateBits = 0
	cfg.Limit = 512
	cfg.MTU = 100 // buffer limit 51_200 B
	cfg.ConnTimeout = time.Second
	cfg.ECN = false
	clk := clock.NewVirtualClock(0)
	e, err := engine.New(cfg, clk, nil)
	if err != nil {
		t.Fatal(err)
	}

	const rounds = 20000
	var maxQueue, maxFlows int
	for i := 0; i < rounds; i++ {
		now := clock.Timestamp(time.Duration(i) * 100 * time.Microsecond)
		for j := 0; j < 2; j++ {
			sport := uint16(1024 + (i*2+j)%60000)
			b := soakPacket(100, sport, uint32(i*2+j))
			if _, err := e.Enqueue(b, now); err != nil {
				t.Fatal(err)
			}
		}
		// Drain one packet per round: the offered load stays above the drain
		// rate until the buffer limit takes over, exercising both the
		// connection table and the longest-queue overflow path.
		if out, err := e.Dequeue(now); err != nil {
			t.Fatal(err)
		} else if out != nil {
			out.Recycle()
		}
		if q := e.QueueLen(); q > maxQueue {
			maxQueue = q
		}
		if i%997 == 0 {
			snap := e.SnapshotAt(now)
			if len(snap.Flows) > maxFlows {
				maxFlows = len(snap.Flows)
			}
		}
		if got := e.QueueLen(); got > cfg.Limit {
			t.Fatalf("round %d: queue %d exceeds limit %d", i, got, cfg.Limit)
		}
	}

	// Drain the bounded backlog before advancing past ConnTimeout.
	last := clock.Timestamp(time.Duration(rounds) * 100 * time.Microsecond)
	for e.QueueLen() > 0 {
		out, err := e.Dequeue(last)
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			t.Fatal("queue did not drain")
		}
		out.Recycle()
	}

	capacity := len(e.Table().Tins) * 1024 * 8
	if maxFlows > capacity {
		t.Fatalf("snapshot exposed %d flows, table capacity is %d", maxFlows, capacity)
	}
	if maxQueue > cfg.Limit {
		t.Fatalf("max queue %d exceeds limit %d", maxQueue, cfg.Limit)
	}

	// After ConnTimeout the idle table must be empty again; a stuck or
	// unbounded connection table would keep returning rows here.
	end := clock.Timestamp(10 * time.Second)
	snap := e.SnapshotAt(end)
	if len(snap.Flows) != 0 {
		t.Fatalf("%d idle flows retained past ConnTimeout", len(snap.Flows))
	}
	if snap.ActiveQueues != 0 {
		t.Fatalf("active queues = %d after drain", snap.ActiveQueues)
	}
	if snap.Global.BufferDrops == 0 {
		t.Fatal("sustained enqueue never hit the buffer limit")
	}
}

// blockingSource emits one packet and then blocks until stop is closed, which
// makes Runner's reader goroutine observable for leak checks.
type blockingSource struct {
	sent atomic.Bool
	data []byte
	stop chan struct{}
}

func (s *blockingSource) ReadPacket(b *pkt.Buffer) error {
	if s.sent.CompareAndSwap(false, true) {
		b.SetData(s.data)
		return nil
	}
	<-s.stop
	return io.EOF
}

type countingSink struct{ packets atomic.Uint64 }

func (s *countingSink) WritePacket(*pkt.Buffer) error {
	s.packets.Add(1)
	return nil
}

// TestRunnerStartStopDoesNotLeakGoroutines guards the shutdown path used by
// service restarts and by the soak script's restart cycles.
func TestRunnerStartStopDoesNotLeakGoroutines(t *testing.T) {
	seed := soakPacket(100, 1234, 1)
	data := append([]byte(nil), seed.Data[:seed.Len]...)

	runtime.GC()
	before := runtime.NumGoroutine()
	for i := 0; i < 40; i++ {
		cfg := config.Default()
		cfg.StatsInterval = time.Hour // no snapshot timer traffic
		e, err := engine.New(cfg, clock.SystemClock{}, nil)
		if err != nil {
			t.Fatal(err)
		}
		src := &blockingSource{data: data, stop: make(chan struct{})}
		sink := &countingSink{}
		r := engine.NewRunner(e, src, sink, clock.SystemClock{})
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() { done <- r.Run(ctx) }()

		deadline := time.Now().Add(2 * time.Second)
		for sink.packets.Load() == 0 && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		close(src.stop)
		cancel()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatalf("iteration %d: runner did not stop", i)
		}
	}

	// Goroutines exit asynchronously; allow a short settling window.
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before+2 && time.Now().Before(deadline) {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
	if after := runtime.NumGoroutine(); after > before+2 {
		t.Fatalf("goroutines grew from %d to %d after 40 runner cycles", before, after)
	}
}
