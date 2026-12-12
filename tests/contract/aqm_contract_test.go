package contract_test

import (
	"math"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/aqm"
	"github.com/medivhc/tun-cake/internal/clock"
)

type fixedRand uint32

func (r fixedRand) Uint32() uint32 { return uint32(r) }

func aqmParams(ecn bool) aqm.Params {
	return aqm.Params{
		Interval: clock.Timestamp(100 * time.Millisecond),
		Target:   clock.Timestamp(5 * time.Millisecond),
		MTUTime:  clock.Timestamp(time.Millisecond),
		PInc:     1 << 24,
		PDec:     1 << 20,
		ECN:      ecn,
	}
}

func ts(ms int64) clock.Timestamp { return clock.Timestamp(ms * int64(time.Millisecond)) }

// TestAQMConfigureContract pins cake_set_rate's target/interval tuning.
func TestAQMConfigureContract(t *testing.T) {
	t.Run("sized", func(t *testing.T) {
		var p aqm.Params
		p.Configure(1_000_000, 1500, ts(5), ts(100))
		if p.MTUTime != clock.Timestamp(1500*time.Microsecond) {
			t.Fatalf("MTUTime = %v, want 1.5ms", p.MTUTime)
		}
		if p.Target != ts(5) || p.Interval != ts(100) {
			t.Fatalf("target/interval = %v/%v, want 5ms/100ms", p.Target, p.Interval)
		}
		if p.PInc != 1<<24 || p.PDec != 1<<20 {
			t.Fatalf("pinc/pdec = %#x/%#x, want 1/256 and 1/4096", p.PInc, p.PDec)
		}
	})
	t.Run("unlimited", func(t *testing.T) {
		var p aqm.Params
		p.Configure(0, 1500, ts(5), ts(100))
		if p.MTUTime != 0 || p.Target != ts(5) || p.Interval != ts(100) {
			t.Fatalf("unlimited params = %+v", p)
		}
		if p.PInc != 1<<24 || p.PDec != 1<<20 {
			t.Fatalf("pinc/pdec = %#x/%#x", p.PInc, p.PDec)
		}
	})
	t.Run("zero-mtu", func(t *testing.T) {
		var p aqm.Params
		p.Configure(1_000_000, 0, ts(5), ts(100))
		if p.MTUTime != 0 || p.Target != ts(5) || p.Interval != ts(100) {
			t.Fatalf("zero-mtu params = %+v", p)
		}
	})
	t.Run("auto-target", func(t *testing.T) {
		var p aqm.Params
		p.Configure(100_000, 1500, ts(5), ts(100))
		if p.MTUTime != ts(15) {
			t.Fatalf("MTUTime = %v, want 15ms", p.MTUTime)
		}
		if p.Target != clock.Timestamp(22_500*time.Microsecond) {
			t.Fatalf("Target = %v, want 22.5ms", p.Target)
		}
		if p.Interval != clock.Timestamp(117_500*time.Microsecond) {
			t.Fatalf("Interval = %v, want 117.5ms", p.Interval)
		}
	})
}

// TestAQMControlLawContract pins t + interval/sqrt(count) truncation.
func TestAQMControlLawContract(t *testing.T) {
	const (
		t0       = clock.Timestamp(100)
		interval = clock.Timestamp(1000)
	)
	cases := []struct {
		inv  uint32
		want clock.Timestamp
	}{
		{0, 100},
		{1 << 31, 600},
		{math.MaxUint32, 1099}, // ~1.0, truncated
	}
	for _, tc := range cases {
		if got := aqm.ControlLaw(t0, interval, tc.inv); got != tc.want {
			t.Fatalf("ControlLaw(inv=%#x) = %v, want %v", tc.inv, got, tc.want)
		}
	}
}

