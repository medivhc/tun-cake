package aqm_test

import (
	"math"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/aqm"
	"github.com/medivhc/tun-cake/internal/clock"
)

func ms(n int64) clock.Timestamp { return clock.Timestamp(n * int64(time.Millisecond)) }

func testParams() aqm.Params {
	return aqm.Params{
		Interval: ms(100),
		Target:   ms(5),
		ECN:      true,
		PInc:     1 << 24,
		PDec:     1 << 20,
	}
}

type fixedRand struct{ v uint32 }

func (r fixedRand) Uint32() uint32 { return r.v }

func TestAQ01BelowTargetAlwaysDelivers(t *testing.T) {
	p := testParams()
	var v aqm.Vars
	for i := 0; i < 100; i++ {
		action, reason := v.ShouldDrop(p, ms(4), 0, 0, true, fixedRand{})
		if action != aqm.ActionDeliver || reason != aqm.ReasonNone {
			t.Fatalf("below target: action=%d reason=%d", action, reason)
		}
	}
	if v.Count != 0 || v.Dropping || v.ECNMarked {
		t.Fatalf("state changed below target: %+v", v)
	}
}

func TestAQ02FirstOverTargetDeliversThenNextDrops(t *testing.T) {
	p := testParams()
	p.ECN = false
	var v aqm.Vars

	action, reason := v.ShouldDrop(p, ms(6), 0, 0, false, fixedRand{})
	if action != aqm.ActionDeliver || reason != aqm.ReasonNone {
		t.Fatalf("first over-target: action=%d reason=%d", action, reason)
	}
	if !v.Dropping || v.Count != 1 {
		t.Fatalf("first over-target state: %+v", v)
	}
	if v.DropNext != ms(6) {
		t.Fatalf("DropNext = %v, want now", v.DropNext)
	}

	action, reason = v.ShouldDrop(p, ms(6), 0, 0, false, fixedRand{})
	if action != aqm.ActionDrop || reason != aqm.ReasonCongested {
		t.Fatalf("second packet: action=%d reason=%d", action, reason)
	}
	if v.Count != 2 {
		t.Fatalf("count = %d, want 2", v.Count)
	}
}

func TestAQ03SustainedCongestionUsesControlLawCadence(t *testing.T) {
	p := testParams()
	p.ECN = false
	var v aqm.Vars

	// First over-target packet is delivered, the second is dropped.
	v.ShouldDrop(p, ms(6), 0, 0, false, fixedRand{})
	action, _ := v.ShouldDrop(p, ms(6), 0, 0, false, fixedRand{})
	if action != aqm.ActionDrop {
		t.Fatalf("expected first drop, got %d", action)
	}

	last := ms(6)
	for i := 0; i < 6; i++ {
		due := v.DropNext
		if due <= last {
			t.Fatalf("drop_next did not advance: %v <= %v", due, last)
		}
		action, reason := v.ShouldDrop(p, due, 0, 0, false, fixedRand{})
		if action != aqm.ActionDrop || reason != aqm.ReasonCongested {
			t.Fatalf("at due time %v: action=%d reason=%d", due, action, reason)
		}
		if want := aqm.InvSqrt(v.Count); v.RecInvSqrt != want {
			t.Fatalf("RecInvSqrt = %d, want %d", v.RecInvSqrt, want)
		}
		last = due
	}
	if v.Count < 8 {
		t.Fatalf("count = %d, want >= 8", v.Count)
	}
}

