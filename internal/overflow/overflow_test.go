package overflow_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/overflow"
	"github.com/medivhc/tun-cake/internal/pkt"
)

func TestHeapTracksBacklogChanges(t *testing.T) {
	tab := flowset.New(1, nil, nil)
	a, _ := tab.LookupOrCreate(0, classify.Result{Tin: 0, FlowHash: 11})
	b, _ := tab.LookupOrCreate(0, classify.Result{Tin: 0, FlowHash: 12})
	tin := tab.Tin(0)

	enqueue := func(f *flowset.Flow, n int) {
		buf := &pkt.Buffer{}
		buf.SetData(make([]byte, n))
		tin.Enqueue(f, buf, 0)
	}

	enqueue(a, 100)
	enqueue(b, 200)

	var h overflow.Heap
	h.Start(tab.Tins)
	if h.Len() != 2 {
		t.Fatalf("Len = %d, want 2", h.Len())
	}
	if _, flow, ok := h.Longest(); !ok || flow != b.Index {
		t.Fatalf("longest = %d, want %d", flow, b.Index)
	}

	// Growing a above b must move it to the root after Update.
	enqueue(a, 500)
	h.Update(0, a.Index)
	if _, flow, ok := h.Longest(); !ok || flow != a.Index {
		t.Fatalf("after grow longest = %d, want %d", flow, a.Index)
	}

	// Draining b removes it from the heap.
	tin.DequeueHead(b)
	h.Update(0, b.Index)
	if h.Len() != 1 {
		t.Fatalf("Len after drain = %d, want 1", h.Len())
	}
	if _, flow, _ := h.Longest(); flow != a.Index {
		t.Fatalf("remaining longest = %d, want %d", flow, a.Index)
	}

	h.Remove(0, a.Index)
	if h.Len() != 0 {
		t.Fatalf("Len after remove = %d, want 0", h.Len())
	}
	if _, _, ok := h.Longest(); ok {
		t.Fatal("empty heap returned an entry")
	}
}

func TestDropLongestFlow(t *testing.T) {
	tab := flowset.New(1, nil, nil)
	tin := tab.Tin(0)
	small, _ := tab.LookupOrCreate(0, classify.Result{Tin: 0, FlowHash: 1})
	large, _ := tab.LookupOrCreate(0, classify.Result{Tin: 0, FlowHash: 2})

	b1 := &pkt.Buffer{}
	b1.SetData(make([]byte, 100))
	tin.Enqueue(small, b1, 0)
	b2 := &pkt.Buffer{}
	b2.SetData(make([]byte, 500))
	tin.Enqueue(large, b2, 0)

	var h overflow.Heap
	h.Start(tab.Tins)
	tinIdx, flowIdx, dropped := h.DropLongest(tab.Tins)
	if dropped == nil {
		t.Fatal("nothing dropped")
	}
	if tinIdx != 0 || flowIdx != 2 || dropped.Len != 500 {
		t.Fatalf("dropped tin=%d flow=%d len=%d", tinIdx, flowIdx, dropped.Len)
	}
	if large.QLen != 0 || large.Dropped != 1 {
		t.Fatalf("flow accounting: qlen=%d dropped=%d", large.QLen, large.Dropped)
	}
	if small.QLen != 1 {
		t.Fatal("wrong flow was touched")
	}
}
