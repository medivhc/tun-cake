//go:build windows

package clock

import (
	"testing"
	"time"
)

func TestQPCTimestampConversion(t *testing.T) {
	const freq = 10_000_000 // 10 MHz, the usual QPC frequency
	cases := []struct {
		name    string
		counter uint64
		want    Timestamp
	}{
		{"zero", 0, 0},
		{"one-second", freq, Timestamp(time.Second)},
		{"one-and-a-half", freq + freq/2, Timestamp(1500 * time.Millisecond)},
		{"remainder", freq / 10, Timestamp(100 * time.Millisecond)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := qpcTimestamp(tc.counter, freq); got != tc.want {
				t.Fatalf("qpcTimestamp(%d) = %d, want %d", tc.counter, got, tc.want)
			}
		})
	}
	if got := qpcTimestamp(123, 0); got != 0 {
		t.Fatalf("zero frequency = %d, want 0", got)
	}
}

func TestSystemClockUsesMonotonicQPC(t *testing.T) {
	first := systemNow()
	time.Sleep(2 * time.Millisecond)
	second := systemNow()
	if second <= first {
		t.Fatalf("QPC did not advance: first=%d second=%d", first, second)
	}
	if elapsed := time.Duration(second - first); elapsed > time.Second {
		t.Fatalf("QPC elapsed %v for a 2 ms sleep", elapsed)
	}
}

func TestSystemClockTimer(t *testing.T) {
	c := SystemClock{}
	timer := c.NewTimer(c.Now() + Timestamp(20*time.Millisecond))
	defer timer.Stop()
	select {
	case <-timer.C():
	case <-time.After(2 * time.Second):
		t.Fatal("SystemClock timer did not fire")
	}
}