func TestAQ04CatchUpAndSaturatedCount(t *testing.T) {
	p := testParams()
	v := aqm.Vars{
		Count:      10,
		RecInvSqrt: aqm.InvSqrt(10),
		Dropping:   false,
	}
	now := ms(1000)
	action, _ := v.ShouldDrop(p, now, now, 0, false, fixedRand{})
	if action != aqm.ActionDeliver {
		t.Fatalf("catch-up action = %d", action)
	}
	if v.Count != 0 {
		t.Fatalf("catch-up count = %d, want 0", v.Count)
	}
	if v.DropNext != now+p.Interval {
		t.Fatalf("activity timeout = %v, want %v", v.DropNext, now+p.Interval)
	}

	v = aqm.Vars{
		Count:      math.MaxUint32,
		RecInvSqrt: aqm.InvSqrt(math.MaxUint32),
		Dropping:   true,
		DropNext:   0,
	}
	action, _ = v.ShouldDrop(p, ms(10), 0, 0, false, fixedRand{})
	if action != aqm.ActionDrop {
		t.Fatalf("saturated action = %d", action)
	}
	if v.Count != math.MaxUint32 {
		t.Fatalf("count wrapped to %d", v.Count)
	}
}

func TestAQ05ECNMarkForECT(t *testing.T) {
	p := testParams()
	p.ECN = true
	v := aqm.Vars{Count: 1, RecInvSqrt: aqm.InvSqrt(1), Dropping: true, DropNext: ms(6)}
	action, reason := v.ShouldDrop(p, ms(6), 0, 0, true, fixedRand{})
	if action != aqm.ActionMark || reason != aqm.ReasonNone {
		t.Fatalf("mark: action=%d reason=%d", action, reason)
	}
	if !v.ECNMarked {
		t.Fatal("ECNMarked not set")
	}
	if v.Count != 2 {
		t.Fatalf("count = %d, want 2", v.Count)
	}
}

func TestAQ06ECNDisabledOrNotECTDrops(t *testing.T) {
	for _, tc := range []struct {
		name string
		ecn  bool
		cap  bool
	}{
		{"disabled", false, true},
		{"not-ect", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := testParams()
			p.ECN = tc.ecn
			v := aqm.Vars{Count: 1, RecInvSqrt: aqm.InvSqrt(1), Dropping: true, DropNext: ms(6)}
			action, reason := v.ShouldDrop(p, ms(6), 0, 0, tc.cap, fixedRand{})
			if action != aqm.ActionDrop || reason != aqm.ReasonCongested {
				t.Fatalf("action=%d reason=%d", action, reason)
			}
			if v.ECNMarked {
				t.Fatal("ECNMarked set on non-ECN drop")
			}
		})
	}
}

func TestAQ08BLUEProbabilityAndHysteresis(t *testing.T) {
	p := testParams()
	p.ECN = false
	v := aqm.Vars{PDrop: 1 << 30}
	action, reason := v.ShouldDrop(p, 0, 0, 0, false, fixedRand{v: 0})
	if action != aqm.ActionDrop || reason != aqm.ReasonBlue {
		t.Fatalf("BLUE drop: action=%d reason=%d", action, reason)
	}
	if v.ECNMarked {
		t.Fatal("BLUE must never mark")
	}

	v = aqm.Vars{PDrop: 1 << 30}
	action, reason = v.ShouldDrop(p, 0, 0, 0, false, fixedRand{v: math.MaxUint32})
	if action != aqm.ActionDeliver || reason != aqm.ReasonNone {
		t.Fatalf("BLUE pass: action=%d reason=%d", action, reason)
	}

	v = aqm.Vars{}
	if !v.QueueFull(p, ms(6)) {
		t.Fatal("QueueFull did not report BLUE activation")
	}
	if v.PDrop != p.PInc || !v.Dropping || v.DropNext != ms(6) || v.Count != 1 {
		t.Fatalf("after QueueFull: %+v", v)
	}
	if v.QueueFull(p, ms(7)) {
		t.Fatal("QueueFull reported activation twice")
	}

	down := false
	now := ms(6)
	for i := 0; i < 32 && !down; i++ {
		now += p.Target + 1
		down = v.QueueEmpty(p, now)
	}
	if !down {
		t.Fatalf("BLUE never became quiescent, p_drop=%d", v.PDrop)
	}
	if v.PDrop != 0 {
		t.Fatalf("p_drop = %d, want 0", v.PDrop)
	}
}

