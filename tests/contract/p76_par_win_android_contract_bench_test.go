package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP76ParWinAndroidContractBench pins the P76 parallel Windows/Android
// contract, acceptance-baseline and docs iteration:
//
//   - the V05-03 documentation entries clobbered by the P75 squash merge are
//     restored across CHANGELOG/RELEASE/ROADMAP/known-issues/acceptance
//     indexes, with V05-03 at RELEASE §3.34 / ROADMAP §1.44 and P75 platform
//     renumbered to §3.35 / §1.45, P76 at §3.36 / §1.46;
//   - the record keeps the ce25132 + restoration commit 1e4d520 baseline,
//     the refreshed Windows evidence (25 test binaries, 4,655,909 B /
//     117-entry zip, 11.242 s single run), the Android AAR/APK and 8-stage
//     emulator counts (fd 110 -> 117 -> 120, 72.522 s) and the P75 comparison;
//   - docs/benchmarks.md §30 records the acceptance baseline as wall-clock
//     observations (not throughput benchmarks);
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED;
//   - CHANGELOG / RELEASE / ROADMAP / known-issues / acceptance and contract
//     indexes point at the P76 record, and the generated acceptance records
//     keep the stable status vocabulary;
//   - the record stays at 0.4.0 while the live source is 0.5.0/versionCode=8.
func TestP76ParWinAndroidContractBench(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p76-par-win-android-contract-bench.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P76",
		"p76-par-win-android-contract-bench",
		"ce25132",
		"1e4d520",
		"1e4d520746fe",
		"V05-03",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"4,655,909",
		"be3ee64bd16cb336cf66b5059479758e4078946a6bc7cf4b4eef8b4210ee779f",
		"117 条目",
		"**25** 个 `windows/amd64` 测试二进制",
		"11.242 s",
		"6,955,008",
		"2,497,024",
		"4,393,409",
		"4,393,446",
		"8,623,497",
		"02c3f997bd06f20a6b4f3c642933695cac9a5781bce7bd391131250ae6dd649b",
		"e6c06ba7dd53616998d803c4882590168287fc57bb8ae85fd69a11b4c685b766",
		"versionCode=7",
		"com.medivhc.tuncake.demo",
		"traffic_packets=1718",
		"reconnect_traffic_packets=1957",
		"fd=110",
		"fd=117",
		"fd=120",
		"72.522 s",
		"| A9 android-performance/Doze | **NOT RUN** |",
		"| A10 android-real-device | **BLOCKED** |",
		"W7",
		"BLOCKED",
		"TestP76ParWinAndroidContractBench",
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
		"## 30. P76 跨平台验收基线：`main` `ce25132`（V05-03 + P75 后）",
		"ce25132",
		"1e4d520",
		"V05-03",
		"4,655,909",
		"be3ee64bd16cb336cf66b5059479758e4078946a6bc7cf4b4eef8b4210ee779f",
		"117 条目",
		"11.242 s",
		"25",
		"4,393,409",
		"4,393,446",
		"8,623,497",
		"e6c06ba7dd53616998d803c4882590168287fc57bb8ae85fd69a11b4c685b766",
		"02c3f997bd06f20a6b4f3c642933695cac9a5781bce7bd391131250ae6dd649b",
		"traffic_packets=1718",
		"reconnect_traffic_packets=1957",
		"110 → 117 → 120",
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
		"ce25132",
		"1e4d520",
		"P76 复核",
		"p76-par-win-android-contract-bench.md",
		"p75-v05-03-trace-export.md",
		"p75-par-win-android-contract-bench.md",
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
		"P76",
		"p76-par-win-android-contract-bench.md",
		"p75-v05-03-trace-export.md",
		"p75-par-win-android-contract-bench.md",
		"4,655,909",
		"4,393,446",
		"traffic_packets=1718",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P76 Windows/Android contract and benchmark baseline",
		"ce25132",
		"1e4d520",
		"p76-par-win-android-contract-bench.md",
		"TestP76ParWinAndroidContractBench",
		"P75 V05-03 trace export",
		"TestP75V0503TraceExportContract",
		"P75 Windows/Android contract and benchmark baseline",
		"P74 V05-02 trace cache observability",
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
		"### 3.36 P76 Windows/Android contract and benchmark baseline",
		"ce25132",
		"1e4d520",
		"p76-par-win-android-contract-bench.md",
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
		"## 1.46 当前迭代：P76 Windows/Android 契约与基准基线",
		"p76-par-win-android-contract-bench.md",
		"4,655,909",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{
		"p74_v05_02_trace_cache_observability_contract_test.go",
		"p74_par_win_android_contract_docs_test.go",
		"p75_v05_03_trace_export_contract_test.go",
		"p75_par_win_android_contract_bench_test.go",
		"p76_par_win_android_contract_bench_test.go",
		"P76 Windows/Android",
	} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	// acceptance-windows.md / acceptance-android.md are regenerated by every
	// platform run; pin only the stable vocabulary here and keep the branch,
	// baseline and artifact numbers in the P76 record above.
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
