package bench

import (
	"reflect"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
)

func TestParseConnections(t *testing.T) {
	got, err := ParseConnections(" 1, 8,64, 256,8 ")
	if err != nil {
		t.Fatal(err)
	}
	want := []int{1, 8, 64, 256}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseConnections = %v, want %v", got, want)
	}
	for _, s := range []string{"", " ", "0", "-1", "abc", "70000", "1,,x"} {
		if _, err := ParseConnections(s); err == nil {
			t.Fatalf("ParseConnections(%q): expected error", s)
		}
	}
}

func TestRunConcurrencyDeterministicAndFair(t *testing.T) {
	cfg := config.Default()
	cfg.Seed = 1
	cfg.MTU = 1500
	cfg.RateBits = 100_000_000
	cfg.ECN = true

	p := Profile{
		Name:       "conn-test",
		Packets:    800,
		Flows:      8,
		Sizes:      []int{64, 512, 1500},
		Pattern:    CBR,
		Interval:   100 * time.Microsecond,
		Seed:       1,
		MixedProto: true,
		ECT:        true,
	}

	a, err := RunConcurrency(p, cfg)
	if err != nil {
		t.Fatal(err)
	}
	b, err := RunConcurrency(p, cfg)
	if err != nil {
		t.Fatal(err)
	}

	if a.Delivered != 800 || a.Dropped != 0 {
		t.Fatalf("delivered/dropped = %d/%d, want 800/0", a.Delivered, a.Dropped)
	}
	if a.Connections != 8 || len(a.PerConnection) != 8 {
		t.Fatalf("connections = %d/%d, want 8", a.Connections, len(a.PerConnection))
	}
	if a.VirtualSpan != b.VirtualSpan || a.Delivered != b.Delivered {
		t.Fatalf("not deterministic: span %s vs %s, delivered %d vs %d",
			a.VirtualSpan, b.VirtualSpan, a.Delivered, b.Delivered)
	}
	if a.Latency.P99 != b.Latency.P99 || a.Latency.Max != b.Latency.Max {
		t.Fatalf("latency not deterministic: %+v vs %+v", a.Latency, b.Latency)
	}
	if a.Fairness < 0.9999 {
		t.Fatalf("fairness = %.6f (min %.6f max %.6f), want ~1", a.Fairness, a.MinService, a.MaxService)
	}

	for i, c := range a.PerConnection {
		if c.OfferedPackets != 100 {
			t.Fatalf("conn %d offered %d packets, want 100", i, c.OfferedPackets)
		}
		if c.DeliveredPackets != 100 || c.DeliveredBytes != c.OfferedBytes {
			t.Fatalf("conn %d delivered %d/%dB of offered %d/%dB",
				i, c.DeliveredPackets, c.DeliveredBytes, c.OfferedPackets, c.OfferedBytes)
		}
	}
}

func TestRunConcurrencySingleConnUsesAllPackets(t *testing.T) {
	cfg := config.Default()
	cfg.Seed = 7
	p := Profile{
		Packets:  150,
		Flows:    1,
		Size:     512,
		Pattern:  CBR,
		Interval: time.Millisecond,
		Seed:     7,
	}
	res, err := RunConcurrency(p, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Connections != 1 || len(res.PerConnection) != 1 {
		t.Fatalf("connections = %d/%d", res.Connections, len(res.PerConnection))
	}
	if got := res.PerConnection[0].DeliveredPackets; got != 150 {
		t.Fatalf("delivered = %d, want 150", got)
	}
	if res.Fairness != 1 {
		t.Fatalf("fairness = %.6f, want 1", res.Fairness)
	}
}
