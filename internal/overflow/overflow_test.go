package overflow_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/overflow"
	"github.com/medivhc/tun-cake/internal/pkt"
)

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
