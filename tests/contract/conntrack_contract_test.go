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

func connEngineMode(t *testing.T, mode config.FlowMode, timeout time.Duration) *engine.Engine {
	t.Helper()
	cfg := config.Default()
	cfg.Seed = 1
	cfg.MTU = 1500
	cfg.ConnTimeout = timeout
	cfg.FlowMode = mode
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func connEngine(t *testing.T, timeout time.Duration) *engine.Engine {
	t.Helper()
	return connEngineMode(t, config.Default().FlowMode, timeout)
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

// TestConntrackFlowModeIdentityContract pins which five-tuples share a
// connection row under each flow mode. Aggregating modes reuse one hash while
// flow-based modes create a row per tuple.
func TestConntrackFlowModeIdentityContract(t *testing.T) {
	a := connSpec("10.0.1.1", "10.0.2.2", 1111, 80, 6)
	b := connSpec("10.0.1.1", "10.0.3.3", 2222, 443, 6) // same source as a
	c := connSpec("10.0.4.4", "10.0.2.2", 3333, 80, 6)  // same destination as a
	d := connSpec("10.0.1.1", "10.0.2.2", 9999, 53, 17) // same hosts as a

	cases := []struct {
		name     string
		mode     config.FlowMode
		specs    []testgen.FlowSpec
		wantRows int
	}{
		{"none-single-row", config.FlowNone, []testgen.FlowSpec{a, b, c}, 1},
		{"srcip-same-source", config.FlowSrcIP, []testgen.FlowSpec{a, b}, 1},
		{"srcip-distinct-source", config.FlowSrcIP, []testgen.FlowSpec{a, c}, 2},
		{"dstip-same-destination", config.FlowDstIP, []testgen.FlowSpec{a, c}, 1},
		{"dstip-distinct-destination", config.FlowDstIP, []testgen.FlowSpec{a, b}, 2},
		{"hosts-same-host-pair", config.FlowHosts, []testgen.FlowSpec{a, d}, 1},
		{"flows-distinct-ports", config.FlowFlows, []testgen.FlowSpec{a, d}, 2},
		{"triple-distinct-ports", config.FlowTriple, []testgen.FlowSpec{a, d}, 2},
		{"dualsrc-distinct-ports", config.FlowDualSrc, []testgen.FlowSpec{a, d}, 2},
		{"dualdst-distinct-ports", config.FlowDualDst, []testgen.FlowSpec{a, d}, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := connEngineMode(t, tc.mode, time.Second)
			hashes := make([]uint32, len(tc.specs))
			for i, spec := range tc.specs {
				res, err := e.Enqueue(connBuf(spec, 64, i+1), 0)
				if err != nil {
					t.Fatal(err)
				}
				hashes[i] = res.FlowHash
			}

			snap := e.SnapshotAt(0)
			if len(snap.Flows) != tc.wantRows {
				t.Fatalf("connection rows = %d, want %d", len(snap.Flows), tc.wantRows)
			}
			if int(snap.Global.ClassifyMisses) != tc.wantRows {
				t.Fatalf("classify misses = %d, want %d", snap.Global.ClassifyMisses, tc.wantRows)
			}
			if got := int(snap.Global.ClassifyHits); got != len(tc.specs)-tc.wantRows {
				t.Fatalf("classify hits = %d, want %d", got, len(tc.specs)-tc.wantRows)
			}
			if tc.wantRows == 1 {
				for i := 1; i < len(hashes); i++ {
					if hashes[i] != hashes[0] {
						t.Fatalf("aggregated flow hash changed: %#x vs %#x", hashes[i], hashes[0])
					}
				}
				return
			}
			seen := make(map[uint32]struct{}, len(hashes))
			for _, h := range hashes {
				if _, dup := seen[h]; dup {
					t.Fatalf("distinct tuples reused flow hash %#x", h)
				}
				seen[h] = struct{}{}
			}
		})
	}
}

// TestConntrackProtocolContract pins the connection row's protocol name and
// port visibility for TCP/UDP, ICMP, ICMPv6 and unknown protocols.
func TestConntrackProtocolContract(t *testing.T) {
	v4spec := connSpec("10.0.0.1", "10.0.0.2", 1234, 5678, 6)
	v6udp := testgen.FlowSpec{
		Src:   netip.MustParseAddr("2001:db8::1"),
		Dst:   netip.MustParseAddr("2001:db8::2"),
		SPort: 5353,
		DPort: 53,
		Proto: 17,
	}
	v6icmp := v6udp
	v6icmp.Proto = 58

	cases := []struct {
		name        string
		frame       []byte
		wantVersion uint8
		wantProto   string
		wantSPort   uint16
		wantDPort   uint16
	}{
		{"tcp-v4", testgen.BuildIPv4(v4spec, 64, 1), 4, "tcp", 1234, 5678},
		{"udp-v6", ipv6Frame(v6udp, 0, 0, 8), 6, "udp", 5353, 53},
		{"icmp-v4", ipv4ProtoFrame(v4spec, 1, 64), 4, "icmp", 0, 0},
		{"icmp-v6", ipv6Frame(v6icmp, 0, 0, 8), 6, "icmpv6", 0, 0},
		{"unknown-v4", ipv4ProtoFrame(v4spec, 132, 64), 4, "132", 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := connEngine(t, time.Second)
			res, err := e.Enqueue(connBufRaw(tc.frame), 0)
			if err != nil {
				t.Fatal(err)
			}
			snap := e.SnapshotAt(0)
			row, ok := flowByHash(snap, res.FlowHash)
			if !ok {
				t.Fatalf("row %#x missing", res.FlowHash)
			}
			if row.IPVersion != tc.wantVersion || row.Proto != tc.wantProto {
				t.Fatalf("row version/proto = %d/%q, want %d/%q",
					row.IPVersion, row.Proto, tc.wantVersion, tc.wantProto)
			}
			if row.SPort != tc.wantSPort || row.DPort != tc.wantDPort {
				t.Fatalf("row ports = %d->%d, want %d->%d",
					row.SPort, row.DPort, tc.wantSPort, tc.wantDPort)
			}
		})
	}
}

