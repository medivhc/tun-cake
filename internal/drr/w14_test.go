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

// TestW14HostBulkQuantum checks that sparse flows from the same source host
// become bulk after their initial quantum and that the host-load divisor then
// applies.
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

	// New flows start with one quantum (design §5.4) and stay sparse until it
	// is exhausted.
	if f1.Deficit != 100 || f2.Deficit != 100 {
		t.Fatalf("initial deficits = %d/%d, want 100/100", f1.Deficit, f2.Deficit)
	}
	if f1.Set != flowset.SetSparse || f2.Set != flowset.SetSparse {
		t.Fatalf("initial sets: f1=%v f2=%v", f1.Set, f2.Set)
	}

	// Exhausting the initial quantum promotes both same-host flows to bulk.
	tin.OnFlowDeficitExhausted(f1)
	tin.OnFlowDeficitExhausted(f2)
	if f1.Set != flowset.SetBulk || f2.Set != flowset.SetBulk {
		t.Fatalf("flows not promoted: f1=%v f2=%v", f1.Set, f2.Set)
	}
	if got := tin.Hosts[f1.SrcHost].SrcBulkCount; got != 2 {
		t.Fatalf("src host bulk count = %d, want 2", got)
	}

	// Two bulk flows share one source host, so each gets ~half a quantum.
	if got := drr.QuantumFor(tin, f1, config.FlowDualSrc, nil); got != 49 {
		t.Fatalf("undithered quantum = %d, want 49 (100*65535/2>>16)", got)
	}
	if got := tin.HostLoad(f1); got != 2 {
		t.Fatalf("host load = %d, want 2", got)
	}
}
