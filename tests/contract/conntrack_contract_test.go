package contract_test

import (
	"net/netip"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/stats"
	"github.com/medivhc/tun-cake/internal/testgen"
)

func connEngine(t *testing.T, timeout time.Duration) *engine.Engine {
	t.Helper()
	cfg := config.Default()
	cfg.Seed = 1
	cfg.MTU = 1500
	cfg.ConnTimeout = timeout
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func connBuf(spec testgen.FlowSpec, size, seq int) *pkt.Buffer {
	b := &pkt.Buffer{}
	b.SetData(testgen.BuildIPv4(spec, size, seq))
	return b
}

func connSpec(src, dst string, sport, dport uint16, proto uint8) testgen.FlowSpec {
	return testgen.FlowSpec{
		Src:   netip.MustParseAddr(src),
		Dst:   netip.MustParseAddr(dst),
		SPort: sport,
		DPort: dport,
		Proto: proto,
	}
}

func flowByHash(s stats.Snapshot, hash uint32) (stats.FlowSnapshot, bool) {
	for _, f := range s.Flows {
		if f.Hash == hash {
			return f, true
		}
	}
	return stats.FlowSnapshot{}, false
}

func drainConn(t *testing.T, e *engine.Engine, now clock.Timestamp) {
	t.Helper()
	for {
		b, err := e.Dequeue(now)
		if err != nil {
			t.Fatal(err)
		}
		if b == nil {
			return
		}
	}
}

// TestConntrackMissHitContract pins that a new five-tuple is a miss, a repeat
// is a hit, and both update one connection row.
func TestConntrackMissHitContract(t *testing.T) {
	e := connEngine(t, time.Second)
	spec := connSpec("10.0.0.1", "10.0.0.2", 1111, 80, 6)

	first, err := e.Enqueue(connBuf(spec, 64, 1), 0)
	if err != nil {
		t.Fatal(err)
	}
	snap := e.SnapshotAt(0)
	if snap.Global.ClassifyMisses != 1 || snap.Global.ClassifyHits != 0 {
		t.Fatalf("first packet: hits=%d misses=%d", snap.Global.ClassifyHits, snap.Global.ClassifyMisses)
	}
	if len(snap.Flows) != 1 {
		t.Fatalf("connection rows = %d, want 1", len(snap.Flows))
	}
	row := snap.Flows[0]
	if row.Hash != first.FlowHash || !row.Active || row.State != "sparse" {
		t.Fatalf("row = %+v, want hash %#x sparse active", row, first.FlowHash)
	}
	if row.Packets != 1 || row.Bytes != 64 || row.QLen != 1 {
		t.Fatalf("row counters = %+v", row)
	}

	second, err := e.Enqueue(connBuf(spec, 128, 2), 0)
	if err != nil {
		t.Fatal(err)
	}
	if second.FlowHash != first.FlowHash {
		t.Fatalf("same tuple hash changed: %#x vs %#x", second.FlowHash, first.FlowHash)
	}
	snap = e.SnapshotAt(0)
	if snap.Global.ClassifyHits != 1 || snap.Global.ClassifyMisses != 1 {
		t.Fatalf("second packet: hits=%d misses=%d", snap.Global.ClassifyHits, snap.Global.ClassifyMisses)
	}
	if len(snap.Flows) != 1 {
		t.Fatalf("connection rows after hit = %d, want 1", len(snap.Flows))
	}
	row = snap.Flows[0]
	if row.Packets != 2 || row.Bytes != 192 || row.QLen != 2 || row.Backlog != 192 {
		t.Fatalf("row after hit = %+v", row)
	}
}

// TestConntrackTimestampsContract pins first_seen/last_seen and the derived
// age/idle values exposed by the flows API.
func TestConntrackTimestampsContract(t *testing.T) {
	e := connEngine(t, time.Second)
	spec := connSpec("10.0.0.1", "10.0.0.2", 1111, 80, 6)

	t0 := clock.Timestamp(5 * time.Millisecond)
	if _, err := e.Enqueue(connBuf(spec, 64, 1), t0); err != nil {
		t.Fatal(err)
	}
	snap := e.SnapshotAt(clock.Timestamp(25 * time.Millisecond))
	if len(snap.Flows) != 1 {
		t.Fatalf("connection rows = %d, want 1", len(snap.Flows))
	}
	row := snap.Flows[0]
	if row.FirstSeen != int64(t0) || row.LastSeen != int64(t0) {
		t.Fatalf("seen = %d/%d, want %d", row.FirstSeen, row.LastSeen, int64(t0))
	}
	if row.AgeNS != int64(20*time.Millisecond) || row.IdleNS != int64(20*time.Millisecond) {
		t.Fatalf("age/idle = %d/%d, want 20ms/20ms", row.AgeNS, row.IdleNS)
	}

	t1 := clock.Timestamp(30 * time.Millisecond)
	if _, err := e.Enqueue(connBuf(spec, 64, 2), t1); err != nil {
		t.Fatal(err)
	}
	snap = e.SnapshotAt(clock.Timestamp(40 * time.Millisecond))
	row = snap.Flows[0]
	if row.FirstSeen != int64(t0) || row.LastSeen != int64(t1) {
		t.Fatalf("seen after refresh = %d/%d, want %d/%d", row.FirstSeen, row.LastSeen, int64(t0), int64(t1))
	}
	if row.AgeNS != int64(35*time.Millisecond) || row.IdleNS != int64(10*time.Millisecond) {
		t.Fatalf("age/idle after refresh = %d/%d, want 35ms/10ms", row.AgeNS, row.IdleNS)
	}
}

// TestConntrackIdleRetentionContract pins the ConnTimeout boundary: an idle
// row stays visible through the timeout and disappears one nanosecond after.
func TestConntrackIdleRetentionContract(t *testing.T) {
	e := connEngine(t, time.Second)
	spec := connSpec("10.0.0.1", "10.0.0.2", 1111, 80, 6)
	if _, err := e.Enqueue(connBuf(spec, 64, 1), 0); err != nil {
		t.Fatal(err)
	}
	drainConn(t, e, clock.Timestamp(10*time.Millisecond))

	snap := e.SnapshotAt(clock.Timestamp(10 * time.Millisecond))
	if len(snap.Flows) != 1 {
		t.Fatalf("idle row missing before timeout: %d rows", len(snap.Flows))
	}
	row := snap.Flows[0]
	if row.Active || row.QLen != 0 || row.State != "idle" {
		t.Fatalf("idle row = %+v", row)
	}
	if row.IdleNS != int64(10*time.Millisecond) {
		t.Fatalf("idle = %d, want 10ms", row.IdleNS)
	}
	if got := len(e.SnapshotAt(clock.Timestamp(time.Second)).Flows); got != 1 {
		t.Fatalf("row at exactly ConnTimeout = %d, want 1", got)
	}
	if got := len(e.SnapshotAt(clock.Timestamp(time.Second) + 1).Flows); got != 0 {
		t.Fatalf("row past ConnTimeout = %d, want 0", got)
	}
}

// TestConntrackRetentionDisabledContract pins ConnTimeout=0 as immediate
// expiry for idle rows.
func TestConntrackRetentionDisabledContract(t *testing.T) {
	e := connEngine(t, 0)
	spec := connSpec("10.0.0.1", "10.0.0.2", 1111, 80, 6)
	if _, err := e.Enqueue(connBuf(spec, 64, 1), 0); err != nil {
		t.Fatal(err)
	}
	drainConn(t, e, clock.Timestamp(10*time.Millisecond))
	if got := len(e.SnapshotAt(clock.Timestamp(10 * time.Millisecond)).Flows); got != 0 {
		t.Fatalf("ConnTimeout=0 retained %d idle rows, want 0", got)
	}
}

// TestConntrackMultipleFlowsContract pins per-tuple accounting and protocol
// naming for concurrent connection rows.
func TestConntrackMultipleFlowsContract(t *testing.T) {
	e := connEngine(t, time.Second)
	a := connSpec("10.0.0.1", "10.0.0.2", 1111, 80, 6)
	b := connSpec("10.0.0.3", "10.0.0.4", 2222, 443, 6)
	c := connSpec("10.0.0.5", "10.0.0.6", 3333, 53, 17)

	resA, err := e.Enqueue(connBuf(a, 64, 1), 0)
	if err != nil {
		t.Fatal(err)
	}
	resB, err := e.Enqueue(connBuf(b, 100, 1), 0)
	if err != nil {
		t.Fatal(err)
	}
	resC, err := e.Enqueue(connBuf(c, 128, 1), 0)
	if err != nil {
		t.Fatal(err)
	}

	snap := e.SnapshotAt(0)
	if len(snap.Flows) != 3 || snap.ActiveQueues != 3 {
		t.Fatalf("rows/active = %d/%d, want 3/3", len(snap.Flows), snap.ActiveQueues)
	}
	check := func(hash uint32, proto, src, dst string, sport, dport uint16, bytes uint64) {
		t.Helper()
		row, ok := flowByHash(snap, hash)
		if !ok {
			t.Fatalf("row %#x missing", hash)
		}
		if row.Proto != proto || row.Src != src || row.Dst != dst ||
			row.SPort != sport || row.DPort != dport {
			t.Fatalf("row %#x tuple = %+v", hash, row)
		}
		if row.Packets != 1 || row.Bytes != bytes {
			t.Fatalf("row %#x counters = %d/%d, want 1/%d", hash, row.Packets, row.Bytes, bytes)
		}
	}
	check(resA.FlowHash, "tcp", "10.0.0.1", "10.0.0.2", 1111, 80, 64)
	check(resB.FlowHash, "tcp", "10.0.0.3", "10.0.0.4", 2222, 443, 100)
	check(resC.FlowHash, "udp", "10.0.0.5", "10.0.0.6", 3333, 53, 128)

	if _, err := e.Enqueue(connBuf(a, 64, 2), 0); err != nil {
		t.Fatal(err)
	}
	snap = e.SnapshotAt(0)
	row, _ := flowByHash(snap, resA.FlowHash)
	if row.Packets != 2 || row.Bytes != 128 {
		t.Fatalf("flow A after refresh = %+v", row)
	}
	if snap.Global.ClassifyMisses != 3 || snap.Global.ClassifyHits != 1 {
		t.Fatalf("hits/misses = %d/%d, want 1/3", snap.Global.ClassifyHits, snap.Global.ClassifyMisses)
	}
}

// TestConntrackReconfigureContract pins that runtime reconfiguration keeps the
// existing connection table and applies the new retention window.
func TestConntrackReconfigureContract(t *testing.T) {
	e := connEngine(t, time.Second)
	spec := connSpec("10.0.0.1", "10.0.0.2", 1111, 80, 6)
	res, err := e.Enqueue(connBuf(spec, 64, 1), clock.Timestamp(5*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	drainConn(t, e, clock.Timestamp(10*time.Millisecond))

	cfg := e.Config()
	cfg.RateBits = 8_000_000
	cfg.ConnTimeout = 2 * time.Second
	if err := e.Reconfigure(cfg); err != nil {
		t.Fatal(err)
	}
	if e.Config().ConnTimeout != 2*time.Second {
		t.Fatalf("ConnTimeout = %v after Reconfigure", e.Config().ConnTimeout)
	}

	snap := e.SnapshotAt(clock.Timestamp(1500 * time.Millisecond))
	row, ok := flowByHash(snap, res.FlowHash)
	if !ok {
		t.Fatal("Reconfigure cleared the connection table")
	}
	if row.FirstSeen != int64(5*time.Millisecond) || row.Packets != 1 {
		t.Fatalf("row after Reconfigure = %+v", row)
	}
	if row.Active || row.State != "idle" {
		t.Fatalf("idle row after Reconfigure = %+v", row)
	}

	expired := clock.Timestamp(5*time.Millisecond + 2*time.Second + time.Nanosecond)
	if got := len(e.SnapshotAt(expired).Flows); got != 0 {
		t.Fatalf("row past new ConnTimeout = %d, want 0", got)
	}
}
