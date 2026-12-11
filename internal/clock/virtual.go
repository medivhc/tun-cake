package clock

import (
	"sort"
	"time"
)

// VirtualClock is a deterministic, goroutine-free clock for tests.
//
// Time only moves when Advance/AdvanceTo is called. Timers are fired in
// deadline order; ties are broken by arm order. It is not safe for concurrent
// use, matching the single-goroutine Engine model.
type VirtualClock struct {
	now    Timestamp
	seq    uint64
	timers []*VirtualTimer
}

var _ Clock = (*VirtualClock)(nil)

// NewVirtualClock returns a clock positioned at start.
func NewVirtualClock(start Timestamp) *VirtualClock {
	return &VirtualClock{now: start}
}

// Now implements Clock.
func (c *VirtualClock) Now() Timestamp { return c.now }

// NewTimer implements Clock.
func (c *VirtualClock) NewTimer(deadline Timestamp) Timer {
	t := &VirtualTimer{clk: c, ch: make(chan struct{}, 1)}
	c.seq++
	t.seq = c.seq
	if deadline <= c.now {
		t.fire()
		return t
	}
	t.deadline = deadline
	t.active = true
	c.timers = append(c.timers, t)
	return t
}

// Advance moves the clock forward by d, firing every timer whose deadline is
// reached. Negative durations are ignored.
func (c *VirtualClock) Advance(d time.Duration) {
	if d <= 0 {
		return
	}
	c.AdvanceTo(c.now + Timestamp(d))
}

// AdvanceTo moves the clock to t (no-op if t is not in the future), firing all
// due timers in deadline/arm order.
func (c *VirtualClock) AdvanceTo(t Timestamp) {
	if t < c.now {
		return
	}
	c.now = t
	for {
		due := c.nextDue()
		if due == nil {
			return
		}
		due.fire()
	}
}

func (c *VirtualClock) nextDue() *VirtualTimer {
	var best *VirtualTimer
	for _, t := range c.timers {
		if !t.active || t.deadline > c.now {
			continue
		}
		if best == nil || t.deadline < best.deadline ||
			(t.deadline == best.deadline && t.seq < best.seq) {
			best = t
		}
	}
	return best
}

func (c *VirtualClock) remove(t *VirtualTimer) {
	for i, x := range c.timers {
		if x == t {
			c.timers = append(c.timers[:i], c.timers[i+1:]...)
			return
		}
	}
}

// Pending returns the number of armed timers (test helper).
func (c *VirtualClock) Pending() int {
	n := 0
	for _, t := range c.timers {
		if t.active {
			n++
		}
	}
	return n
}

// SortTimers is a test helper that reports the armed deadlines in order.
func (c *VirtualClock) SortTimers() []Timestamp {
	out := make([]Timestamp, 0, len(c.timers))
	for _, t := range c.timers {
		if t.active {
			out = append(out, t.deadline)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// VirtualTimer implements Timer.
type VirtualTimer struct {
	clk      *VirtualClock
	ch       chan struct{}
	deadline Timestamp
	seq      uint64
	active   bool
}

var _ Timer = (*VirtualTimer)(nil)

// C implements Timer.
func (t *VirtualTimer) C() <-chan struct{} { return t.ch }

// Stop implements Timer. It reports whether the timer was armed.
func (t *VirtualTimer) Stop() bool {
	if !t.active {
		return false
	}
	t.active = false
	t.clk.remove(t)
	return true
}

// Reset implements Timer. It returns true if the timer was armed. Resetting to
// a deadline in the past fires immediately, matching time.Timer semantics.
func (t *VirtualTimer) Reset(deadline Timestamp) bool {
	wasActive := t.active
	if wasActive {
		t.active = false
		t.clk.remove(t)
	}
	// Drop a pending token from a previous firing.
	select {
	case <-t.ch:
	default:
	}
	t.deadline = deadline
	if deadline <= t.clk.now {
		t.fire()
		return wasActive
	}
	t.clk.seq++
	t.seq = t.clk.seq
	t.active = true
	t.clk.timers = append(t.clk.timers, t)
	return wasActive
}

func (t *VirtualTimer) fire() {
	t.active = false
	t.clk.remove(t)
	t.ch <- struct{}{}
}
