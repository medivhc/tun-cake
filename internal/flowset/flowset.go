// Package flowset holds per-tin flow tables, the set-associative hash and the
// intrusive new/old/decaying flow lists.
//
// W-02 provides the data model and the simple FIFO/list operations. The exact
// CAKE set-associative lookup, host accounting and DRR activation rules are
// filled in W-11/W-13; LookupOrCreate currently uses a direct-map shortcut.
package flowset

import (
	"container/list"
	"net/netip"

	"github.com/medivhc/tun-cake/internal/aqm"
	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/shaper"
)

const (
	Queues  = 1024 // CAKE_QUEUES
	SetWays = 8    // CAKE_SET_WAYS
	MaxTins = 8    // CAKE_MAX_TINS

	// DefaultFlowQuantum is the unshaped fq_codel/CAKE quantum (1514 bytes).
	DefaultFlowQuantum = 1514
)

// SetState mirrors CAKE_SET_*.
type SetState uint8

const (
	SetNone SetState = iota
	SetSparse
	SetSparseWait
	SetBulk
	SetDecaying
)

// Flow is one per-flow queue and its Cobalt state.
type Flow struct {
	head, tail *pkt.Buffer
	QLen       int
	Backlog    int // packet bytes, excluding truesize
	Deficit    int32
	Set        SetState
	Hash       uint32
	SrcHost    uint16
	DstHost    uint16
	Dropped    uint64
	ECNMarked  uint64

	// Connection-tracking view. The tuple is the most recent packet's
	// identity; a flow hash can aggregate several five-tuples in host modes,
	// so this is best-effort descriptive data, not a lookup key.
	FirstSeen clock.Timestamp
	LastSeen  clock.Timestamp
	Packets   uint64
	Bytes     uint64
	IPVersion uint8
	Proto     uint8
	Src, Dst  netip.Addr
	SPort     uint16
	DPort     uint16
	HasPorts  bool

	Cvars aqm.Vars

	Index int           // index into Tin.Flows/Backlogs
	Chain *list.Element // element in new/old/decaying list, nil if inactive
}

// Host tracks the two host-hash tags and bulk-flow counts.
type Host struct {
	SrcTag, DstTag             uint32
	SrcBulkCount, DstBulkCount uint16
}

// TinConfig is the derived configuration for one tin.
type TinConfig struct {
	FlowQuantum uint16
	TinQuantum  uint16
	TinRate     shaper.Rate
	CParams     aqm.Params
}

// Tin is one Diffserv class.
type Tin struct {
	Flows    [Queues]Flow
	Tags     [Queues]uint32
	Hosts    [Queues]Host
	Backlogs [Queues]int

	// used marks a way whose tag is currently reserved for a flow. It is kept
	// separate from Flow.Set because a flow is allocated by LookupOrCreate
	// before its first enqueue activates it.
	used [Queues]bool

	NewFlows      list.List
	OldFlows      list.List
	DecayingFlows list.List

	SparseCount       int
	BulkCount         int
	DecayingCount     int
	UnresponsiveCount int

	FlowQuantum    uint16
	TinQuantum     uint16
	TinDeficit     int32
	TinBacklog     int
	TinRate        shaper.Rate
	TimeNextPacket clock.Timestamp

	// Counters mirrored into stats.TinSnapshot.
	SentPackets    uint64
	SentBytes      uint64
	Dropped        uint64
	ECNMarked      uint64
	ClassifyHits   uint64
	ClassifyMisses uint64

	CParams aqm.Params
}

var _ shaper.Tin = (*Tin)(nil)

// Rate implements shaper.Tin.
func (t *Tin) Rate() shaper.Rate { return t.TinRate }

// TimeNext implements shaper.Tin.
func (t *Tin) TimeNext() clock.Timestamp { return t.TimeNextPacket }

// SetTimeNext implements shaper.Tin.
func (t *Tin) SetTimeNext(ts clock.Timestamp) { t.TimeNextPacket = ts }

// Table owns all tins.
type Table struct {
	Tins []*Tin
	clk  clock.Clock
}

// New allocates tinCount tins. cfgs may be shorter than tinCount.
func New(tinCount int, cfgs []TinConfig, clk clock.Clock) *Table {
	if tinCount <= 0 {
		tinCount = 1
	}
	if tinCount > MaxTins {
		tinCount = MaxTins
	}
	t := &Table{Tins: make([]*Tin, tinCount), clk: clk}
	for i := range t.Tins {
		tin := &Tin{}
		if i < len(cfgs) {
			tin.FlowQuantum = cfgs[i].FlowQuantum
			tin.TinQuantum = cfgs[i].TinQuantum
			tin.TinRate = cfgs[i].TinRate
			tin.CParams = cfgs[i].CParams
		}
		t.Tins[i] = tin
	}
	return t
}

