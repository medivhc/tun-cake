package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP81ParPlatformContract pins the P81 Windows/Android platform acceptance,
// contract and documentation refresh:
//
//   - the record keeps the origin/main 131ce62 baseline plus reconciliation
//     commit 069d913, refreshed Windows evidence (25 test binaries,
//     4,796,409 B / 130-entry zip, 16.236 s single run), the Android AAR/APK
//     and 8-stage emulator counts (traffic_packets=1998,
//     reconnect_traffic_packets=1998, fd 112 -> 111 -> 119, 98.818 s) and the
//     P80 comparison;
//   - docs/benchmarks.md §36 records the acceptance baseline as wall-clock
//     observations (not throughput benchmarks) and keeps §35 while restoring
//     V05-08 records and reconciling canonical RELEASE/ROADMAP numbering
//     (P79 platform §3.41/§1.51, P79 V05-07 §3.42/§1.52, P80 V05-08
//     §3.43/§1.53, P80 platform §3.44/§1.54, P81 V05-08 §3.45/§1.55, P81
//     platform §3.46/§1.56);
//   - docs/design/v05-m0.md §5/§6 platform matrix adds the restored V05-08
//     evidence preflight/validator boundaries (READY/BLOCKED/NOT RUN only,
//     never PASS; synthetic PASS rejected by default; tooling stays outside
//     AAR/CLI; host-only §33/§34/§35/§36 boundary);
//   - CHANGELOG / RELEASE / ROADMAP / known-issues / acceptance and contract
//     indexes point at the P81 record while keeping the restored P80 V05-08
//     and P80 platform entries and the reconciled numbering;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED; the live source stays at
//     0.5.0 with Android versionCode=8 and the generated records keep stable
//     status/version vocabulary.
func TestP81ParPlatformContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p81-par-platform.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P81",
		"p81-par-platform",
		"131ce62",
		"069d913",
		"重排提交",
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
		"§3.45",
		"§1.55",
		"§3.46",
		"§1.56",
		"§33",
		"§34",
		"§36",
		"PASS_WITH_BLOCKED",
		"4,796,409",
		"44b104681459d0961cea3f4f14bb0eeeca680faa478b85a0c558514bb94c24a7",
		"130 条目",
		"11,441,651",
		"**25** 个 `windows/amd64` 测试二进制",
		"16.236 s",
		"7,046,656",
		"2,497,024",
		"4,435,587",
		"4,435,653",
		"92f296e80764b85ab829755a48f6d4d6dc36d453e53c3bc6386077444619a38e",
		"8,693,085",
		"0f76e9a9b4a0a7521274936d2a454d2812f476822b1557a8f002a7bc15ee8cc3",
		"com.medivhc.tuncake.demo",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"fd=112",
		"fd=111",
		"fd=119",
		"112→111→119",
		"98.818 s",
		"| A9 android-performance/Doze | **NOT RUN** |",
		"| A10 android-real-device | **BLOCKED** |",
		"W7",
		"BLOCKED",
		"TestP81ParPlatformContract",
		"V05 设计平台矩阵缺口复核",
		"Windows 真实 Wintun",
		"preflight",
		"synthetic",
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
		"## 35. P80 跨平台验收基线：`main` `0b579d3` + 恢复 `15a5bb3`（P79 平台与 V05-07 后）",
		"## 36. P81 跨平台验收基线：`main` `131ce62` + 重排 `069d913`（P80 平台与 V05-08 后）",
		"131ce62",
		"069d913",
		"V05-08",
		"4,796,409",
		"44b104681459d0961cea3f4f14bb0eeeca680faa478b85a0c558514bb94c24a7",
		"130 条目",
		"16.236 s",
		"25",
		"4,435,587",
		"4,435,653",
		"8,693,085",
		"0f76e9a9b4a0a7521274936d2a454d2812f476822b1557a8f002a7bc15ee8cc3",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"112→111→119",
		"98.818 s",
		"BLOCKED / NOT RUN / BLOCKED",
		"不是吞吐基准",
		"验收基线观测",
		"§33",
		"§34/§35/§36",
		"p81-par-platform.md",
	} {
		if !strings.Contains(bench, want) {
			t.Errorf("docs/benchmarks.md is missing %q", want)
		}
	}

	design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
	for _, want := range []string{
		"## 6. 平台说明（issue #10 / #11）",
		"P81 平台矩阵复核",
		"P81 合并重排与平台复核注记",
		"131ce62",
		"069d913",
		"V05-07",
		"V05-08",
		"scripts/v05-platform-evidence.sh",
		"preflight",
		"READY/BLOCKED/NOT RUN",
		"synthetic: true",
		"upgrades_status=false",
		"不进入 AAR/APK",
		"`versionCode=8`",
		"Linux 保持 GA",
		"preview",
		"`docs/benchmarks.md` §33",
		"§34/§35/§36",
		"V05-08 目标机证据轨道",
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
		"131ce62",
		"069d913",
		"P81 复核",
		"p81-par-platform.md",
		"p80-v05-08-platform-evidence.md",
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
		"P81",
		"p81-par-platform.md",
		"4,796,409",
		"130 条目",
		"4,435,653",
		"4,435,587",
		"8,693,085",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"112→111→119",
		"16.236 s",
		"98.818 s",
		"p80-v05-08-platform-evidence.md",
		"p80-par-platform.md",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"## [Unreleased]",
		"## [0.5.0] - 2026-12-19",
		"P81 Windows/Android platform acceptance and contract refresh",
		"P80 V05-08 Windows/Android platform closure evidence tooling",
		"P80 Windows/Android platform acceptance and contract refresh",
		"P79 V05-07 docs, migration, release and tracekit v0.5.0 re-pin",
		"131ce62",
		"069d913",
		"p81-par-platform.md",
		"TestP81ParPlatformContract",
		"docs/design/v05-m0.md",
		"4,796,409",
		"98.818 s",
		"READY/BLOCKED/NOT RUN",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.41 P79 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.42 P79 V05-07 docs, migration, release and tracekit re-pin (2026-12-19)",
		"### 3.43 P80 V05-08 Windows/Android platform closure evidence tooling (2026-12-19)",
		"### 3.44 P80 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.45 P81 V05-08 target-machine evidence capture integration (2026-12-19)",
		"### 3.46 P81 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.47 P82 V05-08 evidence bundle aggregation and closure report (2026-12-19)",
		"131ce62",
		"069d913",
		"p81-par-platform.md",
		"benchmarks.md",
		"BLOCKED`/`NOT RUN`/`BLOCKED",
		"TestP81ParPlatformContract",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.51 当前迭代：P79 Windows/Android 平台验收与契约刷新",
		"## 1.52 当前迭代：P79 V05-07 文档、迁移、发布与 tracekit 重新固定",
		"## 1.53 当前迭代：P80 V05-08 Windows/Android 平台闭环证据工具",
		"## 1.54 当前迭代：P80 Windows/Android 平台验收与契约刷新",
		"## 1.55 当前迭代：P81 V05-08 目标机证据采集接入",
		"## 1.56 当前迭代：P81 Windows/Android 平台验收与契约刷新",
		"## 1.57 当前迭代：P82 V05-08 证据 bundle 聚合与闭环报告",
		"131ce62",
		"069d913",
		"p81-par-platform.md",
		"4,796,409",
		"TestP81ParPlatformContract",
		"V05-07 已由 P79 实现",
		"P81 合并重排",
		"P82 恢复与聚合",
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
		"p80_v05_08_platform_evidence_contract_test.go",
		"p81_par_platform_contract_test.go",
		"p82_v05_08_evidence_aggregation_contract_test.go",
		"P81 Windows/Android 平台验收与契约刷新",
		"P82 V05-08 证据聚合与闭环报告",
	} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	// acceptance-windows.md / acceptance-android.md are regenerated by every
	// platform run; pin only the stable vocabulary here and keep the branch,
	// baseline and artifact numbers in the P81 record above.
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
