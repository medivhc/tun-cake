package aqm

import "github.com/medivhc/tun-cake/internal/clock"

// RTTEstimator keeps a per-tin exponentially weighted moving average of the
// engine's RTT proxy (enqueue-to-dequeue sojourn). It is intentionally small:
// the packet path observes one sample per delivered packet and the controller
// reads Estimate() at a fixed cadence.
//
// The first sample initialises the average; later samples use alpha = 1/8
// (RFC 6298's default gain), which settles within a few dozen packets while
// still rejecting a single outlier.
type RTTEstimator struct {
	SRTT    clock.Timestamp
	Samples uint64
}

const rttGainShift = 3 // alpha = 1/8

// Observe folds one sojourn sample into the average. Negative samples are
// treated as zero so a clock anomaly cannot drag the estimate below the epoch.
func (e *RTTEstimator) Observe(sample clock.Timestamp) {
	if e == nil {
		return
	}
	if sample < 0 {
		sample = 0
	}
	if e.Samples == 0 {
		e.SRTT = sample
		e.Samples = 1
		return
	}
	delta := int64(sample) - int64(e.SRTT)
	e.SRTT += clock.Timestamp(delta >> rttGainShift)
	e.Samples++
}

// Reset clears the estimator so the next Observe starts a new average.
func (e *RTTEstimator) Reset() {
	if e == nil {
		return
	}
	*e = RTTEstimator{}
}

// Estimate returns the current smoothed RTT proxy (zero before the first
// sample).
func (e *RTTEstimator) Estimate() clock.Timestamp {
	if e == nil {
		return 0
	}
	return e.SRTT
}

// AdaptiveTarget scales a static per-tin Cobalt parameter set down when the
// smoothed RTT proxy exceeds its target. It never loosens the configured
// values: srtt <= base.Target returns base unchanged.
//
// The target is base.Target * base.Target / srtt, clamped to the interval
// [base.Target/4, base.Target]. The control interval scales with the target
// (base.Interval * target / base.Target), but never below 2*target, so a
// smaller target also tightens the CoDel control law instead of only changing
// the drop threshold.
func AdaptiveTarget(base Params, srtt clock.Timestamp) (target, interval clock.Timestamp) {
	target, interval = base.Target, base.Interval
	if srtt <= target || target <= 0 {
		return target, interval
	}
	want := uint64(target) * uint64(target) / uint64(srtt)
	floor := uint64(target) / 4
	if floor == 0 {
		floor = 1
	}
	if want < floor {
		want = floor
	}
	if want >= uint64(target) {
		return target, interval
	}
	target = clock.Timestamp(want)
	iv := uint64(base.Interval) * want / uint64(base.Target)
	if iv < want*2 {
		iv = want * 2
	}
	// Configure may keep interval == target when the rate is unlimited; keep
	// the base pair unchanged in that degenerate case rather than inventing a
	// shorter window than the user asked for.
	if base.Interval <= base.Target {
		iv = uint64(base.Interval)
	}
	interval = clock.Timestamp(iv)
	return target, interval
}
