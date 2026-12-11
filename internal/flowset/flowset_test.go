package flowset_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/pkt"
)

func buffer(n int) *pkt.Buffer {
	b := &pkt.Buffer{}
	b.SetData(make([]byte, n))
	return b
}

func TestLookupEnqueueDequeue(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{FlowQuantum: 1514}}, nil)
	tin := tab.Tin(0)
	if tin == nil {
		t.Fatal("missing tin")
	}
	res := classify.Result{Tin: 0, FlowHash: 42, SrcHostTag: 7, DstHostTag: 9}
	f, created := tab.LookupOrCreate(0, res)
	if !created {
		t.Fatal("flow should be created")
	}
	if f2, created := tab.LookupOrCreate(0, res); created || f2 != f {
		t.Fatal("second lookup must hit the same flow")
	}

	b := buffer(100)
	tin.Enqueue(f, b, 10)
	if f.QLen != 1 || f.Backlog != 100 || tin.TinBacklog != 100 {
		t.Fatalf("after enqueue: qlen=%d backlog=%d tin=%d", f.QLen, f.Backlog, tin.TinBacklog)
	}
	if f.Set != flowset.SetSparse || tin.SparseCount != 1 {
		t.Fatalf("flow not activated: set=%v sparse=%d", f.Set, tin.SparseCount)
	}

	got := tin.DequeueHead(f)
	if got != b || f.QLen != 0 || tin.TinBacklog != 0 {
		t.Fatalf("dequeue mismatch: got=%p qlen=%d tin=%d", got, f.QLen, tin.TinBacklog)
	}
	tin.OnFlowEmpty(f, true)
	if f.Set != flowset.SetNone || tin.SparseCount != 0 {
		t.Fatalf("flow not released: set=%v sparse=%d", f.Set, tin.SparseCount)
	}
}

func TestQueueInterface(t *testing.T) {
	f := &flowset.Flow{}
	a, b, c := buffer(10), buffer(10), buffer(10)
	f.PushTail(a)
	f.PushTail(b)
	f.PushTail(c)
	if f.Len() != 3 || f.Head() != a || f.Tail() != c {
		t.Fatalf("fifo: len=%d head=%p tail=%p", f.Len(), f.Head(), f.Tail())
	}
	f.RemoveBetween(a, b)
	if f.Len() != 2 || a.Next() != c {
		t.Fatalf("remove middle failed: len=%d", f.Len())
	}
}
