// Command tun-cake-bench drives the synthetic traffic harness and prints pps
// numbers for a tun-cake Engine. It never opens a TUN device and never uses the
// wall clock inside the engine (VirtualClock), so it is safe in CI.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"strconv"
	"strings"
	"time"

	"github.com/medivhc/tun-cake/bench"
	"github.com/medivhc/tun-cake/internal/config"
)

func main() {
	var (
		mode     = flag.String("mode", "engine", "workload: engine|noop|empty|ackfilter|rttadaptive|connsweep|multiclient|soak")
		packets  = flag.Int("n", 100000, "number of synthetic packets")
		flows    = flag.Int("flows", 100, "number of flows (1..65535)")
		connsRaw = flag.String("conns", "1,8,64,256", "comma-separated connection counts (connsweep mode)")
		sizesRaw = flag.String("sizes", "64,512,1500", "comma-separated packet sizes")
		size     = flag.Int("size", 512, "single packet size for -mode=noop")
		pattern  = flag.String("pattern", "cbr", "arrival pattern: cbr|poisson")
		dscpsRaw = flag.String("dscps", "", "comma-separated per-flow DSCP cycle (overrides the default)")
		interval = flag.Duration("interval", 100*time.Microsecond, "mean inter-arrival (cbr/poisson)")
		burst    = flag.Int("burst", 0, "packets per burst (cbr only)")
		burstGap = flag.Duration("burst-gap", 0, "gap between bursts (0 = interval)")
		seed     = flag.Uint64("seed", 12345, "generator/hash seed")

		rate   = flag.Uint64("rate", 0, "shaping rate in bit/s (0 = unlimited)")
		flow   = flag.String("flow", "triple", "flow isolation mode")
		tin    = flag.String("tin", "besteffort", "tin layout")
		mtu    = flag.Int("mtu", 1500, "MTU used for derived values")
		ecn    = flag.Bool("ecn", true, "enable ECN")
		limit  = flag.Int("limit", 10240, "hard packet limit")
		batch  = flag.Int("batch", 64, "runner batch size")
		target = flag.Duration("target", config.Default().Target, "Cobalt target sojourn (1h disables AQM drops)")
		aqmIv  = flag.Duration("aqm-interval", config.Default().Interval, "Cobalt interval")
		repeat = flag.Int("repeat", 1, "run the workload N times")
		asJSON = flag.Bool("json", false, "print machine-readable JSON")

		ackMode    = flag.String("ack-filter", "filter", "ACK filter mode: none|filter|aggressive")
		ackCount   = flag.Int("ack-acks", 100, "pure ACKs queued ahead of data (ackfilter mode)")
		ackData    = flag.Int("ack-data", 20, "data packets (ackfilter mode)")
		ackPayload = flag.Int("ack-payload", 260, "TCP payload bytes per data packet (ackfilter mode)")
		ackHorizon = flag.Duration("ack-horizon", 2*time.Second, "virtual deadline (ackfilter mode)")

		rttBursts   = flag.Int("rtt-bursts", 8, "bursts (rttadaptive mode)")
		rttBurst    = flag.Int("rtt-burst-packets", 200, "packets per flow per burst (rttadaptive mode)")
		rttPeriod   = flag.Duration("rtt-period", 200*time.Millisecond, "burst period (rttadaptive mode)")
		rttHorizon  = flag.Duration("rtt-horizon", 8*time.Second, "virtual deadline (rttadaptive mode)")
		rttAdaptive = flag.Bool("rtt-auto", true, "run the adaptive controller (rttadaptive mode)")

		clientsRaw = flag.String("clients", "1,4,2", "comma-separated connection count per concurrent client (multiclient mode)")
		soakFor    = flag.Duration("duration", 0, "wall-clock soak duration, e.g. 5m (soak mode)")
		soakBatch  = flag.Int("soak-batch", 4096, "packets generated per soak chunk")
		maxPackets = flag.Uint64("max-packets", 0, "optional soak packet cap (0 = duration only)")
		sampleEach = flag.Uint64("soak-sample", 4096, "keep 1 in N sojourn samples during soak")

		cpuProfile = flag.String("cpuprofile", "", "write a CPU profile to this file")
		memProfile = flag.String("memprofile", "", "write a heap profile to this file")
	)
	flag.Parse()

	cfg := config.Default()
	cfg.RateBits = *rate
	cfg.Seed = *seed
	cfg.MTU = *mtu
	cfg.ECN = *ecn
	cfg.Limit = *limit
	cfg.BatchSize = *batch
	cfg.Target = *target
	cfg.Interval = *aqmIv

	fm, err := config.ParseFlowMode(*flow)
	if err != nil {
		fail("%v", err)
	}
	cfg.FlowMode = fm
	tm, err := config.ParseTinMode(*tin)
	if err != nil {
		fail("%v", err)
	}
	cfg.TinMode = tm
	if err := cfg.Validate(); err != nil {
		fail("%v", err)
	}

	pat, err := bench.ParsePattern(*pattern)
	if err != nil {
		fail("%v", err)
	}
	sizes, err := parseSizes(*sizesRaw)
	if err != nil {
		fail("%v", err)
	}
	dscps, err := parseDSCPs(*dscpsRaw)
	if err != nil {
		fail("%v", err)
	}

	stopCPU := startCPUProfile(*cpuProfile)
	defer func() {
		stopCPU()
		writeHeapProfile(*memProfile)
	}()

	if *mode == "ackfilter" {
		afm, err := config.ParseACKFilterMode(*ackMode)
		if err != nil {
			fail("%v", err)
		}
		obs, err := bench.RunACKFilterScenario(afm, *ackCount, *ackData, *ackPayload, *rate, *ackHorizon)
		if err != nil {
			fail("%v", err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(obs); err != nil {
				fail("%v", err)
			}
			return
		}
		fmt.Printf("mode=ackfilter ack_filter=%s acks=%d data=%d queued=%d\n",
			obs.Mode, obs.ACKs, obs.DataPackets, obs.Queued)
		fmt.Printf("  delivered: data=%d packets/%d bytes acks=%d\n",
			obs.DeliveredDataPackets, obs.DeliveredDataBytes, obs.DeliveredACKs)
		fmt.Printf("  drops: ack=%d/%d bytes total=%d\n", obs.AckDrops, obs.AckDropBytes, obs.Drops)
		fmt.Printf("  virtual=%s wall=%s data_sojourn_p99=%s\n",
			obs.VirtualSpan, obs.Wall, obs.DataSojournP99)
		return
	}

	if *mode == "rttadaptive" {
		obs, err := bench.RunRTTAdaptiveScenario(*rttAdaptive, *flows, *rttBurst, *rttBursts, *size, *rate, *rttPeriod, *rttHorizon)
		if err != nil {
			fail("%v", err)
		}
		if *asJSON {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(obs); err != nil {
				fail("%v", err)
			}
			return
		}
		fmt.Printf("mode=rttadaptive policy=%s flows=%d bursts=%d packets/burst=%d\n",
			obs.Mode, obs.Flows, obs.Bursts, obs.PacketsPerBurst)
		fmt.Printf("  delivered=%d packets/%d bytes offered=%d\n",
			obs.DeliveredPackets, obs.DeliveredBytes, obs.OfferedBytes)
		fmt.Printf("  drops=%d buffer_drops=%d\n", obs.Drops, obs.BufferDrops)
		fmt.Printf("  sojourn: avg=%s p50=%s p99=%s peak=%s\n",
			obs.AvgSojourn, obs.P50Sojourn, obs.P99Sojourn, obs.PeakSojourn)
		fmt.Printf("  cobalt: target=%s interval=%s base_delay=%s\n",
			obs.Target, obs.Interval, obs.BaseDelay)
		fmt.Printf("  virtual=%s wall=%s\n", obs.VirtualSpan, obs.Wall)
		return
	}

	if *mode == "connsweep" {
		levels, err := bench.ParseConnections(*connsRaw)
		if err != nil {
			fail("%v", err)
		}
		var results []bench.ConcurrencyResult
		for i := 0; i < *repeat; i++ {
			for _, conns := range levels {
				profile := bench.Profile{
					Name:       fmt.Sprintf("connections-%d", conns),
					Packets:    *packets,
					Flows:      conns,
					Sizes:      sizes,
					Pattern:    pat,
					Interval:   *interval,
					Seed:       *seed,
					Burst:      *burst,
					BurstGap:   *burstGap,
					MixedProto: true,
					DSCPs:      dscps,
					ECT:        cfg.ECN,
				}
				if *burst > 0 && *burstGap <= 0 {
					profile.BurstGap = *interval
				}
				res, err := bench.RunConcurrency(profile, cfg)
				if err != nil {
					fail("%v", err)
				}
				results = append(results, res)
				// Each point builds a fresh pool; collect before the next
				// connection count so a long sweep does not retain all of
				// them (the pool's 64 KiB buffers dominate RSS). FreeOSMemory
				// also returns them to the OS, keeping sequential points from
				// paying GC cost during the next measurement.
				debug.FreeOSMemory()
			}
		}
		if *asJSON {
			encode(resultOrSlice(results))
			return
		}
		for i, res := range results {
			if len(results) > 1 {
				fmt.Printf("run=%d\n", i+1)
			}
			printConcurrency(res)
		}
		return
	}

	if *mode == "multiclient" {
		conns, err := parseClients(*clientsRaw)
		if err != nil {
			fail("%v", err)
		}
		profile := bench.MultiClientProfile{
			Name:     "multiclient",
			Clients:  conns,
			Packets:  *packets,
			Sizes:    sizes,
			Pattern:  pat,
			Interval: *interval,
			Burst:    *burst,
			BurstGap: *burstGap,
			Seed:     *seed,
			ECT:      cfg.ECN,
		}
		var results []bench.MultiClientResult
		for i := 0; i < *repeat; i++ {
			res, err := bench.RunMultiClient(profile, cfg)
			if err != nil {
				fail("%v", err)
			}
			results = append(results, res)
		}
		if *asJSON {
			encode(resultOrSlice(results))
			return
		}
		for i, res := range results {
			if len(results) > 1 {
				fmt.Printf("run=%d\n", i+1)
			}
			printMultiClient(res)
		}
		return
	}

	if *mode == "soak" {
		if *soakFor <= 0 {
			fail("-mode=soak needs -duration (e.g. -duration 5m)")
		}
		profile := bench.Profile{
			Name:     "soak",
			Flows:    *flows,
			Sizes:    sizes,
			Pattern:  pat,
			Interval: *interval,
			Seed:     *seed,
			Burst:    *burst,
			BurstGap: *burstGap,
			ECT:      cfg.ECN,
		}
		var results []bench.SoakResult
		for i := 0; i < *repeat; i++ {
			res, err := bench.RunSoak(profile, cfg, bench.SoakOptions{
				Duration:    *soakFor,
				Batch:       *soakBatch,
				MaxPackets:  *maxPackets,
				SampleEvery: *sampleEach,
			})
			if err != nil {
				fail("%v", err)
			}
			results = append(results, res)
		}
		if *asJSON {
			encode(resultOrSlice(results))
			return
		}
		for i, res := range results {
			if len(results) > 1 {
				fmt.Printf("run=%d\n", i+1)
			}
			printSoak(res)
		}
		return
	}

	var results []bench.Result
	for i := 0; i < *repeat; i++ {
		var res bench.Result
		switch *mode {
		case "noop", "baseline":
			res, err = bench.RunNoop(*packets, *size)
		case "empty":
			res, err = bench.RunEmpty(cfg)
		case "engine":
			profile := bench.Profile{
				Name:       "synthetic",
				Packets:    *packets,
				Flows:      *flows,
				Sizes:      sizes,
				Pattern:    pat,
				Interval:   *interval,
				Seed:       *seed,
				Burst:      *burst,
				BurstGap:   *burstGap,
				MixedProto: true,
				DSCPs:      dscps,
				ECT:        cfg.ECN,
			}
			if *burst > 0 && *burstGap <= 0 {
				profile.BurstGap = *interval
			}
			res, err = bench.Run(profile, cfg)
		default:
			fail("unknown -mode %q (want engine|noop|empty)", *mode)
		}
		if err != nil {
			fail("%v", err)
		}
		results = append(results, res)
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if len(results) == 1 {
			if err := enc.Encode(results[0]); err != nil {
				fail("%v", err)
			}
		} else {
			if err := enc.Encode(results); err != nil {
				fail("%v", err)
			}
		}
		return
	}
	for i, res := range results {
		if len(results) > 1 {
			fmt.Printf("run=%d\n", i+1)
		}
		printResult(res)
	}
}

func parseSizes(s string) ([]int, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("bench: bad size %q", p)
		}
		out = append(out, n)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("bench: no sizes parsed from %q", s)
	}
	return out, nil
}

