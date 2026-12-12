package contract_test

import (
	"errors"
	"net/netip"
	"slices"
	"testing"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/testgen"
)

func classifyConfig(flow config.FlowMode, tin config.TinMode) config.Config {
	cfg := config.Default()
	cfg.Seed = 12345
	cfg.FlowMode = flow
	cfg.TinMode = tin
	return cfg
}

func classifyPacket(t *testing.T, c classify.Classifier, spec testgen.FlowSpec) (classify.Result, *pkt.Buffer) {
	t.Helper()
	b := &pkt.Buffer{}
	b.SetData(testgen.BuildIPv4(spec, 64, 1))
	res, err := c.Classify(b)
	if err != nil {
		t.Fatalf("Classify: %v", err)
	}
	return res, b
}

func flowSpec(dscp uint8, ect bool) testgen.FlowSpec {
	return testgen.FlowSpec{
		Src:   netip.MustParseAddr("10.0.0.1"),
		Dst:   netip.MustParseAddr("10.0.0.2"),
		SPort: 1111,
		DPort: 80,
		Proto: 6,
		DSCP:  dscp,
		ECT:   ect,
	}
}

// TestClassifyMalformedContract pins that malformed frames become ErrMalformed
// rather than panics or partial classifications.
func TestClassifyMalformedContract(t *testing.T) {
	c := classify.NewBestEffort(config.FlowTriple)
	mk := func(p []byte) *pkt.Buffer {
		b := &pkt.Buffer{}
		b.SetData(p)
		return b
	}
	badVersion := make([]byte, 40)
	badVersion[0] = 0x05 // version 5 is not IP
	badIHL := make([]byte, 40)
	badIHL[0] = 0x44 // IHL = 4 words, below the IPv4 minimum

	cases := map[string]*pkt.Buffer{
		"nil":         nil,
		"empty":       mk(nil),
		"truncated":   mk([]byte{0x45, 0x00, 0x00, 0x14}),
		"bad-version": mk(badVersion),
		"bad-ihl":     mk(badIHL),
	}
	for name, b := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := c.Classify(b); !errors.Is(err, pkt.ErrMalformed) {
				t.Fatalf("Classify error = %v, want pkt.ErrMalformed", err)
			}
		})
	}
}

// TestClassifyBestEffortContract pins the single-tin layout and that DSCP does
// not create tins in besteffort mode.
func TestClassifyBestEffortContract(t *testing.T) {
	cfg := classifyConfig(config.FlowTriple, config.TinBestEffort)
	c := classify.New(cfg)
	if got := c.TinCount(); got != 1 {
		t.Fatalf("TinCount = %d, want 1", got)
	}
	if got := c.TinOrder(); !slices.Equal(got, []uint8{0}) {
		t.Fatalf("TinOrder = %v, want [0]", got)
	}
	if got := c.FlowMode(); got != config.FlowTriple {
		t.Fatalf("FlowMode = %v, want triple", got)
	}
	for dscp := 0; dscp < 64; dscp++ {
		res, _ := classifyPacket(t, c, flowSpec(uint8(dscp), false))
		if res.Tin != 0 {
			t.Fatalf("DSCP %d mapped to tin %d, want 0", dscp, res.Tin)
		}
	}
}

