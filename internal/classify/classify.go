// Package classify parses packets and maps them to a tin, a flow hash and the
// two host-hash tags used by CAKE's flow isolation.
//
// W-11 implements the full kernel tin selection order (design §4.2), the
// sch_cake DSCP tables (§12.4), and the five-tuple/dual-host hash inputs
// (§4.2 item 3). The set-associative flow table lives in package flowset.
package classify

import (
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/pkt"
)

// Key is the parsed packet identity. It mirrors the fields CAKE extracts before
// hashing (design §4.1).
type Key struct {
	IPVersion    uint8
	Proto        uint8
	Src, Dst     [16]byte
	SPort, DPort uint16
	DSCP         uint8
	ECN          uint8
	FwMark       uint32
	Priority     uint32
}

// FlowKey is the hash input for flow isolation. It intentionally excludes DSCP
// and ECN: both directions of a connection are distinct flows.
type FlowKey struct {
	Proto        uint8
	Src, Dst     [16]byte
	SPort, DPort uint16
}

// Result is the classifier output consumed by flowset and drr.
type Result struct {
	Tin        uint8
	FlowHash   uint32
	SrcHostTag uint32
	DstHostTag uint32
	FlowMode   config.FlowMode // controls host-table allocation in flowset
	Wash       bool            // DSCP was cleared in the packet after classification
}

// Classifier is the interface used by engine (design §4.1).
type Classifier interface {
	Classify(b *pkt.Buffer) (Result, error)
	TinCount() int
	TinOrder() []uint8
	FlowMode() config.FlowMode
	WantsTCP() bool
}

// Parser is the minimal header parser. Buffer.Parse already implements it.
type Parser interface {
	Parse(b *pkt.Buffer) error
}

// BestEffort is the concrete CAKE classifier. The name is historical: it now
// serves every tin mode; "best effort" is simply the default layout.
type BestEffort struct {
	flowMode config.FlowMode
	tinMode  config.TinMode
	wantsTCP bool
	wash     bool
	order    []uint8
	tinCount int
	fwmark   uint32
	priority uint32
	hasher   Hasher
}

var _ Classifier = (*BestEffort)(nil)

// New returns the classifier for cfg. It follows cake_select_tin()'s exact
// precedence: besteffort, fwmark, priority, then DSCP with fallback.
func New(cfg config.Config) Classifier {
	return NewWithHasher(cfg, NewHasher(cfg.Seed))
}

// NewWithHasher is New with an injected hash function. Tests use a fixed seed
// to make flow/host tags reproducible (design §4.2 item 5).
func NewWithHasher(cfg config.Config, h Hasher) Classifier {
	if h == nil {
		h = NewHasher(cfg.Seed)
	}
	order := TinOrder(cfg.TinMode)
	return &BestEffort{
		flowMode: cfg.FlowMode,
		tinMode:  cfg.TinMode,
		wantsTCP: cfg.ACKFilter != config.ACKNone,
		wash:     cfg.Wash,
		order:    order,
		tinCount: len(order),
		fwmark:   cfg.FwMark,
		priority: cfg.Priority,
		hasher:   h,
	}
}

// NewBestEffort is a convenience constructor for tests.
func NewBestEffort(flowMode config.FlowMode) *BestEffort {
	return NewWithHasher(config.Config{
		FlowMode: flowMode,
		TinMode:  config.TinBestEffort,
	}, NewHasher(0)).(*BestEffort)
}

// TinCount implements Classifier.
func (c *BestEffort) TinCount() int { return len(c.order) }

// TinOrder implements Classifier.
func (c *BestEffort) TinOrder() []uint8 {
	out := make([]uint8, len(c.order))
	copy(out, c.order)
	return out
}

// FlowMode implements Classifier.
func (c *BestEffort) FlowMode() config.FlowMode { return c.flowMode }

// WantsTCP implements Classifier.
func (c *BestEffort) WantsTCP() bool { return c.wantsTCP }

