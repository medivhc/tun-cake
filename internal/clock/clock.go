// Package clock defines the monotonic time source used by the engine.
//
// All scheduling code uses Timestamp (int64 nanoseconds) and never reads the
// wall clock directly. Tests use VirtualClock so event ordering is exact.
package clock

import (
	"math"
	"time"
)

// Timestamp is a monotonic time in nanoseconds. Like ktime_t it represents
// either an absolute instant or a duration.
type Timestamp int64

// Never is larger than any real deadline.
const Never Timestamp = math.MaxInt64

// Clock is the only time source the engine is allowed to use.
type Clock interface {
	Now() Timestamp
	NewTimer(deadline Timestamp) Timer
}

// Timer mirrors time.Timer semantics for a single deadline. C is signaled at
// most once per armed period; the channel is buffered so a fired timer never
// blocks the clock.
type Timer interface {
	C() <-chan struct{}
	Stop() bool
	Reset(deadline Timestamp) bool
}

// SystemClock is the production clock. It uses time.Now, which carries a
// monotonic component on Linux, so wall-clock jumps do not affect deadlines.
type SystemClock struct{}

var _ Clock = SystemClock{}

// Now implements Clock.
func (SystemClock) Now() Timestamp { return Timestamp(time.Now().UnixNano()) }

// NewTimer implements Clock.
func (SystemClock) NewTimer(deadline Timestamp) Timer {
	st := &systemTimer{ch: make(chan struct{}, 1)}
	st.arm(deadline)
	return st
}

type systemTimer struct {
	ch    chan struct{}
	timer *time.Timer
}

func (t *systemTimer) C() <-chan struct{} { return t.ch }

func (t *systemTimer) Stop() bool { return t.timer.Stop() }

func (t *systemTimer) Reset(deadline Timestamp) bool { return t.timer.Reset(until(deadline)) }

func (t *systemTimer) arm(deadline Timestamp) {
	d := until(deadline)
	t.timer = time.AfterFunc(d, func() {
		select {
		case t.ch <- struct{}{}:
		default:
		}
	})
}

func until(deadline Timestamp) time.Duration {
	d := time.Duration(deadline - Timestamp(time.Now().UnixNano()))
	if d < 0 {
		return 0
	}
	return d
}
