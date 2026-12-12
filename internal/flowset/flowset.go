// Package flowset holds per-tin flow tables, the set-associative hash and the
// intrusive new/old/decaying flow lists.
//
// W-02 provides the data model and the simple FIFO/list operations. The exact
// CAKE set-associative lookup, host accounting and DRR activation rules are
// filled in W-11/W-13; LookupOrCreate currently uses a direct-map shortcut.
package flowset

import (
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
	head, tail   *pkt.Buffer
	QLen         int
	Backlog      int // packet bytes, excluding truesize
	Deficit      int32
	Set          SetState
	Hash         uint32
	SrcHost      uint16
	DstHost      uint16
	Dropped      uint64
	ECNMarked    uint64
	AckDropped   uint64
	AckDropBytes uint64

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

	// ConnClosed marks that the engine counted this row's current connection
	// generation as closed (idle timeout or row reuse). Returning traffic
	// starts a new generation without allocating a second table row.
	ConnClosed bool

	Cvars aqm.Vars

	Index int // index into Tin.Flows/Backlogs

	// Intrusive new/old/decaying list links. The links live in Flow so queue
	// rotation does not allocate a container/list node per move (W-15).
	next, prev *Flow
	list       *FlowList
}

// FlowList is an intrusive doubly linked list of flows. A flow can belong to at
// most one list at a time; Remove is a no-op when the flow is in another list.
type FlowList struct {
	head, tail *Flow
	n          int
}

// Len returns the number of flows in the list.
func (l *FlowList) Len() int { return l.n }

// Front returns the head flow, or nil.
func (l *FlowList) Front() *Flow { return l.head }

// PushBack appends f. It must not already be linked.
func (l *FlowList) PushBack(f *Flow) {
	if l == nil || f == nil || f.list != nil {
		return
	}
	f.prev = l.tail
	f.next = nil
	if l.tail != nil {
		l.tail.next = f
	} else {
		l.head = f
	}
	l.tail = f
	f.list = l
	l.n++
}

