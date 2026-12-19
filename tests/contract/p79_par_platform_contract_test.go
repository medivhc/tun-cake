package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP79ParPlatformContract pins the P79 Windows/Android platform acceptance,
// contract and documentation refresh:
//
//   - the record keeps the origin/main 2f58f0c baseline plus restoration commit
//     2d6ae38, refreshed Windows evidence (25 test binaries, 4,744,420 B /
//     123-entry zip, 19.380 s single run), the Android AAR/APK and 8-stage
//     emulator counts (traffic_packets=1998, reconnect_traffic_packets=1998,
//     fd 112 -> 115 -> 121, 108.323 s) and the P78 comparison;
//   - docs/benchmarks.md §34 records the acceptance baseline as wall-clock
//     observations (not throughput benchmarks) and keeps P78 platform §32 and
//     P78 V05-06 §33 after the restoration renumbering;
//   - docs/design/v05-m0.md §6 platform matrix adds V05-06 zero-alloc
//     KitObserver/engine snapshot, capacity/flush bounds, memory-only mode,
//     the host-only §33/§34 benchmark boundary, AAR compiling engine/trace but
//     excluding CLI flags/export/runtime/golden, and the open V05-08 platform
//     track;
//   - CHANGELOG / RELEASE / ROADMAP / known-issues / acceptance and contract
//     indexes point at the P79 record while keeping the restored P78 platform
//     and P78 V05-06 entries;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED; the P79 record keeps its
//     historical 0.4.0/versionCode=7 observations while the live source is
//     0.5.0/versionCode=8 (P80 moves P79 platform to §3.42/§1.52).
func TestP79ParPlatformContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p79-par-platform.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P79",
		"p79-par-platform",
		"2f58f0c",
		"2d6ae38",
		"恢复提交",
		"V05-06",
		"V05-08",
		"KitObserver",
		"引擎连接快照零分配",
		"`Recorder` 克隆 `ConnInfo`",
		"-trace-capacity",
		"-trace-flush",
		"32768≈11.25",
		"65536≈22.5",
		"`1<<20`≈360 MiB",
		"`-trace-dir \"\"` 零磁盘",
		"§32",
		"§33",
		"§34",
		"§3.39",
		"§1.49",
		"§3.40",
		"§1.50",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"4,744,420",
		"99bcacd40b847ceab85051a522c55302cbf246ef1e0a95d6bdd96d9fe66a9535",
		"123 条目",
		"**25** 个 `windows/amd64` 测试二进制",
		"19.380 s",
		"7,035,904",
		"2,497,024",
		"4,394,413",
		"4,394,374",
		"8,624,161",
		"f36f51dc85b27c02b7f8e07725beae2c5c63ee3a14d56a3d06c26cabb80d1c17",
		"3433989ccad583629de4222b4d85351fec7c53a8ee6c4b5c8b683e9d3767c85a",
		"versionCode=7",
		"com.medivhc.tuncake.demo",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"fd=112",
		"fd=115",
		"fd=121",
		"112→115→121",
		"108.323 s",
		"| A9 android-performance/Doze | **NOT RUN** |",
		"| A10 android-real-device | **BLOCKED** |",
		"W7",
		"BLOCKED",
		"TestP79ParPlatformContract",
		"V05 设计平台矩阵缺口复核",
		"Windows 真实 Wintun",
		"AAR 仍不暴露",
		"不升级",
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
		"## 33. P78 V05-06 性能与容量守卫：`main` `57fbf0e`",
		"## 34. P79 跨平台验收基线：`main` `2f58f0c` + 恢复 `2d6ae38`（P78 V05-06 后）",
		"2f58f0c",
		"2d6ae38",
		"V05-06",
		"4,744,420",
		"99bcacd40b847ceab85051a522c55302cbf246ef1e0a95d6bdd96d9fe66a9535",
		"123 条目",
		"19.380 s",
		"25",
		"4,394,413",
		"4,394,374",
		"8,624,161",
		"f36f51dc85b27c02b7f8e07725beae2c5c63ee3a14d56a3d06c26cabb80d1c17",
		"3433989ccad583629de4222b4d85351fec7c53a8ee6c4b5c8b683e9d3767c85a",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"112→115→121",
		"BLOCKED / NOT RUN / BLOCKED",
		"不是吞吐基准",
		"验收基线观测",
		"p79-par-platform.md",
	} {
		if !strings.Contains(bench, want) {
			t.Errorf("docs/benchmarks.md is missing %q", want)
		}
	}

	design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
	for _, want := range []string{
		"## 6. 平台说明（issue #10 / #11）",
		"P79 平台矩阵复核",
		"2f58f0c",
		"2d6ae38",
		"V05-06",
		"V05-08",
		"`KitObserver`",
		"引擎连接快照零分配",
		"`Recorder` 克隆 `ConnInfo`",
		"`-trace-capacity`/`-trace-flush`",
		"32768≈11.25",
		"65536≈22.5",
		"`1<<20`≈360 MiB",
		"`-trace-dir \"\"` 零磁盘",
		"`internal/trace` + `internal/engine` 纯 Go 增量",
		"`docs/benchmarks.md` §33 与 §34",
		"不是\n> 目标机吞吐或容量承诺",
		"Windows 真实\n> Wintun",
		"W7 仍\n> `BLOCKED`",
		"V05-08 平台闭环轨道",
		"A8 模拟器证据不升级为 A10 真机 PASS",
		"V05-06 不声明 Android 目标机性能/Doze 证据",
		"Linux/amd64",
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
		"2f58f0c",
		"2d6ae38",
		"P79 复核",
		"p79-par-platform.md",
		"p78-par-platform.md",
		"p78-v05-06-performance-capacity.md",
		"KI-01",
		"BLOCKED",
		"NOT RUN",
		"V05-06",
		"V05-08",
	} {
		if !strings.Contains(issues, want) {
			t.Errorf("docs/known-issues.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P79",
		"p79-par-platform.md",
		"4,744,420",
		"4,394,374",
		"4,394,413",
		"8,624,161",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"112→115→121",
		"19.380 s",
		"108.323 s",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P79 Windows/Android platform acceptance and contract refresh",
		"2f58f0c",
		"2d6ae38",
		"p79-par-platform.md",
		"TestP79ParPlatformContract",
		"docs/design/v05-m0.md",
		"4,744,420",
		"108.323 s",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.39 P78 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.40 P78 V05-06 performance and capacity guard (2026-12-19)",
		"### 3.42 P79 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"2f58f0c",
		"2d6ae38",
		"p79-par-platform.md",
		"benchmarks.md",
		"BLOCKED`/`NOT RUN`/`BLOCKED",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.49 当前迭代：P78 Windows/Android 平台验收与契约刷新",
		"## 1.50 当前迭代：P78 V05-06 性能与容量守卫",
		"## 1.52 当前迭代：P79 Windows/Android 平台验收与契约刷新",
		"2f58f0c",
		"2d6ae38",
		"p79-par-platform.md",
		"4,744,420",
		"TestP79ParPlatformContract",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{
		"p78_par_platform_contract_test.go",
		"p78_v05_06_performance_capacity_contract_test.go",
		"p79_par_platform_contract_test.go",
		"P79 Windows/Android 平台验收与契约刷新",
	} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	// acceptance-windows.md / acceptance-android.md are regenerated by every
	// platform run; pin only the stable vocabulary here and keep the branch,
	// baseline and artifact numbers in the P79 record above.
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
