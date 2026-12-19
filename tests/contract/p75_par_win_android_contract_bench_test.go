package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP75ParWinAndroidContractBench pins the P75 parallel Windows/Android
// contract, acceptance-baseline and docs iteration:
//
//   - the V05-02 documentation entries clobbered by the P74 squash merge are
//     restored across CHANGELOG/RELEASE/ROADMAP/known-issues/acceptance and
//     contract indexes, with V05-02 at RELEASE §3.32 / ROADMAP §1.42 and P74
//     renumbered to §3.33 / §1.43;
//   - the record keeps the 2993d45 + restoration commit b38242b baseline,
//     the refreshed Windows evidence (24 test binaries, 4,599,906 B /
//     115-entry zip, 14.360 s single run), the Android AAR/APK and 8-stage
//     emulator counts (fd 110 -> 110 -> 119, 113.277 s) and the P74 comparison;
//   - docs/benchmarks.md §29 records the acceptance baseline as wall-clock
//     observations (not throughput benchmarks);
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED;
//   - CHANGELOG / RELEASE / ROADMAP / known-issues / acceptance and contract
//     indexes point at the P75 record, and the generated acceptance records
//     keep the stable status vocabulary;
//   - the record stays at 0.4.0 while the live source is 0.5.0/versionCode=8.
func TestP75ParWinAndroidContractBench(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p75-par-win-android-contract-bench.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P75",
		"p75-par-win-android-contract-bench",
		"2993d45",
		"b38242b",
		"b38242b1730f",
		"V05-02",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"4,599,906",
		"544d00a953410c348f7a8bf22f53f663f93b8c48b4429b14b79ac0e17f13b902",
		"115 条目",
		"**24** 个 `windows/amd64` 测试二进制",
		"14.360 s",
		"6,870,528",
		"2,497,024",
		"4,393,768",
		"4,393,689",
		"8,623,721",
		"0a37a490e2a5efbd94c1240c3bf8cded33ffd434cb41b76a0e48f868be79bce1",
		"b634bccd2273908967045f28b0992422a4aeaddb3c86678dd71d9aed430e5c3e",
		"versionCode=7",
		"com.medivhc.tuncake.demo",
		"traffic_packets=561",
		"reconnect_traffic_packets=1998",
		"fd=110",
		"fd=119",
		"113.277 s",
		"| A9 android-performance/Doze | **NOT RUN** |",
		"| A10 android-real-device | **BLOCKED** |",
		"W7",
		"BLOCKED",
		"TestP75ParWinAndroidContractBench",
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
		"## 29. P75 跨平台验收基线：`main` `2993d45`（V05-02 + P74 后）",
		"2993d45",
		"b38242b",
		"V05-02",
		"4,599,906",
		"544d00a953410c348f7a8bf22f53f663f93b8c48b4429b14b79ac0e17f13b902",
		"115 条目",
		"14.360 s",
		"24",
		"4,393,768",
		"4,393,689",
		"8,623,721",
		"b634bccd2273908967045f28b0992422a4aeaddb3c86678dd71d9aed430e5c3e",
		"0a37a490e2a5efbd94c1240c3bf8cded33ffd434cb41b76a0e48f868be79bce1",
		"traffic_packets=561",
		"reconnect_traffic_packets=1998",
		"110 → 110 → 119",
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
		"2993d45",
		"b38242b",
		"P75 复核",
		"p75-par-win-android-contract-bench.md",
		"p74-v05-02-trace-cache-observability.md",
		"p74-par-win-android-contract-docs.md",
		"p73-v05-01-trace-cache-config.md",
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
		"P75",
		"p75-par-win-android-contract-bench.md",
		"p74-v05-02-trace-cache-observability.md",
		"p74-par-win-android-contract-docs.md",
		"4,599,906",
		"4,393,689",
		"traffic_packets=561",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P75 Windows/Android contract and benchmark baseline",
		"2993d45",
		"b38242b",
		"p75-par-win-android-contract-bench.md",
		"TestP75ParWinAndroidContractBench",
		"P74 V05-02 trace cache observability",
		"TestP74V0502TraceCacheObservabilityContract",
		"P73 V05-01 trace cache configuration",
		"TestP73V0501TraceCacheConfigContract",
		"P74 Windows/Android contract and acceptance baseline",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.30 P73 V05-01 trace cache configuration",
		"### 3.31 P73 Windows/Android contract and benchmark baseline",
		"### 3.32 P74 V05-02 trace cache observability",
		"### 3.33 P74 Windows/Android contract and acceptance baseline",
		"### 3.34 P75 V05-03 trace export",
		"### 3.35 P75 Windows/Android contract and benchmark baseline",
		"2993d45",
		"b38242b",
		"p75-par-win-android-contract-bench.md",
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
		"## 1.42 当前迭代：P74 V05-02 trace 缓存可观测面",
		"## 1.43 当前迭代：P74 Windows/Android 跨平台契约与验收基线",
		"## 1.44 当前迭代：P75 V05-03 trace export",
		"## 1.45 当前迭代：P75 Windows/Android 契约与基准基线",
		"p75-par-win-android-contract-bench.md",
		"4,599,906",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{
		"p74_v05_02_trace_cache_observability_contract_test.go",
		"p74_par_win_android_contract_docs_test.go",
		"p75_par_win_android_contract_bench_test.go",
		"P75 Windows/Android",
	} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	// acceptance-windows.md / acceptance-android.md are regenerated by every
	// platform run; pin only the stable vocabulary here and keep the branch,
	// baseline and artifact numbers in the P75 record above.
	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{
		"0.4.0",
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
		"0.4.0",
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
