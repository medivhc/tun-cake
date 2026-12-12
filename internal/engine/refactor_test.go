package engine_test

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
)

func newEngine(t *testing.T, cfg config.Config) *engine.Engine {
	t.Helper()
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestNewRejectsInvalidConfig(t *testing.T) {
	cfg := config.Default()
	cfg.Interval = 0
	if _, err := engine.New(cfg, clock.NewVirtualClock(0), nil); err == nil {
		t.Fatal("invalid config accepted")
	}
}

func TestEnqueueNilBuffer(t *testing.T) {
	e := newEngine(t, config.Default())
	if _, err := e.Enqueue(nil, 0); err == nil {
		t.Fatal("nil buffer accepted")
	}
	// A nil buffer is a caller bug: it is rejected before the classifier and
	// therefore does not count as a packet drop.
	if got := e.Snapshot().Global.Drops; got != 0 {
		t.Fatalf("drops = %d, want 0", got)
	}
	if e.QueueLen() != 0 {
		t.Fatalf("queue length = %d", e.QueueLen())
	}
}

func TestEnqueueMalformedPacketIsDropped(t *testing.T) {
	e := newEngine(t, config.Default())
	b := &pkt.Buffer{}
	b.SetData([]byte{0x00, 0x01, 0x02, 0x03})
	res, err := e.Enqueue(b, 0)
	if err == nil {
		t.Fatal("malformed packet accepted")
	}
	if !res.Dropped || res.Queued {
		t.Fatalf("result = %+v", res)
	}
	snap := e.Snapshot()
	if snap.Global.Drops != 1 || snap.Global.ClassifyMisses != 0 {
		t.Fatalf("counters = %+v", snap.Global)
	}
	if e.QueueLen() != 0 {
		t.Fatalf("queue length = %d", e.QueueLen())
	}
}

func TestReconfigureValidatesAndUpdatesDerivedValues(t *testing.T) {
	e := newEngine(t, config.Default())
	if got := e.BufferLimit(); got != 4<<20 {
		t.Fatalf("initial buffer limit = %d, want 150000", got)
	}

	next := config.Default()
	next.Limit = 200
	next.MTU = 900
	next.RateBits = 8_000_000
	if err := e.Reconfigure(next); err != nil {
		t.Fatal(err)
	}
	if got := e.BufferLimit(); got != 180_000 {
		t.Fatalf("reconfigured buffer limit = %d, want 180000", got)
	}
	if e.Config().RateBits != 8_000_000 {
		t.Fatalf("config not applied: %+v", e.Config())
	}

	bad := config.Default()
	bad.BatchSize = 0
	if err := e.Reconfigure(bad); err == nil {
		t.Fatal("invalid reconfigure accepted")
	}
	if e.Config().RateBits != 8_000_000 {
		t.Fatal("failed reconfigure mutated the engine")
	}
}

func TestDrainEmptiesQueue(t *testing.T) {
	e := newEngine(t, config.Default())
	for i := 0; i < 3; i++ {
		b := buffer(64)
		binary.BigEndian.PutUint16(b.Data[20:22], uint16(1000+i))
		if _, err := e.Enqueue(b, 0); err != nil {
			t.Fatal(err)
		}
	}
	if e.QueueLen() != 3 {
		t.Fatalf("queue length = %d, want 3", e.QueueLen())
	}
	got := e.Drain()
	if len(got) != 3 {
		t.Fatalf("drained %d packets, want 3", len(got))
	}
	if e.QueueLen() != 0 {
		t.Fatalf("queue length after drain = %d", e.QueueLen())
	}
	if again := e.Drain(); len(again) != 0 {
		t.Fatalf("second drain returned %d packets", len(again))
	}
}

func TestAdjustedLenATMModes(t *testing.T) {
	cases := []struct {
		name string
		atm  config.ATMMode
		over int32
		mpu  uint16
		size int
		want int
	}{
		{"atm cell padding", config.ATMATM, 0, 0, 50, 106},
		{"ptm 64/65 framing", config.ATMPTM, 0, 0, 50, 51},
		{"negative overhead clamps to zero", config.ATMNone, -100, 0, 50, 0},
		{"mpu after overhead", config.ATMNone, -14, 64, 50, 64},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.Default()
			cfg.ATMMode = tc.atm
			cfg.Overhead = tc.over
			cfg.MPU = tc.mpu
			e := newEngine(t, cfg)
			b := buffer(tc.size)
			if _, err := e.Enqueue(b, 0); err != nil {
				t.Fatal(err)
			}
			if b.AdjustedLen != tc.want {
				t.Fatalf("AdjustedLen = %d, want %d", b.AdjustedLen, tc.want)
			}
		})
	}
}

func TestSnapshotRecordsProtocolNames(t *testing.T) {
	e := newEngine(t, config.Default())
	cases := []struct {
		proto uint8
		want  string
	}{
		{1, "icmp"},
		{17, "udp"},
		{58, "icmpv6"},
		{132, "132"},
	}
	for i, tc := range cases {
		p := packet(64)
		p[9] = tc.proto
		binary.BigEndian.PutUint16(p[20:22], uint16(2000+i))
		b := &pkt.Buffer{}
		b.SetData(p)
		if _, err := e.Enqueue(b, 0); err != nil {
			t.Fatalf("enqueue proto %d: %v", tc.proto, err)
		}
	}
	rows := e.SnapshotAt(clock.Timestamp(10 * time.Millisecond)).Flows
	if len(rows) != len(cases) {
		t.Fatalf("rows = %d, want %d: %+v", len(rows), len(cases), rows)
	}
	for _, tc := range cases {
		found := false
		for _, row := range rows {
			if row.Proto == tc.want {
				found = true
			}
		}
		if !found {
			t.Errorf("protocol %d missing from %+v", tc.proto, rows)
		}
	}
}

func TestEngineAccessors(t *testing.T) {
	cfg := config.Default()
	e := newEngine(t, cfg)
	if e.Config().TunName != cfg.TunName {
		t.Fatalf("Config = %+v", e.Config())
	}
	if e.Stats() == nil || e.Table() == nil {
		t.Fatal("nil accessor")
	}
	if e.QueueLen() != 0 {
		t.Fatalf("QueueLen = %d", e.QueueLen())
	}
}
