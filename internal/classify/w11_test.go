package classify_test

import (
	"net/netip"
	"testing"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/pkt"
)

// The expected tables are copied independently from docs/DESIGN.md §12.4 (and
// Linux sch_cake.c) so a one-cell transcription error in diffserv.go fails.
var wantTables = map[config.TinMode][64]uint8{
	config.TinBestEffort: {
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	},
	config.TinPrecedence: {
		0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 1, 1, 1, 1,
		2, 2, 2, 2, 2, 2, 2, 2, 3, 3, 3, 3, 3, 3, 3, 3,
		4, 4, 4, 4, 4, 4, 4, 4, 5, 5, 5, 5, 5, 5, 5, 5,
		6, 6, 6, 6, 6, 6, 6, 6, 7, 7, 7, 7, 7, 7, 7, 7,
	},
	config.TinDiffserv3: {
		0, 1, 0, 0, 2, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 2, 0,
		2, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0,
	},
	config.TinDiffserv4: {
		0, 1, 0, 0, 2, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0,
		2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0,
		3, 0, 2, 0, 2, 0, 2, 0, 3, 0, 0, 0, 3, 0, 3, 0,
		3, 0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 0, 0, 0, 0, 0,
	},
	config.TinDiffserv8: {
		2, 0, 1, 2, 4, 2, 2, 2, 1, 2, 1, 2, 1, 2, 1, 2,
		5, 2, 4, 2, 4, 2, 4, 2, 3, 2, 3, 2, 3, 2, 3, 2,
		6, 2, 3, 2, 3, 2, 3, 2, 6, 2, 2, 2, 6, 2, 6, 2,
		7, 2, 2, 2, 2, 2, 2, 2, 7, 2, 2, 2, 2, 2, 2, 2,
	},
}

func TestDiffservTablesExact(t *testing.T) {
	for mode, want := range wantTables {
		for dscp := 0; dscp < 64; dscp++ {
			if got := classify.TinIndex(mode, uint8(dscp)); got != want[dscp] {
				t.Fatalf("%v dscp %d = %d, want %d", mode, dscp, got, want[dscp])
			}
		}
	}
}

func TestTinOrder(t *testing.T) {
	cases := map[config.TinMode][]uint8{
		config.TinBestEffort: {0},
		config.TinPrecedence: {0, 1, 2, 3, 4, 5, 6, 7},
		config.TinDiffserv8:  {0, 1, 2, 3, 4, 5, 6, 7},
		config.TinDiffserv4:  {1, 0, 2, 3},
		config.TinDiffserv3:  {1, 0, 2},
	}
	for mode, want := range cases {
		got := classify.TinOrder(mode)
		if len(got) != len(want) {
			t.Fatalf("%v order = %v, want %v", mode, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%v order = %v, want %v", mode, got, want)
			}
		}
		// Returned slices must be independent of package state.
		got[0] = 0xff
		if again := classify.TinOrder(mode); again[0] == 0xff {
			t.Fatalf("%v TinOrder returns shared storage", mode)
		}
	}
}

func TestTinIndexClampsHighDSCP(t *testing.T) {
	if got := classify.TinIndex(config.TinPrecedence, 255); got != 7 {
		t.Fatalf("dscp 255 clamped index = %d, want 7", got)
	}
}

func TestTinSelectionOrder(t *testing.T) {
	cfg := config.Default()
	cfg.TinMode = config.TinDiffserv4
	cfg.Seed = 7

	// EF (DSCP 46) maps to diffserv4 tin 3; fwmark/priority override it.
	tests := []struct {
		name string
		mod  func(*config.Config)
		meta func(*pkt.Buffer)
		want uint8
	}{
		{"dscp", func(*config.Config) {}, func(*pkt.Buffer) {}, 3},
		{"fwmark1", func(c *config.Config) { c.FwMark = 1 }, func(*pkt.Buffer) {}, 1},
		{"fwmark2", func(c *config.Config) { c.FwMark = 2 }, func(*pkt.Buffer) {}, 0},
		{"fwmark-out-of-range", func(c *config.Config) { c.FwMark = 5 }, func(*pkt.Buffer) {}, 3},
		{"priority1", func(c *config.Config) { c.Priority = 1 }, func(*pkt.Buffer) {}, 1},
		{"priority2", func(c *config.Config) { c.Priority = 2 }, func(*pkt.Buffer) {}, 0},
		{"priority-out-of-range", func(c *config.Config) { c.Priority = 9 }, func(*pkt.Buffer) {}, 3},
		{"packet-fwmark", func(*config.Config) {}, func(b *pkt.Buffer) { b.Meta.FwMark = 3 }, 2},
		{"packet-priority", func(*config.Config) {}, func(b *pkt.Buffer) { b.Meta.Priority = 0x10004 }, 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := cfg
			tc.mod(&c)
			b := &pkt.Buffer{}
			b.SetData(packet(46, 0, 1234, 80))
			tc.meta(b)
			res, err := classify.New(c).Classify(b)
			if err != nil {
				t.Fatal(err)
			}
			if res.Tin != tc.want {
				t.Fatalf("tin = %d, want %d", res.Tin, tc.want)
			}
		})
	}
}

func TestBestEffortIgnoresOverrides(t *testing.T) {
	cfg := config.Default()
	cfg.TinMode = config.TinBestEffort
	cfg.FwMark = 1
	cfg.Priority = 1
	b := &pkt.Buffer{}
	b.SetData(packet(46, 0, 1234, 80))
	res, err := classify.New(cfg).Classify(b)
	if err != nil {
		t.Fatal(err)
	}
	if res.Tin != 0 {
		t.Fatalf("besteffort tin = %d", res.Tin)
	}
}

