package clock_test

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
)

func TestVirtualClockFiresInDeadlineOrder(t *testing.T) {
	c := clock.NewVirtualClock(1000)
	late := c.NewTimer(3000)
	early := c.NewTimer(2000)

	c.AdvanceTo(2500)
	select {
	case <-early.C():
	default:
		t.Fatal("early timer did not fire")
	}
	select {
	case <-late.C():
		t.Fatal("late timer fired too early")
	default:
	}

	c.Advance(time.Second)
	select {
	case <-late.C():
	default:
		t.Fatal("late timer did not fire")
	}
	if got := c.Now(); got != 1000002500 {
		t.Fatalf("now = %d, want 1000002500", got)
	}
}

func TestVirtualTimerStopAndReset(t *testing.T) {
	c := clock.NewVirtualClock(0)
	tm := c.NewTimer(10)
	if !tm.Stop() {
		t.Fatal("Stop should report armed timer")
	}
	if c.Pending() != 0 {
		t.Fatalf("pending = %d, want 0", c.Pending())
	}
	if tm.Reset(20) { // Reset on a stopped timer returns false
		t.Fatal("Reset reported an armed timer")
	}
	c.AdvanceTo(20)
	select {
	case <-tm.C():
	default:
		t.Fatal("reset timer did not fire")
	}
}
