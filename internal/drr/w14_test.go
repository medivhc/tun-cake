package drr_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/drr"
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/pkt"
)

func pktBuf(n int) *pkt.Buffer {
	b := &pkt.Buffer{}
	b.SetData(make([]byte, n))
	return b
}

// TestW14HostBulkQuantum checks that SelectFlow promotes sparse flows from the
// same source host to bulk and that the host-load divisor then applies.
func TestW14HostBulkQuantum(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{
		FlowQuantum: 100,
		FlowMode:    config.FlowDualSrc,
	}}, nil)
	tin := tab.Tin(0)
	res := classify.Result{Tin: 0, SrcHostTag: 9, FlowMode: config.FlowDualSrc}

	res.FlowHash = 11
	f1, _ := tab.LookupOrCreate(0, res)
	res.FlowHash = 12
	f2, _ := tab.LookupOrCreate(0, res)
	tin.Enqueue(f1, pktBuf(200), 0)
	tin.Enqueue(f2, pktBuf(200), 0)

	var s drr.Selector
	got, ok := s.SelectFlow(tin, true)
	if !ok || got != f1 {
		t.Fatalf("first SelectFlow = %v %v", got, ok)
	}
	// The kernel retries after promoting a flow, so both same-host flows are
	// promoted before one is returned.
	if f1.Set != flowset.SetBulk || f2.Set != flowset.SetBulk {
		t.Fatalf("flows not promoted: f1=%v f2=%v", f1.Set, f2.Set)
	}
	if got := tin.Hosts[f1.SrcHost].SrcBulkCount; got != 2 {
		t.Fatalf("src host bulk count = %d, want 2", got)
	}
	s.Charge(tin, f1, 200)

	got, ok = s.SelectFlow(tin, true)
	if !ok || got != f2 {
		t.Fatalf("second SelectFlow = %v %v", got, ok)
	}
	if f2.Set != flowset.SetBulk || tin.Hosts[f1.SrcHost].SrcBulkCount != 2 {
		t.Fatalf("f2 not promoted: set=%v bulk=%d", f2.Set, tin.Hosts[f1.SrcHost].SrcBulkCount)
	}

	// Two bulk flows share one source host, so each gets ~half a quantum.
	if got := drr.QuantumFor(tin, f1, config.FlowDualSrc, nil); got != 49 {
		t.Fatalf("dithered quantum = %d, want 49 (100*65535/2>>16)", got)
	}
	if got := tin.HostLoad(f1); got != 2 {
		t.Fatalf("host load = %d, want 2", got)
	}
}
