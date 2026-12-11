package bench

import (
	"fmt"
	"math"
	"net/netip"
	"sort"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/stats"
	"github.com/medivhc/tun-cake/internal/trace"
)

// SinkFunc observes a delivered packet. The harness recycles the buffer after
// the callback returns; copy the bytes if they must outlive it.
type SinkFunc func(*pkt.Buffer)

// LatencyStats summarizes in-engine sojourn (enqueue -> dequeue). Jitter is
// packet delay variation: |sojourn_i - sojourn_{i-1}| over delivered packets.
// Percentiles use the nearest-rank method. These are virtual-clock scheduler
// numbers, not OS timer/GC jitter.
type LatencyStats struct {
	Samples    int
	Mean       time.Duration
	P50        time.Duration
	P90        time.Duration
	P99        time.Duration
	Max        time.Duration
	JitterMean time.Duration
	JitterP50  time.Duration
	JitterP99  time.Duration
	JitterStd  time.Duration
}

// Result reports one harness run. PPS is delivered packets per wall-clock
// second; OfferedPPS counts every generated packet.
type Result struct {
	Mode         string
	Profile      string
	Packets      int
	Flows        int
	Sizes        []int
	Pattern      string
	Enqueued     uint64
	Delivered    uint64
	Dropped      uint64
	Bytes        uint64
	GenerateWall time.Duration
	RunWall      time.Duration
	VirtualSpan  time.Duration
	PPS          float64
	OfferedPPS   float64
	VirtualPPS   float64
	MBps         float64
	Latency      LatencyStats
	Snapshot     stats.Snapshot
}

// Run generates the profile (timed separately), then feeds it through a fresh
// Engine using a VirtualClock.
func Run(profile Profile, cfg config.Config) (Result, error) {
	genStart := time.Now()
	pkts, err := profile.Generate()
	if err != nil {
		return Result{}, err
	}
	genWall := time.Since(genStart)
	res, err := RunPackets(profile, pkts, cfg, nil)
	if err != nil {
		return res, err
	}
	res.GenerateWall = genWall
	return res, nil
}

// RunPackets drives an Engine with pre-generated packets. It follows the
// Runner's shape (enqueue everything due, then drain) but without goroutines or
// a real sink, so the measurement is the packet path itself.
func RunPackets(profile Profile, packets []Packet, cfg config.Config, sink SinkFunc) (Result, error) {
	if err := profile.Validate(); err != nil {
		return Result{}, err
	}
	startTs := profile.Start
	if len(packets) > 0 {
		startTs = packets[0].At
	}
	clk := clock.NewVirtualClock(startTs)
	eng, err := engine.New(cfg, clk, trace.Noop{})
	if err != nil {
		return Result{}, err
	}
	pool := pkt.NewPool(65535)

	res := Result{
		Mode:    "engine",
		Profile: profile.Name,
		Packets: len(packets),
		Flows:   profile.Flows,
		Sizes:   append([]int(nil), profile.EffectiveSizes()...),
		Pattern: profile.Pattern.String(),
	}
	var lat latencyCollector

	start := time.Now()
	next := 0
	stalls := 0

	for next < len(packets) || eng.QueueLen() > 0 {
		now := clk.Now()
		progressed := false

		// Enqueue every packet whose virtual arrival time has been reached.
		for next < len(packets) && packets[next].At <= now {
			b := pool.Get()
			b.SetData(packets[next].Data)
			r, err := eng.Enqueue(b, now)
			if err != nil || !r.Queued {
				pool.Put(b)
				res.Dropped++
			} else {
				res.Enqueued++
			}
			next++
			progressed = true
		}

		// Drain until the shaper says "not due".
		before := eng.QueueLen()
		for {
			b, err := eng.Dequeue(now)
			if err != nil {
				return res, err
			}
			if b == nil {
				break
			}
			if sink != nil {
				sink(b)
			}
			res.Delivered++
			res.Bytes += uint64(b.Len)
			lat.add(time.Duration(now - b.EnqueueTS))
			pool.Put(b)
			progressed = true
		}
		if eng.QueueLen() < before {
			// AQM drops are progress too, and may be all one Dequeue call did.
			progressed = true
		}

		if next >= len(packets) && eng.QueueLen() == 0 {
			break
		}

		// Advance to the next arrival or the next shaper deadline.
		cand := clock.Never
		if next < len(packets) && packets[next].At > now {
			cand = packets[next].At
		}
		if dl, ok := eng.NextDeadline(now); ok && dl > now && dl < cand {
			cand = dl
		}
		if cand == clock.Never {
			if progressed {
				// Try another pass at the same virtual instant.
				continue
			}
			if next < len(packets) {
				cand = packets[next].At
			}
			if cand <= now {
				cand = now + 1
			}
		}
		if cand <= now {
			cand = now + 1
		}
		clk.AdvanceTo(cand)
		if progressed {
			stalls = 0
		} else {
			stalls++
			if stalls > 1_000_000 {
				return res, fmt.Errorf("bench: no progress at %d ns (queued=%d, next=%d/%d)", now, eng.QueueLen(), next, len(packets))
			}
		}
	}

	res.RunWall = time.Since(start)
	res.VirtualSpan = time.Duration(clk.Now() - startTs)
	res.Latency = lat.stats()
	res.Snapshot = eng.Snapshot()
	res.finish()
	return res, nil
}

