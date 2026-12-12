package bench

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/testgen"
	"github.com/medivhc/tun-cake/internal/trace"
)

// SoakOptions controls a wall-clock-bounded, streaming run. Unlike Run, the
// packet stream is generated in bounded batches so a multi-minute run does not
// pre-allocate the whole packet set.
type SoakOptions struct {
	// Duration is the minimum wall-clock time to keep feeding the engine.
	Duration time.Duration
	// Batch is the number of packets generated per chunk. Defaults to 4096.
	Batch int
	// MaxPackets stops early when > 0. It is a safety valve, not a rate limit.
	MaxPackets uint64
	// SampleEvery keeps 1 in N sojourn samples for latency percentiles.
	// Defaults to 4096 so a long run uses bounded memory.
	SampleEvery uint64
}

// MemoryStats captures process and Go heap behavior across a soak run. The
// start/end heap values are read after a runtime.GC so retained growth is
// visible; the total-allocation delta is allocation churn.
type MemoryStats struct {
	HeapAllocStart  uint64        `json:"heap_alloc_start_bytes"`
	HeapAllocEnd    uint64        `json:"heap_alloc_end_bytes"`
	HeapInuseEnd    uint64        `json:"heap_inuse_end_bytes"`
	TotalAllocDelta uint64        `json:"total_alloc_delta_bytes"`
	MallocsDelta    uint64        `json:"mallocs_delta"`
	FreesDelta      uint64        `json:"frees_delta"`
	NumGC           uint32        `json:"num_gc"`
	PauseTotal      time.Duration `json:"gc_pause_total_ns"`
	RSSStart        uint64        `json:"rss_start_bytes"`
	RSSEnd          uint64        `json:"rss_end_bytes"`
	RSSHighWater    uint64        `json:"rss_high_water_bytes"`
}

// SoakResult embeds the ordinary Result and adds the wall-clock window and
// memory/GC deltas for the run.
type SoakResult struct {
	Result
	Duration  time.Duration `json:"duration_ns"`
	Processed uint64        `json:"processed_packets"`
	Memory    MemoryStats   `json:"memory"`
}

