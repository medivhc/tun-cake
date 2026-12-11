// Package flowset holds per-tin flow tables, the set-associative hash and the
// intrusive new/old/decaying flow lists.
//
// W-02 provides the data model and the simple FIFO/list operations. The exact
// CAKE set-associative lookup, host accounting and DRR activation rules are
// filled in W-11/W-13; LookupOrCreate currently uses a direct-map shortcut.
package flowset

import (
	"container/list"

	"github.com/medivhc/tun-cake/internal/aqm"
	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/clock"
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
	Cvars      aqm.Vars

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

// LookupOrCreate returns the flow for a classifier result. W-02 uses a direct
// index (hash % Queues); W-11 replaces it with the exact 1024x8 set lookup.
func (t *Table) LookupOrCreate(tinIdx uint8, r classify.Result) (f *Flow, created bool) {
	tin := t.Tin(tinIdx)
	if tin == nil {
		return nil, false
	}
	idx := int(r.FlowHash % Queues)

	// Direct hit. A tag is allocated as soon as a flow is created, even before
	// its first enqueue activates it.
	if r.FlowHash != 0 && tin.Tags[idx] == r.FlowHash {
		return &tin.Flows[idx], false
	}
	// Reuse a free way in this set if possible.
	inner := idx % SetWays
	outer := idx - inner
	for k := 0; k < SetWays; k++ {
		j := outer + (inner+k)%SetWays
		if r.FlowHash != 0 && tin.Tags[j] == r.FlowHash {
			return &tin.Flows[j], false
		}
		if tin.Tags[j] == 0 {
			idx = j
			break
		}
	}

	f = &tin.Flows[idx]
	f.Index = idx
	f.Hash = r.FlowHash
	f.SrcHost = uint16(r.SrcHostTag)
	f.DstHost = uint16(r.DstHostTag)
	tin.Tags[idx] = r.FlowHash
	return f, true
}

// Enqueue appends b to the flow and activates the flow/list if needed.
func (tin *Tin) Enqueue(f *Flow, b *pkt.Buffer, now clock.Timestamp) {
	if tin == nil || f == nil || b == nil {
		return
	}
	tin.ActivateOnEnqueue(f)
	b.EnqueueTS = now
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
	tin.Tags[f.Index] = 0
	tin.Backlogs[f.Index] = 0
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
