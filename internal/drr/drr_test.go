package drr_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/drr"
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/pkt"
)

func TestSelectFlowAddsQuantumAndMovesToOld(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{FlowQuantum: 1000}}, nil)
	tin := tab.Tin(0)
	f, _ := tab.LookupOrCreate(0, classify.Result{Tin: 0, FlowHash: 1})
	b := &pkt.Buffer{}
	b.SetData(make([]byte, 64))
	tin.Enqueue(f, b, 0)

	var s drr.Selector
	got, ok := s.SelectFlow(tin, true)
	if !ok || got != f {
		t.Fatalf("SelectFlow = %v %v", got, ok)
	}
	if f.Deficit <= 0 {
		t.Fatalf("deficit = %d, want > 0", f.Deficit)
	}
	if tin.OldFlows.Len() != 1 || tin.NewFlows.Len() != 0 {
		t.Fatalf("lists new=%d old=%d", tin.NewFlows.Len(), tin.OldFlows.Len())
	}
	s.Charge(tin, f, 200)
	if f.Deficit != 800 || tin.TinDeficit != -200 {
		t.Fatalf("charge: flow=%d tin=%d", f.Deficit, tin.TinDeficit)
	}
}

func TestSelectTinRoundRobin(t *testing.T) {
	tins := []*flowset.Tin{{TinBacklog: 10}, {TinBacklog: 0}, {TinBacklog: 5}}
	var s drr.Selector
	first, idx, ok := s.SelectTin(tins, false)
	if !ok || first != tins[0] || idx != 0 {
		t.Fatal("first tin")
	}
	second, idx, ok := s.SelectTin(tins, false)
	if !ok || second != tins[2] || idx != 2 {
		t.Fatalf("second tin = %d", idx)
	}
}

func TestQuantumForPlaceholder(t *testing.T) {
	tin := &flowset.Tin{FlowQuantum: 1514}
	if q := drr.QuantumFor(tin, nil, 0, nil); q != 1514 {
		t.Fatalf("quantum = %d", q)
	}
	if q := drr.QuantumFor(tin, nil, 0, func() uint16 { return 0 }); q < 1513 || q > 1514 {
		t.Fatalf("dithered quantum = %d", q)
	}
}