// Remove unlinks f if it belongs to this list.
func (l *FlowList) Remove(f *Flow) {
	if l == nil || f == nil || f.list != l {
		return
	}
	if f.prev != nil {
		f.prev.next = f.next
	} else {
		l.head = f.next
	}
	if f.next != nil {
		f.next.prev = f.prev
	} else {
		l.tail = f.prev
	}
	f.next, f.prev, f.list = nil, nil, nil
	l.n--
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
	FlowMode    config.FlowMode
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

	NewFlows      FlowList
	OldFlows      FlowList
	DecayingFlows FlowList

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
	AckDrops       uint64
	AckDropBytes   uint64
	ClassifyHits   uint64
	ClassifyMisses uint64

	CParams  aqm.Params
	FlowMode config.FlowMode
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
			tin.FlowMode = cfgs[i].FlowMode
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

// LookupOutcome describes what LookupOrCreate did to the selected row. It lets
// the engine count connection lifecycle events without a second hot-path map.
type LookupOutcome struct {
	Created   bool // this call started a new flow-table row or identity
	Displaced bool // the selected row previously held a connection
	Active    bool // the displaced row still had queued packets
	Closed    bool // the displaced row's generation was already counted closed
}

// LookupOrCreate returns the flow for a classifier result, performing the
// exact cake_hash() set-associative lookup and (for dual-src/dual-dst/triple)
// host-table allocation from design §5.3.
func (t *Table) LookupOrCreate(tinIdx uint8, r classify.Result) (f *Flow, created bool) {
	f, out := t.LookupOrCreateWithOutcome(tinIdx, r)
	return f, out.Created
}

// LookupOrCreateWithOutcome is LookupOrCreate plus the lifecycle details the
// engine needs for connection-level counters and the trace observer.
func (t *Table) LookupOrCreateWithOutcome(tinIdx uint8, r classify.Result) (f *Flow, out LookupOutcome) {
	tin := t.Tin(tinIdx)
	if tin == nil {
		return nil, LookupOutcome{}
	}
	hash := r.FlowHash
	idx := int(hash % Queues)

	// Fast path: the direct way is reserved for exactly this flow.
	if tin.used[idx] && tin.Tags[idx] == hash {
		return &tin.Flows[idx], LookupOutcome{}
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
	out = LookupOutcome{Created: !matched}
	if !matched {
		out.Displaced = f.Packets > 0
		out.Active = f.QLen > 0
		out.Closed = f.ConnClosed
	}
	if !matched && f.QLen == 0 {
		// A fresh flow (or a way collision on an idle slot) must not inherit
		// the previous occupant's connection statistics or Cobalt state.
		f.FirstSeen = 0
		f.LastSeen = 0
		f.Packets = 0
		f.Bytes = 0
		f.Dropped = 0
		f.ECNMarked = 0
		f.AckDropped = 0
		f.AckDropBytes = 0
		f.IPVersion = 0
		f.Proto = 0
		f.Src = netip.Addr{}
		f.Dst = netip.Addr{}
		f.SPort = 0
		f.DPort = 0
		f.HasPorts = false
		f.ConnClosed = false
		f.Deficit = 0
		f.Cvars = aqm.Vars{}
		f.Detach()
	}
	if !matched {
		// A collision merge keeps the queued packets but starts a new
		// connection generation on the merged row.
		f.ConnClosed = false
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
	return f, out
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
	tin.RefundBacklog(f, b.Len)
	return b
}

// RefundBacklog removes n bytes from the tin backlog without touching the flow
// FIFO. DequeueHead uses it for a normal pop; the ACK filter uses it after
// flowset.Flow.RemoveBetween already unlinked the victim and decremented the
// flow backlog. Both paths apply the same non-negative clamp so the tin total
// can never drift below zero.
func (tin *Tin) RefundBacklog(f *Flow, n int) {
	if tin == nil || f == nil {
		return
	}
	tin.TinBacklog -= n
	if tin.TinBacklog < 0 {
		tin.TinBacklog = 0
	}
	tin.Backlogs[f.Index] = f.Backlog
}

// ActivateOnEnqueue moves a newly non-empty flow into the new list and applies
// CAKE's SPARSE_WAIT -> BULK promotion (design §7.3).
func (tin *Tin) ActivateOnEnqueue(f *Flow) {
	if tin == nil || f == nil {
		return
	}
	switch f.Set {
	case SetNone:
		f.Set = SetSparse
		tin.NewFlows.PushBack(f)
		tin.SparseCount++
		// Design §5.4: a newly activated flow starts with one host-scaled
		// quantum instead of zero. Without this the selector promotes it to
		// bulk on the very first dequeue, before it has received the burst
		// that makes new/sparse treatment useful.
		f.Deficit = tin.initialQuantum(f)
	case SetSparseWait:
		// The flow emptied while still in the bulk rotation; on return it is
		// accounted as bulk and contributes to the host load.
		f.Set = SetBulk
		if tin.SparseCount > 0 {
			tin.SparseCount--
		}
		tin.BulkCount++
		tin.incHostBulk(f)
	}
}

// initialQuantum returns the first quantum granted to a newly activated flow.
// It mirrors cake_get_flow_quantum's host division (design §5.4/§7.3) without
// the per-round dither, which only compensates division roundoff on repeated
// recharges. load <= 1 keeps FlowQuantum exact, matching drr.QuantumFor's
// undithered path.
func (tin *Tin) initialQuantum(f *Flow) int32 {
	q := uint32(tin.FlowQuantum)
	if q == 0 {
		q = DefaultFlowQuantum
	}
	load := tin.HostLoadFor(f, tin.flowMode())
	if load <= 1 {
		return int32(q)
	}
	if load > Queues {
		load = Queues
	}
	return int32((q * (65535 / uint32(load))) >> 16)
}

// OnFlowDeficitExhausted performs cake_dequeue's sparse -> bulk transition
// when a still-backlogged flow runs out of deficit. An empty flow becomes
// SPARSE_WAIT: it keeps the sparse accounting but rotates with bulk flows.
func (tin *Tin) OnFlowDeficitExhausted(f *Flow) {
	if tin == nil || f == nil || f.Set != SetSparse {
		return
	}
	if f.Head() != nil {
		if tin.SparseCount > 0 {
			tin.SparseCount--
		}
		tin.BulkCount++
		f.Set = SetBulk
		tin.incHostBulk(f)
		return
	}
	f.Set = SetSparseWait
}

// eachHost calls fn for the source and destination host slots that the flow
// mode actually maintains. It centralises the mode and bounds checks shared by
// the bulk counters and HostLoad.
func (tin *Tin) eachHost(f *Flow, fn func(h *Host, src bool)) {
	if tin == nil || f == nil {
		return
	}
	if allocSrcHost(tin.FlowMode) && int(f.SrcHost) < len(tin.Hosts) {
		fn(&tin.Hosts[f.SrcHost], true)
	}
	if allocDstHost(tin.FlowMode) && int(f.DstHost) < len(tin.Hosts) {
		fn(&tin.Hosts[f.DstHost], false)
	}
}

// hostBulkCount returns the host slot's bulk counter selected by direction.
func hostBulkCount(h *Host, src bool) *uint16 {
	if src {
		return &h.SrcBulkCount
	}
	return &h.DstBulkCount
}

// incHostBulk bumps the per-host bulk-flow count used by cake_get_flow_quantum.
func (tin *Tin) incHostBulk(f *Flow) {
	tin.eachHost(f, func(h *Host, src bool) {
		if c := hostBulkCount(h, src); *c < Queues {
			*c++
		}
	})
}

// decHostBulk is incHostBulk's inverse.
func (tin *Tin) decHostBulk(f *Flow) {
	tin.eachHost(f, func(h *Host, src bool) {
		if c := hostBulkCount(h, src); *c > 0 {
			*c--
		}
	})
}

// HostLoad returns cake_get_flow_quantum's host_load divisor for f.
func (tin *Tin) HostLoad(f *Flow) int { return tin.HostLoadFor(f, tin.flowMode()) }

// HostLoadFor is HostLoad for an explicit flow mode. drr.QuantumFor uses it to
// keep the host-table semantics in one place even though its public signature
// carries the mode separately.
func (tin *Tin) HostLoadFor(f *Flow, mode config.FlowMode) int {
	load := 1
	if tin == nil || f == nil {
		return load
	}
	if allocSrcHost(mode) && int(f.SrcHost) < len(tin.Hosts) {
		if n := int(tin.Hosts[f.SrcHost].SrcBulkCount); n > load {
			load = n
		}
	}
	if allocDstHost(mode) && int(f.DstHost) < len(tin.Hosts) {
		if n := int(tin.Hosts[f.DstHost].DstBulkCount); n > load {
			load = n
		}
	}
	return load
}

// flowMode returns the tin's flow mode, treating a nil tin as FlowNone.
func (tin *Tin) flowMode() config.FlowMode {
	if tin == nil {
		return config.FlowNone
	}
	return tin.FlowMode
}

// OnFlowEmpty removes an empty flow from its rotation and releases its tag.
func (tin *Tin) OnFlowEmpty(f *Flow, cvarsIdle bool) {
	if tin == nil || f == nil || f.QLen != 0 {
		return
	}
	f.Detach()
	switch f.Set {
	case SetSparse, SetSparseWait:
		if tin.SparseCount > 0 {
			tin.SparseCount--
		}
	case SetBulk:
		if tin.BulkCount > 0 {
			tin.BulkCount--
		}
		tin.decHostBulk(f)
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

// Detach unlinks f from whichever rotation list it belongs to, if any.
func (f *Flow) Detach() {
	if f != nil && f.list != nil {
		f.list.Remove(f)
	}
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
		if f.head != victim {
			return
		}
		f.head = victim.Next()
	} else if prev.Next() != victim {
		return
	} else {
		prev.SetNext(victim.Next())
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
