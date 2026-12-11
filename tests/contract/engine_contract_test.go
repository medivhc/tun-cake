package contract_test

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/testgen"
	"github.com/medivhc/tun-cake/internal/trace"
)

func newEngine(t *testing.T, clk clock.Clock, obs trace.Observer) *engine.Engine {
	t.Helper()
	cfg := config.Default()
	cfg.Seed = 1
	cfg.MTU = 1500
	e, err := engine.New(cfg, clk, obs)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func packet(size int) *pkt.Buffer {
	b := &pkt.Buffer{}
	b.SetData(testgen.BuildIPv4(testgen.FlowSpec{
		SPort: 1024, DPort: 443, Proto: 6, ECT: true,
	}, size, 1))
	return b
}

// TestEngineEmptyContract pins the "empty engine is inert" contract used by the
// runner's polling loop.
func TestEngineEmptyContract(t *testing.T) {
	e := newEngine(t, clock.NewVirtualClock(0), trace.Noop{})
	if got := e.QueueLen(); got != 0 {
		t.Fatalf("QueueLen = %d, want 0", got)
	}
	b, err := e.Dequeue(0)
	if b != nil || err != nil {
		t.Fatalf("Dequeue on empty = (%v, %v), want (nil, nil)", b, err)
	}
	if dl, ok := e.NextDeadline(0); ok {
		t.Fatalf("NextDeadline on empty = (%d, true), want ok=false", dl)
	}
	if drain := e.Drain(); len(drain) != 0 {
		t.Fatalf("Drain on empty returned %d packets", len(drain))
	}
	s := e.Snapshot()
	if s.Global.Packets != 0 || s.Global.Drops != 0 || s.ActiveQueues != 0 {
		t.Fatalf("empty snapshot = %+v", s.Global)
	}
}

// TestEnqueueErrorsContract pins the two rejected inputs: nil and malformed.
func TestEnqueueErrorsContract(t *testing.T) {
	e := newEngine(t, clock.NewVirtualClock(0), trace.Noop{})

	if _, err := e.Enqueue(nil, 0); err == nil {
		t.Fatal("Enqueue(nil) accepted")
	}
	bad := &pkt.Buffer{}
	bad.SetData([]byte{0x45, 0x00}) // truncated IPv4 header
	res, err := e.Enqueue(bad, 0)
	if err == nil {
		t.Fatal("Enqueue(malformed) accepted")
	}
	if !res.Dropped {
		t.Fatalf("malformed EnqueueResult = %+v, want Dropped", res)
	}
	if got := e.Snapshot().Global.Drops; got != 1 {
		t.Fatalf("drops after malformed enqueue = %d, want 1", got)
	}
}

// TestEnqueueDequeueContract pins payload preservation, counters and FIFO for
// one flow.
func TestEnqueueDequeueContract(t *testing.T) {
	e := newEngine(t, clock.NewVirtualClock(0), trace.Noop{})
	b := packet(100)
	if _, err := e.Enqueue(b, 0); err != nil {
		t.Fatal(err)
	}
	if got := e.QueueLen(); got != 1 {
		t.Fatalf("QueueLen = %d, want 1", got)
	}
	out, err := e.Dequeue(0)
	if err != nil || out == nil {
		t.Fatalf("Dequeue = (%v, %v)", out, err)
	}
	if out.Len != b.Len {
		t.Fatalf("delivered len = %d, want %d", out.Len, b.Len)
	}
	if string(out.Data[:out.Len]) != string(b.Data[:b.Len]) {
		t.Fatal("delivered payload differs from enqueued payload")
	}
	if got := e.QueueLen(); got != 0 {
		t.Fatalf("QueueLen after dequeue = %d, want 0", got)
	}
	s := e.Snapshot()
	if s.Global.Packets != 1 || s.Global.Bytes != uint64(b.Len) {
		t.Fatalf("global counters = %+v, want packets=1 bytes=%d", s.Global, b.Len)
	}
	if s.Tins[0].SentPackets != 1 || s.Tins[0].SentBytes != uint64(b.Len) {
		t.Fatalf("tin counters = %+v, want 1 packet / %d bytes", s.Tins[0], b.Len)
	}
	if out, err := e.Dequeue(0); out != nil || err != nil {
		t.Fatalf("second Dequeue = (%v, %v), want (nil, nil)", out, err)
	}
}

// TestDrainContract pins that Drain empties the queue (used on shutdown).
func TestDrainContract(t *testing.T) {
	e := newEngine(t, clock.NewVirtualClock(0), trace.Noop{})
	const n = 5
	for i := 0; i < n; i++ {
		if _, err := e.Enqueue(packet(64), 0); err != nil {
			t.Fatal(err)
		}
	}
	out := e.Drain()
	if len(out) != n {
		t.Fatalf("Drain returned %d packets, want %d", len(out), n)
	}
	if got := e.QueueLen(); got != 0 {
		t.Fatalf("QueueLen after Drain = %d, want 0", got)
	}
}

// TestNextDeadlineShapedContract pins the shaper wake-up contract: after one
// packet at 8 Mbit/s, the next 1500 B packet is due 1.5 ms later.
func TestNextDeadlineShapedContract(t *testing.T) {
	cfg := config.Default()
	cfg.Seed = 1
	cfg.MTU = 1500
	cfg.RateBits = 8_000_000 // 1 MB/s
	cfg.Target = 50 * time.Millisecond
	clk := clock.NewVirtualClock(0)
	e, err := engine.New(cfg, clk, trace.Noop{})
	if err != nil {
		t.Fatal(err)
	}
	first := packet(1500)
	second := packet(1500)
	for _, b := range []*pkt.Buffer{first, second} {
		if _, err := e.Enqueue(b, 0); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := e.Dequeue(0); err != nil || got == nil {
		t.Fatalf("first Dequeue = (%v, %v)", got, err)
	}
	dl, ok := e.NextDeadline(0)
	if !ok {
		t.Fatal("NextDeadline = false with queued packet")
	}
	const want = 1_500_000 // ns: 1500 B at 1 MB/s
	if got := int64(dl); got != want {
		t.Fatalf("NextDeadline = %d ns, want %d", got, want)
	}
	if got, err := e.Dequeue(clock.Timestamp(want - 1)); got != nil || err != nil {
		t.Fatalf("early Dequeue = (%v, %v), want (nil, nil)", got, err)
	}
	if got, err := e.Dequeue(clock.Timestamp(want)); got == nil || err != nil {
		t.Fatalf("due Dequeue = (%v, %v), want packet", got, err)
	}
}

// TestReconfigureContract pins validate-then-apply semantics.
func TestReconfigureContract(t *testing.T) {
	e := newEngine(t, clock.NewVirtualClock(0), trace.Noop{})
	before := e.Config()

	bad := before
	bad.Target = bad.Interval + time.Second
	if err := e.Reconfigure(bad); err == nil {
		t.Fatal("Reconfigure accepted invalid target")
	}
	if got := e.Config(); got != before {
		t.Fatalf("failed Reconfigure mutated config: %+v", got)
	}

	good := before
	good.RateBits = 1_000_000_000 // 125 MB/s, buffer limit becomes limit*mtu
	if err := e.Reconfigure(good); err != nil {
		t.Fatal(err)
	}
	if got := e.Config().RateBits; got != good.RateBits {
		t.Fatalf("Config().RateBits = %d, want %d", got, good.RateBits)
	}
	if want := good.Limit * 1500; e.BufferLimit() != want {
		t.Fatalf("BufferLimit = %d, want %d", e.BufferLimit(), want)
	}
}

// TestObserverContract pins the enqueue/deliver event sequence and that both
// events carry the same flow hash/tin.
func TestObserverContract(t *testing.T) {
	rec := &trace.Recorder{}
	e := newEngine(t, clock.NewVirtualClock(0), rec)
	b := packet(64)
	res, err := e.Enqueue(b, 0)
	if err != nil || !res.Queued {
		t.Fatalf("Enqueue = (%+v, %v)", res, err)
	}
	if _, err := e.Dequeue(0); err != nil {
		t.Fatal(err)
	}
	if len(rec.Events) < 2 {
		t.Fatalf("events = %d, want at least 2", len(rec.Events))
	}
	var enq, del trace.Event
	foundEnq, foundDel := false, false
	for _, ev := range rec.Events {
		switch ev.Kind {
		case trace.EvFlowNew:
			if foundEnq {
				t.Fatalf("flow.new after enqueue: %+v", rec.Events)
			}
		case trace.EvEnqueue:
			enq, foundEnq = ev, true
		case trace.EvDeliver:
			del, foundDel = ev, true
		case trace.EvFlowClose:
			if !foundDel {
				t.Fatalf("flow.close before deliver: %+v", rec.Events)
			}
		}
	}
	if !foundEnq || !foundDel {
		t.Fatalf("event kinds = %v; want enqueue, deliver", rec.Events)
	}
	if enq.FlowHash != res.FlowHash || del.FlowHash != res.FlowHash {
		t.Fatalf("flow hash enqueue=%#x deliver=%#x want %#x", enq.FlowHash, del.FlowHash, res.FlowHash)
	}
	if enq.Tin != res.Tin || del.Tin != res.Tin {
		t.Fatalf("tin enqueue=%d deliver=%d want %d", enq.Tin, del.Tin, res.Tin)
	}
}
