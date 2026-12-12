package drr

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/flowset"
)

func TestPickListOrder(t *testing.T) {
	tin := &flowset.Tin{}
	if pickList(tin, true) != nil {
		t.Fatal("empty tin returned a list")
	}
	tin.NewFlows.PushBack(&flowset.Flow{})
	tin.OldFlows.PushBack(&flowset.Flow{})
	tin.DecayingFlows.PushBack(&flowset.Flow{})

	if got := pickList(tin, true); got != &tin.DecayingFlows {
		t.Fatalf("first pick = %p, want decaying", got)
	}
	if got := pickList(tin, false); got != &tin.NewFlows {
		t.Fatalf("subsequent pick = %p, want new", got)
	}

	tin.DecayingFlows.Init()
	if got := pickList(tin, true); got != &tin.NewFlows {
		t.Fatalf("without decaying = %p, want new", got)
	}
	tin.NewFlows.Init()
	if got := pickList(tin, true); got != &tin.OldFlows {
		t.Fatalf("only old = %p, want old", got)
	}
}

func TestMoveToOldHandlesStaleChain(t *testing.T) {
	tin := &flowset.Tin{}
	f := &flowset.Flow{}
	f.Chain = tin.NewFlows.PushBack(f)
	moveToOld(tin, f)
	if tin.NewFlows.Len() != 0 || tin.OldFlows.Len() != 1 {
		t.Fatalf("new=%d old=%d", tin.NewFlows.Len(), tin.OldFlows.Len())
	}

	// A flow whose Chain points at nothing must still enter the old list.
	stale := &flowset.Flow{}
	moveToOld(tin, stale)
	if tin.OldFlows.Len() != 2 || stale.Chain == nil {
		t.Fatalf("stale move: old=%d chain=%v", tin.OldFlows.Len(), stale.Chain)
	}
}

func TestQuantumUsesSelectorDither(t *testing.T) {
	tin := &flowset.Tin{FlowQuantum: 1000}
	f := &flowset.Flow{}
	s := &Selector{Rand16: func() uint16 { return 0xffff }}
	if got := s.quantum(tin, f); got != uint16((1000*65535+0xffff)>>16) {
		t.Fatalf("quantum = %d", got)
	}
}

func TestSelectTinShapedPicksEarliest(t *testing.T) {
	tins := []*flowset.Tin{
		{TinBacklog: 10, TimeNextPacket: clock.Timestamp(30)},
		nil,
		{TinBacklog: 0, TimeNextPacket: clock.Timestamp(1)},
		{TinBacklog: 5, TimeNextPacket: clock.Timestamp(20)},
	}
	var s Selector
	got, idx, ok := s.SelectTin(tins, true)
	if !ok || got != tins[3] || idx != 3 {
		t.Fatalf("shaped select = %v %d %v", got, idx, ok)
	}
	if s.CursorTin != 0 {
		t.Fatalf("cursor = %d", s.CursorTin)
	}

	if _, _, ok := s.SelectTin(nil, true); ok {
		t.Fatal("nil tin slice selected")
	}
	if _, _, ok := s.SelectTin([]*flowset.Tin{{TinBacklog: 0}, nil}, true); ok {
		t.Fatal("all-empty shaped selection succeeded")
	}
}

func TestSelectTinRoundRobinSkipsNilAndEmpty(t *testing.T) {
	tins := []*flowset.Tin{nil, {TinBacklog: 0}, {TinBacklog: 1}}
	var s Selector
	got, idx, ok := s.SelectTin(tins, false)
	if !ok || got != tins[2] || idx != 2 {
		t.Fatalf("round robin = %v %d %v", got, idx, ok)
	}
	if _, _, ok := s.SelectTin([]*flowset.Tin{nil, {}}, false); ok {
		t.Fatal("all-empty round robin succeeded")
	}
}

func TestSelectFlowRejectsNilAndEmpty(t *testing.T) {
	var s Selector
	if _, ok := s.SelectFlow(nil, true); ok {
		t.Fatal("nil tin selected a flow")
	}
	if _, ok := s.SelectFlow(&flowset.Tin{}, true); ok {
		t.Fatal("empty tin selected a flow")
	}
}

func TestChargeNilSafe(t *testing.T) {
	var s Selector
	s.Charge(nil, nil, 100)
	f := &flowset.Flow{Deficit: 10}
	s.Charge(nil, f, 4)
	if f.Deficit != 6 {
		t.Fatalf("deficit = %d", f.Deficit)
	}
	tin := &flowset.Tin{TinDeficit: 10}
	s.Charge(tin, nil, 4)
	if tin.TinDeficit != 6 {
		t.Fatalf("tin deficit = %d", tin.TinDeficit)
	}
}

func TestQuantumForNilTinAndLoadClamp(t *testing.T) {
	if got := QuantumFor(nil, nil, config.FlowTriple, nil); got != flowset.DefaultFlowQuantum {
		t.Fatalf("nil tin quantum = %d", got)
	}
	tin := &flowset.Tin{FlowQuantum: 0}
	if got := QuantumFor(tin, nil, config.FlowTriple, nil); got != flowset.DefaultFlowQuantum {
		t.Fatalf("zero quantum = %d", got)
	}

	// A host count above the table size is clamped to CAKE_QUEUES.
	tin = &flowset.Tin{FlowQuantum: 65535, FlowMode: config.FlowDualSrc}
	tin.Hosts[1].SrcBulkCount = flowset.Queues + 100
	f := &flowset.Flow{SrcHost: 1}
	if got := QuantumFor(tin, f, config.FlowDualSrc, nil); got != 62 {
		t.Fatalf("clamped quantum = %d, want 62", got)
	}
}
