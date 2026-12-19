package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP78ParPlatformContract pins the P78 Windows/Android platform acceptance,
// contract and documentation refresh:
//
//   - the record keeps the origin/main 57fbf0e baseline plus restoration commit
//     a10c467, refreshed Windows evidence (25 test binaries, 4,721,813 B /
//     121-entry zip, 13.452 s single run), the Android AAR/APK and 8-stage
//     emulator counts (traffic_packets=1998, reconnect_traffic_packets=1998,
//     fd 112 -> 114 -> 119, 82.042 s) and the P77 comparison;
//   - docs/benchmarks.md §32 records the acceptance baseline as wall-clock
//     observations (not throughput benchmarks);
//   - docs/design/v05-m0.md §6 platform matrix adds V05-02 observability and
//     V05-05 --runtime FILE / tun-cake.runtime/v1 / counter_reset /
//     sequence_gap / sequence_missing / golden-runtime plus the AAR/CLI
//     boundary, Android x86_64 emulator row and Linux/arm64, macOS and
//     unverified-ABI boundaries;
//   - CHANGELOG / RELEASE / ROADMAP / known-issues / acceptance and contract
//     indexes point at the P78 record while keeping the restored P77 platform
//     and V05-05 entries;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED; the P78 record stays at 0.4.0
//     while the live source is 0.5.0/versionCode=8.
func TestP78ParPlatformContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p78-par-platform.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P78",
		"p78-par-platform",
		"57fbf0e",
		"a10c467",
		"恢复提交",
		"V05-01",
		"V05-02",
		"V05-03",
		"V05-04",
		"V05-05",
		"--runtime FILE",
		"tun-cake.runtime/v1",
		"counter_reset",
		"sequence_gap",
		"sequence_missing",
		"golden-runtime",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"4,721,813",
		"a1e1a09d4af0b52365731d441167f47402d79db8526f9176d6f4b186eabd061d",
		"121 条目",
		"**25** 个 `windows/amd64` 测试二进制",
		"13.452 s",
		"7,035,904",
		"2,497,024",
		"4,393,704",
		"4,393,614",
		"8,623,417",
		"762e0284caa7928de0297cfcb5bbdd38ea77967c526b9b5981f2c31ab1d18113",
		"203f7d22f1a43241aa033c66ad60bcbe32d7c89f8aa51bf452b73afa7a3ecc9c",
		"versionCode=7",
		"com.medivhc.tuncake.demo",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"fd=112",
		"fd=114",
		"fd=119",
		"112→114→119",
		"82.042 s",
		"| A9 android-performance/Doze | **NOT RUN** |",
		"| A10 android-real-device | **BLOCKED** |",
		"W7",
		"BLOCKED",
		"TestP78ParPlatformContract",
		"V05 设计平台矩阵缺口",
		"Android x86_64 模拟器",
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
		"## 32. P78 跨平台验收基线：`main` `57fbf0e` + 恢复 `a10c467`（P77 V05-05 后）",
		"57fbf0e",
		"a10c467",
		"V05-05",
		"4,721,813",
		"a1e1a09d4af0b52365731d441167f47402d79db8526f9176d6f4b186eabd061d",
		"121 条目",
		"13.452 s",
		"25",
		"4,393,704",
		"4,393,614",
		"8,623,417",
		"762e0284caa7928de0297cfcb5bbdd38ea77967c526b9b5981f2c31ab1d18113",
		"203f7d22f1a43241aa033c66ad60bcbe32d7c89f8aa51bf452b73afa7a3ecc9c",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"112 → 114 → 119",
		"BLOCKED / NOT RUN / BLOCKED",
		"不是吞吐基准",
		"验收基线观测",
		"p78-par-platform.md",
	} {
		if !strings.Contains(bench, want) {
			t.Errorf("docs/benchmarks.md is missing %q", want)
		}
	}

	design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
	for _, want := range []string{
		"## 6. 平台说明（issue #10 / #11）",
		"P78 平台矩阵复核",
		"57fbf0e",
		"a10c467",
		"V05-01",
		"V05-02",
		"V05-03",
		"V05-04",
		"V05-05",
		"`--runtime FILE`",
		"tun-cake.runtime/v1",
		"counter_reset",
		"sequence_gap",
		"sequence_missing",
		"golden-runtime",
		"Android/x86_64（模拟器）",
		"AAR 仍是 `mobile/tuncake` VpnService 数据面库，不打包 CLI/export 子命令",
		"也不含 `--runtime`、聚合或 golden",
		"trace export --runtime",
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
		"57fbf0e",
		"a10c467",
		"P78 复核",
		"p78-par-platform.md",
		"p77-par-platform.md",
		"p76-par-win-android-contract-bench.md",
		"KI-01",
		"BLOCKED",
		"NOT RUN",
		"V05-05 已由 P77 实现",
	} {
		if !strings.Contains(issues, want) {
			t.Errorf("docs/known-issues.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P78",
		"p78-par-platform.md",
		"4,721,813",
		"4,393,614",
		"4,393,704",
		"8,623,417",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"112→114→119",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P78 Windows/Android platform acceptance and contract refresh",
		"57fbf0e",
		"a10c467",
		"p78-par-platform.md",
		"TestP78ParPlatformContract",
		"docs/design/v05-m0.md",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.37 P77 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.38 P77 V05-05 runtime JSONL (2026-12-19)",
		"### 3.39 P78 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"57fbf0e",
		"a10c467",
		"p78-par-platform.md",
		"benchmarks.md",
		"BLOCKED`/`NOT RUN`/`BLOCKED",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.47 当前迭代：P77 Windows/Android 平台验收与契约刷新",
		"## 1.48 当前迭代：P77 V05-05 runtime JSONL",
		"## 1.49 当前迭代：P78 Windows/Android 平台验收与契约刷新",
		"57fbf0e",
		"a10c467",
		"p78-par-platform.md",
		"4,721,813",
		"TestP78ParPlatformContract",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{
		"p77_par_platform_contract_test.go",
		"p78_par_platform_contract_test.go",
		"P78 Windows/Android 平台验收与契约刷新",
	} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	// acceptance-windows.md / acceptance-android.md are regenerated by every
	// platform run; pin only the stable vocabulary here and keep the branch,
	// baseline and artifact numbers in the P78 record above.
	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{
		"0.4.0",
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
		"0.4.0",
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
