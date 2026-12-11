package shaper_test

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/shaper"
)

type fakeTin struct {
	rate shaper.Rate
	next clock.Timestamp
}

func (f *fakeTin) Rate() shaper.Rate             { return f.rate }
func (f *fakeTin) TimeNext() clock.Timestamp     { return f.next }
func (f *fakeTin) SetTimeNext(t clock.Timestamp) { f.next = t }

func TestRateByteUnits(t *testing.T) {
	r := shaper.NewRate(1000) // B/s
	if got := r.Duration(1000); got != clock.Timestamp(time.Second) {
		t.Fatalf("Duration(1000) = %v, want 1s", got)
	}
	if got := r.Duration(1); got != clock.Timestamp(time.Millisecond) {
		t.Fatalf("Duration(1) = %v, want 1ms", got)
	}
	if got := shaper.NewRate(0).Duration(1234); got != 0 {
		t.Fatalf("unlimited Duration = %v", got)
	}
	if shaper.NewRate(1).BytesPerSec != 1 {
		t.Fatal("clamping must not mutate BytesPerSec")
	}
}

func TestAdvanceGlobalAndTin(t *testing.T) {
	s := shaper.Scheduler{Global: shaper.NewRate(1000)} // 1ms/B
	tin := &fakeTin{rate: shaper.NewRate(2000)}         // 0.5ms/B

	s.Advance(tin, 100, 0, false)
	if s.TimeNextPacket != clock.Timestamp(100*time.Millisecond) {
		t.Fatalf("global next = %v", s.TimeNextPacket)
	}
	if tin.next != clock.Timestamp(50*time.Millisecond) {
		t.Fatalf("tin next = %v", tin.next)
	}
	if s.FailsafeNextPacket != clock.Timestamp(150*time.Millisecond) {
		t.Fatalf("failsafe = %v", s.FailsafeNextPacket)
	}
}

func TestNextDeadline(t *testing.T) {
	s := shaper.Scheduler{Global: shaper.NewRate(1000), TimeNextPacket: 10, FailsafeNextPacket: 20}
	if d, ok := s.NextDeadline(0, 1); !ok || d != 10 {
		t.Fatalf("deadline = %v ok=%v", d, ok)
	}
	if _, ok := s.NextDeadline(30, 1); ok {
		t.Fatal("already due must not ask for a timer")
	}
	if _, ok := s.NextDeadline(0, 0); ok {
		t.Fatal("empty queue must not ask for a timer")
	}
}
