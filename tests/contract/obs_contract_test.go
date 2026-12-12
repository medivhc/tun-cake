package contract_test

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/testgen"
)

// TestConnectionLifecycleMetricsContract pins the public connection counters:
// new rows, clean idle-timeout closes, and a new generation when traffic
// returns to an expired row.
func TestConnectionLifecycleMetricsContract(t *testing.T) {
	e := connEngine(t, 100*time.Millisecond)
	a := connSpec("10.0.0.1", "10.0.0.2", 1111, 80, 6)
	b := connSpec("10.0.0.3", "10.0.0.4", 2222, 443, 6)

	for _, spec := range []testgen.FlowSpec{a, b} {
		if _, err := e.Enqueue(connBuf(spec, 64, 1), 0); err != nil {
			t.Fatal(err)
		}
	}
	snap := e.SnapshotAt(0)
	if snap.Connections.New != 2 || snap.Connections.Closed != 0 || snap.Connections.Abnormal != 0 {
		t.Fatalf("after two new connections: %+v", snap.Connections)
	}
	if snap.Global.ClassifyMisses != 2 {
		t.Fatalf("classify misses = %d, want 2", snap.Global.ClassifyMisses)
	}

	drainConn(t, e, clock.Timestamp(10*time.Millisecond))
	if got := e.SnapshotAt(clock.Timestamp(50 * time.Millisecond)).Connections; got.New != 2 || got.Closed != 0 {
		t.Fatalf("closed counted before ConnTimeout: %+v", got)
	}

	closed := e.SnapshotAt(clock.Timestamp(100*time.Millisecond + 1)).Connections
	if closed.New != 2 || closed.Closed != 2 || closed.Abnormal != 0 {
		t.Fatalf("after ConnTimeout: %+v, want 2 new / 2 closed", closed)
	}
	// Repeated snapshots must not count the same close twice.
	again := e.SnapshotAt(clock.Timestamp(500 * time.Millisecond)).Connections
	if again != closed {
		t.Fatalf("repeated snapshot changed counters: %+v -> %+v", closed, again)
	}

	// The five-tuple returns after expiry: the row is reused, so it is a new
	// connection generation even though classify reports a hit.
	if _, err := e.Enqueue(connBuf(a, 64, 2), clock.Timestamp(600*time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	returned := e.SnapshotAt(clock.Timestamp(600 * time.Millisecond))
	if returned.Connections.New != 3 || returned.Connections.Closed != 2 {
		t.Fatalf("returning traffic: %+v, want 3 new / 2 closed", returned.Connections)
	}
	if returned.Global.ClassifyMisses != 2 {
		t.Fatalf("returning traffic counted as a classify miss: %+v", returned.Global)
	}
}
