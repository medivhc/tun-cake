package flowset_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/flowset"
)

// TestW14DualSrcSparsePromotion checks the kernel's sparse -> bulk promotion
// and the per-source-host bulk counters that drive the DRR++ host quantum.
func TestW14DualSrcSparsePromotion(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{
		FlowQuantum: 1514,
		FlowMode:    config.FlowDualSrc,
	}}, nil)
	tin := tab.Tin(0)
	res := classify.Result{Tin: 0, SrcHostTag: 7, FlowMode: config.FlowDualSrc}

	res.FlowHash = 1
	f1, _ := tab.LookupOrCreate(0, res)
	res.FlowHash = 2
	f2, _ := tab.LookupOrCreate(0, res)
	if f1.SrcHost != f2.SrcHost {
		t.Fatalf("flows from one source host got hosts %d/%d", f1.SrcHost, f2.SrcHost)
	}

	tin.Enqueue(f1, buffer(100), 0)
	tin.Enqueue(f2, buffer(100), 0)
	if f1.Set != flowset.SetSparse || f2.Set != flowset.SetSparse ||
		tin.SparseCount != 2 || tin.BulkCount != 0 {
		t.Fatalf("initial sets: f1=%v f2=%v sparse=%d bulk=%d",
			f1.Set, f2.Set, tin.SparseCount, tin.BulkCount)
	}

	// Two backlogged flows running out of deficit become bulk and each bumps
	// the shared source host's bulk count.
	tin.OnFlowDeficitExhausted(f1)
	if f1.Set != flowset.SetBulk || tin.SparseCount != 1 || tin.BulkCount != 1 {
		t.Fatalf("after f1: set=%v sparse=%d bulk=%d", f1.Set, tin.SparseCount, tin.BulkCount)
	}
	if got := tin.Hosts[f1.SrcHost].SrcBulkCount; got != 1 {
		t.Fatalf("src host bulk count = %d, want 1", got)
	}
	tin.OnFlowDeficitExhausted(f2)
	if f2.Set != flowset.SetBulk || tin.SparseCount != 0 || tin.BulkCount != 2 {
		t.Fatalf("after f2: set=%v sparse=%d bulk=%d", f2.Set, tin.SparseCount, tin.BulkCount)
	}
	if got := tin.Hosts[f1.SrcHost].SrcBulkCount; got != 2 {
		t.Fatalf("src host bulk count = %d, want 2", got)
	}
	if got := tin.HostLoad(f1); got != 2 {
		t.Fatalf("host load = %d, want 2", got)
	}

	// Emptying one flow releases its host share and bulk accounting.
	if b := tin.DequeueHead(f2); b == nil {
		t.Fatal("f2 should have a packet")
	}
	tin.OnFlowEmpty(f2, true)
	if f2.Set != flowset.SetNone || tin.BulkCount != 1 {
		t.Fatalf("after empty: set=%v bulk=%d", f2.Set, tin.BulkCount)
	}
	if got := tin.Hosts[f1.SrcHost].SrcBulkCount; got != 1 {
		t.Fatalf("src host bulk count after empty = %d, want 1", got)
	}
	if got := tin.HostLoad(f1); got != 1 {
		t.Fatalf("host load after empty = %d, want 1", got)
	}
}

// TestW14EmptySparseGoesToSparseWait mirrors cake_dequeue: an empty sparse flow
// keeps sparse accounting but rotates with bulk flows until re-activated.
func TestW14EmptySparseGoesToSparseWait(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{FlowQuantum: 1514}}, nil)
	tin := tab.Tin(0)
	f, _ := tab.LookupOrCreate(0, classify.Result{Tin: 0, FlowHash: 3})
	tin.Enqueue(f, buffer(10), 0)
	tin.DequeueHead(f)
	tin.OnFlowDeficitExhausted(f)
	if f.Set != flowset.SetSparseWait || tin.SparseCount != 1 || tin.BulkCount != 0 {
		t.Fatalf("set=%v sparse=%d bulk=%d", f.Set, tin.SparseCount, tin.BulkCount)
	}

	// Re-activation promotes it to bulk and charges the host table.
	tin.FlowMode = config.FlowDualSrc
	tin.Enqueue(f, buffer(10), 0)
	if f.Set != flowset.SetBulk || tin.SparseCount != 0 || tin.BulkCount != 1 {
		t.Fatalf("reactivated: set=%v sparse=%d bulk=%d", f.Set, tin.SparseCount, tin.BulkCount)
	}
}