func TestAQ09ConfigureAutoTuning(t *testing.T) {
	tests := []struct {
		rateBytes    uint64
		wantTarget   clock.Timestamp
		wantInterval clock.Timestamp
		wantMTU      clock.Timestamp
	}{
		{0, ms(5), ms(100), 0},
		{8000, ms(281) + 250*clock.Timestamp(time.Microsecond), ms(562) + 500*clock.Timestamp(time.Microsecond), ms(187) + 500*clock.Timestamp(time.Microsecond)},
		{125000, ms(18), ms(113), ms(12)},
		{125000000, ms(5), ms(100), 12 * clock.Timestamp(time.Microsecond)},
		{1250000000, ms(5), ms(100), 1199 * clock.Timestamp(time.Nanosecond)},
	}
	for _, tc := range tests {
		var p aqm.Params
		p.Configure(tc.rateBytes, 1500, ms(5), ms(100))
		if p.Target != tc.wantTarget || p.Interval != tc.wantInterval || p.MTUTime != tc.wantMTU {
			t.Fatalf("rate %d: target=%v interval=%v mtu=%v, want %v/%v/%v",
				tc.rateBytes, p.Target, p.Interval, p.MTUTime,
				tc.wantTarget, tc.wantInterval, tc.wantMTU)
		}
		if p.PInc != 1<<24 || p.PDec != 1<<20 {
			t.Fatalf("rate %d: pinc/pdec = %#x/%#x", tc.rateBytes, p.PInc, p.PDec)
		}
	}
}

func TestAQ10InvSqrtCacheAndAccuracy(t *testing.T) {
	cache := [...]uint32{
		0xFFFFFFFF, 0xFFFFFFFF, 3037000500, 2479700525,
		2147483647, 1920767767, 1753413056, 1623345051,
		1518500250, 1431655765, 1358187914, 1294981364,
		1239850263, 1191209601, 1147878294, 1108955788,
	}
	for i, want := range cache {
		if got := aqm.InvSqrt(uint32(i)); got != want {
			t.Fatalf("InvSqrt(%d) = %d, want %d", i, got, want)
		}
	}
	for _, n := range []uint32{16, 17, 31, 100, 1000, 10000, 100000, 1000000, math.MaxUint32} {
		exact := math.Round(float64(uint64(1)<<32) / math.Sqrt(float64(n)))
		got := float64(aqm.InvSqrt(n))
		if math.Abs(got-exact) > 1 {
			t.Fatalf("InvSqrt(%d) = %.0f, want %.0f (+/-1)", n, got, exact)
		}
	}
	if got := aqm.InvSqrt(16); got != 1<<30 {
		t.Fatalf("InvSqrt(16) = %d, want 2^30", got)
	}
}

func TestAQ11QueueEmptyBacksOff(t *testing.T) {
	p := testParams()
	v := aqm.Vars{Count: 5, RecInvSqrt: aqm.InvSqrt(5), DropNext: 100}
	v.QueueEmpty(p, 99)
	if v.Count != 5 || v.DropNext != 100 {
		t.Fatalf("early empty changed state: %+v", v)
	}
	v.QueueEmpty(p, 100)
	if v.Count != 4 {
		t.Fatalf("count = %d, want 4", v.Count)
	}
	if want := clock.Timestamp(100) + aqm.ControlLaw(0, p.Interval, aqm.InvSqrt(4)); v.DropNext != want {
		t.Fatalf("DropNext = %v, want %v", v.DropNext, want)
	}
	if v.Dropping {
		t.Fatal("QueueEmpty did not leave dropping state")
	}

	v = aqm.Vars{Count: 1, RecInvSqrt: aqm.InvSqrt(1), DropNext: 100}
	v.QueueEmpty(p, 100)
	if v.Count != 0 || v.DropNext != clock.Timestamp(100)+p.Interval-1 {
		t.Fatalf("last backoff: %+v", v)
	}
}

