// Package drr implements CAKE's DRR++ flow/tin selection and deficit
// accounting (design §7). W-02 provides a working round-robin skeleton; W-13
// fills the exact sparse/bulk/decaying transitions and host-load quantum.
package drr

import (
	"container/list"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/flowset"
)

// Selector owns the tin/flow cursors. It is single-goroutine state.
type Selector struct {
	CursorTin  int
	CursorFlow int

	// Rand16 dithers the per-flow quantum like get_random_u16() in
	// cake_get_flow_quantum. nil keeps the quantum undithered (tests).
	Rand16 func() uint16
}

// SelectTin chooses the next tin. In shaped mode it picks the non-empty tin
// with the earliest TimeNextPacket; otherwise it round-robins. It returns the
// tin, its index and whether one was found.
func (s *Selector) SelectTin(tins []*flowset.Tin, shaped bool) (*flowset.Tin, int, bool) {
	if len(tins) == 0 {
		return nil, 0, false
	}
	if shaped {
		best, bestIdx := -1, 0
		for i, t := range tins {
			if t == nil || t.TinBacklog == 0 {
				continue
			}
			if best < 0 || t.TimeNextPacket < tins[best].TimeNextPacket {
				best, bestIdx = i, i
			}
		}
		if best < 0 {
			return nil, 0, false
		}
		s.CursorTin = (bestIdx + 1) % len(tins)
		return tins[bestIdx], bestIdx, true
	}
	for k := 0; k < len(tins); k++ {
		i := (s.CursorTin + k) % len(tins)
		if t := tins[i]; t != nil && t.TinBacklog != 0 {
			s.CursorTin = (i + 1) % len(tins)
			return t, i, true
		}
	}
	return nil, 0, false
}

// SelectFlow selects a flow with positive deficit, maintaining the
// new/old/decaying lists. It returns false when no flow can be served.
func (s *Selector) SelectFlow(t *flowset.Tin, first bool) (*flowset.Flow, bool) {
	if t == nil {
		return nil, false
	}
	for {
		l := pickList(t, first)
		if l == nil || l.Len() == 0 {
			return nil, false
		}
		e := l.Front()
		f, ok := e.Value.(*flowset.Flow)
		if !ok || f == nil {
			l.Remove(e)
			continue
		}
		first = false

		if f.Deficit > 0 {
			s.CursorFlow = f.Index
			return f, true
		}

		// Deficit exhausted: mirror cake_dequeue's sparse/bulk transition.
		t.OnFlowDeficitExhausted(f)
		f.Deficit += int32(s.quantum(t, f))
		moveToOld(t, f)
	}
}

func pickList(t *flowset.Tin, first bool) *list.List {
	if first {
		switch {
		case t.DecayingFlows.Len() > 0:
			return &t.DecayingFlows
		case t.NewFlows.Len() > 0:
			return &t.NewFlows
		case t.OldFlows.Len() > 0:
			return &t.OldFlows
		}
		return nil
	}
	switch {
	case t.NewFlows.Len() > 0:
		return &t.NewFlows
	case t.OldFlows.Len() > 0:
		return &t.OldFlows
	case t.DecayingFlows.Len() > 0:
		return &t.DecayingFlows
	}
	return nil
}

func moveToOld(t *flowset.Tin, f *flowset.Flow) {
	if f.Chain != nil {
		t.NewFlows.Remove(f.Chain)
		t.OldFlows.Remove(f.Chain)
		t.DecayingFlows.Remove(f.Chain)
	}
	f.Chain = t.OldFlows.PushBack(f)
}

// quantum returns the dithered flow quantum for the current host load.
func (s *Selector) quantum(t *flowset.Tin, f *flowset.Flow) uint16 {
	return QuantumFor(t, f, t.FlowMode, s.Rand16)
}

// Charge subtracts the billable packet length from the flow and tin deficits.
func (s *Selector) Charge(t *flowset.Tin, f *flowset.Flow, adjustedLen int) {
	if f != nil {
		f.Deficit -= int32(adjustedLen)
	}
	if t != nil {
		t.TinDeficit -= int32(adjustedLen)
	}
}

// quantumDiv mirrors cake_init's quantum_div table (65535/i), including the
// kernel's special ~0 entry for index 0.
var quantumDiv [flowset.Queues + 1]uint32

func init() {
	quantumDiv[0] = 0xffff
	for i := 1; i <= flowset.Queues; i++ {
		quantumDiv[i] = 65535 / uint32(i)
	}
}

// QuantumFor mirrors cake_get_flow_quantum. In dual-src/dual-dst/triple modes
// the quantum is divided by the busiest host's bulk-flow count, so several
// flows from one host share a single fair share. rand16 applies the kernel's
// dithering to avoid roundoff accumulation; nil keeps the result exact.
func QuantumFor(t *flowset.Tin, f *flowset.Flow, mode config.FlowMode, rand16 func() uint16) uint16 {
	if t == nil {
		return flowset.DefaultFlowQuantum
	}
	q := uint32(t.FlowQuantum)
	if q == 0 {
		q = flowset.DefaultFlowQuantum
	}
	load := 1
	if f != nil {
		if (mode == config.FlowDualSrc || mode == config.FlowTriple) &&
			int(f.SrcHost) < len(t.Hosts) {
			if n := int(t.Hosts[f.SrcHost].SrcBulkCount); n > load {
				load = n
			}
		}
		if (mode == config.FlowDualDst || mode == config.FlowTriple) &&
			int(f.DstHost) < len(t.Hosts) {
			if n := int(t.Hosts[f.DstHost].DstBulkCount); n > load {
				load = n
			}
		}
	}
	if load > flowset.Queues {
		load = flowset.Queues
	}
	div := quantumDiv[load]
	if load <= 1 && rand16 == nil {
		return uint16(q)
	}
	var dither uint32
	if rand16 != nil {
		dither = uint32(rand16())
	}
	return uint16((q*div + dither) >> 16)
}
