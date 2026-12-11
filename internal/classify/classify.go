// Package classify parses packets and maps them to a tin, a flow hash and the
// two host-hash tags used by CAKE's flow isolation.
//
// W-02 implements the best-effort tin and a stable FNV-based hash skeleton.
// W-11 replaces the hash with the exact host_keys/flow_keys sequence of
// cake_hash() and fills the Diffserv tables in diffserv.go.
package classify

import (
	"encoding/binary"
	"hash/fnv"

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
	Wash       bool // DSCP was cleared in the packet after classification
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

// BestEffort is the only W-02 classifier: every packet goes to tin 0, but the
// flow and host hashes are still computed so flow isolation can be tested.
type BestEffort struct {
	flowMode config.FlowMode
	wantsTCP bool
	wash     bool
	order    []uint8
}

var _ Classifier = (*BestEffort)(nil)

// New returns the classifier for cfg.TinMode. Until W-11 lands, every mode is
// served by BestEffort; the tin layout is still reported by TinCount/TinOrder.
func New(cfg config.Config) Classifier {
	return &BestEffort{
		flowMode: cfg.FlowMode,
		wantsTCP: cfg.ACKFilter != config.ACKNone,
		wash:     cfg.Wash,
		order:    TinOrder(cfg.TinMode),
	}
}

// NewBestEffort is a convenience constructor for tests.
func NewBestEffort(flowMode config.FlowMode) *BestEffort {
	return &BestEffort{flowMode: flowMode, order: []uint8{0}}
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

// Classify implements Classifier. It parses the packet, keeps the original DSCP
// for tin selection, and only then applies "wash" (clear DSCP, preserve ECN).
func (c *BestEffort) Classify(b *pkt.Buffer) (Result, error) {
	if err := b.Parse(); err != nil {
		return Result{}, err
	}
	k := KeyFromBuffer(b)
	res := Result{
		Tin:        0, // TODO(W-11): use the Diffserv table for non-best-effort modes.
		FlowHash:   FlowHash(FlowKey{Proto: k.Proto, Src: k.Src, Dst: k.Dst, SPort: k.SPort, DPort: k.DPort}),
		SrcHostTag: HostTag(k.Src),
		DstHostTag: HostTag(k.Dst),
	}
	// Wash runs after the original DSCP has been captured, matching
	// cake_handle_diffserv(): classification sees the original value.
	if c.wash {
		b.ClearDSCP()
		res.Wash = true
	}
	return res, nil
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

// FlowHash is a stable placeholder for cake_hash(). W-11 must replace it with
// the kernel's sorted-key hash while preserving direction via host_keys.
func FlowHash(k FlowKey) uint32 {
	h := fnv.New32a()
	var buf [4]byte
	buf[0] = k.Proto
	_, _ = h.Write(buf[:1])
	_, _ = h.Write(k.Src[:])
	_, _ = h.Write(k.Dst[:])
	binary.BigEndian.PutUint16(buf[:2], k.SPort)
	binary.BigEndian.PutUint16(buf[2:], k.DPort)
	_, _ = h.Write(buf[:])
	return h.Sum32()
}

// HostTag hashes one address, matching the intent of CAKE's host_keys: ports,
// protocol and IPv6 flow label are not part of a host tag.
func HostTag(addr [16]byte) uint32 {
	h := fnv.New32a()
	_, _ = h.Write(addr[:])
	return h.Sum32()
}
