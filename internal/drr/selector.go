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
		if f.Set == flowset.SetSparse {
			if f.Head() != nil {
				// TODO(W-13): update per-host bulk counters here.
				if t.SparseCount > 0 {
					t.SparseCount--
				}
				t.BulkCount++
				f.Set = flowset.SetBulk
			} else {
				f.Set = flowset.SetSparseWait
			}
		}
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

func (s *Selector) quantum(t *flowset.Tin, f *flowset.Flow) uint16 {
	q := t.FlowQuantum
	if q == 0 {
		q = flowset.DefaultFlowQuantum
	}
	return q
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

// QuantumFor mirrors cake_get_flow_quantum. The host-load divisor is W-13; W-02
// returns the base quantum, optionally dithered by rand16.
func QuantumFor(t *flowset.Tin, f *flowset.Flow, mode config.FlowMode, rand16 func() uint16) uint16 {
	q := uint32(t.FlowQuantum)
	if q == 0 {
		q = flowset.DefaultFlowQuantum
	}
	if rand16 == nil {
		return uint16(q)
	}
	return uint16((q*65535 + uint32(rand16())) >> 16)
}