// connBufRaw wraps an already-built frame for Enqueue.
func connBufRaw(frame []byte) *pkt.Buffer {
	b := &pkt.Buffer{}
	b.SetData(frame)
	return b
}

// TestConntrackActiveRetentionContract pins that ConnTimeout only hides idle
// rows: an active row with queued packets stays visible no matter how old it
// is.
func TestConntrackActiveRetentionContract(t *testing.T) {
	e := connEngine(t, time.Second)
	spec := connSpec("10.0.0.1", "10.0.0.2", 1111, 80, 6)
	res, err := e.Enqueue(connBuf(spec, 64, 1), 0)
	if err != nil {
		t.Fatal(err)
	}
	now := clock.Timestamp(10 * time.Second) // ten times ConnTimeout, still queued
	row, ok := flowByHash(e.SnapshotAt(now), res.FlowHash)
	if !ok {
		t.Fatal("active row was hidden by ConnTimeout")
	}
	if !row.Active || row.QLen != 1 || row.State != "sparse" {
		t.Fatalf("active row = %+v, want active sparse with one packet", row)
	}
	if row.IdleNS != int64(now) {
		t.Fatalf("idle = %d, want %d", row.IdleNS, int64(now))
	}
}

// TestConntrackNegativeTimeoutContract pins that a negative retention window is
// rejected at engine construction rather than acting as "never expire".
func TestConntrackNegativeTimeoutContract(t *testing.T) {
	cfg := config.Default()
	cfg.ConnTimeout = -time.Nanosecond
	if _, err := engine.New(cfg, clock.NewVirtualClock(0), nil); err == nil {
		t.Fatal("engine.New accepted a negative ConnTimeout")
	}
}
