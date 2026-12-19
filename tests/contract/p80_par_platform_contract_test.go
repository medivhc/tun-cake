package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP80ParPlatformContract pins the P80 Windows/Android platform acceptance,
// contract and documentation refresh:
//
//   - the record keeps the origin/main 0b579d3 baseline plus restoration commit
//     15a5bb3, refreshed Windows evidence (25 test binaries, 4,776,464 B /
//     127-entry zip, 15.791 s single run), the Android AAR/APK and 8-stage
//     emulator counts (traffic_packets=3969, reconnect_traffic_packets=1998,
//     fd 110 -> 117 -> 119, 78.137 s) and the P79 comparison;
//   - docs/benchmarks.md §35 records the acceptance baseline as wall-clock
//     observations (not throughput benchmarks) and keeps P79 platform §34
//     while P79 V05-07 returns to RELEASE §3.41 / ROADMAP §1.51;
//   - docs/design/v05-m0.md §5/§6 platform matrix adds delivered V05-07
//     (0.5.0 release notes/migration/checklist, tracekit v0.5.0 library-only
//     snapshot, Linux GA vs Windows/Android preview), the host-only
//     §33/§34/§35 benchmark boundary and the open V05-08 platform track;
//   - CHANGELOG / RELEASE / ROADMAP / known-issues / acceptance and contract
//     indexes point at the P80 record while keeping the restored P79 V05-07
//     entries and the P79 platform entries;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED; the live source stays at
//     0.5.0 with Android versionCode=8 and the generated records show 0.5.0.
func TestP80ParPlatformContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p80-par-platform.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P80",
		"p80-par-platform",
		"0b579d3",
		"15a5bb3",
		"恢复提交",
		"V05-07",
		"V05-08",
		"0.5.0",
		"versionCode=8",
		"§3.41",
		"§1.51",
		"§3.42",
		"§1.52",
		"§3.43",
		"§1.53",
		"§3.44",
		"§1.54",
		"§33",
		"§34",
		"§35",
		"PASS_WITH_BLOCKED",
		"4,776,464",
		"b955b34bd798511e8bbb4a819ac1b308476d6390967b2d7c83aaad3201bd836c",
		"127 条目",
		"11,379,365",
		"**25** 个 `windows/amd64` 测试二进制",
		"15.791 s",
		"7,046,656",
		"2,497,024",
		"4,435,746",
		"4,435,613",
		"6a5629bf67018368a9f3e0f199b4644dbc1626eba2ed4ec850c2a64b6c7db136",
		"8,693,077",
		"02c79a58ddc3fe0b87c06ac8a88db4f3f0640898606d7836cda3c5e08808a322",
		"com.medivhc.tuncake.demo",
		"traffic_packets=3969",
		"reconnect_traffic_packets=1998",
		"fd=110",
		"fd=117",
		"fd=119",
		"110→117→119",
		"78.137 s",
		"| A9 android-performance/Doze | **NOT RUN** |",
		"| A10 android-real-device | **BLOCKED** |",
		"W7",
		"BLOCKED",
		"TestP80ParPlatformContract",
		"V05 设计平台矩阵缺口复核",
		"Windows 真实 Wintun",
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
		"## 33. P78 V05-06 性能与容量守卫：`main` `57fbf0e`",
		"## 34. P79 跨平台验收基线：`main` `2f58f0c` + 恢复 `2d6ae38`（P78 V05-06 后）",
		"## 35. P80 跨平台验收基线：`main` `0b579d3` + 恢复 `15a5bb3`（P79 平台与 V05-07 后）",
		"0b579d3",
		"15a5bb3",
		"V05-07",
		"4,776,464",
		"b955b34bd798511e8bbb4a819ac1b308476d6390967b2d7c83aaad3201bd836c",
		"127 条目",
		"15.791 s",
		"25",
		"4,435,746",
		"4,435,613",
		"8,693,077",
		"02c79a58ddc3fe0b87c06ac8a88db4f3f0640898606d7836cda3c5e08808a322",
		"traffic_packets=3969",
		"reconnect_traffic_packets=1998",
		"110→117→119",
		"78.137 s",
		"BLOCKED / NOT RUN / BLOCKED",
		"不是吞吐基准",
		"验收基线观测",
		"p80-par-platform.md",
	} {
		if !strings.Contains(bench, want) {
			t.Errorf("docs/benchmarks.md is missing %q", want)
		}
	}

	design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
	for _, want := range []string{
		"## 6. 平台说明（issue #10 / #11）",
		"P80 平台矩阵复核",
		"P80 平台复核注记",
		"0b579d3",
		"15a5bb3",
		"V05-07",
		"V05-08",
		"docs/release-notes/0.5.0.md",
		"docs/migration-0.5.0.md",
		"tracekit v0.5.0",
		"library-only",
		"`versionCode=8`",
		"Linux 保持 GA",
		"preview",
		"`docs/benchmarks.md` §33",
		"§34/§35",
		"V05-08 平台闭环轨道",
		"A8 模拟器证据不升级为 A10 真机 PASS",
		"V05-07 也不声明真机 GA",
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

	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{
		"0b579d3",
		"15a5bb3",
		"P80 复核",
		"p80-par-platform.md",
		"P79 V05-07 复核",
		"p79-par-platform.md",
		"p78-par-platform.md",
		"KI-01",
		"BLOCKED",
		"NOT RUN",
		"V05-07",
		"V05-08",
	} {
		if !strings.Contains(issues, want) {
			t.Errorf("docs/known-issues.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P80",
		"p80-par-platform.md",
		"4,776,464",
		"127 条目",
		"4,435,613",
		"4,435,746",
		"8,693,077",
		"traffic_packets=3969",
		"reconnect_traffic_packets=1998",
		"110→117→119",
		"15.791 s",
		"78.137 s",
		"p79-v05-07-docs-migration-release.md",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"## [Unreleased]",
		"## [0.5.0] - 2026-12-19",
		"P80 Windows/Android platform acceptance and contract refresh",
		"P79 V05-07 docs, migration, release and tracekit v0.5.0 re-pin",
		"0b579d3",
		"15a5bb3",
		"p80-par-platform.md",
		"TestP80ParPlatformContract",
		"docs/design/v05-m0.md",
		"4,776,464",
		"78.137 s",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.41 P79 V05-07 docs, migration, release and tracekit re-pin (2026-12-19)",
		"### 3.42 P79 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.43 P80 V05-08 Windows/Android platform closure evidence tooling (2026-12-19)",
		"### 3.44 P80 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"0b579d3",
		"15a5bb3",
		"p80-par-platform.md",
		"benchmarks.md",
		"BLOCKED`/`NOT RUN`/`BLOCKED",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.51 当前迭代：P79 V05-07 文档、迁移、发布与 tracekit 重新固定",
		"## 1.52 当前迭代：P79 Windows/Android 平台验收与契约刷新",
		"## 1.53 当前迭代：P80 V05-08 Windows/Android 平台闭环证据工具",
		"## 1.54 当前迭代：P80 Windows/Android 平台验收与契约刷新",
		"0b579d3",
		"15a5bb3",
		"p80-par-platform.md",
		"4,776,464",
		"TestP80ParPlatformContract",
		"V05-07 已由 P79 实现",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{
		"p79_par_platform_contract_test.go",
		"p79_v05_07_docs_migration_release_contract_test.go",
		"p80_par_platform_contract_test.go",
		"P80 Windows/Android 平台验收与契约刷新",
	} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	// acceptance-windows.md / acceptance-android.md are regenerated by every
	// platform run; pin only the stable vocabulary here and keep the branch,
	// baseline and artifact numbers in the P80 record above.
	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{
		"0.5.0",
		"15a5bb3f05fa",
		"p80-par-platform",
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
		"15a5bb3f05fa",
		"p80-par-platform",
		"| 工作区 dirty（运行前） | false |",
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
