package flowset_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/pkt"
)

func buf(n int) *pkt.Buffer {
	b := &pkt.Buffer{}
	b.SetData(make([]byte, n))
	return b
}

func TestFlowFIFOEdges(t *testing.T) {
	var empty flowset.Flow
	if empty.Head() != nil || empty.Tail() != nil || empty.PopHead() != nil {
		t.Fatal("empty flow returned a packet")
	}
	var nilFlow *flowset.Flow
	if nilFlow.Len() != 0 {
		t.Fatalf("nil flow Len = %d", nilFlow.Len())
	}

	var f flowset.Flow
	f.PushTail(nil) // no-op
	a, b := buf(10), buf(20)
	f.PushTail(a)
	f.PushTail(b)
	if f.Head() != a || f.Tail() != b || f.Len() != 2 || f.Backlog != 30 {
		t.Fatalf("push tail: head=%p tail=%p len=%d backlog=%d", f.Head(), f.Tail(), f.Len(), f.Backlog)
	}

	f.RemoveBetween(nil, a) // removes the head
	if f.Head() != b || f.Len() != 1 || f.Backlog != 20 {
		t.Fatalf("remove head: head=%p len=%d backlog=%d", f.Head(), f.Len(), f.Backlog)
	}
	f.RemoveBetween(nil, b) // removes the new head and clears the tail
	if f.Head() != nil || f.Tail() != nil || f.Len() != 0 || f.Backlog != 0 {
		t.Fatalf("remove tail: head=%p tail=%p len=%d backlog=%d", f.Head(), f.Tail(), f.Len(), f.Backlog)
	}
}

func TestRemoveBetweenIgnoresStaleLinks(t *testing.T) {
	var f flowset.Flow
	a, b, stranger := buf(10), buf(20), buf(30)
	f.PushTail(a)
	f.PushTail(b)

	f.RemoveBetween(a, a) // prev.Next() != victim
	if f.Head() != a || f.Len() != 2 {
		t.Fatalf("non-adjacent removal changed the queue: head=%p len=%d", f.Head(), f.Len())
	}
	f.RemoveBetween(nil, stranger) // victim is not the head
	if f.Head() != a || f.Len() != 2 {
		t.Fatalf("stranger removal changed the queue: head=%p len=%d", f.Head(), f.Len())
	}
	f.RemoveBetween(nil, nil) // no-op
	f.RemoveBetween(a, b)
	if f.Head() != a || f.Tail() != a || f.Len() != 1 || f.Backlog != 10 {
		t.Fatalf("remove middle: head=%p tail=%p len=%d backlog=%d", f.Head(), f.Tail(), f.Len(), f.Backlog)
	}
}

func TestTinNilAndEmptyGuards(t *testing.T) {
	var tin *flowset.Tin
	var f flowset.Flow
	b := buf(10)
	tin.Enqueue(&f, b, 0)
	tin.DequeueHead(&f)
	tin.ActivateOnEnqueue(&f)
	tin.OnFlowDeficitExhausted(&f)
	tin.OnFlowEmpty(&f, true)
}

func TestDequeueHeadEmptyAndNilFlow(t *testing.T) {
	tab := flowset.New(1, nil, nil)
	tin := tab.Tin(0)
	if got := tin.DequeueHead(nil); got != nil {
		t.Fatalf("nil flow pop = %p", got)
	}
	if got := tin.DequeueHead(&flowset.Flow{}); got != nil {
		t.Fatalf("empty flow pop = %p", got)
	}
}

func TestTableBoundsAndDefaults(t *testing.T) {
	var nilTable *flowset.Table
	if nilTable.Tin(0) != nil {
		t.Fatal("nil table returned a tin")
	}
	if f, created := nilTable.LookupOrCreate(0, classify.Result{}); f != nil || created {
		t.Fatal("nil table created a flow")
	}

	one := flowset.New(0, nil, nil)
	if len(one.Tins) != 1 {
		t.Fatalf("tin count = %d, want 1", len(one.Tins))
	}
	if one.Tin(1) != nil {
		t.Fatal("out-of-range tin not nil")
	}
	if f, _ := one.LookupOrCreate(5, classify.Result{}); f != nil {
		t.Fatal("out-of-range tin produced a flow")
	}

	clamped := flowset.New(flowset.MaxTins+3, nil, nil)
	if len(clamped.Tins) != flowset.MaxTins {
		t.Fatalf("tin count = %d, want %d", len(clamped.Tins), flowset.MaxTins)
	}

	// Fewer configs than tins leaves the missing ones at their zero value.
	partial := flowset.New(3, []flowset.TinConfig{{FlowQuantum: 900}}, nil)
	if partial.Tins[0].FlowQuantum != 900 || partial.Tins[1].FlowQuantum != 0 {
		t.Fatalf("partial config = %+v", partial.Tins)
	}
}

func TestOnFlowEmptyRequiresEmptyQueue(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{FlowMode: 0}}, nil)
	tin := tab.Tin(0)
	f, _ := tab.LookupOrCreate(0, classify.Result{FlowHash: 1})
	tin.Enqueue(f, buf(10), 0)
	tin.OnFlowEmpty(f, true)
	if f.Set != flowset.SetSparse || tin.SparseCount != 1 {
		t.Fatalf("non-empty flow was retired: set=%v sparse=%d", f.Set, tin.SparseCount)
	}
}

func TestOnFlowDeficitExhaustedIgnoresNonSparse(t *testing.T) {
	tin := &flowset.Tin{}
	f := &flowset.Flow{Set: flowset.SetBulk}
	tin.OnFlowDeficitExhausted(f)
	if f.Set != flowset.SetBulk {
		t.Fatalf("bulk flow changed to %v", f.Set)
	}
}