func parseDSCPs(s string) ([]uint8, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	out := make([]uint8, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || n > 63 {
			return nil, fmt.Errorf("bench: bad DSCP %q (want 0..63)", p)
		}
		out = append(out, uint8(n))
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("bench: no DSCPs parsed from %q", s)
	}
	return out, nil
}

func printResult(r bench.Result) {
	fmt.Printf("mode=%s profile=%s packets=%d flows=%d sizes=%v pattern=%s\n",
		r.Mode, r.Profile, r.Packets, r.Flows, r.Sizes, r.Pattern)
	fmt.Printf("  enqueued=%d delivered=%d dropped=%d bytes=%d\n",
		r.Enqueued, r.Delivered, r.Dropped, r.Bytes)
	fmt.Printf("  generate=%s run=%s virtual=%s\n",
		r.GenerateWall, r.RunWall, r.VirtualSpan)
	fmt.Printf("  delivered_pps=%.0f offered_pps=%.0f virtual_pps=%.0f throughput_MBps=%.2f\n",
		r.PPS, r.OfferedPPS, r.VirtualPPS, r.MBps)
	if l := r.Latency; l.Samples > 0 {
		fmt.Printf("  sojourn: p50=%s p90=%s p99=%s max=%s mean=%s\n",
			l.P50, l.P90, l.P99, l.Max, l.Mean)
		fmt.Printf("  jitter:  mean=%s p50=%s p99=%s std=%s\n",
			l.JitterMean, l.JitterP50, l.JitterP99, l.JitterStd)
	}
	if g := r.Snapshot.Global; g.Packets != 0 || g.Drops != 0 {
		fmt.Printf("  engine: packets=%d drops=%d ecn_marks=%d ingress_drops=%d\n",
			g.Packets, g.Drops, g.ECNMarks, g.IngressDrops)
	}
	if len(r.Snapshot.Tins) > 1 {
		for i, t := range r.Snapshot.Tins {
			fmt.Printf("  tin=%d sent=%d/%dB dropped=%d ecn=%d active=%d/%d target=%s interval=%s\n",
				i, t.SentPackets, t.SentBytes, t.Dropped, t.ECNMarked,
				t.ActiveSparse, t.ActiveBulk, t.Target, t.Interval)
		}
	}
}