// Classify implements Classifier. It parses the packet, selects the tin using
// the original DSCP, computes the mode-dependent flow/host hashes, and only
// then applies "wash" (clear DSCP, preserve ECN).
func (c *BestEffort) Classify(b *pkt.Buffer) (Result, error) {
	if err := b.Parse(); err != nil {
		return Result{}, err
	}
	k := KeyFromBuffer(b)
	fk := FlowKey{Proto: k.Proto, Src: k.Src, Dst: k.Dst, SPort: k.SPort, DPort: k.DPort}

	flow := c.hasher.Flow(fk)
	srcHost := c.hasher.SrcHost(fk)
	dstHost := c.hasher.DstHost(fk)
	res := Result{
		Tin:        c.selectTin(k),
		FlowHash:   flowHashForMode(c.flowMode, flow, srcHost, dstHost),
		SrcHostTag: srcHost,
		DstHostTag: dstHost,
		FlowMode:   c.flowMode,
	}
	// Wash runs after the original DSCP has been captured, matching
	// cake_handle_diffserv(): classification sees the original value.
	if c.wash {
		b.ClearDSCP()
		res.Wash = true
	}
	return res, nil
}

// selectTin mirrors cake_select_tin() (design §4.2 item 2). The order is part
// of the ABI: besteffort first, then fwmark, then priority, then DSCP.
func (c *BestEffort) selectTin(k Key) uint8 {
	if c.tinMode == config.TinBestEffort {
		return 0
	}

	fwmark := k.FwMark
	if fwmark == 0 {
		fwmark = c.fwmark
	}
	if fwmark != 0 && fwmark <= uint32(c.tinCount) {
		return c.order[fwmark-1]
	}

	priority := k.Priority
	if priority == 0 {
		priority = c.priority
	}
	// skb->priority's TC_H_MIN must be in 1..tinCount; this project has no
	// qdisc handle, so the low 16 bits are the simulated minor value.
	if minor := priority & 0xffff; minor != 0 && minor <= uint32(c.tinCount) {
		return c.order[minor-1]
	}

	return clampTin(TinIndex(c.tinMode, k.DSCP), c.tinCount)
}

// flowHashForMode matches the tail of cake_hash(): the five-tuple hash is
// combined with the selected host hashes only when FLOWS is absent.
//
//	HOSTS   = SRC_IP|DST_IP          -> srcHash ^ dstHash
//	FLOWS                            -> five-tuple hash
//	DUAL_DST = FLOWS|DST_IP          -> five-tuple ^ dstHash
//	TRIPLE   = FLOWS|HOSTS           -> five-tuple (host tables still maintained)
func flowHashForMode(mode config.FlowMode, flow, srcHost, dstHost uint32) uint32 {
	switch mode {
	case config.FlowNone:
		return 0
	case config.FlowSrcIP:
		return srcHost
	case config.FlowDstIP:
		return dstHost
	case config.FlowHosts:
		return srcHost ^ dstHost
	case config.FlowFlows, config.FlowTriple:
		return flow
	case config.FlowDualSrc:
		return flow ^ srcHost
	case config.FlowDualDst:
		return flow ^ dstHost
	default:
		return flow
	}
}

// KeyFromBuffer builds a Key from the already parsed packet metadata. Addresses
// are stored in their 16-byte (IPv4-mapped for v4) form for hashing.
func KeyFromBuffer(b *pkt.Buffer) Key {
	info := b.Info
	k := Key{
		IPVersion: info.IPVersion,
		Proto:     info.Proto,
		SPort:     info.SPort,
		DPort:     info.DPort,
		DSCP:      info.DSCP,
		ECN:       info.ECN,
		FwMark:    b.Meta.FwMark,
		Priority:  b.Meta.Priority,
	}
	if info.Src.IsValid() {
		k.Src = info.Src.As16()
	}
	if info.Dst.IsValid() {
		k.Dst = info.Dst.As16()
	}
	return k
}

// defaultHasher backs the package-level compatibility helpers. Its seed is
// picked once per process.
var defaultHasher = NewHasher(0)

// FlowHash hashes a five-tuple with the process-wide hasher. New code should
// use a Hasher from NewHasher so tests can pin the seed.
func FlowHash(k FlowKey) uint32 { return defaultHasher.Flow(k) }

// HostTag hashes one address (legacy helper; directionless). CAKE's actual
// source/destination host keys come from Hasher.SrcHost/DstHost.
func HostTag(addr [16]byte) uint32 {
	return defaultHasher.DstHost(FlowKey{Dst: addr})
}