// RunSoak feeds one Engine for at least opts.Duration of wall time. Arrival
// spacing still comes from the virtual clock, so throughput and scheduler
// behavior stay deterministic; wall time only bounds how long we keep going.
// Packet payloads are pre-built per flow/size pair and reused, so the measured
// path is the engine rather than the generator.
func RunSoak(profile Profile, cfg config.Config, opts SoakOptions) (SoakResult, error) {
	if err := profile.Validate(); err != nil {
		return SoakResult{}, err
	}
	if opts.Duration <= 0 {
		return SoakResult{}, fmt.Errorf("bench: soak duration must be > 0")
	}
	if opts.Batch <= 0 {
		opts.Batch = 4096
	}
	if opts.SampleEvery == 0 {
		opts.SampleEvery = 4096
	}
	if opts.MaxPackets > 0 && uint64(opts.Batch) > opts.MaxPackets {
		opts.Batch = int(opts.MaxPackets)
	}

	sizes := profile.EffectiveSizes()
	flows := profile.Flows
	if flows <= 0 {
		return SoakResult{}, fmt.Errorf("bench: soak needs at least one flow")
	}

	// Reuse one immutable packet per (flow, size). BuildIPv4 is deterministic,
	// and the engine copies bytes into its own buffers on enqueue.
	payload := make([][][]byte, flows)
	for f := 0; f < flows; f++ {
		spec := profile.FlowFor(f)
		payload[f] = make([][]byte, len(sizes))
		for si, size := range sizes {
			payload[f][si] = testgen.BuildIPv4(spec, size, f)
		}
	}

	clk := clock.NewVirtualClock(profile.Start)
	eng, err := engine.New(cfg, clk, trace.Noop{})
	if err != nil {
		return SoakResult{}, err
	}
	pool := pkt.NewPool(65535)

	res := SoakResult{Result: Result{
		Mode:    "soak",
		Profile: profile.Name,
		Flows:   flows,
		Sizes:   append([]int(nil), sizes...),
		Pattern: profile.Pattern.String(),
	}}

	runtime.GC()
	var memStart runtime.MemStats
	runtime.ReadMemStats(&memStart)
	rssStart := readRSS()

	var lat latencyCollector
	sampled := uint64(0)
	start := time.Now()
	nextAt := profile.Start
	seq := 0
	processed := uint64(0)
	var rng *rand.Rand
	if profile.Pattern == Poisson {
		rng = rand.New(rand.NewSource(int64(profile.Seed)))
	}
	batch := make([]Packet, opts.Batch)

	for time.Since(start) < opts.Duration {
		if opts.MaxPackets > 0 && processed >= opts.MaxPackets {
			break
		}
		count := opts.Batch
		if opts.MaxPackets > 0 && processed+uint64(count) > opts.MaxPackets {
			count = int(opts.MaxPackets - processed)
		}
		if count <= 0 {
			break
		}

		chunk := batch[:count]
		for i := 0; i < count; i++ {
			if seq > 0 {
				if profile.Pattern == Poisson {
					u := rng.Float64()
					for u == 0 {
						u = rng.Float64()
					}
					gap := time.Duration(-math.Log(1-u) * float64(profile.Interval))
					if gap < 0 {
						gap = 0
					}
					nextAt += clock.Timestamp(gap)
				} else {
					nextAt += clock.Timestamp(profile.Interval)
				}
			}
			flow := seq % flows
			data := payload[flow][seq%len(sizes)]
			chunk[i] = Packet{At: nextAt, Flow: flow, Len: len(data), Data: data}
			seq++
		}

		if err := drainBatch(eng, clk, pool, chunk, &res.Result, &lat, &sampled, opts.SampleEvery); err != nil {
			return res, err
		}
		processed += uint64(count)
	}

	res.RunWall = time.Since(start)
	res.Duration = res.RunWall
	res.VirtualSpan = time.Duration(clk.Now() - profile.Start)
	res.Latency = lat.stats()
	res.Snapshot = eng.Snapshot()
	res.finish()

	runtime.GC()
	var memEnd runtime.MemStats
	runtime.ReadMemStats(&memEnd)
	rssEnd, rssHWM := readRSSWithHWM()
	if rssStart == 0 {
		rssStart = rssEnd
	}
	res.Processed = processed
	res.Memory = MemoryStats{
		HeapAllocStart:  memStart.HeapAlloc,
		HeapAllocEnd:    memEnd.HeapAlloc,
		HeapInuseEnd:    memEnd.HeapInuse,
		TotalAllocDelta: memEnd.TotalAlloc - memStart.TotalAlloc,
		MallocsDelta:    memEnd.Mallocs - memStart.Mallocs,
		FreesDelta:      memEnd.Frees - memStart.Frees,
		NumGC:           memEnd.NumGC - memStart.NumGC,
		PauseTotal:      time.Duration(memEnd.PauseTotalNs - memStart.PauseTotalNs),
		RSSStart:        rssStart,
		RSSEnd:          rssEnd,
		RSSHighWater:    rssHWM,
	}
	return res, nil
}

func drainBatch(eng *engine.Engine, clk *clock.VirtualClock, pool *pkt.Pool, packets []Packet, res *Result, lat *latencyCollector, sampled *uint64, every uint64) error {
	next := 0
	stalls := 0
	res.Packets += len(packets)
	for next < len(packets) || eng.QueueLen() > 0 {
		now := clk.Now()
		progressed := false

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

		before := eng.QueueLen()
		for {
			b, err := eng.Dequeue(now)
			if err != nil {
				return err
			}
			if b == nil {
				break
			}
			res.Delivered++
			res.Bytes += uint64(b.Len)
			*sampled = *sampled + 1
			if every <= 1 || *sampled%every == 0 {
				lat.add(time.Duration(now - b.EnqueueTS))
			}
			pool.Put(b)
			progressed = true
		}
		if eng.QueueLen() < before {
			progressed = true
		}

		if next >= len(packets) && eng.QueueLen() == 0 {
			break
		}

		cand := clock.Never
		if next < len(packets) && packets[next].At > now {
			cand = packets[next].At
		}
		if dl, ok := eng.NextDeadline(now); ok && dl > now && dl < cand {
			cand = dl
		}
		if cand == clock.Never {
			if progressed {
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
				return fmt.Errorf("bench: soak made no progress at %d ns", now)
			}
		}
	}
	return nil
}

func readRSS() uint64 {
	rss, _ := readRSSWithHWM()
	return rss
}

// readRSSWithHWM reads VmRSS and VmHWM from /proc/self/status. It returns zeros
// on platforms without procfs so the benchmark still runs in containers.
func readRSSWithHWM() (rss, hwm uint64) {
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0, 0
	}
	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		v, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		switch fields[0] {
		case "VmRSS:":
			rss = v * 1024
		case "VmHWM:":
			hwm = v * 1024
		}
	}
	return rss, hwm
}