func printConcurrency(r bench.ConcurrencyResult) {
	printResult(r.Result)
	fmt.Printf("  connections=%d fairness_min_max=%.4f service_ratio=%.4f..%.4f\n",
		r.Connections, r.Fairness, r.MinService, r.MaxService)
}

func parseClients(s string) ([]bench.ClientSpec, error) {
	if strings.TrimSpace(s) == "" {
		return nil, fmt.Errorf("bench: -clients is empty")
	}
	parts := strings.Split(s, ",")
	out := make([]bench.ClientSpec, 0, len(parts))
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil || n <= 0 {
			return nil, fmt.Errorf("bench: bad client fan-out %q (want >0)", p)
		}
		out = append(out, bench.ClientSpec{Name: fmt.Sprintf("client-%d", i+1), Conns: n})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("bench: no clients parsed from %q", s)
	}
	return out, nil
}

func resultOrSlice[T any](v []T) any {
	if len(v) == 1 {
		return v[0]
	}
	return v
}

func encode(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fail("%v", err)
	}
}

func printMultiClient(r bench.MultiClientResult) {
	printResult(r.Result)
	fmt.Printf("  fairness_min_max=%.4f\n", r.Fairness)
	for _, c := range r.Clients {
		fmt.Printf("  client=%s conns=%d offered=%d/%dB delivered=%d/%dB\n",
			c.Name, c.Conns, c.OfferedPackets, c.OfferedBytes,
			c.DeliveredPackets, c.DeliveredBytes)
	}
}

