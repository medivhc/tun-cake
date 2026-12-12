package stats_test

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/stats"
)

func TestHistogramCumulativeBuckets(t *testing.T) {
	h := stats.NewHistogram([]time.Duration{
		time.Millisecond,
		10 * time.Millisecond,
		100 * time.Millisecond,
	})
	for _, d := range []time.Duration{
		500 * time.Microsecond, // <= 1ms
		2 * time.Millisecond,   // <= 10ms
		50 * time.Millisecond,  // <= 100ms
		500 * time.Millisecond, // > last bound -> +Inf only
	} {
		h.Observe(d)
	}
	s := h.Snapshot()
	if s.Count != 4 {
		t.Fatalf("count = %d, want 4", s.Count)
	}
	want := []uint64{1, 2, 3}
	for i := range want {
		if s.Buckets[i] != want[i] {
			t.Fatalf("bucket[%d] = %d, want %d (all=%v)", i, s.Buckets[i], want[i], s.Buckets)
		}
	}
	if got, wantSum := s.SumNS, uint64(552500000); got != wantSum {
		t.Fatalf("sum = %d, want %d", got, wantSum)
	}
	if avg := s.Average(); avg != 138125*time.Microsecond {
		t.Fatalf("average = %s", avg)
	}
}

func TestHistogramNegativeClampedToZero(t *testing.T) {
	h := stats.NewHistogram([]time.Duration{time.Millisecond})
	h.Observe(-5 * time.Second)
	s := h.Snapshot()
	if s.Buckets[0] != 1 || s.SumNS != 0 {
		t.Fatalf("negative sample = %+v", s)
	}
	if s.Average() != 0 {
		t.Fatalf("average with zero sum = %s", s.Average())
	}
}

func TestMergeHistogramSnapshots(t *testing.T) {
	a := stats.NewHistogram([]time.Duration{time.Millisecond, 10 * time.Millisecond})
	a.Observe(time.Millisecond)
	b := stats.NewHistogram([]time.Duration{time.Millisecond, 10 * time.Millisecond})
	b.Observe(5 * time.Millisecond)
	b.Observe(50 * time.Millisecond)
	merged := stats.MergeHistogramSnapshots([]stats.HistogramSnapshot{a.Snapshot(), b.Snapshot()})
	if merged.Count != 3 {
		t.Fatalf("count = %d, want 3", merged.Count)
	}
	if merged.Buckets[0] != 1 || merged.Buckets[1] != 2 {
		t.Fatalf("merged buckets = %v", merged.Buckets)
	}
	if merged.Average() != 18*time.Millisecond+666*time.Microsecond+666*time.Nanosecond {
		t.Fatalf("merged average = %s", merged.Average())
	}
}

func TestMergeHistogramSnapshotsEmpty(t *testing.T) {
	got := stats.MergeHistogramSnapshots(nil)
	if got.Count != 0 || len(got.Bounds) != 0 {
		t.Fatalf("empty merge = %+v", got)
	}
}
