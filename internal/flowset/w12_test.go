package flowset_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/flowset"
)

// TestW12NewFlowStartsWithQuantum pins design §5.4: a newly activated flow
// receives one host-scaled quantum immediately. Without the seed the selector
// would spend the first dequeue promoting it to bulk, so the new/sparse list
// would never actually deliver a burst.
func TestW12NewFlowStartsWithQuantum(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{
		FlowQuantum: 1514,
		FlowMode:    config.FlowDualSrc,
	}}, nil)
	tin := tab.Tin(0)
	res := classify.Result{Tin: 0, SrcHostTag: 7, FlowMode: config.FlowDualSrc}

	res.FlowHash = 1
	f1, _ := tab.LookupOrCreate(0, res)
	tin.Enqueue(f1, buffer(64), 0)
	if f1.Set != flowset.SetSparse {
		t.Fatalf("new flow set = %v, want sparse", f1.Set)
	}
	if f1.Deficit != 1514 {
		t.Fatalf("new flow deficit = %d, want 1514", f1.Deficit)
	}

	// Once two flows from the same host are bulk, a newly activated flow
	// shares the host's fair quantum (host_load = 2).
	tin.OnFlowDeficitExhausted(f1)
	if got := tin.Hosts[f1.SrcHost].SrcBulkCount; got != 1 {
		t.Fatalf("src host bulk count = %d, want 1", got)
	}
	res.FlowHash = 3
	f3, _ := tab.LookupOrCreate(0, res)
	tin.Enqueue(f3, buffer(64), 0)
	tin.OnFlowDeficitExhausted(f3)
	if got := tin.Hosts[f1.SrcHost].SrcBulkCount; got != 2 {
		t.Fatalf("src host bulk count = %d, want 2", got)
	}
	res.FlowHash = 2
	f2, _ := tab.LookupOrCreate(0, res)
	tin.Enqueue(f2, buffer(64), 0)
	want := int32((uint32(1514) * (65535 / 2)) >> 16)
	if f2.Deficit != want {
		t.Fatalf("host-shared deficit = %d, want %d (hosts %d/%d, load %d)", f2.Deficit, want,
			f1.SrcHost, f2.SrcHost, tin.HostLoadFor(f2, config.FlowDualSrc))
	}
}