func printSoak(r bench.SoakResult) {
	printResult(r.Result)
	m := r.Memory
	fmt.Printf("  soak: duration=%s processed=%d\n", r.Duration, r.Processed)
	fmt.Printf("  memory: heap_start=%dB heap_end=%dB total_alloc_delta=%dB mallocs_delta=%d frees_delta=%d\n",
		m.HeapAllocStart, m.HeapAllocEnd, m.TotalAllocDelta, m.MallocsDelta, m.FreesDelta)
	fmt.Printf("  memory: rss_start=%dB rss_end=%dB rss_hwm=%dB gc=%d pause_total=%s\n",
		m.RSSStart, m.RSSEnd, m.RSSHighWater, m.NumGC, m.PauseTotal)
}

func startCPUProfile(path string) func() {
	if path == "" {
		return func() {}
	}
	f, err := os.Create(path)
	if err != nil {
		fail("cpuprofile: %v", err)
	}
	if err := pprof.StartCPUProfile(f); err != nil {
		f.Close()
		fail("cpuprofile: %v", err)
	}
	return func() {
		pprof.StopCPUProfile()
		if err := f.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "tun-cake-bench: cpuprofile close: %v\n", err)
		}
	}
}

func writeHeapProfile(path string) {
	if path == "" {
		return
	}
	runtime.GC()
	f, err := os.Create(path)
	if err != nil {
		fail("memprofile: %v", err)
	}
	if err := pprof.WriteHeapProfile(f); err != nil {
		f.Close()
		fail("memprofile: %v", err)
	}
	if err := f.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "tun-cake-bench: memprofile close: %v\n", err)
	}
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "tun-cake-bench: "+format+"\n", args...)
	os.Exit(1)
}
