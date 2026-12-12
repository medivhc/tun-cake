package integration_test

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/bench"
)

// TestP17RTTAdaptiveIntegration runs the deterministic bursty overload through
// the real engine and checks the product tradeoff: the smoothed-RTT controller
// must cut tail sojourn materially without collapsing delivery.
func TestP17RTTAdaptiveIntegration(t *testing.T) {
	const (
		flows   = 2
		burst   = 8
		bursts  = 400
		size    = 1500
		rate    = 8_000_000
		period  = 20 * time.Millisecond
		horizon = 10 * time.Second
	)
	static, err := bench.RunRTTAdaptiveScenario(false, flows, burst, bursts, size, rate, period, horizon)
	if err != nil {
		t.Fatal(err)
	}
	adaptive, err := bench.RunRTTAdaptiveScenario(true, flows, burst, bursts, size, rate, period, horizon)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("static: delivered=%d drops=%d avg=%s p50=%s p99=%s peak=%s target=%s interval=%s base=%s",
		static.DeliveredBytes, static.Drops, static.AvgSojourn, static.P50Sojourn,
		static.P99Sojourn, static.PeakSojourn, static.Target, static.Interval, static.BaseDelay)
	t.Logf("adaptive: delivered=%d drops=%d avg=%s p50=%s p99=%s peak=%s target=%s interval=%s base=%s",
		adaptive.DeliveredBytes, adaptive.Drops, adaptive.AvgSojourn, adaptive.P50Sojourn,
		adaptive.P99Sojourn, adaptive.PeakSojourn, adaptive.Target, adaptive.Interval, adaptive.BaseDelay)

	if static.Target != 5*time.Millisecond || static.Interval != 100*time.Millisecond {
		t.Fatalf("static pair = %v/%v, want 5ms/100ms", static.Target, static.Interval)
	}
	if adaptive.Target >= static.Target || adaptive.Interval >= static.Interval {
		t.Fatalf("adaptive did not tighten: %v/%v", adaptive.Target, adaptive.Interval)
	}
	if adaptive.P99Sojourn*4 >= static.P99Sojourn*3 {
		t.Fatalf("adaptive p99 = %v, want <= 75%% of %v", adaptive.P99Sojourn, static.P99Sojourn)
	}
	if adaptive.DeliveredBytes*100 < static.DeliveredBytes*97 {
		t.Fatalf("adaptive delivered %d, want >= 97%% of %d", adaptive.DeliveredBytes, static.DeliveredBytes)
	}
	if adaptive.BufferDrops != 0 || static.BufferDrops != 0 {
		t.Fatalf("buffer drops: static=%d adaptive=%d", static.BufferDrops, adaptive.BufferDrops)
	}
	if adaptive.BaseDelay == 0 {
		t.Fatal("adaptive base delay was not published")
	}
}