// TestClassifyTinLayoutContract pins the tin counts, fwmark/priority order and
// the DSCP tables for every layout.
func TestClassifyTinLayoutContract(t *testing.T) {
	layouts := []struct {
		mode  config.TinMode
		count int
		order []uint8
	}{
		{config.TinDiffserv3, 3, []uint8{1, 0, 2}},
		{config.TinDiffserv4, 4, []uint8{1, 0, 2, 3}},
		{config.TinDiffserv8, 8, []uint8{0, 1, 2, 3, 4, 5, 6, 7}},
		{config.TinBestEffort, 1, []uint8{0}},
		{config.TinPrecedence, 8, []uint8{0, 1, 2, 3, 4, 5, 6, 7}},
	}
	for _, layout := range layouts {
		if got := classify.TinCount(layout.mode); got != layout.count {
			t.Fatalf("TinCount(%v) = %d, want %d", layout.mode, got, layout.count)
		}
		if got := classify.TinOrder(layout.mode); !slices.Equal(got, layout.order) {
			t.Fatalf("TinOrder(%v) = %v, want %v", layout.mode, got, layout.order)
		}
	}

	dscpCases := []struct {
		mode config.TinMode
		dscp uint8
		want uint8
	}{
		{config.TinDiffserv3, 0, 0},
		{config.TinDiffserv3, 4, 2},
		{config.TinDiffserv3, 8, 1},
		{config.TinDiffserv3, 40, 0},
		{config.TinDiffserv3, 44, 2},
		{config.TinDiffserv3, 46, 2},
		{config.TinDiffserv4, 0, 0},
		{config.TinDiffserv4, 8, 1},
		{config.TinDiffserv4, 18, 2},
		{config.TinDiffserv4, 34, 2},
		{config.TinDiffserv4, 46, 3},
		{config.TinDiffserv4, 56, 3},
		{config.TinDiffserv8, 0, 2},
		{config.TinDiffserv8, 2, 1},
		{config.TinDiffserv8, 16, 5},
		{config.TinDiffserv8, 24, 3},
		{config.TinDiffserv8, 48, 7},
		{config.TinPrecedence, 0, 0},
		{config.TinPrecedence, 8, 1},
		{config.TinPrecedence, 24, 3},
		{config.TinPrecedence, 63, 7},
	}
	for _, tc := range dscpCases {
		if got := classify.TinIndex(tc.mode, tc.dscp); got != tc.want {
			t.Fatalf("TinIndex(%v, %d) = %d, want %d", tc.mode, tc.dscp, got, tc.want)
		}
		cfg := classifyConfig(config.FlowTriple, tc.mode)
		c := classify.NewWithHasher(cfg, classify.NewHasher(cfg.Seed))
		res, _ := classifyPacket(t, c, flowSpec(tc.dscp, false))
		if res.Tin != tc.want {
			t.Fatalf("Classify(%v, DSCP %d).Tin = %d, want %d", tc.mode, tc.dscp, res.Tin, tc.want)
		}
	}
}

// TestClassifyTinOrderClampContract pins that TinOrder returns a defensive
// copy and that out-of-range DSCP is clamped to 63.
func TestClassifyTinOrderClampContract(t *testing.T) {
	order := classify.TinOrder(config.TinDiffserv4)
	order[0] = 99
	if got := classify.TinOrder(config.TinDiffserv4)[0]; got != 1 {
		t.Fatalf("TinOrder result aliased internal table: got %d, want 1", got)
	}
	if got := classify.TinIndex(config.TinPrecedence, 255); got != 7 {
		t.Fatalf("TinIndex(precedence, 255) = %d, want 7", got)
	}
	if got := classify.TinIndex(config.TinDiffserv8, 255); got != 2 {
		t.Fatalf("TinIndex(diffserv8, 255) = %d, want 2", got)
	}
}

// TestClassifyFlowModeContract pins the exact FlowHash composition for every
// flow mode. Host tags stay identical across modes because the hasher seed is
// fixed.
func TestClassifyFlowModeContract(t *testing.T) {
	spec := flowSpec(0, false)
	flowsCfg := classifyConfig(config.FlowFlows, config.TinBestEffort)
	flows, _ := classifyPacket(t, classify.NewWithHasher(flowsCfg, classify.NewHasher(flowsCfg.Seed)), spec)

	cases := []struct {
		mode config.FlowMode
		want uint32
	}{
		{config.FlowNone, 0},
		{config.FlowSrcIP, flows.SrcHostTag},
		{config.FlowDstIP, flows.DstHostTag},
		{config.FlowHosts, flows.SrcHostTag ^ flows.DstHostTag},
		{config.FlowFlows, flows.FlowHash},
		{config.FlowDualSrc, flows.FlowHash ^ flows.SrcHostTag},
		{config.FlowDualDst, flows.FlowHash ^ flows.DstHostTag},
		{config.FlowTriple, flows.FlowHash},
	}
	for _, tc := range cases {
		cfg := classifyConfig(tc.mode, config.TinBestEffort)
		res, _ := classifyPacket(t, classify.NewWithHasher(cfg, classify.NewHasher(cfg.Seed)), spec)
		if res.FlowMode != tc.mode {
			t.Fatalf("%v: FlowMode = %v", tc.mode, res.FlowMode)
		}
		if res.FlowHash != tc.want {
			t.Fatalf("%v: FlowHash = %#x, want %#x", tc.mode, res.FlowHash, tc.want)
		}
	}
}

