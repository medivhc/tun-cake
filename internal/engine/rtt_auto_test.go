package engine_test

import (
	"net/netip"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/testgen"
)

// rttAutoDrain feeds a fixed burst (all enqueued at t=0) through the shaper and
// returns the final delivered count, the snapshot, and the final Cobalt pair.
func rttAutoDrain(t *testing.T, cfg config.Config, packets int) (int, uint64, time.Duration, time.Duration) {
	t.Helper()
	e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
	if err != nil {
		t.Fatal(err)
	}
	flow := testgen.FlowSpec{
		Src:   netip.AddrFrom4([4]byte{10, 0, 0, 1}),
		Dst:   netip.AddrFrom4([4]byte{10, 0, 0, 2}),
		SPort: 40000, DPort: 9000, Proto: 17, ECT: true,
	}
	for i := 0; i < packets; i++ {
		b := &pkt.Buffer{}
		b.SetData(testgen.BuildIPv4(flow, 1500, i))
		if _, err := e.Enqueue(b, 0); err != nil {
			t.Fatal(err)
		}
	}

	now := clock.Timestamp(0)
	delivered := 0
	var base uint64
	for i := 0; i < 10_000_000; i++ {
		b, err := e.Dequeue(now)
		if err != nil {
			t.Fatal(err)
		}
		if b != nil {
			delivered++
			continue
		}
		if e.QueueLen() == 0 {
			break
		}
		dl, ok := e.NextDeadline(now)
		if !ok || dl <= now {
			now++
		} else {
			now = dl
		}
		if now > clock.Timestamp(2*time.Second) {
			break
		}
	}
	snap := e.SnapshotAt(now)
	if len(snap.Tins) != 1 {
		t.Fatalf("tins = %d", len(snap.Tins))
	}
	base = uint64(snap.Tins[0].BaseDelay)
	if base == 0 {
		t.Fatalf("base delay not populated: %+v", snap.Tins[0])
	}
	return delivered, base, snap.Tins[0].Target, snap.Tins[0].Interval
}

// TestRTTAdaptiveTargetTightensAndReportsBaseDelay verifies the engine wiring:
// the static pair is unchanged without -rtt-auto, while the adaptive path
// lowers target/interval from the smoothed sojourn and exposes the estimate.
func TestRTTAdaptiveTargetTightensAndReportsBaseDelay(t *testing.T) {
	base := config.Default()
	base.RateBits = 8_000_000 // 1,000,000 B/s
	base.MTU = 1500
	base.Interval = 100 * time.Millisecond
	base.Target = 5 * time.Millisecond
	base.Seed = 1
	base.ECN = true

	deliveredStatic, baseDelayStatic, targetStatic, intervalStatic := rttAutoDrain(t, base, 128)
	if deliveredStatic == 0 {
		t.Fatal("static run delivered no packets")
	}
	if targetStatic != 5*time.Millisecond || intervalStatic != 100*time.Millisecond {
		t.Fatalf("static target/interval = %v/%v, want 5ms/100ms", targetStatic, intervalStatic)
	}
	if baseDelayStatic < uint64(5*time.Millisecond) {
		t.Fatalf("static base delay = %v, want the burst sojourn", time.Duration(baseDelayStatic))
	}

	adaptive := base
	adaptive.RTTAuto = true
	deliveredAdaptive, baseDelayAdaptive, targetAdaptive, intervalAdaptive := rttAutoDrain(t, adaptive, 128)
	if deliveredAdaptive == 0 {
		t.Fatal("adaptive run delivered no packets")
	}
	if targetAdaptive >= targetStatic {
		t.Fatalf("adaptive target = %v, want < %v", targetAdaptive, targetStatic)
	}
	if targetAdaptive < targetStatic/4 {
		t.Fatalf("adaptive target = %v, below the base/4 floor", targetAdaptive)
	}
	if intervalAdaptive >= intervalStatic {
		t.Fatalf("adaptive interval = %v, want < %v", intervalAdaptive, intervalStatic)
	}
	if intervalAdaptive < 2*targetAdaptive {
		t.Fatalf("adaptive interval = %v, below 2*target", intervalAdaptive)
	}
	if baseDelayAdaptive == 0 {
		t.Fatal("adaptive base delay not populated")
	}
}