// TestAQMInvSqrtContract pins the cached values and the numeric accuracy of
// the Newton-Raphson path.
func TestAQMInvSqrtContract(t *testing.T) {
	if got := aqm.InvSqrt(0); got != math.MaxUint32 {
		t.Fatalf("InvSqrt(0) = %d, want MaxUint32", got)
	}
	if got := aqm.InvSqrt(1); got != math.MaxUint32 {
		t.Fatalf("InvSqrt(1) = %d, want MaxUint32", got)
	}
	if got := aqm.InvSqrt(4); got != 2147483647 {
		t.Fatalf("InvSqrt(4) = %d, want 2147483647", got)
	}
	for _, n := range []uint32{2, 3, 4, 8, 15, 16, 17, 64, 1000, 1 << 20} {
		got := float64(aqm.InvSqrt(n)) / (1 << 32)
		want := 1 / math.Sqrt(float64(n))
		if math.Abs(got-want) > 2e-5 {
			t.Fatalf("InvSqrt(%d)/2^32 = %.9f, want %.9f", n, got, want)
		}
	}
	for n := uint32(1); n < 1024; n++ {
		if aqm.InvSqrt(n) <= aqm.InvSqrt(n+1) {
			t.Fatalf("InvSqrt not strictly decreasing at %d: %d <= %d",
				n, aqm.InvSqrt(n), aqm.InvSqrt(n+1))
		}
	}
}

// TestAQMFirstOverTargetPacketDeliveredContract pins the CAKE quirk that the
// first packet above target is still delivered; dropping starts at drop_next.
func TestAQMFirstOverTargetPacketDeliveredContract(t *testing.T) {
	v := aqm.Vars{}
	action, reason := v.ShouldDrop(aqmParams(false), ts(10), 0, 0, false, nil)
	if action != aqm.ActionDeliver || reason != aqm.ReasonNone {
		t.Fatalf("first over-target = (%v, %v), want deliver/none", action, reason)
	}
	if !v.Dropping || v.Count != 1 || v.DropNext != ts(10) {
		t.Fatalf("state = %+v, want Dropping count=1 drop_next=10ms", v)
	}
}

// TestAQMBulkFlowTargetContract pins the bulk-flow term in the over-target
// test: more competing flows delay the first drop.
func TestAQMBulkFlowTargetContract(t *testing.T) {
	v := aqm.Vars{}
	action, _ := v.ShouldDrop(aqmParams(false), ts(7), 0, 4, false, nil)
	if action != aqm.ActionDeliver || v.Dropping {
		t.Fatalf("sojourn 7ms with 4 bulk flows = (%v, dropping=%v), want deliver", action, v.Dropping)
	}
}

// TestAQMCongestionDropContract pins the drop decision at drop_next when ECN
// is unavailable.
func TestAQMCongestionDropContract(t *testing.T) {
	p := aqmParams(false)
	v := aqm.Vars{}
	v.ShouldDrop(p, ts(10), 0, 0, false, nil)
	action, reason := v.ShouldDrop(p, ts(10), 0, 0, false, nil)
	if action != aqm.ActionDrop || reason != aqm.ReasonCongested {
		t.Fatalf("due drop = (%v, %v), want drop/congested", action, reason)
	}
	if v.Count != 2 {
		t.Fatalf("Count = %d, want 2", v.Count)
	}
}

// TestAQMECNMarkContract pins ECN marking versus dropping for the same state.
func TestAQMECNMarkContract(t *testing.T) {
	p := aqmParams(true)
	v := aqm.Vars{}
	v.ShouldDrop(p, ts(10), 0, 0, true, nil)
	action, reason := v.ShouldDrop(p, ts(10), 0, 0, true, nil)
	if action != aqm.ActionMark || reason != aqm.ReasonNone || !v.ECNMarked {
		t.Fatalf("ECN-capable due = (%v, %v, marked=%v), want mark", action, reason, v.ECNMarked)
	}

	action, reason = v.ShouldDrop(p, v.DropNext, 0, 0, false, nil)
	if action != aqm.ActionDrop || reason != aqm.ReasonCongested {
		t.Fatalf("non-ECN due = (%v, %v), want drop/congested", action, reason)
	}
}

