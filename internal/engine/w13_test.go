package engine_test

import (
	"context"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/stats"
)

type onceSource struct {
	once atomic.Bool
	data []byte
	stop chan struct{}
}

func (s *onceSource) ReadPacket(b *pkt.Buffer) error {
	if s.once.CompareAndSwap(false, true) {
		b.SetData(append([]byte(nil), s.data...))
		return nil
	}
	<-s.stop
	return io.EOF
}

type discardSink struct{}

func (discardSink) WritePacket(*pkt.Buffer) error { return nil }

func newConnEngine(t *testing.T, connTimeout time.Duration) *engine.Engine {
	t.Helper()
	cfg := config.Default()
	cfg.ConnTimeout = connTimeout
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestConnectionTrackingSnapshot(t *testing.T) {
	e := newConnEngine(t, time.Second)

	first, err := e.Enqueue(aqmPacket(64, 2001, 0), 0)
	if err != nil {
		t.Fatal(err)
	}
	snap := e.SnapshotAt(0)
	if snap.Global.ClassifyMisses != 1 || snap.Global.ClassifyHits != 0 {
		t.Fatalf("first packet: hits=%d misses=%d", snap.Global.ClassifyHits, snap.Global.ClassifyMisses)
	}
	if len(snap.Tins) == 0 || snap.Tins[0].ClassifyMisses != 1 {
		t.Fatalf("tin miss not recorded: %+v", snap.Tins)
	}
	if len(snap.Flows) != 1 {
		t.Fatalf("want 1 connection row, got %d", len(snap.Flows))
	}
	f := snap.Flows[0]
	if f.Hash != first.FlowHash || f.Tin != 0 {
		t.Fatalf("row identity: hash=%d want %d tin=%d", f.Hash, first.FlowHash, f.Tin)
	}
	if !f.Active || f.State != "sparse" || f.QLen != 1 || f.Backlog != 64 {
		t.Fatalf("row queue state: active=%v state=%q qlen=%d backlog=%d",
			f.Active, f.State, f.QLen, f.Backlog)
	}
	if f.IPVersion != 4 || f.Proto != "tcp" || f.Src != "10.0.0.1" || f.Dst != "10.0.0.2" ||
		f.SPort != 2001 || f.DPort != 80 {
		t.Fatalf("tuple not recorded: %+v", f)
	}
	if f.Packets != 1 || f.Bytes != 64 || f.FirstSeen != 0 {
		t.Fatalf("connection counters: packets=%d bytes=%d first=%d", f.Packets, f.Bytes, f.FirstSeen)
	}

	// The same five-tuple must be a classifier hit and update the row in place.
	if _, err := e.Enqueue(aqmPacket(64, 2001, 0), 0); err != nil {
		t.Fatal(err)
	}
	snap = e.SnapshotAt(0)
	if snap.Global.ClassifyHits != 1 || snap.Global.ClassifyMisses != 1 {
		t.Fatalf("second packet: hits=%d misses=%d", snap.Global.ClassifyHits, snap.Global.ClassifyMisses)
	}
	if snap.Tins[0].ClassifyHits != 1 {
		t.Fatalf("tin hit not recorded: %+v", snap.Tins[0])
	}
	if len(snap.Flows) != 1 {
		t.Fatalf("want 1 connection row, got %d", len(snap.Flows))
	}
	if snap.Flows[0].Packets != 2 || snap.Flows[0].Bytes != 128 || snap.Flows[0].QLen != 2 {
		t.Fatalf("row not updated: %+v", snap.Flows[0])
	}

	// Drain the queue. The idle flow stays visible until ConnTimeout.
	now := clock.Timestamp(10 * time.Millisecond)
	for {
		b, err := e.Dequeue(now)
		if err != nil {
			t.Fatal(err)
		}
		if b == nil {
			break
		}
	}
	snap = e.SnapshotAt(now)
	if len(snap.Flows) != 1 {
		t.Fatalf("idle flow dropped before timeout: %d rows", len(snap.Flows))
	}
	if snap.Flows[0].Active || snap.Flows[0].QLen != 0 || snap.Flows[0].State != "idle" {
		t.Fatalf("drained flow state: %+v", snap.Flows[0])
	}
	if snap.Flows[0].IdleNS != int64(now) {
		t.Fatalf("idle=%d want %d", snap.Flows[0].IdleNS, int64(now))
	}
	if snap.ActiveQueues != 0 {
		t.Fatalf("active queues=%d after drain", snap.ActiveQueues)
	}

	// Past ConnTimeout the connection disappears from the table.
	snap = e.SnapshotAt(now + clock.Timestamp(2*time.Second))
	if len(snap.Flows) != 0 {
		t.Fatalf("expired connection still visible: %+v", snap.Flows)
	}
}

func TestConnectionTrackingDisabledRetention(t *testing.T) {
	e := newConnEngine(t, 0)
	if _, err := e.Enqueue(aqmPacket(64, 2002, 0), 0); err != nil {
		t.Fatal(err)
	}
	now := clock.Timestamp(10 * time.Millisecond)
	for {
		b, err := e.Dequeue(now)
		if err != nil {
			t.Fatal(err)
		}
		if b == nil {
			break
		}
	}
	if got := len(e.SnapshotAt(now).Flows); got != 0 {
		t.Fatalf("ConnTimeout=0 retained %d idle flows", got)
	}
}

func TestRunnerPublishesSnapshots(t *testing.T) {
	cfg := config.Default()
	cfg.StatsInterval = time.Millisecond
	e, err := engine.New(cfg, clock.SystemClock{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	seed := aqmPacket(64, 3001, 0)
	src := &onceSource{
		data: append([]byte(nil), seed.Data[:seed.Len]...),
		stop: make(chan struct{}),
	}
	r := engine.NewRunner(e, src, discardSink{}, clock.SystemClock{})
	snaps := make(chan stats.Snapshot, 16)
	r.OnSnapshot = func(s stats.Snapshot) {
		select {
		case snaps <- s:
		default:
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- r.Run(ctx) }()

	var got stats.Snapshot
	deadline := time.After(3 * time.Second)
	for got.Global.Packets == 0 {
		select {
		case got = <-snaps:
		case <-deadline:
			close(src.stop)
			t.Fatal("runner did not publish a snapshot with the enqueued packet")
		}
	}
	if got.Global.ClassifyMisses != 1 || len(got.Flows) != 1 {
		t.Fatalf("published snapshot: misses=%d flows=%d", got.Global.ClassifyMisses, len(got.Flows))
	}
	if got.Flows[0].SPort != 3001 || got.Flows[0].Proto != "tcp" {
		t.Fatalf("published flow: %+v", got.Flows[0])
	}

	close(src.stop)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runner returned %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("runner did not stop after the source closed")
	}
}

func TestConnectionTrackingQueueDropsVisible(t *testing.T) {
	e := newCodelEngine(t, false)
	const n = 24
	var hash uint32
	for i := 0; i < n; i++ {
		res, err := e.Enqueue(aqmPacket(64, 2003, 0), 0)
		if err != nil {
			t.Fatal(err)
		}
		hash = res.FlowHash
	}
	now := clock.Timestamp(10 * time.Millisecond)
	for i := 0; i < 64; i++ {
		if _, err := e.Dequeue(now); err != nil {
			t.Fatal(err)
		}
		if f := flowOf(t, e, hash); now < f.Cvars.DropNext {
			now = f.Cvars.DropNext
		}
		if g := e.SnapshotAt(now).Global; g.Packets+g.Drops >= n {
			break
		}
	}
	snap := e.SnapshotAt(now)
	if snap.Global.Drops == 0 {
		t.Fatal("expected queue drops")
	}
	if len(snap.Tins) == 0 || snap.Tins[0].Dropped == 0 {
		t.Fatalf("tin queue drops not exposed: %+v", snap.Tins)
	}
	found := false
	for _, f := range snap.Flows {
		if f.Hash == hash {
			found = true
			if f.Dropped != snap.Global.Drops {
				t.Fatalf("flow drops=%d global=%d", f.Dropped, snap.Global.Drops)
			}
		}
	}
	if !found {
		t.Fatalf("dropping connection missing from table: %+v", snap.Flows)
	}
}
