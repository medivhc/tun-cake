package bench

import (
	"bytes"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/pkt"
)

func TestGenerateDeterministic(t *testing.T) {
	p := Profile{
		Packets:    200,
		Flows:      7,
		Sizes:      []int{64, 512, 1500},
		Pattern:    CBR,
		Interval:   100 * time.Microsecond,
		Seed:       42,
		MixedProto: true,
		ECT:        true,
	}
	a, err := p.Generate()
	if err != nil {
		t.Fatal(err)
	}
	b, err := p.Generate()
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != 200 || len(b) != 200 {
		t.Fatalf("len = %d/%d", len(a), len(b))
	}
	for i := range a {
		if a[i].At != b[i].At || a[i].Flow != b[i].Flow || a[i].Len != b[i].Len {
			t.Fatalf("packet %d differs: %+v vs %+v", i, a[i], b[i])
		}
		if !bytes.Equal(a[i].Data, b[i].Data) {
			t.Fatalf("packet %d payload differs", i)
		}
	}
	// CBR: exact 100us spacing.
	if got, want := a[1].At-a[0].At, clock.Timestamp(100*time.Microsecond); got != want {
		t.Fatalf("spacing = %v, want %v", got, want)
	}
	if a[0].Len != 64 || a[1].Len != 512 || a[2].Len != 1500 {
		t.Fatalf("size cycle = %d,%d,%d", a[0].Len, a[1].Len, a[2].Len)
	}
}

func TestGeneratePoissonDeterministicAndMonotonic(t *testing.T) {
	p := Profile{
		Packets:  100,
		Flows:    2,
		Size:     128,
		Pattern:  Poisson,
		Interval: 100 * time.Microsecond,
		Seed:     7,
	}
	a, err := p.Generate()
	if err != nil {
		t.Fatal(err)
	}
	b, err := p.Generate()
	if err != nil {
		t.Fatal(err)
	}
	for i := range a {
		if a[i].At != b[i].At {
			t.Fatalf("poisson not deterministic at %d: %d vs %d", i, a[i].At, b[i].At)
		}
		if i > 0 && a[i].At < a[i-1].At {
			t.Fatalf("poisson time went backwards at %d", i)
		}
	}
}

func TestBuildIPv4Parses(t *testing.T) {
	p := Profile{Flows: 2, MixedProto: true, ECT: true, DSCP: 46}
	cases := []struct {
		flow  FlowSpec
		proto uint8
	}{
		{p.FlowFor(0), 6},
		{p.FlowFor(1), 17},
	}
	for _, tc := range cases {
		data := BuildIPv4(tc.flow, 100, 1)
		if len(data) != 100 {
			t.Fatalf("len = %d", len(data))
		}
		var buf pkt.Buffer
		buf.SetData(data)
		if err := buf.Parse(); err != nil {
			t.Fatalf("parse proto %d: %v", tc.proto, err)
		}
		info := buf.Info
		if info.IPVersion != 4 || info.Proto != tc.proto {
			t.Fatalf("info = %+v", info)
		}
		if !info.HasPorts || info.SPort != tc.flow.SPort || info.DPort != tc.flow.DPort {
			t.Fatalf("ports = %d->%d", info.SPort, info.DPort)
		}
		if info.DSCP != 46 || info.ECN != 2 {
			t.Fatalf("dscp/ecn = %d/%d", info.DSCP, info.ECN)
		}
	}
}

func TestDSCPCycleAndBuildTCP(t *testing.T) {
	p := Profile{Flows: 4, DSCPs: []uint8{0, 8, 16, 46}}
	want := []uint8{0, 8, 16, 46}
	for i, w := range want {
		if got := p.FlowFor(i).DSCP; got != w {
			t.Fatalf("flow %d DSCP = %d, want %d", i, got, w)
		}
		data := BuildTCP(p.FlowFor(i), 40, 11, 9001, 0x10 /* ACK */)
		var buf pkt.Buffer
		buf.SetData(data)
		if err := buf.Parse(); err != nil {
			t.Fatal(err)
		}
		if !buf.Info.HasTCP {
			t.Fatalf("flow %d: TCP not parsed", i)
		}
		if buf.Info.TCP.Ack != 9001 || buf.Info.TCP.Seq != 11 {
			t.Fatalf("flow %d: seq/ack = %d/%d", i, buf.Info.TCP.Seq, buf.Info.TCP.Ack)
		}
	}
}

func TestProfileValidate(t *testing.T) {
	bad := []Profile{
		{Flows: 0, Size: 64},
		{Flows: 70000, Size: 64},
		{Flows: 1, Sizes: []int{20}},
		{Flows: 1, Packets: 2, Pattern: Poisson},
	}
	for i, p := range bad {
		if err := p.Validate(); err == nil {
			t.Fatalf("case %d: expected error", i)
		}
	}
	good := Profile{Flows: 1, Size: 64}
	if err := good.Validate(); err != nil {
		t.Fatalf("good profile: %v", err)
	}
}

func TestDefaultProfileValid(t *testing.T) {
	p := DefaultProfile()
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	if p.Packets <= 0 || p.Flows <= 0 {
		t.Fatalf("default profile = %+v", p)
	}
}
