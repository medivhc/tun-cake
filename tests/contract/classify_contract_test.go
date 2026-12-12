package contract_test

import (
	"encoding/binary"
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

// ipv4ProtoFrame is testgen.BuildIPv4 with an arbitrary protocol byte.
// BuildIPv4 only emits TCP/UDP, so contract tests use this to pin the
// portless/ICMP/unknown-protocol paths.
func ipv4ProtoFrame(spec testgen.FlowSpec, proto uint8, size int) []byte {
	p := testgen.BuildIPv4(spec, size, 1)
	p[9] = proto
	return p
}

// ipv6Frame builds a minimal IPv6 frame with the given traffic class and L4
// length. Ports are filled for TCP/UDP when four bytes are available; TCP gets
// a valid 20-byte data offset.
func ipv6Frame(spec testgen.FlowSpec, dscp, ecn uint8, l4Len int) []byte {
	if l4Len < 0 {
		l4Len = 0
	}
	p := make([]byte, 40+l4Len)
	tc := dscp<<2 | ecn
	p[0] = 0x60 | tc>>4
	p[1] = tc << 4
	binary.BigEndian.PutUint16(p[4:6], uint16(l4Len))
	p[6] = spec.Proto
	p[7] = 64
	src, dst := spec.Src.As16(), spec.Dst.As16()
	copy(p[8:24], src[:])
	copy(p[24:40], dst[:])
	if (spec.Proto == 6 || spec.Proto == 17) && l4Len >= 4 {
		binary.BigEndian.PutUint16(p[40:42], spec.SPort)
		binary.BigEndian.PutUint16(p[42:44], spec.DPort)
	}
	if spec.Proto == 6 && l4Len >= 20 {
		p[40+12] = 0x50
	}
	return p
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

// TestClassifyIPv6Contract pins the IPv6 path: traffic-class DSCP/ECN, ports,
// five-tuple hashing, DSCP-independent flow identity and wash semantics.
func TestClassifyIPv6Contract(t *testing.T) {
	spec := testgen.FlowSpec{
		Src:   netip.MustParseAddr("2001:db8::1"),
		Dst:   netip.MustParseAddr("2001:db8::2"),
		SPort: 5353,
		DPort: 53,
		Proto: 17,
	}
	cfg := classifyConfig(config.FlowTriple, config.TinDiffserv4)
	c := classify.NewWithHasher(cfg, classify.NewHasher(cfg.Seed))

	classify6 := func(frame []byte) (classify.Result, *pkt.Buffer) {
		t.Helper()
		b := &pkt.Buffer{}
		b.SetData(frame)
		res, err := c.Classify(b)
		if err != nil {
			t.Fatalf("Classify: %v", err)
		}
		return res, b
	}

	res, b := classify6(ipv6Frame(spec, 46, 2, 8))
	if b.Info.IPVersion != 6 || b.Info.Proto != 17 {
		t.Fatalf("Info = %+v, want IPv6 UDP", b.Info)
	}
	if b.Info.DSCP != 46 || b.Info.ECN != 2 {
		t.Fatalf("DSCP/ECN = %d/%d, want 46/2", b.Info.DSCP, b.Info.ECN)
	}
	if !b.Info.HasPorts || b.Info.SPort != 5353 || b.Info.DPort != 53 {
		t.Fatalf("ports = %+v, want 5353->53", b.Info)
	}
	if res.Tin != 3 {
		t.Fatalf("DSCP 46 tin = %d, want 3", res.Tin)
	}
	if res.FlowHash == 0 || res.SrcHostTag == res.DstHostTag {
		t.Fatalf("suspicious IPv6 hashes: %+v", res)
	}

	again, _ := classify6(ipv6Frame(spec, 46, 2, 8))
	if again.FlowHash != res.FlowHash {
		t.Fatalf("IPv6 flow hash not reproducible: %#x vs %#x", again.FlowHash, res.FlowHash)
	}

	otherPort := spec
	otherPort.DPort = 443
	portRes, _ := classify6(ipv6Frame(otherPort, 46, 2, 8))
	if portRes.FlowHash == res.FlowHash {
		t.Fatal("IPv6 destination port is not part of the flow hash")
	}

	noDSCP, _ := classify6(ipv6Frame(spec, 0, 0, 8))
	if noDSCP.FlowHash != res.FlowHash {
		t.Fatalf("IPv6 DSCP/ECN changed FlowHash: %#x vs %#x", noDSCP.FlowHash, res.FlowHash)
	}
	if noDSCP.Tin == res.Tin {
		t.Fatalf("IPv6 DSCP 0 and 46 both mapped to tin %d", res.Tin)
	}

	washCfg := classifyConfig(config.FlowTriple, config.TinDiffserv4)
	washCfg.Wash = true
	washRes, washBuf := func() (classify.Result, *pkt.Buffer) {
		wb := &pkt.Buffer{}
		wb.SetData(ipv6Frame(spec, 46, 2, 8))
		wres, err := classify.NewWithHasher(washCfg, classify.NewHasher(washCfg.Seed)).Classify(wb)
		if err != nil {
			t.Fatal(err)
		}
		return wres, wb
	}()
	if !washRes.Wash || washBuf.Info.DSCP != 0 || washBuf.Info.ECN != 2 {
		t.Fatalf("IPv6 wash = %+v info=%+v, want DSCP 0 ECN 2", washRes, washBuf.Info)
	}
	tc := (washBuf.Data[0]&0x0f)<<4 | washBuf.Data[1]>>4
	if tc != 2 {
		t.Fatalf("IPv6 traffic class after wash = %#x, want ECN 2", tc)
	}
	if washRes.FlowHash != res.FlowHash {
		t.Fatalf("IPv6 wash changed FlowHash: %#x vs %#x", washRes.FlowHash, res.FlowHash)
	}
}

// TestClassifyIPv4HeaderBoundaryContract pins header-length, total-length,
// TCP-data-offset, fragment and portless boundaries through the classifier
// interface, so parser changes cannot silently alter classification.
func TestClassifyIPv4HeaderBoundaryContract(t *testing.T) {
	spec := flowSpec(0, false)
	base := func(size int) []byte { return testgen.BuildIPv4(spec, size, 1) }
	v6spec := testgen.FlowSpec{
		Src:   netip.MustParseAddr("2001:db8::1"),
		Dst:   netip.MustParseAddr("2001:db8::2"),
		SPort: 5353,
		DPort: 53,
		Proto: 17,
	}

	options := make([]byte, 68)
	options[0] = 0x46 // IPv4, IHL 6
	binary.BigEndian.PutUint16(options[2:4], uint16(len(options)))
	options[8] = 64
	options[9] = 6
	copy(options[12:16], []byte{10, 0, 0, 1})
	copy(options[16:20], []byte{10, 0, 0, 2})
	binary.BigEndian.PutUint16(options[24:26], 1111)
	binary.BigEndian.PutUint16(options[26:28], 80)
	options[36] = 0x50 // TCP data offset at L4Off+12

	totalZero := base(64)
	binary.BigEndian.PutUint16(totalZero[2:4], 0)

	totalShort := base(64)
	binary.BigEndian.PutUint16(totalShort[2:4], 19)

	totalOverrun := base(64)
	binary.BigEndian.PutUint16(totalOverrun[2:4], uint16(len(totalOverrun)+1))

	tcpShortOffset := base(40)
	tcpShortOffset[32] = 0x40 // data offset 4 words, below the 5-word minimum

	tcpOverOffset := base(40)
	tcpOverOffset[32] = 0x60 // data offset 6 words, beyond the 20-byte L4 area

	nonFirstFragment := base(64)
	nonFirstFragment[6], nonFirstFragment[7] = 0x00, 0x01 // offset 1, MF clear

	firstFragment := base(64)
	firstFragment[6], firstFragment[7] = 0x20, 0x00 // offset 0, MF set

	udpTruncated := ipv4ProtoFrame(spec, 17, 28)
	binary.BigEndian.PutUint16(udpTruncated[2:4], 22)
	udpTruncated = udpTruncated[:22] // L4Len 2: no complete port pair

	shortIPv6 := ipv6Frame(v6spec, 0, 0, 8)[:39]
	overrunIPv6 := ipv6Frame(v6spec, 0, 0, 8)
	binary.BigEndian.PutUint16(overrunIPv6[4:6], 100)

	cases := []struct {
		name        string
		frame       []byte
		wantErr     bool
		wantVersion uint8
		wantPorts   bool
		wantTCP     bool
		wantSPort   uint16
		wantDPort   uint16
	}{
		{"ipv4-options", options, false, 4, true, true, 1111, 80},
		{"ipv4-total-zero-uses-buffer", totalZero, false, 4, true, true, 1111, 80},
		{"ipv4-total-below-header", totalShort, true, 0, false, false, 0, 0},
		{"ipv4-total-overruns-buffer", totalOverrun, true, 0, false, false, 0, 0},
		{"tcp-data-offset-too-small", tcpShortOffset, true, 0, false, false, 0, 0},
		{"tcp-data-offset-too-large", tcpOverOffset, true, 0, false, false, 0, 0},
		{"ipv4-non-first-fragment", nonFirstFragment, false, 4, false, false, 0, 0},
		{"ipv4-first-fragment", firstFragment, false, 4, true, true, 1111, 80},
		{"ipv4-icmp-portless", ipv4ProtoFrame(spec, 1, 64), false, 4, false, false, 0, 0},
		{"ipv4-udp-truncated-ports", udpTruncated, false, 4, false, false, 0, 0},
		{"ipv6-header-truncated", shortIPv6, true, 0, false, false, 0, 0},
		{"ipv6-payload-overruns-buffer", overrunIPv6, true, 0, false, false, 0, 0},
	}
	cfg := classifyConfig(config.FlowTriple, config.TinBestEffort)
	c := classify.NewWithHasher(cfg, classify.NewHasher(cfg.Seed))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := &pkt.Buffer{}
			b.SetData(tc.frame)
			_, err := c.Classify(b)
			if tc.wantErr {
				if !errors.Is(err, pkt.ErrMalformed) {
					t.Fatalf("Classify error = %v, want pkt.ErrMalformed", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Classify: %v", err)
			}
			if b.Info.IPVersion != tc.wantVersion {
				t.Fatalf("IPVersion = %d, want %d", b.Info.IPVersion, tc.wantVersion)
			}
			if b.Info.HasPorts != tc.wantPorts {
				t.Fatalf("HasPorts = %t, want %t", b.Info.HasPorts, tc.wantPorts)
			}
			if b.Info.HasTCP != tc.wantTCP {
				t.Fatalf("HasTCP = %t, want %t", b.Info.HasTCP, tc.wantTCP)
			}
			if b.Info.SPort != tc.wantSPort || b.Info.DPort != tc.wantDPort {
				t.Fatalf("ports = %d->%d, want %d->%d",
					b.Info.SPort, b.Info.DPort, tc.wantSPort, tc.wantDPort)
			}
		})
	}
}

// TestClassifyNilHasherContract pins that NewWithHasher(nil) behaves exactly
// like New, so callers may pass an optional hasher.
func TestClassifyNilHasherContract(t *testing.T) {
	cfg := classifyConfig(config.FlowDualSrc, config.TinDiffserv4)
	frame := testgen.BuildIPv4(flowSpec(18, false), 64, 1)
	run := func(c classify.Classifier) classify.Result {
		t.Helper()
		b := &pkt.Buffer{}
		b.SetData(frame)
		res, err := c.Classify(b)
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	got := run(classify.NewWithHasher(cfg, nil))
	want := run(classify.New(cfg))
	if got != want {
		t.Fatalf("nil hasher result = %+v, want %+v", got, want)
	}
}

// TestClassifyTinPrecedenceContract pins the full tin selection order across
// layouts: besteffort ignores overrides, fwmark beats priority, an out-of-range
// fwmark falls through to priority, and a zero priority minor falls to DSCP.
func TestClassifyTinPrecedenceContract(t *testing.T) {
	cases := []struct {
		name     string
		mode     config.TinMode
		fwmark   uint32
		priority uint32
		dscp     uint8
		want     uint8
	}{
		{"besteffort-ignores-overrides", config.TinBestEffort, 3, 2, 46, 0},
		{"priority-before-dscp", config.TinDiffserv4, 0, 2, 46, 0},
		{"out-of-range-fwmark-falls-to-priority", config.TinDiffserv4, 5, 2, 46, 0},
		{"in-range-fwmark-wins", config.TinDiffserv4, 4, 2, 46, 3},
		{"priority-minor-selects-tin", config.TinDiffserv4, 0, 0x00010002, 46, 0},
		{"priority-minor-zero-falls-to-dscp", config.TinDiffserv4, 0, 0x00050000, 46, 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := classifyConfig(config.FlowTriple, tc.mode)
			b := &pkt.Buffer{}
			b.SetData(testgen.BuildIPv4(flowSpec(tc.dscp, false), 64, 1))
			b.Meta.FwMark = tc.fwmark
			b.Meta.Priority = tc.priority
			res, err := classify.NewWithHasher(cfg, classify.NewHasher(cfg.Seed)).Classify(b)
			if err != nil {
				t.Fatal(err)
			}
			if res.Tin != tc.want {
				t.Fatalf("fwmark %d priority %#x DSCP %d -> tin %d, want %d",
					tc.fwmark, tc.priority, tc.dscp, res.Tin, tc.want)
			}
		})
	}
}
