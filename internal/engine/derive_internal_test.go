package engine

import (
	"net/netip"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/shaper"
)

func TestEffectiveMTU(t *testing.T) {
	cases := []struct{ in, want int }{
		{-1, 1500},
		{0, 1500},
		{68, 68},
		{1500, 1500},
		{9000, 9000},
	}
	for _, tc := range cases {
		if got := effectiveMTU(tc.in); got != tc.want {
			t.Errorf("effectiveMTU(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

func TestDiffservShift(t *testing.T) {
	cases := []struct {
		mode  config.TinMode
		i     int
		shift uint
		ok    bool
	}{
		{config.TinDiffserv4, 0, 0, true},
		{config.TinDiffserv4, 1, 4, true},
		{config.TinDiffserv4, 2, 1, true},
		{config.TinDiffserv4, 3, 2, true},
		{config.TinDiffserv4, 4, 0, true}, // wraps like i&3
		{config.TinDiffserv3, 0, 0, true},
		{config.TinDiffserv3, 1, 4, true},
		{config.TinDiffserv3, 2, 2, true},
		{config.TinDiffserv3, 3, 0, true}, // wraps like i%3
		{config.TinDiffserv8, 0, 0, false},
		{config.TinPrecedence, 0, 0, false},
		{config.TinBestEffort, 0, 0, false},
	}
	for _, tc := range cases {
		shift, ok := diffservShift(tc.mode, tc.i)
		if shift != tc.shift || ok != tc.ok {
			t.Errorf("diffservShift(%v,%d) = %d,%v want %d,%v",
				tc.mode, tc.i, shift, ok, tc.shift, tc.ok)
		}
	}
}

func TestTinRatePerLayout(t *testing.T) {
	const rateBytes = uint64(800_000)
	cases := []struct {
		name string
		mode config.TinMode
		want []uint64
	}{
		{"besteffort", config.TinBestEffort, []uint64{800_000}},
		{"diffserv3", config.TinDiffserv3, []uint64{800_000, 50_000, 200_000}},
		{"diffserv4", config.TinDiffserv4, []uint64{800_000, 50_000, 400_000, 200_000}},
		{"diffserv8", config.TinDiffserv8, []uint64{800_000, 700_000, 612_500, 535_937}},
		{"precedence", config.TinPrecedence, []uint64{800_000, 700_000, 612_500, 535_937}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for i, want := range tc.want {
				if got := tinRate(tc.mode, i, rateBytes); got.BytesPerSec != want {
					t.Errorf("tin %d rate = %d, want %d", i, got.BytesPerSec, want)
				}
			}
		})
	}
	if got := tinRate(config.TinDiffserv4, 0, 0); got != (shaper.Rate{}) {
		t.Errorf("unlimited tin rate = %+v, want zero", got)
	}
}

func TestTinQuantumPerLayout(t *testing.T) {
	cases := []struct {
		name string
		mode config.TinMode
		want []uint16
	}{
		{"besteffort", config.TinBestEffort, []uint16{65535}},
		{"diffserv3", config.TinDiffserv3, []uint16{1024, 64, 256}},
		{"diffserv4", config.TinDiffserv4, []uint16{1024, 64, 512, 256}},
		// 256 then 256*7/8 repeatedly, with a one-step floor at 1.
		{"diffserv8", config.TinDiffserv8, []uint16{256, 224, 196, 171}},
		{"precedence", config.TinPrecedence, []uint16{256, 224, 196, 171}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for i, want := range tc.want {
				if got := tinQuantum(tc.mode, i); got != want {
					t.Errorf("tin %d quantum = %d, want %d", i, got, want)
				}
			}
		})
	}
}

func TestFlowQuantumForClamps(t *testing.T) {
	cases := []struct {
		rate uint64
		want uint16
	}{
		{0, flowset.DefaultFlowQuantum},
		{1000, 300},           // 1000>>12 < 300
		{300 << 12, 300},      // exactly the low clamp
		{1514 << 12, 1514},    // exactly the high clamp
		{100_000 << 12, 1514}, // above the high clamp
	}
	for _, tc := range cases {
		if got := flowQuantumFor(tc.rate); got != tc.want {
			t.Errorf("flowQuantumFor(%d) = %d, want %d", tc.rate, got, tc.want)
		}
	}
}

func TestComputeBufferLimit(t *testing.T) {
	cases := []struct {
		name     string
		rate     uint64
		interval time.Duration
		limit    int
		mtu      int
		want     int
	}{
		{"floor", 0, 100 * time.Millisecond, 10240, 1500, 4 << 20},
		{"zero interval", 100_000, 0, 10240, 1500, 4 << 20},
		{"packet limit", 0, 100 * time.Millisecond, 100, 1500, 150_000},
		{"rate limited", 20_000_000, 100 * time.Millisecond, 0, 1500, 8_000_000},
		{"limit zero means unlimited", 0, 100 * time.Millisecond, 0, 1500, 4 << 20},
		{"mtu zero disables limit", 0, 100 * time.Millisecond, 100, 0, 4 << 20},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := computeBufferLimit(tc.rate, tc.interval, tc.limit, tc.mtu); got != tc.want {
				t.Fatalf("computeBufferLimit = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestFlowSetNameAllStates(t *testing.T) {
	cases := []struct {
		state flowset.SetState
		want  string
	}{
		{flowset.SetNone, "idle"},
		{flowset.SetSparse, "sparse"},
		{flowset.SetSparseWait, "sparse_wait"},
		{flowset.SetBulk, "bulk"},
		{flowset.SetDecaying, "decaying"},
		{flowset.SetState(99), "idle"},
	}
	for _, tc := range cases {
		if got := flowSetName(tc.state); got != tc.want {
			t.Errorf("flowSetName(%v) = %q, want %q", tc.state, got, tc.want)
		}
	}
}

func TestProtoNameAllProtocols(t *testing.T) {
	cases := []struct {
		proto uint8
		want  string
	}{
		{0, ""},
		{1, "icmp"},
		{6, "tcp"},
		{17, "udp"},
		{58, "icmpv6"},
		{132, "132"},
	}
	for _, tc := range cases {
		if got := protoName(tc.proto); got != tc.want {
			t.Errorf("protoName(%d) = %q, want %q", tc.proto, got, tc.want)
		}
	}
}

func TestConnInfoNilAndPopulated(t *testing.T) {
	if got := connInfo(nil, "idle"); got != nil {
		t.Fatalf("connInfo(nil) = %+v", got)
	}
	f := &flowset.Flow{
		Hash: 7, IPVersion: 4, Proto: 6,
		Src: netip.MustParseAddr("10.0.0.1"), Dst: netip.MustParseAddr("10.0.0.2"),
		SPort: 1234, DPort: 80, Packets: 3, Bytes: 192,
		FirstSeen: 10, LastSeen: 20,
	}
	got := connInfo(f, "bulk")
	if got == nil {
		t.Fatal("connInfo returned nil for a flow")
	}
	if got.IPVersion != 4 || got.Proto != 6 || got.SPort != 1234 || got.DPort != 80 ||
		got.Packets != 3 || got.Bytes != 192 || got.FirstSeen != 10 || got.LastSeen != 20 ||
		got.State != "bulk" {
		t.Fatalf("connInfo = %+v", got)
	}
}

func TestAccountHelpersClamp(t *testing.T) {
	var e Engine
	e.accountQueued(100)
	if e.qlen != 1 || e.bufferUsed != 100 {
		t.Fatalf("queued: qlen=%d used=%d", e.qlen, e.bufferUsed)
	}
	e.accountDequeued(40)
	if e.qlen != 0 || e.bufferUsed != 60 {
		t.Fatalf("dequeued: qlen=%d used=%d", e.qlen, e.bufferUsed)
	}
	e.accountDequeued(1000)
	if e.bufferUsed != 0 {
		t.Fatalf("bufferUsed = %d, want clamp at 0", e.bufferUsed)
	}
	if e.qlen != -1 {
		t.Fatalf("qlen = %d, want -1 (callers must not double-dequeue)", e.qlen)
	}
}