func TestWashSelectsOnOriginalDSCP(t *testing.T) {
	cfg := config.Default()
	cfg.TinMode = config.TinDiffserv4
	cfg.Wash = true
	b := &pkt.Buffer{}
	b.SetData(packet(46, 2, 1234, 80))
	res, err := classify.New(cfg).Classify(b)
	if err != nil {
		t.Fatal(err)
	}
	if res.Tin != 3 {
		t.Fatalf("tin = %d, want original-DSCP tin 3", res.Tin)
	}
	if !res.Wash {
		t.Fatal("wash flag not set")
	}
	if got := b.Bytes()[1]; got != 2 {
		t.Fatalf("TOS = %#x, want ECN-only 0x02", got)
	}
}

func flowKeyForPacket(sport, dport uint16) classify.FlowKey {
	src := netip.MustParseAddr("192.0.2.1").As16()
	dst := netip.MustParseAddr("198.51.100.2").As16()
	return classify.FlowKey{Proto: 6, Src: src, Dst: dst, SPort: sport, DPort: dport}
}

func TestFlowHashUsesModeCombination(t *testing.T) {
	h := classify.NewHasher(99)
	k := flowKeyForPacket(1234, 80)
	flow, src, dst := h.Flow(k), h.SrcHost(k), h.DstHost(k)

	cases := map[config.FlowMode]uint32{
		config.FlowNone:    0,
		config.FlowSrcIP:   src,
		config.FlowDstIP:   dst,
		config.FlowHosts:   src ^ dst,
		config.FlowFlows:   flow,
		config.FlowDualSrc: flow ^ src,
		config.FlowDualDst: flow ^ dst,
		config.FlowTriple:  flow,
	}
	for mode, want := range cases {
		cfg := config.Default()
		cfg.FlowMode = mode
		cfg.TinMode = config.TinBestEffort
		c := classify.NewWithHasher(cfg, h)
		b := &pkt.Buffer{}
		b.SetData(packet(0, 0, 1234, 80))
		res, err := c.Classify(b)
		if err != nil {
			t.Fatal(err)
		}
		if res.FlowHash != want {
			t.Fatalf("%v flow hash = %#x, want %#x", mode, res.FlowHash, want)
		}
		if res.SrcHostTag != src || res.DstHostTag != dst {
			t.Fatalf("%v host tags = %#x/%#x", mode, res.SrcHostTag, res.DstHostTag)
		}
		if res.FlowMode != mode {
			t.Fatalf("%v result mode = %v", mode, res.FlowMode)
		}
	}
}

func TestHostTagsIgnoreFlowFields(t *testing.T) {
	c := classify.NewBestEffort(config.FlowTriple)
	base := classifyPacket(t, c, packet(0, 0, 1234, 80))
	changed := classifyPacket(t, c, packet(46, 2, 4321, 443))

	if base.SrcHostTag != changed.SrcHostTag || base.DstHostTag != changed.DstHostTag {
		t.Fatal("host tags must depend only on addresses")
	}
	if base.FlowHash == changed.FlowHash {
		t.Fatal("five-tuple flow hash must change with ports")
	}

	// Changing the source must not change the destination host tag.
	p := packet(0, 0, 1234, 80)
	copy(p[12:16], []byte{192, 0, 2, 9})
	other := classifyPacket(t, c, p)
	if other.SrcHostTag == base.SrcHostTag {
		t.Fatal("source host tag did not change with source address")
	}
	if other.DstHostTag != base.DstHostTag {
		t.Fatal("destination host tag changed with source address")
	}
}

func TestFlowHashKeepsDirection(t *testing.T) {
	h := classify.NewHasher(3)
	a := flowKeyForPacket(1234, 80)
	b := a
	b.Src, b.Dst = a.Dst, a.Src
	b.SPort, b.DPort = a.DPort, a.SPort
	if h.Flow(a) == h.Flow(b) {
		t.Fatal("reversed five-tuple must produce a different flow hash")
	}
	if h.SrcHost(a) == h.SrcHost(b) {
		t.Fatal("source host hash ignored address direction")
	}
	if h.DstHost(a) == h.DstHost(b) {
		t.Fatal("destination host hash ignored address direction")
	}
}

func TestHashDeterminism(t *testing.T) {
	k := flowKeyForPacket(1234, 80)
	a, b := classify.NewHasher(1234), classify.NewHasher(1234)
	if a.Flow(k) != b.Flow(k) || a.SrcHost(k) != b.SrcHost(k) || a.DstHost(k) != b.DstHost(k) {
		t.Fatal("same seed produced different hashes")
	}
	c := classify.NewHasher(1235)
	if a.Flow(k) == c.Flow(k) {
		t.Fatal("different seeds produced the same flow hash")
	}
}

// Ensure the test packet really is the five-tuple used by flowKeyForPacket.
func TestPacketFixtureMatchesFlowKey(t *testing.T) {
	b := &pkt.Buffer{}
	b.SetData(packet(0, 0, 1234, 80))
	if err := b.Parse(); err != nil {
		t.Fatal(err)
	}
	k := classify.KeyFromBuffer(b)
	fk := classify.FlowKey{Proto: k.Proto, Src: k.Src, Dst: k.Dst, SPort: k.SPort, DPort: k.DPort}
	want := flowKeyForPacket(1234, 80)
	if fk != want {
		t.Fatalf("fixture mismatch: %+v != %+v", fk, want)
	}
}
