package stats

import "time"

// RTTBounds is the default latency histogram used for the packet RTT proxy.
// The proxy is measured inside the engine as enqueue-to-dequeue sojourn; it is
// not an end-to-end TCP RTT sample. Bounds cover 100us..5s, which spans both
// an unloaded shaper and a heavily backlogged queue.
var RTTBounds = []time.Duration{
	100 * time.Microsecond,
	250 * time.Microsecond,
	500 * time.Microsecond,
	time.Millisecond,
	2 * time.Millisecond,
	5 * time.Millisecond,
	10 * time.Millisecond,
	20 * time.Millisecond,
	50 * time.Millisecond,
	100 * time.Millisecond,
	200 * time.Millisecond,
	500 * time.Millisecond,
	time.Second,
	2 * time.Second,
	5 * time.Second,
}

// HistogramSnapshot is an immutable, cumulative histogram view. Buckets[i] is
// the count at or below Bounds[i]; the implicit +Inf bucket equals Count.
type HistogramSnapshot struct {
	Bounds  []time.Duration `json:"bounds_ns,omitempty"`
	Buckets []uint64        `json:"buckets,omitempty"`
	SumNS   uint64          `json:"sum_ns"`
	Count   uint64          `json:"count"`
}

// Average returns the observed mean, or zero when no samples exist.
func (h HistogramSnapshot) Average() time.Duration {
	if h.Count == 0 {
		return 0
	}
	return time.Duration(h.SumNS / h.Count)
}

// Histogram is a fixed-bucket latency histogram. It is intentionally
// allocation-free on Observe and owned by the engine goroutine; snapshots copy
// the cumulative counts before publishing.
type Histogram struct {
	bounds  []time.Duration
	counts  []uint64
	sumNS   uint64
	samples uint64
}

// NewHistogram builds a histogram with explicit upper bounds.
func NewHistogram(bounds []time.Duration) Histogram {
	b := append([]time.Duration(nil), bounds...)
	return Histogram{bounds: b, counts: make([]uint64, len(b))}
}

// NewRTTHistogram uses RTTBounds.
func NewRTTHistogram() Histogram { return NewHistogram(RTTBounds) }

// Observe records one duration. Negative values are clamped to zero.
func (h *Histogram) Observe(d time.Duration) {
	if d < 0 {
		d = 0
	}
	h.samples++
	h.sumNS += uint64(d)
	for i, bound := range h.bounds {
		if d <= bound {
			h.counts[i]++
			return
		}
	}
}

// Snapshot returns cumulative bucket counts plus sum/count.
func (h *Histogram) Snapshot() HistogramSnapshot {
	out := HistogramSnapshot{
		Bounds:  append([]time.Duration(nil), h.bounds...),
		Buckets: make([]uint64, len(h.counts)),
		SumNS:   h.sumNS,
		Count:   h.samples,
	}
	var cumulative uint64
	for i, c := range h.counts {
		cumulative += c
		out.Buckets[i] = cumulative
	}
	return out
}

// MergeHistogramSnapshots sums per-tin histograms into one global snapshot.
// All inputs are expected to share the same bounds; the first non-empty
// histogram supplies them.
func MergeHistogramSnapshots(in []HistogramSnapshot) HistogramSnapshot {
	var out HistogramSnapshot
	for _, h := range in {
		if len(h.Bounds) == 0 {
			continue
		}
		if len(out.Bounds) == 0 {
			out.Bounds = append([]time.Duration(nil), h.Bounds...)
			out.Buckets = make([]uint64, len(h.Buckets))
		}
		out.SumNS += h.SumNS
		out.Count += h.Count
		for i := range out.Buckets {
			if i < len(h.Buckets) {
				out.Buckets[i] += h.Buckets[i]
			}
		}
	}
	return out
}
