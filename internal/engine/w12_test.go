package engine_test

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/pkt"
)

func aqmPacket(n int, sport uint16, ecn uint8) *pkt.Buffer {
	if n < 40 {
		n = 40
	}
	p := make([]byte, n)
	p[0] = 0x45
	binary.BigEndian.PutUint16(p[2:4], uint16(n))
	p[1] = ecn & 0x03 // DSCP 0, requested ECN bits
	p[8] = 64
	p[9] = 6
	copy(p[12:16], []byte{10, 0, 0, 1})
	copy(p[16:20], []byte{10, 0, 0, 2})
	binary.BigEndian.PutUint16(p[20:22], sport)
	binary.BigEndian.PutUint16(p[22:24], 80)
	p[32] = 0x50 // TCP data offset 5
	b := &pkt.Buffer{}
	b.SetData(p)
	return b
}

func newCodelEngine(t *testing.T, ecn bool) *engine.Engine {
	t.Helper()
	cfg := config.Default()
	cfg.Target = 5 * time.Millisecond
	cfg.Interval = 100 * time.Millisecond
	cfg.ECN = ecn
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func flowOf(t *testing.T, e *engine.Engine, hash uint32) *flowset.Flow {
	t.Helper()
	tin := e.Table().Tin(0)
	if tin == nil {
		t.Fatal("no tin")
	}
	for i := range tin.Flows {
		if tin.Flows[i].Hash == hash {
			return &tin.Flows[i]
		}
	}
	t.Fatalf("flow with hash %d not found", hash)
	return nil
}

func validIPv4Checksum(p []byte) bool {
	if len(p) < 20 || p[0]>>4 != 4 {
		return false
	}
	var sum uint32
	for i := 0; i+1 < 20; i += 2 {
		sum += uint32(binary.BigEndian.Uint16(p[i : i+2]))
	}
	for sum>>16 != 0 {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	return uint16(sum) == 0xffff
}

func TestAQMCongestedFlowIsThinned(t *testing.T) {
	e := newCodelEngine(t, false)
	const n = 32
	var hash uint32
	for i := 0; i < n; i++ {
		res, err := e.Enqueue(aqmPacket(64, 1000, 0), 0)
		if err != nil {
			t.Fatal(err)
		}
		hash = res.FlowHash
	}
	if got := e.Snapshot().Global.Drops; got != 0 {
		t.Fatalf("enqueue dropped %d packets; AQM must only drop on dequeue", got)
	}

	delivered, drops := 0, 0
	now := 10 * time.Millisecond
	for i := 0; i < 64; i++ {
		before := e.Snapshot().Global.Drops
		out, err := e.Dequeue(clock.Timestamp(now))
		if err != nil {
			t.Fatal(err)
		}
		if out != nil {
			delivered++
		}
		snap := e.Snapshot().Global
		if snap.Drops > before {
			drops++
		}
		// Move to the next control-law deadline so sustained congestion
		// produces more than the initial immediate drop.
		if f := flowOf(t, e, hash); clock.Timestamp(now) < f.Cvars.DropNext {
			now = time.Duration(f.Cvars.DropNext)
		}
		if e.Snapshot().Global.Packets+snap.Drops == n {
			break
		}
	}

	snap := e.Snapshot().Global
	f := flowOf(t, e, hash)
	if drops == 0 || snap.Drops == 0 {
		t.Fatalf("congested flow was not thinned: delivered=%d drops=%d", delivered, snap.Drops)
	}
	if snap.Drops != f.Dropped {
		t.Fatalf("global drops=%d, flow drops=%d", snap.Drops, f.Dropped)
	}
	if snap.Packets+snap.Drops != n {
		t.Fatalf("packets=%d drops=%d, want total %d", snap.Packets, snap.Drops, n)
	}
}

func TestAQMLastPacketIsDelivered(t *testing.T) {
	e := newCodelEngine(t, false)
	var hash uint32
	for i := 0; i < 2; i++ {
		res, err := e.Enqueue(aqmPacket(64, 1001, 0), 0)
		if err != nil {
			t.Fatal(err)
		}
		hash = res.FlowHash
	}
	now := clock.Timestamp(10 * time.Millisecond)
	first, err := e.Dequeue(now)
	if err != nil || first == nil {
		t.Fatalf("first dequeue: %v %v", first, err)
	}
	last, err := e.Dequeue(now)
	if err != nil || last == nil {
		t.Fatalf("last packet was dropped: %v %v", last, err)
	}
	f := flowOf(t, e, hash)
	if f.Cvars.Count < 2 {
		t.Fatalf("last packet bypassed ShouldDrop: count=%d", f.Cvars.Count)
	}
	if snap := e.Snapshot().Global; snap.Drops != 0 || snap.Packets != 2 {
		t.Fatalf("last-packet rule: drops=%d packets=%d", snap.Drops, snap.Packets)
	}
}

func TestAQMECNMarkingAndChecksum(t *testing.T) {
	e := newCodelEngine(t, true)
	const n = 16
	var hash uint32
	for i := 0; i < n; i++ {
		res, err := e.Enqueue(aqmPacket(64, 1002, 2), 0) // ECT(0)
		if err != nil {
			t.Fatal(err)
		}
		hash = res.FlowHash
	}

	marked := 0
	now := 10 * time.Millisecond
	for i := 0; i < 64 && e.Snapshot().Global.Packets+e.Snapshot().Global.Drops < n; i++ {
		out, err := e.Dequeue(clock.Timestamp(now))
		if err != nil {
			t.Fatal(err)
		}
		if out != nil && out.Data[1]&0x03 == 3 {
			marked++
			if !validIPv4Checksum(out.Data[:out.Len]) {
				t.Fatalf("packet %d: bad IPv4 checksum after SetCE", i)
			}
		}
		if f := flowOf(t, e, hash); clock.Timestamp(now) < f.Cvars.DropNext {
			now = time.Duration(f.Cvars.DropNext)
		}
	}

	snap := e.Snapshot().Global
	if marked == 0 {
		t.Fatal("no packets were ECN-marked")
	}
	if snap.ECNMarks != uint64(marked) {
		t.Fatalf("ECNMarks=%d, delivered CE packets=%d", snap.ECNMarks, marked)
	}
	if tinSnap := e.Snapshot().Tins[0]; tinSnap.ECNMarked != uint64(marked) {
		t.Fatalf("tin ECNMarked=%d, delivered CE packets=%d", tinSnap.ECNMarked, marked)
	}
	if snap.Drops != 0 {
		t.Fatalf("ECN-capable flow dropped %d packets", snap.Drops)
	}
}

func TestAQMSparseFlowIsNotDropped(t *testing.T) {
	e := newCodelEngine(t, false)
	var congested, sparse uint32
	for i := 0; i < 40; i++ {
		res, err := e.Enqueue(aqmPacket(64, 1003, 0), 0)
		if err != nil {
			t.Fatal(err)
		}
		congested = res.FlowHash
	}
	res, err := e.Enqueue(aqmPacket(64, 1004, 0), clock.Timestamp(10*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	sparse = res.FlowHash

	now := clock.Timestamp(10 * time.Millisecond)
	sawSparse := false
	for i := 0; i < 80; i++ {
		out, err := e.Dequeue(now)
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			break
		}
		if binary.BigEndian.Uint16(out.Data[20:22]) == 1004 {
			sawSparse = true
		}
	}
	if !sawSparse {
		t.Fatal("sparse flow was never served")
	}
	if f := flowOf(t, e, sparse); f.Dropped != 0 {
		t.Fatalf("sparse flow dropped %d packets", f.Dropped)
	}
	if f := flowOf(t, e, congested); f.Dropped == 0 {
		t.Fatal("congested flow was not thinned")
	}
}

func TestAQMQueueEmptyTransitionsUnresponsive(t *testing.T) {
	e := newCodelEngine(t, false)
	tin := e.Table().Tin(0)
	tin.UnresponsiveCount = 1
	res, err := e.Enqueue(aqmPacket(64, 1005, 0), 0)
	if err != nil {
		t.Fatal(err)
	}
	f := flowOf(t, e, res.FlowHash)
	// Pre-arm a BLUE state whose timeout has elapsed, so QueueEmpty
	// reports the active->quiescent transition.
	f.Cvars.PDrop = 1
	f.Cvars.BlueTimer = 0
	if out, _ := e.Dequeue(clock.Timestamp(10 * time.Millisecond)); out == nil {
		t.Fatal("packet not delivered")
	}
	if tin.UnresponsiveCount != 0 {
		t.Fatalf("unresponsive count = %d, want 0", tin.UnresponsiveCount)
	}
}

// TestW12NewFlowBurstKeepsSparsePriority exercises the design §5.4/§7.3
// activation rule end to end: a newly arriving burst must be drained from the
// sparse/new list before the already-queued bulk flow, and must not be AQM
// dropped just because the tin is congested.
func TestW12NewFlowBurstKeepsSparsePriority(t *testing.T) {
	e := newCodelEngine(t, false)
	const bulkPkts, newPkts = 40, 8
	var bulkHash, newHash uint32
	for i := 0; i < bulkPkts; i++ {
		res, err := e.Enqueue(aqmPacket(64, 1006, 0), 0)
		if err != nil {
			t.Fatal(err)
		}
		bulkHash = res.FlowHash
	}
	// Drain the bulk flow past its initial quantum so it is a resident bulk
	// flow (old list) when the new burst arrives.
	for i := 0; i < 32; i++ {
		out, err := e.Dequeue(0)
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			t.Fatalf("bulk drain %d returned nil", i)
		}
	}
	if f := flowOf(t, e, bulkHash); f.Set != flowset.SetBulk {
		t.Fatalf("bulk flow set = %v after a quantum, want bulk", f.Set)
	}
	for i := 0; i < newPkts+4; i++ {
		res, err := e.Enqueue(aqmPacket(64, 1007, 0), clock.Timestamp(10*time.Millisecond))
		if err != nil {
			t.Fatal(err)
		}
		newHash = res.FlowHash
	}

	now := clock.Timestamp(10 * time.Millisecond)
	for i := 0; i < newPkts; i++ {
		out, err := e.Dequeue(now)
		if err != nil {
			t.Fatal(err)
		}
		if out == nil {
			t.Fatalf("dequeue %d returned nil; new burst was not fully served", i)
		}
		if sport := binary.BigEndian.Uint16(out.Data[20:22]); sport != 1007 {
			t.Fatalf("dequeue %d served sport %d before the new-flow burst completed", i, sport)
		}
	}
	if f := flowOf(t, e, newHash); f.Dropped != 0 {
		t.Fatalf("new flow dropped %d packets during its initial burst", f.Dropped)
	}
	if f := flowOf(t, e, bulkHash); f.Dropped != 0 {
		t.Fatalf("bulk flow was dropped before it was even scheduled: %d", f.Dropped)
	}
	if f := flowOf(t, e, newHash); f.Set != flowset.SetSparse {
		t.Fatalf("new flow set = %v after one quantum, want sparse", f.Set)
	}
}