// TestClassifyHashStabilityContract pins the hash inputs: DSCP/ECN do not
// change a flow, while ports and direction do.
func TestClassifyHashStabilityContract(t *testing.T) {
	cfg := classifyConfig(config.FlowTriple, config.TinDiffserv4)
	newClassifier := func() classify.Classifier {
		return classify.NewWithHasher(cfg, classify.NewHasher(cfg.Seed))
	}
	base, _ := classifyPacket(t, newClassifier(), flowSpec(0, false))
	sameFlow, _ := classifyPacket(t, newClassifier(), flowSpec(46, true))
	if base.FlowHash != sameFlow.FlowHash {
		t.Fatalf("DSCP/ECN changed FlowHash: %#x vs %#x", base.FlowHash, sameFlow.FlowHash)
	}
	if base.Tin == sameFlow.Tin {
		t.Fatalf("DSCP 0 and 46 both mapped to tin %d", base.Tin)
	}
	otherPort := flowSpec(0, false)
	otherPort.SPort = 2222
	portRes, _ := classifyPacket(t, newClassifier(), otherPort)
	if portRes.FlowHash == base.FlowHash {
		t.Fatal("source port is not part of the flow hash")
	}

	reverse := flowSpec(0, false)
	reverse.Src, reverse.Dst = reverse.Dst, reverse.Src
	reverse.SPort, reverse.DPort = reverse.DPort, reverse.SPort
	reverseRes, _ := classifyPacket(t, newClassifier(), reverse)
	if reverseRes.FlowHash == base.FlowHash {
		t.Fatal("reverse direction reused the forward flow hash")
	}

	again, _ := classifyPacket(t, newClassifier(), flowSpec(0, false))
	if again.FlowHash != base.FlowHash {
		t.Fatalf("fixed seed is not reproducible: %#x vs %#x", again.FlowHash, base.FlowHash)
	}
	if base.SrcHostTag == base.DstHostTag {
		t.Fatal("source and destination host tags must be structurally distinct")
	}
}

// TestClassifyWashContract pins that wash clears DSCP after selecting the tin
// and preserves ECN (and the flow hash).
func TestClassifyWashContract(t *testing.T) {
	cfg := classifyConfig(config.FlowTriple, config.TinDiffserv4)
	cfg.Wash = true
	c := classify.NewWithHasher(cfg, classify.NewHasher(cfg.Seed))
	res, b := classifyPacket(t, c, flowSpec(46, true))
	if res.Tin != 3 || !res.Wash {
		t.Fatalf("wash result = %+v, want tin 3 and Wash", res)
	}
	if b.Info.DSCP != 0 || b.Info.ECN != 2 {
		t.Fatalf("washed Info = DSCP %d ECN %d, want 0/2", b.Info.DSCP, b.Info.ECN)
	}
	if b.Data[1] != 2 {
		t.Fatalf("washed TOS = %#x, want ECT(0) with DSCP 0", b.Data[1])
	}

	keep := classifyConfig(config.FlowTriple, config.TinDiffserv4)
	keepRes, keepBuf := classifyPacket(t, classify.NewWithHasher(keep, classify.NewHasher(keep.Seed)), flowSpec(46, true))
	if keepRes.Wash {
		t.Fatal("Wash reported without cfg.Wash")
	}
	if keepBuf.Info.DSCP != 46 {
		t.Fatalf("DSCP = %d without wash, want 46", keepBuf.Info.DSCP)
	}
	if keepRes.FlowHash != res.FlowHash {
		t.Fatalf("wash changed FlowHash: %#x vs %#x", res.FlowHash, keepRes.FlowHash)
	}
}

