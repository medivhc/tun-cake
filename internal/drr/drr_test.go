package drr_test

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/config"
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

	// Design §5.4 seeds the first quantum on activation.
	if f.Deficit != 1000 || tin.NewFlows.Len() != 1 {
		t.Fatalf("activation: deficit=%d new=%d", f.Deficit, tin.NewFlows.Len())
	}

	var s drr.Selector
	got, ok := s.SelectFlow(tin, true)
	if !ok || got != f {
		t.Fatalf("SelectFlow = %v %v", got, ok)
	}
	if f.Deficit <= 0 || tin.NewFlows.Len() != 1 {
		t.Fatalf("initial quantum: deficit=%d new=%d", f.Deficit, tin.NewFlows.Len())
	}
	s.Charge(tin, f, 1000)
	if f.Deficit != 0 {
		t.Fatalf("after first quantum: deficit = %d, want 0", f.Deficit)
	}

	// Recharging a depleted sparse flow promotes it and moves it to old.
	got, ok = s.SelectFlow(tin, true)
	if !ok || got != f {
		t.Fatalf("SelectFlow after depletion = %v %v", got, ok)
	}
	if f.Deficit != 1000 || f.Set != flowset.SetBulk {
		t.Fatalf("recharge: deficit=%d set=%v", f.Deficit, f.Set)
	}
	if tin.OldFlows.Len() != 1 || tin.NewFlows.Len() != 0 {
		t.Fatalf("lists new=%d old=%d", tin.NewFlows.Len(), tin.OldFlows.Len())
	}
	s.Charge(tin, f, 200)
	if f.Deficit != 800 || tin.TinDeficit != -1200 {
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

// TestSelectFlowBoundedUnderHostOverload is the regression test for the P11
// soak finding: with many bulk flows behind one source/destination host, the
// per-host quantum divisor can shrink the effective quantum to zero. The DRR
// retry loop then rotated the whole list without ever finding a flow with a
// positive deficit, so a single Dequeue could pin a core (and delay shutdown)
// indefinitely. SelectFlow must always make forward progress in bounded work.
func TestSelectFlowBoundedUnderHostOverload(t *testing.T) {
	const flowCount = 512
	tab := flowset.New(1, []flowset.TinConfig{{
		FlowQuantum: 300,
		FlowMode:    config.FlowTriple,
	}}, nil)
	tin := tab.Tin(0)
	// Pretend every host bucket already holds the maximum number of bulk
	// flows; QuantumFor then yields 0 for a 300-byte flow quantum.
	for i := range tin.Hosts {
		tin.Hosts[i].SrcBulkCount = flowset.Queues
		tin.Hosts[i].DstBulkCount = flowset.Queues
	}
	for i := 0; i < flowCount; i++ {
		f, _ := tab.LookupOrCreate(0, classify.Result{Tin: 0, FlowHash: uint32(i + 1)})
		tin.Enqueue(f, pktBuf(64), 0)
		f.Set = flowset.SetBulk
	}
	if q := drr.QuantumFor(tin, &tin.Flows[0], config.FlowTriple, nil); q != 0 {
		t.Fatalf("test setup: quantum = %d, want 0", q)
	}

	var s drr.Selector
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 2000; i++ {
			f, ok := s.SelectFlow(tin, true)
			if !ok {
				t.Errorf("SelectFlow %d: no flow", i)
				return
			}
			s.Charge(tin, f, 1514)
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("SelectFlow made no progress under host overload")
	}
}