// TestAQ05bAlreadyCEOpsAreMarkable covers the kernel's INET_ECN_set_ce
// success set: an already-CE packet still takes the mark path (SetCE is
// idempotent at the packet layer), and it must not be converted into a drop.
func TestAQ05bAlreadyCEOpsAreMarkable(t *testing.T) {
	p := testParams()
	p.ECN = true
	v := aqm.Vars{Count: 1, RecInvSqrt: aqm.InvSqrt(1), Dropping: true, DropNext: ms(6)}
	action, reason := v.ShouldDrop(p, ms(6), 0, 0, true, fixedRand{})
	if action != aqm.ActionMark || reason != aqm.ReasonNone {
		t.Fatalf("already-CE packet: action=%d reason=%d", action, reason)
	}
	if !v.ECNMarked || v.Count != 2 {
		t.Fatalf("state after mark: %+v", v)
	}
}

// TestAQ12BLUEActivationBalances checks that QueueFull and QueueEmpty form a
// complete rise/fall cycle: BLUE becomes active once, decays after a quiet
// target period, and never marks ECN.
func TestAQ12BLUEActivationBalances(t *testing.T) {
	p := testParams()
	p.ECN = true
	var v aqm.Vars

	if !v.QueueFull(p, ms(10)) {
		t.Fatal("QueueFull did not report BLUE activation")
	}
	if v.PDrop != p.PInc || !v.Dropping || v.Count != 1 || v.DropNext != ms(10) {
		t.Fatalf("after QueueFull: %+v", v)
	}
	action, reason := v.ShouldDrop(p, ms(10), 0, 0, false, fixedRand{v: 0})
	if action != aqm.ActionDrop || reason != aqm.ReasonCongested || v.ECNMarked {
		t.Fatalf("BLUE active verdict: action=%d reason=%d marked=%v", action, reason, v.ECNMarked)
	}

	if v.QueueFull(p, ms(11)) {
		t.Fatal("QueueFull reported activation twice inside one target window")
	}
	down := false
	now := ms(10)
	for i := 0; i < 64 && !down; i++ {
		now += p.Target + 1
		down = v.QueueEmpty(p, now)
	}
	if !down || v.PDrop != 0 {
		t.Fatalf("BLUE did not decay: down=%v p_drop=%d", down, v.PDrop)
	}
	if v.ECNMarked {
		t.Fatal("QueueEmpty must not set ECNMarked")
	}
}

// TestAQ13BulkFlowCountRaisesDropThreshold checks the mtu_time*bulk_flows term
// from design §6.3. A moderate sojourn that is over target on an idle tin must
// not be considered persistent when enough bulk flows are resident.
func TestAQ13BulkFlowCountRaisesDropThreshold(t *testing.T) {
	p := aqm.Params{
		Interval: ms(100),
		Target:   ms(5),
		MTUTime:  ms(1),
		ECN:      false,
	}
	// 8ms > target and > 4*mtu_time, but < 2*mtu_time*8 = 16ms.
	var idle aqm.Vars
	if action, _ := idle.ShouldDrop(p, ms(8), 0, 0, false, fixedRand{}); action != aqm.ActionDeliver {
		t.Fatalf("idle-tin first verdict = %d, want deliver", action)
	}
	if action, _ := idle.ShouldDrop(p, ms(8), 0, 0, false, fixedRand{}); action != aqm.ActionDrop {
		t.Fatalf("idle-tin second verdict = %d, want drop", action)
	}

	var busy aqm.Vars
	for i := 0; i < 4; i++ {
		if action, _ := busy.ShouldDrop(p, ms(8), 0, 8, false, fixedRand{}); action != aqm.ActionDeliver {
			t.Fatalf("busy-tin verdict %d = %d, want deliver", i, action)
		}
	}
	if busy.Dropping || busy.Count != 0 {
		t.Fatalf("busy tin entered dropping state: %+v", busy)
	}
}