// TestClassifyFwMarkContract pins the fwmark override precedence and the
// in-range rule (1..tinCount).
func TestClassifyFwMarkContract(t *testing.T) {
	cfg := classifyConfig(config.FlowTriple, config.TinDiffserv4)
	c := classify.NewWithHasher(cfg, classify.NewHasher(cfg.Seed))
	cases := []struct {
		mark uint32
		dscp uint8
		want uint8
	}{
		{0, 46, 3},
		{1, 46, 1},
		{2, 46, 0},
		{3, 46, 2},
		{4, 46, 3},
		{5, 46, 3}, // out of range: fall back to DSCP
	}
	for _, tc := range cases {
		b := &pkt.Buffer{}
		b.SetData(testgen.BuildIPv4(flowSpec(tc.dscp, false), 64, 1))
		b.Meta.FwMark = tc.mark
		res, err := c.Classify(b)
		if err != nil {
			t.Fatal(err)
		}
		if res.Tin != tc.want {
			t.Fatalf("fwmark %d DSCP %d -> tin %d, want %d", tc.mark, tc.dscp, res.Tin, tc.want)
		}
	}

	cfg.FwMark = 2
	cfgRes, _ := classifyPacket(t, classify.NewWithHasher(cfg, classify.NewHasher(cfg.Seed)), flowSpec(46, false))
	if cfgRes.Tin != 0 {
		t.Fatalf("config fwmark 2 -> tin %d, want 0", cfgRes.Tin)
	}
}

// TestClassifyPriorityContract pins the priority override, its low-16-bit
// minor extraction and its fallback when out of range.
func TestClassifyPriorityContract(t *testing.T) {
	cfg := classifyConfig(config.FlowTriple, config.TinDiffserv4)
	c := classify.NewWithHasher(cfg, classify.NewHasher(cfg.Seed))
	cases := []struct {
		priority uint32
		want     uint8
	}{
		{1, 1},
		{2, 0},
		{3, 2},
		{4, 3},
		{5, 0}, // out of range: DSCP 0 maps to tin 0
		{0x00010002, 0},
	}
	for _, tc := range cases {
		b := &pkt.Buffer{}
		b.SetData(testgen.BuildIPv4(flowSpec(0, false), 64, 1))
		b.Meta.Priority = tc.priority
		res, err := c.Classify(b)
		if err != nil {
			t.Fatal(err)
		}
		if res.Tin != tc.want {
			t.Fatalf("priority %#x -> tin %d, want %d", tc.priority, res.Tin, tc.want)
		}
	}

	b := &pkt.Buffer{}
	b.SetData(testgen.BuildIPv4(flowSpec(0, false), 64, 1))
	b.Meta.FwMark = 3
	b.Meta.Priority = 2
	res, err := c.Classify(b)
	if err != nil {
		t.Fatal(err)
	}
	if res.Tin != 2 {
		t.Fatalf("fwmark must win over priority: tin %d, want 2", res.Tin)
	}

	cfg.Priority = 3
	cfgRes, _ := classifyPacket(t, classify.NewWithHasher(cfg, classify.NewHasher(cfg.Seed)), flowSpec(0, false))
	if cfgRes.Tin != 2 {
		t.Fatalf("config priority 3 -> tin %d, want 2", cfgRes.Tin)
	}
}

// TestClassifyWantsTCPContract pins that ACK filtering opts into TCP parsing.
func TestClassifyWantsTCPContract(t *testing.T) {
	cfg := classifyConfig(config.FlowTriple, config.TinBestEffort)
	if classify.New(cfg).WantsTCP() {
		t.Fatal("ACKNone must not request TCP metadata")
	}
	for _, mode := range []config.ACKFilterMode{config.ACKFilter, config.ACKAggressive} {
		cfg.ACKFilter = mode
		if !classify.New(cfg).WantsTCP() {
			t.Fatalf("%v did not request TCP metadata", mode)
		}
	}
}
