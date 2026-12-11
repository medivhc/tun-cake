package flowset_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/flowset"
)

func TestSetAssociativeCollision(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{FlowQuantum: 1514}}, nil)
	tin := tab.Tin(0)

	// All hashes reduce to the same queue (hash % 1024 == 1), so they share
	// one 8-way set: 1, 1025, 2049, ...
	seen := make(map[int]bool, flowset.SetWays)
	for i := 0; i < flowset.SetWays; i++ {
		hash := uint32(1 + i*flowset.Queues)
		f, created := tab.LookupOrCreate(0, classify.Result{FlowHash: hash})
		if !created {
			t.Fatalf("flow %d was not created", i)
		}
		if seen[f.Index] {
			t.Fatalf("flow %d reused way %d", i, f.Index)
		}
		seen[f.Index] = true
		if f.Index/flowset.SetWays != 0 {
			t.Fatalf("flow %d landed in the wrong set: way %d", i, f.Index)
		}
	}

	// The ninth same-set flow must accept the collision on the original
	// reduced way and replace its tag (DR-06).
	ninth := uint32(1 + flowset.SetWays*flowset.Queues)
	f, created := tab.LookupOrCreate(0, classify.Result{FlowHash: ninth})
	if !created {
		t.Fatal("collision flow should be reported as created")
	}
	if f.Index != 1 {
		t.Fatalf("collision landed on way %d, want original way 1", f.Index)
	}
	if tin.Tags[f.Index] != ninth || f.Hash != ninth {
		t.Fatalf("collision tag = %d/%d", tin.Tags[f.Index], f.Hash)
	}
	if again, created := tab.LookupOrCreate(0, classify.Result{FlowHash: ninth}); created || again != f {
		t.Fatal("collision flow did not become a direct hit")
	}
}

func TestSetAssociativeReservedWay(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{FlowQuantum: 1514}}, nil)

	a, created := tab.LookupOrCreate(0, classify.Result{FlowHash: 42})
	if !created {
		t.Fatal("first flow not created")
	}
	if again, created := tab.LookupOrCreate(0, classify.Result{FlowHash: 42}); created || again != a {
		t.Fatal("same hash did not hit the direct way")
	}

	// Same set, different tag: must land on another way, not overwrite a.
	b, created := tab.LookupOrCreate(0, classify.Result{FlowHash: 42 + flowset.Queues})
	if !created || b == a || b.Index == a.Index {
		t.Fatalf("second flow collided early: created=%v index=%d/%d", created, a.Index, b.Index)
	}
	if again, created := tab.LookupOrCreate(0, classify.Result{FlowHash: 42}); created || again != a {
		t.Fatal("reserved-way search lost the original flow")
	}
}

func TestFlowNoneUsesOneZeroHashQueue(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{FlowQuantum: 1514}}, nil)
	a, created := tab.LookupOrCreate(0, classify.Result{FlowHash: 0})
	if !created {
		t.Fatal("zero-hash flow not created")
	}
	b, created := tab.LookupOrCreate(0, classify.Result{FlowHash: 0})
	if created || b != a {
		t.Fatal("FlowNone must reuse its single queue")
	}
	// A different hash must not be mistaken for the zero-tag placeholder.
	c, created := tab.LookupOrCreate(0, classify.Result{FlowHash: 1024})
	if !created || c == a {
		t.Fatal("nonzero flow collided with the zero-hash flow")
	}
}

func TestTagRetainedAcrossEmpty(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{FlowQuantum: 1514}}, nil)
	tin := tab.Tin(0)
	f, _ := tab.LookupOrCreate(0, classify.Result{FlowHash: 77})
	tin.Enqueue(f, buffer(10), 0)
	tin.DequeueHead(f)
	tin.OnFlowEmpty(f, true)

	if tin.Tags[f.Index] != 77 {
		t.Fatal("expired flow tag was not retained")
	}
	again, created := tab.LookupOrCreate(0, classify.Result{FlowHash: 77})
	if created || again != f {
		t.Fatal("returning flow did not reuse its reserved way")
	}
	if again.Set != flowset.SetNone {
		t.Fatal("lookup alone must not activate the flow")
	}
}

func TestDualDstHostAllocation(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{FlowQuantum: 1514}}, nil)
	tin := tab.Tin(0)
	res := classify.Result{
		FlowHash:   100,
		SrcHostTag: 0x1111,
		DstHostTag: 0x2222,
		FlowMode:   config.FlowDualDst,
	}
	f, created := tab.LookupOrCreate(0, res)
	if !created {
		t.Fatal("flow not created")
	}
	if got := tin.Hosts[f.DstHost].DstTag; got != res.DstHostTag {
		t.Fatalf("dst host tag = %#x, want %#x", got, res.DstHostTag)
	}
	if f.SrcHost != 0 || tin.Hosts[0].SrcTag != 0 {
		t.Fatal("dual-dst must not allocate a source host entry")
	}

	// A second flow to the same destination host reuses the host-table index.
	other, _ := tab.LookupOrCreate(0, classify.Result{
		FlowHash:   101,
		SrcHostTag: 0x3333,
		DstHostTag: 0x2222,
		FlowMode:   config.FlowDualDst,
	})
	if other.DstHost != f.DstHost {
		t.Fatalf("same destination host mapped to %d and %d", f.DstHost, other.DstHost)
	}
}

func TestTripleAllocatesBothHosts(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{FlowQuantum: 1514}}, nil)
	tin := tab.Tin(0)
	res := classify.Result{
		FlowHash:   200,
		SrcHostTag: 0xaaaa,
		DstHostTag: 0xbbbb,
		FlowMode:   config.FlowTriple,
	}
	f, _ := tab.LookupOrCreate(0, res)
	if got := tin.Hosts[f.SrcHost].SrcTag; got != res.SrcHostTag {
		t.Fatalf("src host tag = %#x, want %#x", got, res.SrcHostTag)
	}
	if got := tin.Hosts[f.DstHost].DstTag; got != res.DstHostTag {
		t.Fatalf("dst host tag = %#x, want %#x", got, res.DstHostTag)
	}
}

func TestSingleHostModesSkipHostTables(t *testing.T) {
	tab := flowset.New(1, []flowset.TinConfig{{FlowQuantum: 1514}}, nil)
	tin := tab.Tin(0)
	for i, mode := range []config.FlowMode{config.FlowNone, config.FlowSrcIP, config.FlowDstIP, config.FlowHosts, config.FlowFlows} {
		f, _ := tab.LookupOrCreate(0, classify.Result{
			FlowHash:   uint32(300 + i),
			SrcHostTag: 0x1,
			DstHostTag: 0x2,
			FlowMode:   mode,
		})
		if f.SrcHost != 0 || f.DstHost != 0 {
			t.Fatalf("%v allocated host entries: %d/%d", mode, f.SrcHost, f.DstHost)
		}
	}
	if tin.Hosts[0].SrcTag != 0 || tin.Hosts[0].DstTag != 0 {
		t.Fatal("host table was touched by a non-host mode")
	}
}
