package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP73PlatformContractsBenchContract pins the P73 parallel
// Windows/Android contracts and benchmark-baseline iteration:
//
//   - the record keeps the e144388 baseline, the refreshed Windows
//     build-host/package evidence (24 test binaries, 4,551,689 B / 111-entry
//     zip, 12.872 s single run), the Android x86_64 universal AAR/APK and
//     8-stage emulator counts (fd 112 -> 114 -> 120, 96.666 s) and the P72
//     comparison;
//   - docs/benchmarks.md §27 records the acceptance baseline as wall-clock
//     observations (not throughput benchmarks) and keeps data-plane evidence
//     on P71/§26;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED: build-host and emulator PASS
//     are not target-device PASS;
//   - CHANGELOG / RELEASE / ROADMAP / known-issues / acceptance and contract
//     indexes point at the P73 record, and the generated acceptance records
//     keep the stable status vocabulary;
//   - the record stays at 0.4.0 while the live source is 0.5.0/versionCode=8.
func TestP73PlatformContractsBenchContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p73-par-win-android-contract-bench.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P73",
		"p73-par-win-android-contract-bench",
		"e144388",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"4,551,689",
		"718d724c2933b11ea77efad5e0f0eafcff567eff150beac042d827441eeec9c2",
		"111 条目",
		"**24** 个 `windows/amd64` 测试二进制",
		"12.872 s",
		"4,393,685",
		"4,393,718",
		"8,623,713",
		"2bb7848356e314c4def335a1f5f9e74053953e8f99e62af644c8a6b7eb77c585",
		"versionCode=7",
		"com.medivhc.tuncake.demo",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"fd=112",
		"fd=114",
		"fd=120",
		"96.666 s",
		"| A9 android-performance/Doze | **NOT RUN** |",
		"| A10 android-real-device | **BLOCKED** |",
		"W7",
		"BLOCKED",
		"TestP73PlatformContractsBenchContract",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	bench := readContractText(t, filepath.Join("docs", "benchmarks.md"))
	for _, want := range []string{
		"## 27. P73 跨平台验收基线：`main` `e144388`（P72 后）",
		"e144388",
		"4,551,689",
		"718d724c2933b11ea77efad5e0f0eafcff567eff150beac042d827441eeec9c2",
		"111 条目",
		"12.872 s",
		"24",
		"4,393,685",
		"4,393,718",
		"8,623,713",
		"2bb7848356e314c4def335a1f5f9e74053953e8f99e62af644c8a6b7eb77c585",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"112 → 114 → 120",
		"BLOCKED / NOT RUN / BLOCKED",
		"不是吞吐基准",
		"验收基线观测",
	} {
		if !strings.Contains(bench, want) {
			t.Errorf("docs/benchmarks.md is missing %q", want)
		}
	}

	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{
		"e144388",
		"P73 复核",
		"p73-par-win-android-contract-bench.md",
		"KI-01",
		"BLOCKED",
		"NOT RUN",
	} {
		if !strings.Contains(issues, want) {
			t.Errorf("docs/known-issues.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P73",
		"p73-par-win-android-contract-bench.md",
		"4,551,689",
		"traffic_packets=1998",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P73 Windows/Android contract and benchmark baseline",
		"e144388",
		"p73-par-win-android-contract-bench.md",
		"TestP73PlatformContractsBenchContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.31 P73 Windows/Android contract and benchmark baseline",
		"e144388",
		"p73-par-win-android-contract-bench.md",
		"benchmarks.md",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.41 当前迭代：P73 Windows/Android 契约与基准基线",
		"p73-par-win-android-contract-bench.md",
		"4,551,689",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{"p73_platform_contracts_bench_contract_test.go", "P73 Windows/Android"} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	// acceptance-windows.md / acceptance-android.md are regenerated by every
	// platform run; pin only the stable vocabulary here and keep the branch,
	// baseline and artifact numbers in the P73 record above.
	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{
		"0.5.0",
		"PASS_WITH_BLOCKED",
		"| PASS | W5 | package |",
		"| BLOCKED | W7 | real-wintun |",
	} {
		if !strings.Contains(windows, want) {
			t.Errorf("docs/acceptance-windows.md is missing %q", want)
		}
	}
	android := readContractText(t, filepath.Join("docs", "acceptance-android.md"))
	for _, want := range []string{
		"0.5.0",
		"PASS_WITH_BLOCKED",
		"| PASS | A8 | android-emulator |",
		"| BLOCKED | A10 | android-real-device |",
	} {
		if !strings.Contains(android, want) {
			t.Errorf("docs/acceptance-android.md is missing %q", want)
		}
	}

	main := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
	if m := regexp.MustCompile(`(?m)^var version = "([^"]+)"`).FindStringSubmatch(main); m == nil || m[1] != "0.5.0" {
		t.Errorf("cmd/tun-cake/main.go version = %v, want 0.5.0", m)
	}
	gradle := readContractText(t, filepath.Join("android", "app", "build.gradle.kts"))
	if !strings.Contains(gradle, "versionCode = 8") || !strings.Contains(gradle, `versionName = "0.5.0"`) {
		t.Errorf("android/app/build.gradle.kts does not keep versionCode=8/versionName=0.5.0")
	}
}
