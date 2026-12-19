package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP74ParWinAndroidContractDocs pins the P74 parallel
// Windows/Android contract, acceptance-baseline and docs iteration:
//
//   - the V05-01 documentation entries clobbered by the P73 squash merge are
//     restored across CHANGELOG/RELEASE/ROADMAP/known-issues/acceptance and
//     contract indexes, with V05-01 at RELEASE §3.30 / ROADMAP §1.40 and P73
//     renumbered to §3.31 / §1.41;
//   - the record keeps the 51fb7b0 + restoration commit 42274b1 baseline,
//     the refreshed Windows evidence (24 test binaries, 4,574,057 B /
//     113-entry zip, 13.840 s single run), the Android AAR/APK and 8-stage
//     emulator counts (fd 112 -> 117 -> 120, 96.828 s) and the P73 comparison;
//   - docs/benchmarks.md §28 records the acceptance baseline as wall-clock
//     observations (not throughput benchmarks);
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED;
//   - CHANGELOG / RELEASE / ROADMAP / known-issues / acceptance and contract
//     indexes point at the P74 record, and the generated acceptance records
//     keep the stable status vocabulary;
//   - the record stays at 0.4.0 while the live source is 0.5.0/versionCode=8.
func TestP74ParWinAndroidContractDocs(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p74-par-win-android-contract-docs.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P74",
		"p74-par-win-android-contract-docs",
		"51fb7b0",
		"42274b1",
		"42274b1674af",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"4,574,057",
		"92f6b190500ec8cfd447172100e72277db13025d727ee30ebaa69440247bd989",
		"113 条目",
		"**24** 个 `windows/amd64` 测试二进制",
		"13.840 s",
		"6,849,536",
		"4,393,721",
		"4,393,713",
		"8,623,705",
		"3310e5afa2a094cf023c6a6f786325ff482efb7a9b2ce600ca84906e55aa18e4",
		"1600e92c9d217f6a93e43dab37b9b41c03f188212b76ccef6c956d8737ba30e1",
		"versionCode=7",
		"com.medivhc.tuncake.demo",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1997",
		"fd=112",
		"fd=117",
		"fd=120",
		"96.828 s",
		"| A9 android-performance/Doze | **NOT RUN** |",
		"| A10 android-real-device | **BLOCKED** |",
		"W7",
		"BLOCKED",
		"TestP74ParWinAndroidContractDocs",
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
		"## 28. P74 跨平台验收基线：`main` `51fb7b0`（V05-01 + P73 后）",
		"51fb7b0",
		"42274b1",
		"V05-01",
		"4,574,057",
		"92f6b190500ec8cfd447172100e72277db13025d727ee30ebaa69440247bd989",
		"113 条目",
		"13.840 s",
		"24",
		"4,393,721",
		"4,393,713",
		"8,623,705",
		"3310e5afa2a094cf023c6a6f786325ff482efb7a9b2ce600ca84906e55aa18e4",
		"1600e92c9d217f6a93e43dab37b9b41c03f188212b76ccef6c956d8737ba30e1",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1997",
		"112 → 117 → 120",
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
		"51fb7b0",
		"P74 复核",
		"p74-par-win-android-contract-docs.md",
		"p73-v05-01-trace-cache-config.md",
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
		"P74",
		"p74-par-win-android-contract-docs.md",
		"p73-v05-01-trace-cache-config.md",
		"p73-par-win-android-contract-bench.md",
		"4,574,057",
		"traffic_packets=1998",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P74 Windows/Android contract and acceptance baseline",
		"51fb7b0",
		"p74-par-win-android-contract-docs.md",
		"TestP74ParWinAndroidContractDocs",
		"P73 V05-01 trace cache configuration",
		"TestP73V0501TraceCacheConfigContract",
		"P73 Windows/Android contract and benchmark baseline",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.30 P73 V05-01 trace cache configuration",
		"### 3.31 P73 Windows/Android contract and benchmark baseline",
		"### 3.33 P74 Windows/Android contract and acceptance baseline",
		"51fb7b0",
		"42274b1",
		"p74-par-win-android-contract-docs.md",
		"benchmarks.md",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.40 当前迭代：P73 V05-01 trace 缓存配置面",
		"## 1.41 当前迭代：P73 Windows/Android 契约与基准基线",
		"## 1.43 当前迭代：P74 Windows/Android 跨平台契约与验收基线",
		"p74-par-win-android-contract-docs.md",
		"4,574,057",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{
		"p73_v05_01_trace_cache_config_contract_test.go",
		"p73_platform_contracts_bench_contract_test.go",
		"p74_par_win_android_contract_docs_test.go",
		"P74 Windows/Android",
	} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	// acceptance-windows.md / acceptance-android.md are regenerated by every
	// platform run; pin only the stable vocabulary here and keep the branch,
	// baseline and artifact numbers in the P74 record above.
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
