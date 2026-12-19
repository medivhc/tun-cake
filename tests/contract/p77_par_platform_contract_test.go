package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP77ParPlatformContract pins the P77 Windows/Android platform acceptance,
// contract and documentation refresh:
//
//   - the record keeps the 7ea2803 baseline, refreshed Windows evidence
//     (25 test binaries, 4,689,220 B / 119-entry zip, 15.221 s single run),
//     the Android AAR/APK and 8-stage emulator counts (traffic_packets=2096,
//     reconnect_traffic_packets=1998, fd 110 -> 110 -> 119, 64.688 s) and the
//     P76 comparison;
//   - docs/benchmarks.md §31 records the acceptance baseline as wall-clock
//     observations (not throughput benchmarks);
//   - docs/design/v05-m0.md §6 platform matrix covers V05-01/V05-03/V05-04,
//     the AAR versus CLI/export boundary, the Android x86_64 emulator row and
//     Linux/arm64, macOS and unverified-ABI boundaries;
//   - CHANGELOG / RELEASE / ROADMAP / known-issues / acceptance and contract
//     indexes point at the P77 record;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED; the P77 record stays at 0.4.0
//     while the live source is 0.5.0/versionCode=8.
func TestP77ParPlatformContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p77-par-platform.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P77",
		"p77-par-platform",
		"7ea2803",
		"V05-01",
		"V05-03",
		"V05-04",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"4,689,220",
		"fe660253d2db35ec8fb3c8b528c4676bccccf956726fd7e01c2485970d71408f",
		"119 条目",
		"**25** 个 `windows/amd64` 测试二进制",
		"15.221 s",
		"6,997,504",
		"2,497,024",
		"4,393,790",
		"4,393,652",
		"8,623,465",
		"d9b5a36dbf7e4f4e62b3f24af961a83f6b6c42dc0de7c4d53cd146ff82741189",
		"04ef2952809fd1153c552f28ab41236f02ba8c690b7eb9248874d0d7ca58f565",
		"versionCode=7",
		"com.medivhc.tuncake.demo",
		"traffic_packets=2096",
		"reconnect_traffic_packets=1998",
		"fd=110",
		"fd=119",
		"110→110→119",
		"64.688 s",
		"| A9 android-performance/Doze | **NOT RUN** |",
		"| A10 android-real-device | **BLOCKED** |",
		"W7",
		"BLOCKED",
		"TestP77ParPlatformContract",
		"V05 设计平台矩阵缺口",
		"Android/x86_64",
		"Linux/arm64",
		"macOS amd64/arm64",
		"armv7/x86",
		"不打包 CLI/export",
		"均不升级状态",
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
		"## 31. P77 跨平台验收基线：`main` `7ea2803`（P76 + V05-04 后）",
		"7ea2803",
		"V05-04",
		"4,689,220",
		"fe660253d2db35ec8fb3c8b528c4676bccccf956726fd7e01c2485970d71408f",
		"119 条目",
		"15.221 s",
		"25",
		"4,393,652",
		"4,393,790",
		"8,623,465",
		"d9b5a36dbf7e4f4e62b3f24af961a83f6b6c42dc0de7c4d53cd146ff82741189",
		"04ef2952809fd1153c552f28ab41236f02ba8c690b7eb9248874d0d7ca58f565",
		"traffic_packets=2096",
		"reconnect_traffic_packets=1998",
		"110 → 110 → 119",
		"BLOCKED / NOT RUN / BLOCKED",
		"不是吞吐基准",
		"验收基线观测",
		"p77-par-platform.md",
	} {
		if !strings.Contains(bench, want) {
			t.Errorf("docs/benchmarks.md is missing %q", want)
		}
	}

	design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
	for _, want := range []string{
		"## 6. 平台说明（issue #10 / #11）",
		"P77 平台矩阵复核",
		"7ea2803",
		"V05-01",
		"V05-03",
		"V05-04",
		"Android/x86_64（模拟器）",
		"AAR 仍是 `mobile/tuncake` VpnService 数据面库，不打包 CLI/export 子命令",
		"Linux/arm64",
		"macOS/amd64、macOS/arm64",
		"Android armv7 / x86",
		"A9 仍 `NOT RUN`、A10 仍 `BLOCKED`",
		"W7 仍 `BLOCKED`",
		"不产生任何平台状态升级",
	} {
		if !strings.Contains(design, want) {
			t.Errorf("docs/design/v05-m0.md is missing %q", want)
		}
	}
	if strings.Contains(design, "导出子命令可编译进 CLI/AAR 侧") {
		t.Errorf("docs/design/v05-m0.md §6 still conflates the AAR with the CLI/export subcommand")
	}

	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{
		"7ea2803",
		"P77 复核",
		"p77-par-platform.md",
		"p76-par-win-android-contract-bench.md",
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
		"P77",
		"p77-par-platform.md",
		"4,689,220",
		"4,393,790",
		"8,623,465",
		"traffic_packets=2096",
		"reconnect_traffic_packets=1998",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P77 Windows/Android platform acceptance and contract refresh",
		"7ea2803",
		"p77-par-platform.md",
		"TestP77ParPlatformContract",
		"docs/design/v05-m0.md",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.36 P76 Windows/Android contract and benchmark baseline",
		"### 3.37 P77 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"7ea2803",
		"p77-par-platform.md",
		"benchmarks.md",
		"BLOCKED`/`NOT RUN`/`BLOCKED",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.46 当前迭代：P76 Windows/Android 契约与基准基线",
		"## 1.47 当前迭代：P77 Windows/Android 平台验收与契约刷新",
		"7ea2803",
		"p77-par-platform.md",
		"4,689,220",
		"TestP77ParPlatformContract",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{
		"p76_par_win_android_contract_bench_test.go",
		"p77_par_platform_contract_test.go",
		"P77 Windows/Android 平台验收与契约刷新",
	} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	// acceptance-windows.md / acceptance-android.md are regenerated by every
	// platform run; pin only the stable vocabulary here and keep the branch,
	// baseline and artifact numbers in the P77 record above.
	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{
		"0.5.0",
		"PASS_WITH_BLOCKED",
		"| PASS | W5 | package |",
		"| SKIP | W3/W6 | wine-tests |",
		"| BLOCKED | W7 | real-wintun |",
	} {
		if !strings.Contains(windows, want) {
			t.Errorf("docs/acceptance-windows.md is missing %q", want)
		}
	}
	if strings.Contains(windows, "/home/") {
		t.Errorf("docs/acceptance-windows.md leaks a host-specific absolute path")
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
	if strings.Contains(android, "/home/") {
		t.Errorf("docs/acceptance-android.md leaks a host-specific absolute path")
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