// Tin returns a tin by index, or nil.
func (t *Table) Tin(i uint8) *Tin {
	if t == nil || int(i) >= len(t.Tins) {
		return nil
	}
	return t.Tins[i]
}

// LookupOrCreate returns the flow for a classifier result, performing the
// exact cake_hash() set-associative lookup and (for dual-src/dual-dst/triple)
// host-table allocation from design §5.3.
func (t *Table) LookupOrCreate(tinIdx uint8, r classify.Result) (f *Flow, created bool) {
	tin := t.Tin(tinIdx)
	if tin == nil {
		return nil, false
	}
	hash := r.FlowHash
	idx := int(hash % Queues)

	// Fast path: the direct way is reserved for exactly this flow.
	if tin.used[idx] && tin.Tags[idx] == hash {
		return &tin.Flows[idx], false
	}

	inner := idx % SetWays
	outer := idx - inner
	slot := -1
	matched := false

	// First look for a way already reserved for this flow. Keeping the tag
	// after a flow expires lets a returning flow land on the same queue.
	// A zero tag is only meaningful when the way was actually used: the
	// all-zero Tags array must not look like a reserved FlowNone queue.
	for i := 0; i < SetWays; i++ {
		j := outer + (inner+i)%SetWays
		if tin.Tags[j] == hash && (tin.used[j] || hash != 0) {
			slot = j
			matched = true
			break
		}
	}
	// Then look for a completely unused way.
	if slot < 0 {
		for i := 0; i < SetWays; i++ {
			j := outer + (inner+i)%SetWays
			if !tin.used[j] {
				slot = j
				break
			}
		}
	}
	// All ways busy: accept the collision on the original way (kernel
	// way_collisions). The new flow reuses that queue slot.
	if slot < 0 {
		slot = idx
	}

	f = &tin.Flows[slot]
	if !matched && f.QLen == 0 {
		// A fresh flow (or a way collision on an idle slot) must not inherit
		// the previous occupant's connection statistics or Cobalt state.
		f.FirstSeen = 0
		f.LastSeen = 0
		f.Packets = 0
		f.Bytes = 0
		f.Dropped = 0
		f.ECNMarked = 0
		f.IPVersion = 0
		f.Proto = 0
		f.Src = netip.Addr{}
		f.Dst = netip.Addr{}
		f.SPort = 0
		f.DPort = 0
		f.HasPorts = false
		f.Deficit = 0
		f.Cvars = aqm.Vars{}
	}
	f.Index = slot
	f.Hash = hash
	f.SrcHost = 0
	f.DstHost = 0
	tin.Tags[slot] = hash
	tin.used[slot] = true

	if allocSrcHost(r.FlowMode) {
		f.SrcHost = tin.allocHost(r.SrcHostTag, true)
	}
	if allocDstHost(r.FlowMode) {
		f.DstHost = tin.allocHost(r.DstHostTag, false)
	}
	return f, !matched
}

// allocHost returns the host-table index for tag, using the same 1024x8
// set-associative scheme as flows. W-11 fills the tags; bulk counts are
// maintained by the DRR/host accounting work in W-13.
func (tin *Tin) allocHost(tag uint32, src bool) uint16 {
	idx := int(tag % Queues)
	inner := idx % SetWays
	outer := idx - inner

	for i := 0; i < SetWays; i++ {
		j := outer + (inner+i)%SetWays
		if tin.hostTag(j, src) == tag {
			return uint16(j)
		}
	}
	for i := 0; i < SetWays; i++ {
		j := outer + (inner+i)%SetWays
		if tin.hostTag(j, src) == 0 {
			tin.setHostTag(j, src, tag)
			return uint16(j)
		}
	}
	// Set is full: reuse the starting way, mirroring the host-table fallback.
	tin.setHostTag(idx, src, tag)
	return uint16(idx)
}

func (tin *Tin) hostTag(i int, src bool) uint32 {
	if src {
		return tin.Hosts[i].SrcTag
	}
	return tin.Hosts[i].DstTag
}

func (tin *Tin) setHostTag(i int, src bool, tag uint32) {
	if src {
		tin.Hosts[i].SrcTag = tag
	} else {
		tin.Hosts[i].DstTag = tag
	}
}

// allocSrcHost reports whether the flow mode keeps source host accounting.
func allocSrcHost(mode config.FlowMode) bool {
	return mode == config.FlowDualSrc || mode == config.FlowTriple
}

// allocDstHost reports whether the flow mode keeps destination host accounting.
func allocDstHost(mode config.FlowMode) bool {
	return mode == config.FlowDualDst || mode == config.FlowTriple
}

