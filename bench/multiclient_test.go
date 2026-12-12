package bench

import (
	"bytes"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
)

func testMultiClientProfile() MultiClientProfile {
	return MultiClientProfile{
		Name: "test",
		Clients: []ClientSpec{
			{Name: "one", Conns: 1},
			{Name: "four", Conns: 4},
			{Name: "two", Conns: 2},
		},
		Packets:  3000,
		Sizes:    []int{64, 512},
		Pattern:  CBR,
		Interval: 10 * time.Microsecond,
		Seed:     12345,
		ECT:      true,
	}
}

func TestMultiClientGenerateDeterministic(t *testing.T) {
	p := testMultiClientProfile()
	a, err := p.Generate()
	if err != nil {
		t.Fatal(err)
	}
	b, err := p.Generate()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != len(b) || len(a) != p.Packets {
		t.Fatalf("len(a)=%d len(b)=%d want %d", len(a), len(b), p.Packets)
	}
	for i := range a {
		if a[i].At != b[i].At || a[i].Flow != b[i].Flow || a[i].Len != b[i].Len {
			t.Fatalf("packet %d differs: %+v vs %+v", i, a[i], b[i])
		}
		if !bytes.Equal(a[i].Data, b[i].Data) {
			t.Fatalf("packet %d bytes differ", i)
		}
	}
}

func TestMultiClientOffersEqualPacketsPerClient(t *testing.T) {
	p := testMultiClientProfile()
	res, err := RunMultiClient(p, config.Default())
	if err != nil {
		t.Fatal(err)
	}
	if res.Mode != "multiclient" {
		t.Fatalf("mode = %q", res.Mode)
	}
	if len(res.Clients) != 3 {
		t.Fatalf("clients = %d", len(res.Clients))
	}
	var min, max uint64
	for i, c := range res.Clients {
		if c.OfferedPackets == 0 || c.DeliveredPackets == 0 {
			t.Fatalf("client %s offered=%d delivered=%d", c.Name, c.OfferedPackets, c.DeliveredPackets)
		}
		if i == 0 || c.OfferedPackets < min {
			min = c.OfferedPackets
		}
		if c.OfferedPackets > max {
			max = c.OfferedPackets
		}
	}
	if max-min > 1 {
		t.Fatalf("offered spread = %d..%d, want <=1", min, max)
	}
	if res.Fairness < 0.5 || res.Fairness > 1 {
		t.Fatalf("fairness = %f", res.Fairness)
	}
}

func TestMultiClientShapedFairness(t *testing.T) {
	p := testMultiClientProfile()
	// The engine now enforces the byte buffer limit derived from rate×interval
	// (50 Mbit × 100 ms ⇒ 4 MiB lower bound). Keep the offered load below it so
	// this test measures DRR fairness rather than overflow drops.
	p.Packets = 12000
	cfg := config.Default()
	cfg.RateBits = 50_000_000
	cfg.Limit = 100000
	cfg.Target = 90 * time.Millisecond
	res, err := RunMultiClient(p, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if res.Delivered == 0 {
		t.Fatal("no packets delivered")
	}
	if res.Fairness < 0.9 {
		t.Fatalf("fairness = %f, clients=%+v", res.Fairness, res.Clients)
	}
}

func TestMultiClientRejectsBadSpec(t *testing.T) {
	p := testMultiClientProfile()
	p.Clients = []ClientSpec{{Name: "bad", Conns: 0}}
	if _, err := p.Generate(); err == nil {
		t.Fatal("expected error for zero connections")
	}
}