// RunNoop is the empty/baseline run: it exercises only the packet pool and the
// copy into a Buffer, without classification, queues, AQM or the shaper.
func RunNoop(packets, size int) (Result, error) {
	if packets < 0 || size < 40 || size > 65535 {
		return Result{}, fmt.Errorf("bench: invalid noop workload packets=%d size=%d", packets, size)
	}
	data := BuildIPv4(FlowSpec{
		Src:   netip.AddrFrom4([4]byte{10, 0, 0, 1}),
		Dst:   netip.AddrFrom4([4]byte{10, 0, 0, 2}),
		SPort: 1024,
		DPort: 443,
		Proto: 6,
		ECT:   true,
	}, size, 0)
	pool := pkt.NewPool(65535)

	start := time.Now()
	for i := 0; i < packets; i++ {
		b := pool.Get()
		b.SetData(data)
		pool.Put(b)
	}
	res := Result{
		Mode:      "noop",
		Profile:   "empty-baseline",
		Packets:   packets,
		Flows:     1,
		Sizes:     []int{size},
		Pattern:   "cbr",
		Delivered: uint64(packets),
		Bytes:     uint64(packets) * uint64(size),
		RunWall:   time.Since(start),
	}
	res.finish()
	return res, nil
}

// RunEmpty measures Engine construction and teardown with zero traffic. It is
// useful for separating fixed setup cost (flow tables, buffers) from pps.
func RunEmpty(cfg config.Config) (Result, error) {
	start := time.Now()
	eng, err := engine.New(cfg, clock.NewVirtualClock(0), trace.Noop{})
	if err != nil {
		return Result{}, err
	}
	res := Result{
		Mode:     "empty",
		Profile:  "empty-run",
		RunWall:  time.Since(start),
		Snapshot: eng.Snapshot(),
	}
	res.finish()
	return res, nil
}

func (r *Result) finish() {
	secs := r.RunWall.Seconds()
	if secs > 0 {
		r.PPS = float64(r.Delivered) / secs
		r.OfferedPPS = float64(r.Packets) / secs
		r.MBps = float64(r.Bytes) / 1e6 / secs
	}
	if r.VirtualSpan > 0 {
		r.VirtualPPS = float64(r.Delivered) / r.VirtualSpan.Seconds()
	}
}

type latencyCollector struct {
	sojourns []time.Duration
	jitters  []time.Duration
	prev     time.Duration
	havePrev bool
}

func (l *latencyCollector) add(s time.Duration) {
	l.sojourns = append(l.sojourns, s)
	if l.havePrev {
		d := s - l.prev
		if d < 0 {
			d = -d
		}
		l.jitters = append(l.jitters, d)
	}
	l.prev = s
	l.havePrev = true
}

func (l *latencyCollector) stats() LatencyStats {
	n := len(l.sojourns)
	if n == 0 {
		return LatencyStats{}
	}
	soj := append([]time.Duration(nil), l.sojourns...)
	sort.Slice(soj, func(i, j int) bool { return soj[i] < soj[j] })
	var sum float64
	for _, d := range soj {
		sum += float64(d)
	}
	out := LatencyStats{
		Samples: n,
		Mean:    time.Duration(sum / float64(n)),
		P50:     percentile(soj, 0.50),
		P90:     percentile(soj, 0.90),
		P99:     percentile(soj, 0.99),
		Max:     soj[n-1],
	}
	m := len(l.jitters)
	if m == 0 {
		return out
	}
	j := append([]time.Duration(nil), l.jitters...)
	sort.Slice(j, func(i, k int) bool { return j[i] < j[k] })
	var jsum float64
	for _, d := range j {
		jsum += float64(d)
	}
	jmean := jsum / float64(m)
	var variance float64
	for _, d := range j {
		delta := float64(d) - jmean
		variance += delta * delta
	}
	out.JitterMean = time.Duration(jmean)
	out.JitterP50 = percentile(j, 0.50)
	out.JitterP99 = percentile(j, 0.99)
	out.JitterStd = time.Duration(math.Sqrt(variance / float64(m)))
	return out
}

// percentile uses the nearest-rank method on a sorted slice.
func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	rank := int(math.Ceil(p*float64(len(sorted)))) - 1
	if rank < 0 {
		rank = 0
	}
	if rank >= len(sorted) {
		rank = len(sorted) - 1
	}
	return sorted[rank]
}
