package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP78V0506PerformanceCapacityContract pins the P78 V05-06 performance and
// capacity guard from docs/design/v05-m0.md §2.5/§5:
//
//   - the process default trace capacity stays 32768 and the startup cap is
//     1<<20, while 65536 is available explicitly;
//   - BenchmarkTraceHotPath covers trace off/on at 32768/65536 plus the
//     persist=true flush variant, and TestPerfRegressionBudget keeps the six
//     existing cases while adding trace 32768/65536 (budget 6000 ns/op) with a
//     zero-allocation assertion; TestTraceCapacityGuard covers pre/post-wrap
//     allocations, stats reconciliation and memory-only segments=0;
//   - docs/manual/observability.md §5 and docs/benchmarks.md §33 record the
//     360 B fixed slot and capacity/memory bounds (32768≈11.25 MiB,
//     65536≈22.5 MiB, cap 1<<20≈360 MiB) plus the `-trace-dir ""` memory-only
//     zero-disk/no-flush-goroutine lifecycle;
//   - the acceptance record and CHANGELOG / RELEASE / ROADMAP / known-issues /
//     acceptance and contract indexes stay aligned;
//   - the P78 record stays at 0.4.0 while the live source is 0.5.0/versionCode=8, and W7/A9/A10 stay
//     BLOCKED/NOT RUN/BLOCKED.
func TestP78V0506PerformanceCapacityContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p78-v05-06-performance-capacity.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P78", "V05-06", "p78-v05-06-performance-capacity", "p78-next", "57fbf0e", "0.4.0",
		"TestP78V0506PerformanceCapacityContract",
		"TestPerfRegressionBudget", "TestTraceCapacityGuard", "BenchmarkTraceHotPath",
		"32768", "65536", "1048576", "1<<20", "360 B",
		"11.25 MiB", "22.5 MiB", "360 MiB",
		"0 allocs/op", "0 B/op", `-trace-dir ""`, "仅内存", "flush goroutine",
		"+7.8%", ">10%", "W7/A9/A10", "BLOCKED", "NOT RUN",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	t.Run("capacity defaults and sources stay pinned", func(t *testing.T) {
		mainGo := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
		if !strings.Contains(mainGo, "defaultTraceCapacity = 32768") {
			t.Error("cmd/tun-cake/main.go is missing defaultTraceCapacity = 32768")
		}
		if !regexp.MustCompile(`maxTraceCapacity\s*=\s*1 << 20`).MatchString(mainGo) {
			t.Error("cmd/tun-cake/main.go is missing maxTraceCapacity = 1 << 20")
		}

		benchTrace := readContractText(t, filepath.Join("bench", "trace_test.go"))
		for _, want := range []string{
			"func BenchmarkTraceHotPath",
			"func TestTraceCapacityGuard",
			`"off"`,
			`"on/capacity=32768"`,
			`"on/capacity=65536"`,
			`"on/capacity=32768/flush"`,
			"ReportAllocs",
			"AllocsPerRun(1000",
			"want 0",
			"32768", "65536",
		} {
			if !strings.Contains(benchTrace, want) {
				t.Errorf("bench/trace_test.go is missing %q", want)
			}
		}

		benchRegression := readContractText(t, filepath.Join("bench", "regression_test.go"))
		for _, want := range []string{
			"func TestPerfRegressionBudget",
			`"noop/64B", 250`,
			`"noop/1500B", 350`,
			`"engine/1flow/64B", 2500`,
			`"engine/100flows/1500B", 3000`,
			`"engine/256conns/1500B", 3500`,
			`"parse-classify/1500B", 1500`,
			`"engine/100flows/1500B+trace/32768", 6000`,
			`"engine/100flows/1500B+trace/65536", 6000`,
			"AllocsPerRun(100",
			"want 0",
		} {
			if !strings.Contains(benchRegression, want) {
				t.Errorf("bench/regression_test.go is missing %q", want)
			}
		}

		traceTest := readContractText(t, filepath.Join("internal", "trace", "trace_test.go"))
		if !strings.Contains(traceTest, "TestRecorderClonesConnSnapshot") {
			t.Error("internal/trace/trace_test.go is missing TestRecorderClonesConnSnapshot")
		}
		kit := readContractText(t, filepath.Join("internal", "trace", "kit.go"))
		for _, want := range []string{"addrText", "unsafe.String", "WantsConn"} {
			if !strings.Contains(kit, want) {
				t.Errorf("internal/trace/kit.go is missing %q", want)
			}
		}
		snapshot := readContractText(t, filepath.Join("internal", "engine", "snapshot.go"))
		for _, want := range []string{"emitWithConn", "connScratch"} {
			if !strings.Contains(snapshot, want) {
				t.Errorf("internal/engine/snapshot.go is missing %q", want)
			}
		}
	})

	t.Run("binary, version and platform invariants", func(t *testing.T) {
		work, err := filepath.Abs(filepath.Join("..", ".."))
		if err != nil {
			t.Fatal(err)
		}
		stdout, stderr, code := runP75(t, work, "version")
		if code != 0 || stderr != "" || stdout != "0.5.0\n" {
			t.Fatalf("version exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}

		helpOut, helpErr, helpCode := run(t, daemonBin, "-h")
		if helpCode != 0 {
			t.Fatalf("-h exit = %d, want 0; stderr=%s", helpCode, helpErr)
		}
		usage := helpOut + helpErr
		for _, want := range []string{"-trace-capacity", "32768", "1048576", "rounded up to a power of two"} {
			if !strings.Contains(usage, want) {
				t.Errorf("-h output missing %q", want)
			}
		}

		gradle := readContractText(t, filepath.Join("android", "app", "build.gradle.kts"))
		for _, want := range []string{"versionCode = 8", `versionName = "0.5.0"`} {
			if !strings.Contains(gradle, want) {
				t.Errorf("android/app/build.gradle.kts is missing %q", want)
			}
		}
		mobile := readContractText(t, filepath.Join("mobile", "tuncake", "tuncake.go"))
		if !strings.Contains(mobile, `const Version = "0.5.0"`) {
			t.Error("mobile/tuncake/tuncake.go is missing Version 0.5.0")
		}
	})

	t.Run("docs and indexes stay aligned", func(t *testing.T) {
		bench := readContractText(t, filepath.Join("docs", "benchmarks.md"))
		for _, want := range []string{
			"## 33. P78 V05-06 性能与容量守卫：",
			"57fbf0e",
			"BenchmarkTraceHotPath",
			"on/capacity=32768",
			"on/capacity=65536",
			"on/capacity=32768/flush",
			"3,136,887",
			"765,696",
			"770,364",
			"747,992",
			"13–14 B/op",
			"0 allocs/op",
			"+7.8%",
			">10%",
			"360 B",
			"11.25 MiB",
			"22.5 MiB",
			"360 MiB",
			"1<<20",
			"TestTraceCapacityGuard",
			"TestPerfRegressionBudget",
			"6000",
			`-trace-dir ""`,
		} {
			if !strings.Contains(bench, want) {
				t.Errorf("docs/benchmarks.md is missing %q", want)
			}
		}

		obs := readContractText(t, filepath.Join("docs", "manual", "observability.md"))
		for _, want := range []string{
			"容量与内存上限（V05-06）",
			"360 B",
			"32768", "65536", "1048576", "1<<20",
			"11.25 MiB", "22.5 MiB", "360 MiB",
			"0 allocs/op",
			`-trace-dir ""`,
			"flush goroutine",
			"TestPerfRegressionBudget",
			"TestTraceCapacityGuard",
		} {
			if !strings.Contains(obs, want) {
				t.Errorf("docs/manual/observability.md is missing %q", want)
			}
		}

		design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
		for _, want := range []string{
			"P78 V05-06 进度注记",
			"57fbf0e",
			"360 B", "11.25 MiB", "22.5 MiB", "360 MiB",
			"0 allocs/op",
			">10%",
			"p78-v05-06-performance-capacity.md",
		} {
			if !strings.Contains(design, want) {
				t.Errorf("docs/design/v05-m0.md is missing %q", want)
			}
		}

		index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
		for _, want := range []string{
			"P78", "p78-v05-06-performance-capacity.md",
			"11.25 MiB", "360 MiB", "0 allocs/op", "+7.8%",
		} {
			if !strings.Contains(index, want) {
				t.Errorf("docs/acceptance/README.md is missing %q", want)
			}
		}

		testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
		if !strings.Contains(testIndex, "p78_v05_06_performance_capacity_contract_test.go") {
			t.Error("tests/contract/README.md is missing the P78 row")
		}

		changelog := readContractText(t, "CHANGELOG.md")
		for _, want := range []string{
			"P78 V05-06 performance and capacity guard",
			"57fbf0e",
			"BenchmarkTraceHotPath",
			"TestTraceCapacityGuard",
			"TestP78V0506PerformanceCapacityContract",
			"0 allocs/op", "11.25 MiB", "360 MiB",
		} {
			if !strings.Contains(changelog, want) {
				t.Errorf("CHANGELOG.md is missing %q", want)
			}
		}

		release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
		for _, want := range []string{
			"### 3.40 P78 V05-06 performance and capacity guard (2026-12-19)",
			"### 3.38 P77 V05-05 runtime JSONL (2026-12-19)",
			"### 3.37 P77 Windows/Android platform acceptance and contract refresh (2026-12-19)",
			"57fbf0e",
			"TestP78V0506PerformanceCapacityContract",
			"0 allocs/op", "+7.8%", "11.25 MiB", "360 MiB",
		} {
			if !strings.Contains(release, want) {
				t.Errorf("docs/RELEASE.md is missing %q", want)
			}
		}

		roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
		for _, want := range []string{
			"## 1.50 当前迭代：P78 V05-06 性能与容量守卫",
			"## 1.48 当前迭代：P77 V05-05 runtime JSONL",
			"## 1.47 当前迭代：P77 Windows/Android 平台验收与契约刷新",
			"V05-06 已由 P78 实现",
			"p78-v05-06-performance-capacity.md",
			"BenchmarkTraceHotPath",
			"TestPerfRegressionBudget",
			"TestTraceCapacityGuard",
			"TestP78V0506PerformanceCapacityContract",
			"W7/A9/A10",
			"BLOCKED", "NOT RUN",
			"0 allocs/op",
		} {
			if !strings.Contains(roadmap, want) {
				t.Errorf("docs/ROADMAP.md is missing %q", want)
			}
		}

		issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
		for _, want := range []string{
			"P78 V05-06 复核",
			"57fbf0e",
			"11.25 MiB", "22.5 MiB", "360 MiB",
			"0 allocs/op", "+7.8%",
			"TestPerfRegressionBudget",
			"W7/A9/A10", "BLOCKED", "NOT RUN",
		} {
			if !strings.Contains(issues, want) {
				t.Errorf("docs/known-issues.md is missing %q", want)
			}
		}
	})
}
