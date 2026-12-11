package bench

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
)

func TestRunNoopBaseline(t *testing.T) {
	res, err := RunNoop(1000, 512)
	if err != nil {
		t.Fatal(err)
	}
	if res.Delivered != 1000 || res.Bytes != 1000*512 {
		t.Fatalf("result = %+v", res)
	}
	if res.PPS <= 0 {
		t.Fatalf("pps = %v", res.PPS)
	}
}

func TestRunEmptyBaseline(t *testing.T) {
	res, err := RunEmpty(config.Default())
	if err != nil {
		t.Fatal(err)
	}
	if res.Delivered != 0 || res.Packets != 0 {
		t.Fatalf("empty result = %+v", res)
	}
	if res.RunWall <= 0 {
		t.Fatalf("RunWall = %v", res.RunWall)
	}
}

func TestHarnessUnlimited(t *testing.T) {
	p := Profile{
		Name:       "unlimited",
		Packets:    500,
		Flows:      10,
		Sizes:      []int{64, 512, 1500},
		Pattern:    CBR,
		Interval:   100 * time.Microsecond,
		Seed:       1,
		MixedProto: true,
		ECT:        true,
	}
	cfg := config.Default()
	res, err := Run(p, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Enqueued != 500 || res.Delivered != 500 || res.Dropped != 0 {
		t.Fatalf("counts = %+v", res)
	}
	if got := res.Snapshot.Global.Packets; got != 500 {
		t.Fatalf("engine packets = %d", got)
	}
	pkts, err := p.Generate()
	if err != nil {
		t.Fatal(err)
	}
	if res.Bytes != TotalBytes(pkts) {
		t.Fatalf("bytes = %d, want %d", res.Bytes, TotalBytes(pkts))
	}
	if res.PPS <= 0 || res.VirtualSpan <= 0 {
		t.Fatalf("rates = %+v", res)
	}
}

func TestHarnessShaped(t *testing.T) {
	p := Profile{
		Packets:    10,
		Flows:      1,
		Size:       100,
		Pattern:    CBR,
		Seed:       1,
		MixedProto: false,
	}
	cfg := config.Default()
	cfg.RateBits = 8000 // 1000 B/s -> 100ms per 100-byte packet
	res, err := Run(p, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Delivered != 10 {
		t.Fatalf("delivered = %d", res.Delivered)
	}
	// The first packet is due at t=0; the 10th at t=900ms.
	if res.VirtualSpan < 900*time.Millisecond {
		t.Fatalf("virtual span = %v, want >= 900ms", res.VirtualSpan)
	}
	if res.Snapshot.Global.Packets != 10 {
		t.Fatalf("engine packets = %d", res.Snapshot.Global.Packets)
	}
	// All packets arrive at t=0, so sojourn grows by exactly one serialization
	// time (100ms) per packet.
	if res.Latency.Samples != 10 {
		t.Fatalf("latency samples = %d, want 10", res.Latency.Samples)
	}
	if res.Latency.P99 == 0 || res.Latency.Max <= 0 {
		t.Fatalf("latency = %+v", res.Latency)
	}
	if res.Latency.Max > res.VirtualSpan {
		t.Fatalf("max sojourn %s exceeds virtual span %s", res.Latency.Max, res.VirtualSpan)
	}
	if got, want := res.Latency.JitterP50, 100*time.Millisecond; got != want {
		t.Fatalf("jitter p50 = %s, want %s", got, want)
	}
}
