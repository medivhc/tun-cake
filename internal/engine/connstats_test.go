package engine

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/flowset"
)

func newCounterEngine(t *testing.T) *Engine {
	t.Helper()
	e, err := New(config.Default(), clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestAccountConnectionLookup(t *testing.T) {
	e := newCounterEngine(t)

	// Active way collision: the displaced generation is abnormal, the merged
	// identity is a new generation.
	active := &flowset.Flow{Packets: 1, QLen: 1}
	e.accountConnectionLookup(active, flowset.LookupOutcome{Created: true, Displaced: true, Active: true}, 0)
	got := e.Stats().Global.ConnectionSnapshot()
	if got.New != 1 || got.Closed != 0 || got.Abnormal != 1 {
		t.Fatalf("active collision counters = %+v, want 1 new / 1 abnormal", got)
	}

	// Idle row reused for a different flow: the previous generation closes
	// cleanly and the replacement is new.
	idle := &flowset.Flow{Packets: 1}
	e.accountConnectionLookup(idle, flowset.LookupOutcome{Created: true, Displaced: true}, 0)
	got = e.Stats().Global.ConnectionSnapshot()
	if got.New != 2 || got.Closed != 1 || got.Abnormal != 1 {
		t.Fatalf("idle displacement counters = %+v, want 2 new / 1 closed / 1 abnormal", got)
	}

	// Traffic returns to an idle row after ConnTimeout without an intervening
	// snapshot: it closes the old generation and opens a new one.
	returning := &flowset.Flow{Packets: 1, LastSeen: 0, Set: flowset.SetNone}
	e.accountConnectionLookup(returning, flowset.LookupOutcome{}, clock.Timestamp(31*time.Second))
	got = e.Stats().Global.ConnectionSnapshot()
	if got.New != 3 || got.Closed != 2 || got.Abnormal != 1 {
		t.Fatalf("expired return counters = %+v, want 3 new / 2 closed / 1 abnormal", got)
	}
	if returning.ConnClosed {
		t.Fatal("returning generation is still marked closed")
	}

	// Packets on an active row are a hit, not a new or closed generation.
	e.accountConnectionLookup(&flowset.Flow{Packets: 1, QLen: 2}, flowset.LookupOutcome{}, clock.Timestamp(time.Hour))
	if got := e.Stats().Global.ConnectionSnapshot(); got.New != 3 || got.Closed != 2 {
		t.Fatalf("active row changed counters: %+v", got)
	}
}

func TestCloseIdleConnectionIsIdempotent(t *testing.T) {
	e := newCounterEngine(t)
	f := &flowset.Flow{Packets: 1}
	e.closeIdleConnection(f)
	e.closeIdleConnection(f)
	if got := e.Stats().Global.ConnectionSnapshot(); got.Closed != 1 || got.New != 0 {
		t.Fatalf("idle close counters = %+v, want 1 closed", got)
	}
	if !f.ConnClosed {
		t.Fatal("close did not mark the generation")
	}
}