// TestAQMBlueDropContract pins the BLUE random-drop path and its Rand nil
// behaviour.
func TestAQMBlueDropContract(t *testing.T) {
	p := aqmParams(false)
	v := aqm.Vars{PDrop: 1} // probability 2^-32
	action, reason := v.ShouldDrop(p, 0, 0, 0, false, fixedRand(0))
	if action != aqm.ActionDrop || reason != aqm.ReasonBlue {
		t.Fatalf("BLUE rand 0 = (%v, %v), want drop/blue", action, reason)
	}

	action, _ = v.ShouldDrop(p, 0, 0, 0, false, fixedRand(1))
	if action != aqm.ActionDeliver {
		t.Fatalf("BLUE rand 1 = %v, want deliver", action)
	}
	action, _ = v.ShouldDrop(p, 0, 0, 0, false, nil)
	if action != aqm.ActionDeliver {
		t.Fatalf("BLUE nil rand = %v, want deliver", action)
	}
}

// TestAQMQueueEmptyContract pins BLUE backoff and Cobalt count decay on an
// empty service.
func TestAQMQueueEmptyContract(t *testing.T) {
	p := aqmParams(false)
	v := aqm.Vars{PDrop: 2 * p.PDec}
	if down := v.QueueEmpty(p, ts(10)); down {
		t.Fatal("QueueEmpty reported BLUE inactive too early")
	}
	if v.PDrop != p.PDec || v.BlueTimer != ts(10) || v.Dropping {
		t.Fatalf("after first empty = %+v", v)
	}
	if down := v.QueueEmpty(p, ts(20)); !down {
		t.Fatal("QueueEmpty did not report BLUE inactive when p_drop reached zero")
	}
	if v.PDrop != 0 || v.BlueTimer != ts(20) {
		t.Fatalf("after second empty = %+v", v)
	}

	counted := aqm.Vars{Count: 3, DropNext: ts(5)}
	counted.QueueEmpty(p, ts(10))
	if counted.Count != 2 {
		t.Fatalf("Count after QueueEmpty = %d, want 2", counted.Count)
	}
}

// TestAQMQueueFullContract pins BLUE activation and repeat-call throttling.
func TestAQMQueueFullContract(t *testing.T) {
	p := aqmParams(false)
	v := aqm.Vars{}
	if up := v.QueueFull(p, ts(10)); !up {
		t.Fatal("QueueFull did not report BLUE activation")
	}
	if v.PDrop != p.PInc || !v.Dropping || v.DropNext != ts(10) || v.Count != 1 {
		t.Fatalf("after first full = %+v", v)
	}
	if up := v.QueueFull(p, ts(12)); up {
		t.Fatal("QueueFull re-reported activation inside target")
	}
	if v.PDrop != p.PInc || v.BlueTimer != ts(10) || v.DropNext != ts(12) {
		t.Fatalf("after throttled full = %+v", v)
	}
}

// TestAQMActionConstantsContract pins the numeric ABI of Action and DropReason.
func TestAQMActionConstantsContract(t *testing.T) {
	if aqm.ActionDeliver != 0 || aqm.ActionDrop != 1 || aqm.ActionMark != 2 {
		t.Fatalf("actions = %d/%d/%d, want 0/1/2",
			aqm.ActionDeliver, aqm.ActionDrop, aqm.ActionMark)
	}
	if aqm.ReasonNone != 0 || aqm.ReasonCongested != 1 || aqm.ReasonBlue != 2 ||
		aqm.ReasonOverlimit != 3 || aqm.ReasonAckFilter != 4 {
		t.Fatalf("reasons = %d/%d/%d/%d/%d, want 0..4",
			aqm.ReasonNone, aqm.ReasonCongested, aqm.ReasonBlue,
			aqm.ReasonOverlimit, aqm.ReasonAckFilter)
	}
}
