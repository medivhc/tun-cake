package flowset

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/clock"
)

// fillCollisionSet occupies all eight ways of the set that starts at queue 64,
// then returns the table. Hashes 64..71 map to those ways; hash 1088 maps to
// the same set (1088 % 1024 == 64) and forces the way-collision fallback.
func fillCollisionSet(t *testing.T, qlen int, closed bool) (*Table, *Flow) {
	t.Helper()
	tab := New(1, nil, clock.NewVirtualClock(0))
	var first *Flow
	for i := uint32(0); i < SetWays; i++ {
		f, out := tab.LookupOrCreateWithOutcome(0, classify.Result{FlowHash: 64 + i})
		if !out.Created || out.Displaced {
			t.Fatalf("hash %d outcome = %+v, want a fresh row", 64+i, out)
		}
		f.Packets = 1
		f.QLen = qlen
		f.ConnClosed = closed
		if i == 0 {
			first = f
		}
	}
	return tab, first
}

func TestLookupOutcomeActiveCollision(t *testing.T) {
	tab, displaced := fillCollisionSet(t, 1, false)
	f, out := tab.LookupOrCreateWithOutcome(0, classify.Result{FlowHash: 1088})
	if f != displaced {
		t.Fatal("collision did not reuse the direct way")
	}
	if !out.Created || !out.Displaced || !out.Active || out.Closed {
		t.Fatalf("active collision outcome = %+v, want created+displaced+active", out)
	}
	// A collision with queued packets keeps the queue and merges the identity.
	if f.QLen != 1 || f.Packets != 1 {
		t.Fatalf("active collision reset the queue: qlen=%d packets=%d", f.QLen, f.Packets)
	}
}

func TestLookupOutcomeIdleDisplacement(t *testing.T) {
	tab, _ := fillCollisionSet(t, 0, false)
	f, out := tab.LookupOrCreateWithOutcome(0, classify.Result{FlowHash: 1088})
	if !out.Created || !out.Displaced || out.Active || out.Closed {
		t.Fatalf("idle displacement outcome = %+v, want created+displaced", out)
	}
	if f.Packets != 0 || f.ConnClosed {
		t.Fatalf("idle row was not reset: packets=%d closed=%v", f.Packets, f.ConnClosed)
	}
}

func TestLookupOutcomeAlreadyClosed(t *testing.T) {
	tab, _ := fillCollisionSet(t, 0, true)
	_, out := tab.LookupOrCreateWithOutcome(0, classify.Result{FlowHash: 1088})
	if !out.Displaced || !out.Closed || out.Active {
		t.Fatalf("closed-row outcome = %+v, want displaced+closed", out)
	}
}
