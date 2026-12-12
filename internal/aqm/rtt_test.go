package aqm_test

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/aqm"
	"github.com/medivhc/tun-cake/internal/clock"
)

func TestRTTEstimatorFirstSampleAndEWMA(t *testing.T) {
	var e aqm.RTTEstimator
	if got := e.Estimate(); got != 0 || e.Samples != 0 {
		t.Fatalf("empty estimator = %v/%d", got, e.Samples)
	}
	e.Observe(clock.Timestamp(80 * time.Millisecond))
	if e.Samples != 1 || e.Estimate() != clock.Timestamp(80*time.Millisecond) {
		t.Fatalf("first sample = %v/%d", e.Estimate(), e.Samples)
	}
	// alpha=1/8: 80 -> 82.5 -> ...
	e.Observe(clock.Timestamp(100 * time.Millisecond))
	if got, want := e.Estimate(), clock.Timestamp(82_500*time.Microsecond); got != want {
		t.Fatalf("after second sample = %v, want %v", got, want)
	}
	e.Observe(clock.Timestamp(-time.Second))
	if e.Estimate() < 0 {
		t.Fatalf("negative sample produced %v", e.Estimate())
	}
	e.Reset()
	if e.Samples != 0 || e.Estimate() != 0 {
		t.Fatalf("reset = %v/%d", e.Estimate(), e.Samples)
	}
}

func TestRTTEstimatorConverges(t *testing.T) {
	var e aqm.RTTEstimator
	for i := 0; i < 64; i++ {
		e.Observe(clock.Timestamp(20 * time.Millisecond))
	}
	if got := e.Estimate(); got < clock.Timestamp(19*time.Millisecond) || got > clock.Timestamp(21*time.Millisecond) {
		t.Fatalf("converged estimate = %v, want ~20ms", got)
	}
}

func TestAdaptiveTargetTightensAndRestores(t *testing.T) {
	base := aqm.Params{
		Target:   clock.Timestamp(5 * time.Millisecond),
		Interval: clock.Timestamp(100 * time.Millisecond),
	}
	// At or below target the static pair is preserved.
	if target, interval := aqm.AdaptiveTarget(base, clock.Timestamp(3*time.Millisecond)); target != base.Target || interval != base.Interval {
		t.Fatalf("low srtt = %v/%v, want %v/%v", target, interval, base.Target, base.Interval)
	}
	// 10ms doubles the smoothed delay, so the target halves and the control
	// interval scales with it (not below 2*target).
	target, interval := aqm.AdaptiveTarget(base, clock.Timestamp(10*time.Millisecond))
	if target != clock.Timestamp(2500*time.Microsecond) {
		t.Fatalf("target at 10ms = %v, want 2.5ms", target)
	}
	if interval != clock.Timestamp(50*time.Millisecond) {
		t.Fatalf("interval at 10ms = %v, want 50ms", interval)
	}
	// Very high delay clamps at base.Target/4.
	target, interval = aqm.AdaptiveTarget(base, clock.Timestamp(10*time.Second))
	if target != clock.Timestamp(1250*time.Microsecond) {
		t.Fatalf("target floor = %v, want 1.25ms", target)
	}
	if interval != clock.Timestamp(25*time.Millisecond) {
		t.Fatalf("interval floor = %v, want 25ms", interval)
	}
	// Unlimited-rate configuration may keep interval == target; do not invent a
	// shorter interval than the user supplied.
	degenerate := aqm.Params{Target: clock.Timestamp(5 * time.Millisecond), Interval: clock.Timestamp(5 * time.Millisecond)}
	if _, iv := aqm.AdaptiveTarget(degenerate, clock.Timestamp(50*time.Millisecond)); iv != degenerate.Interval {
		t.Fatalf("degenerate interval = %v, want %v", iv, degenerate.Interval)
	}
}
