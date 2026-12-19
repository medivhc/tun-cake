package bench

import (
	"os"
	"strconv"
	"testing"
	"time"
)

// TestPerfRegressionBudget is a coarse, wall-clock regression gate for the hot
// in-memory paths. It is deliberately not a benchmark replacement: the budgets
// leave 7–10x headroom over the P19 main baseline so shared CI hosts stay
// green, while a lost zero-allocation property or an order-of-magnitude slowdown
// fails fast.
//
// Slow or heavily loaded CI can widen every budget with
// TUNCAKE_BENCH_BUDGET_SCALE=2 (or higher). The test is skipped by -short.
func TestPerfRegressionBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("performance budget skipped in -short mode")
	}

	scale := 1.0
	if raw := os.Getenv("TUNCAKE_BENCH_BUDGET_SCALE"); raw != "" {
		parsed, err := strconv.ParseFloat(raw, 64)
		if err != nil || parsed <= 0 {
			t.Fatalf("TUNCAKE_BENCH_BUDGET_SCALE=%q: want a positive number", raw)
		}
		scale = parsed
	}

	noopStep := func(size int) func() (func() error, func(), error) {
		return func() (func() error, func(), error) { return newNoopWorkload(size).step, nil, nil }
	}
	engineStep := func(flows, size int) func() (func() error, func(), error) {
		return func() (func() error, func(), error) {
			w, err := newEngineWorkload(flows, size)
			if err != nil {
				return nil, nil, err
			}
			return w.step, nil, nil
		}
	}
	classifyStep := func() (func() error, func(), error) {
		w := newClassifyWorkload()
		return w.step, nil, nil
	}
	traceStep := func(flows, size, capacity int) func() (func() error, func(), error) {
		return func() (func() error, func(), error) {
			w, tr, err := newTracedEngineWorkload(flows, size, capacity)
			if err != nil {
				return nil, nil, err
			}
			cleanup := func() {
				if tr != nil {
					_ = tr.Close()
				}
			}
			return w.step, cleanup, nil
		}
	}

	cases := []struct {
		name       string
		maxNS      float64
		iterations int
		newStep    func() (func() error, func(), error)
	}{
		{"noop/64B", 250, 200_000, noopStep(64)},
		{"noop/1500B", 350, 200_000, noopStep(1500)},
		{"engine/1flow/64B", 2500, 100_000, engineStep(1, 64)},
		{"engine/100flows/1500B", 3000, 100_000, engineStep(100, 1500)},
		{"engine/256conns/1500B", 3500, 100_000, engineStep(256, 1500)},
		{"parse-classify/1500B", 1500, 200_000, classifyStep},
		{"engine/100flows/1500B+trace/32768", 6000, 100_000, traceStep(100, 1500, 32768)},
		{"engine/100flows/1500B+trace/65536", 6000, 100_000, traceStep(100, 1500, 65536)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			step, cleanup, err := tc.newStep()
			if err != nil {
				t.Fatal(err)
			}
			if cleanup != nil {
				defer cleanup()
			}
			if step == nil {
				t.Fatal("workload returned a nil step")
			}

			for i := 0; i < tc.iterations/10; i++ {
				if err := step(); err != nil {
					t.Fatalf("warmup: %v", err)
				}
			}

			var allocErr error
			if allocs := testing.AllocsPerRun(100, func() {
				if allocErr == nil {
					allocErr = step()
				}
			}); allocs != 0 {
				t.Fatalf("allocs/op = %.1f, want 0 (zero-allocation contract)", allocs)
			}
			if allocErr != nil {
				t.Fatalf("allocation probe: %v", allocErr)
			}

			if raceEnabled {
				t.Logf("%d ops: zero allocations verified; skipping wall-clock budget under -race", tc.iterations)
				return
			}

			best := 0.0
			for round := 0; round < 3; round++ {
				var stepErr error
				start := time.Now()
				for i := 0; i < tc.iterations; i++ {
					if stepErr = step(); stepErr != nil {
						break
					}
				}
				elapsed := time.Since(start)
				if stepErr != nil {
					t.Fatalf("timed round %d: %v", round, stepErr)
				}
				nsPerOp := float64(elapsed.Nanoseconds()) / float64(tc.iterations)
				if best == 0 || nsPerOp < best {
					best = nsPerOp
				}
			}

			budget := tc.maxNS * scale
			t.Logf("%.1f ns/op (budget %.0f, best of 3, %d ops/round)", best, budget, tc.iterations)
			if best > budget {
				t.Fatalf("%.1f ns/op exceeds %.0f ns/op budget; set TUNCAKE_BENCH_BUDGET_SCALE to widen on slow hosts",
					best, budget)
			}
		})
	}
}
