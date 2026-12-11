package aqm_test

import (
	"math"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/aqm"
	"github.com/medivhc/tun-cake/internal/clock"
)

func TestConfigureUsesByteRate(t *testing.T) {
	p := aqm.Params{}
	p.Configure(1_000_000, 1500, clock.Timestamp(5*time.Millisecond), clock.Timestamp(100*time.Millisecond))
	if p.MTUTime != clock.Timestamp(1500*time.Microsecond) {
		t.Fatalf("MTUTime = %v, want 1.5ms", p.MTUTime)
	}
	if p.Target != clock.Timestamp(5*time.Millisecond) {
		t.Fatalf("Target = %v", p.Target)
	}
	if p.Interval != clock.Timestamp(100*time.Millisecond) {
		t.Fatalf("Interval = %v", p.Interval)
	}
	if p.PInc != 1<<24 || p.PDec != 1<<20 {
		t.Fatalf("pinc/pdec = %#x/%#x", p.PInc, p.PDec)
	}
}

func TestControlLawAndInvSqrt(t *testing.T) {
	if got := aqm.ControlLaw(10, 100, 1<<31); got != 60 {
		t.Fatalf("ControlLaw = %d, want 60", got)
	}
	if got := aqm.InvSqrt(1); got != math.MaxUint32 {
		t.Fatalf("InvSqrt(1) = %d", got)
	}
	if got := aqm.InvSqrt(4); got < 1<<31-2 || got > 1<<31+2 {
		t.Fatalf("InvSqrt(4) = %d, want ~2^31", got)
	}
}

func TestShouldDropPlaceholder(t *testing.T) {
	t.Skip("W-12: AQ-03 ShouldDrop state machine")
}

func TestECNPlaceholder(t *testing.T) {
	t.Skip("W-12: AQ-05b CE idempotence through Cobalt")
}