// Enqueue appends b to the flow and activates the flow/list if needed.
func (tin *Tin) Enqueue(f *Flow, b *pkt.Buffer, now clock.Timestamp) {
	if tin == nil || f == nil || b == nil {
		return
	}
	tin.ActivateOnEnqueue(f)
	b.EnqueueTS = now
	if f.Packets == 0 {
		f.FirstSeen = now
	}
	f.LastSeen = now
	f.Packets++
	f.Bytes += uint64(b.Len)
	if b.Info.Parsed {
		f.IPVersion = b.Info.IPVersion
		f.Proto = b.Info.Proto
		f.Src = b.Info.Src
		f.Dst = b.Info.Dst
		f.SPort = b.Info.SPort
		f.DPort = b.Info.DPort
		f.HasPorts = b.Info.HasPorts
	}
	f.PushTail(b)
	tin.TinBacklog += b.Len
	tin.Backlogs[f.Index] = f.Backlog
}

// DequeueHead removes one packet from the flow and updates accounting.
func (tin *Tin) DequeueHead(f *Flow) *pkt.Buffer {
	if tin == nil || f == nil {
		return nil
	}
	b := f.PopHead()
	if b == nil {
		return nil
	}
	tin.TinBacklog -= b.Len
	if tin.TinBacklog < 0 {
		tin.TinBacklog = 0
	}
	tin.Backlogs[f.Index] = f.Backlog
	return b
}

// ActivateOnEnqueue moves a newly non-empty flow into the new list. W-11 adds
// the host bulk counters and the exact sparse/bulk transition.
func (tin *Tin) ActivateOnEnqueue(f *Flow) {
	if f.Set != SetNone {
		return
	}
	f.Set = SetSparse
	f.Chain = tin.NewFlows.PushBack(f)
	tin.SparseCount++
}

// OnFlowDeficitExhausted is the DRR hook; W-13 implements the sparse->bulk and
// old-list transitions.
func (tin *Tin) OnFlowDeficitExhausted(f *Flow) {
	// TODO(W-13): mirror cake_dequeue's deficit<=0 branch.
}

// OnFlowEmpty removes an empty flow from its rotation and releases its tag.
func (tin *Tin) OnFlowEmpty(f *Flow, cvarsIdle bool) {
	if tin == nil || f == nil || f.QLen != 0 {
		return
	}
	if f.Chain != nil {
		tin.NewFlows.Remove(f.Chain)
		tin.OldFlows.Remove(f.Chain)
		tin.DecayingFlows.Remove(f.Chain)
		f.Chain = nil
	}
	switch f.Set {
	case SetSparse, SetSparseWait:
		if tin.SparseCount > 0 {
			tin.SparseCount--
		}
	case SetBulk:
		if tin.BulkCount > 0 {
			tin.BulkCount--
		}
	case SetDecaying:
		if tin.DecayingCount > 0 {
			tin.DecayingCount--
		}
	}
	f.Set = SetNone
	tin.used[f.Index] = false
	tin.Backlogs[f.Index] = 0
	// Tags[f.Index] is intentionally retained: CAKE reserves the way for a
	// returning flow, and the next LookupOrCreate fast-hits it.
}

// Head returns the FIFO head, or nil. It satisfies ackfilter.Queue.
func (f *Flow) Head() *pkt.Buffer { return f.head }

// Tail returns the FIFO tail, or nil. It satisfies ackfilter.Queue.
func (f *Flow) Tail() *pkt.Buffer { return f.tail }

// Len returns the queued packet count. It satisfies ackfilter.Queue.
func (f *Flow) Len() int {
	if f == nil {
		return 0
	}
	return f.QLen
}

// RemoveBetween unlinks victim. prev == nil removes the head. It satisfies
// ackfilter.Queue.
func (f *Flow) RemoveBetween(prev, victim *pkt.Buffer) {
	if f == nil || victim == nil {
		return
	}
	if prev == nil {
		if f.head == victim {
			f.head = victim.Next()
		}
	} else if prev.Next() == victim {
		prev.SetNext(victim.Next())
	} else {
		return
	}
	if f.tail == victim {
		f.tail = prev
	}
	victim.SetNext(nil)
	if f.QLen > 0 {
		f.QLen--
	}
	f.Backlog -= victim.Len
	if f.Backlog < 0 {
		f.Backlog = 0
	}
}

// PushTail appends b to the flow FIFO.
func (f *Flow) PushTail(b *pkt.Buffer) {
	if f == nil || b == nil {
		return
	}
	b.SetNext(nil)
	if f.tail == nil {
		f.head = b
	} else {
		f.tail.SetNext(b)
	}
	f.tail = b
	f.QLen++
	f.Backlog += b.Len
}

// PopHead removes and returns the flow head, or nil.
func (f *Flow) PopHead() *pkt.Buffer {
	if f == nil || f.head == nil {
		return nil
	}
	b := f.head
	f.head = b.Next()
	if f.head == nil {
		f.tail = nil
	}
	b.SetNext(nil)
	f.QLen--
	f.Backlog -= b.Len
	if f.Backlog < 0 {
		f.Backlog = 0
	}
	return b
}
