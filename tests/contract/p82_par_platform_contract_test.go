package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP82ParPlatformContract pins the P82 Windows/Android platform acceptance,
// contract and documentation refresh:
//
//   - the record keeps the origin/main 5970d31 baseline plus reconciliation
//     commit ebfb4a2, refreshed Windows evidence (25 test binaries,
//     4,815,060 B / 132-entry zip, 12.910 s single run), the Android AAR/APK
//     and 8-stage emulator counts (traffic_packets=1998,
//     reconnect_traffic_packets=1998, stream-loss send_errors=0, fd
//     112 -> 117 -> 120, 230.350 s) and the P81 comparison;
//   - docs/benchmarks.md §37 records the acceptance baseline as wall-clock
//     observations (not throughput benchmarks) and keeps §35/§36 while
//     restoring the P81 V05-08 capture records;
//   - docs/design/v05-m0.md §5/§6 platform matrix adds the restored V05-08
//     capture wiring boundaries (emit + e2e -EvidenceJson/--evidence-json
//     only produce bundles that still need validate; tooling stays outside
//     AAR/CLI; host-only §33/§34/§35/§36/§37 boundary);
//   - CHANGELOG / RELEASE / ROADMAP / known-issues / acceptance and contract
//     indexes point at the P82 record while restoring the P81 V05-08 capture
//     record/indexes and keeping the canonical numbering;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED; the live source stays at
//     0.5.0 with Android versionCode=8 and the generated records keep stable
//     status/version vocabulary.
func TestP82ParPlatformContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p82-par-platform.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P82",
		"p82-par-platform",
		"5970d31",
		"ebfb4a2",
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
		"§3.47",
		"§1.57",
		"§3.48",
		"§1.58",
		"§33",
		"§34",
		"§36",
		"§37",
		"PASS_WITH_BLOCKED",
		"4,815,060",
		"d2790a707791a531b0a6e5770cfec56806bb0e899add462212dfc6916be1cd11",
		"132 条目",
		"11,506,262",
		"**25** 个 `windows/amd64` 测试二进制",
		"12.910 s",
		"7,046,656",
		"2,497,024",
		"4,435,638",
		"4,435,624",
		"d5ae7f4d3a7e5b38777bbe86fa48e58ae08bea068a6fb64c3d52d92424d6df8a",
		"8,693,085",
		"12bbcd98f601e3c0045bdeff0f9924c8e52fa2cb1bdfce7a4fdbff2276be7ac5",
		"com.medivhc.tuncake.demo",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"send_errors=0",
		"fd=112",
		"fd=117",
		"fd=120",
		"112→117→120",
		"230.350 s",
		"| A9 android-performance/Doze | **NOT RUN** |",
		"| A10 android-real-device | **BLOCKED** |",
		"W7",
		"BLOCKED",
		"TestP82ParPlatformContract",
		"V05 设计平台矩阵缺口复核",
		"Windows 真实 Wintun",
		"preflight",
		"emit",
		"-EvidenceJson",
		"--evidence-json",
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
		"## 36. P81 跨平台验收基线：`main` `131ce62` + 重排 `069d913`（P80 平台与 V05-08 后）",
		"## 37. P82 跨平台验收基线：`main` `5970d31` + 重排 `ebfb4a2`（P81 平台与 V05-08 采集接入后）",
		"5970d31",
		"ebfb4a2",
		"V05-08",
		"4,815,060",
		"d2790a707791a531b0a6e5770cfec56806bb0e899add462212dfc6916be1cd11",
		"132 条目",
		"12.910 s",
		"25",
		"4,435,638",
		"4,435,624",
		"8,693,085",
		"d5ae7f4d3a7e5b38777bbe86fa48e58ae08bea068a6fb64c3d52d92424d6df8a",
		"12bbcd98f601e3c0045bdeff0f9924c8e52fa2cb1bdfce7a4fdbff2276be7ac5",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"112→117→120",
		"230.350 s",
		"BLOCKED / NOT RUN / BLOCKED",
		"不是吞吐基准",
		"验收基线观测",
		"§33",
		"§34/§35/§36/§37",
		"p82-par-platform.md",
	} {
		if !strings.Contains(bench, want) {
			t.Errorf("docs/benchmarks.md is missing %q", want)
		}
	}

	design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
	for _, want := range []string{
		"## 6. 平台说明（issue #10 / #11）",
		"P82 平台矩阵复核注记",
		"P82 平台矩阵注记",
		"5970d31",
		"ebfb4a2",
		"V05-07",
		"V05-08",
		"scripts/v05-platform-evidence.py emit",
		"-EvidenceJson",
		"--evidence-json",
		"preflight",
		"READY/BLOCKED/NOT RUN",
		"synthetic: true",
		"upgrades_status=false",
		"不进入 AAR/APK",
		"`versionCode=8`",
		"Linux 保持 GA",
		"preview",
		"`docs/benchmarks.md` §33",
		"§34/§35/§36/§37",
		"V05-08 目标机证据轨道",
		"A8 模拟器证据不升级为 A10 真机 PASS",
		"V05-07 也不声明真机 GA",
		"W7 仍 `BLOCKED`",
		"A9 仍 `NOT RUN`、A10 仍 `BLOCKED`",
		"不产生任何平台状态升级",
	} {
		if !strings.Contains(design, want) {
			t.Errorf("docs/design/v05-m0.md is missing %q", want)
		}
	}

	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{
		"5970d31",
		"ebfb4a2",
		"P82 复核",
		"p82-par-platform.md",
		"p81-par-platform.md",
		"p81-v05-08-evidence-capture.md",
		"p80-v05-08-platform-evidence.md",
		"p80-par-platform.md",
		"P79 V05-07 复核",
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
		"P82",
		"p82-par-platform.md",
		"4,815,060",
		"132 条目",
		"4,435,624",
		"4,435,638",
		"8,693,085",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"112→117→120",
		"12.910 s",
		"230.350 s",
		"p81-v05-08-evidence-capture.md",
		"p80-v05-08-platform-evidence.md",
		"p80-par-platform.md",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{
		"p81_v05_08_evidence_capture_contract_test.go",
		"p80_v05_08_platform_evidence_contract_test.go",
		"p82_par_platform_contract_test.go",
		"P82 Windows/Android 平台验收与契约刷新",
		"P81 V05-08 目标机证据采集接入",
	} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"## [Unreleased]",
		"## [0.5.0] - 2026-12-19",
		"P82 Windows/Android platform acceptance and contract refresh",
		"P81 Windows/Android platform acceptance and contract refresh",
		"P81 V05-08 target-machine evidence capture integration",
		"P80 V05-08 Windows/Android platform closure evidence tooling",
		"P79 V05-07 docs, migration, release and tracekit v0.5.0 re-pin",
		"5970d31",
		"ebfb4a2",
		"p82-par-platform.md",
		"TestP82ParPlatformContract",
		"docs/design/v05-m0.md",
		"4,815,060",
		"230.350 s",
		"preflight",
		"READY/BLOCKED/NOT RUN",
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
		"### 3.45 P81 V05-08 target-machine evidence capture integration (2026-12-19)",
		"### 3.46 P81 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.47 P82 V05-08 evidence bundle aggregation and closure report (2026-12-19)",
		"### 3.48 P82 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"5970d31",
		"ebfb4a2",
		"p82-par-platform.md",
		"4,815,060",
		"230.350 s",
		"BLOCKED`/`NOT RUN`/`BLOCKED",
		"TestP82ParPlatformContract",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}
	for _, h := range []string{
		"### 3.41 P79 V05-07 docs, migration, release and tracekit re-pin (2026-12-19)",
		"### 3.42 P79 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.43 P80 V05-08 Windows/Android platform closure evidence tooling (2026-12-19)",
		"### 3.44 P80 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.45 P81 V05-08 target-machine evidence capture integration (2026-12-19)",
		"### 3.46 P81 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.47 P82 V05-08 evidence bundle aggregation and closure report (2026-12-19)",
		"### 3.48 P82 Windows/Android platform acceptance and contract refresh (2026-12-19)",
	} {
		if c := strings.Count(release, h); c != 1 {
			t.Errorf("docs/RELEASE.md heading %q appears %d times, want 1", h, c)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.51 当前迭代：P79 V05-07 文档、迁移、发布与 tracekit 重新固定",
		"## 1.52 当前迭代：P79 Windows/Android 平台验收与契约刷新",
		"## 1.53 当前迭代：P80 V05-08 Windows/Android 平台闭环证据工具",
		"## 1.54 当前迭代：P80 Windows/Android 平台验收与契约刷新",
		"## 1.55 当前迭代：P81 V05-08 目标机证据采集接入",
		"## 1.56 当前迭代：P81 Windows/Android 平台验收与契约刷新",
		"## 1.57 当前迭代：P82 V05-08 证据 bundle 聚合与闭环报告",
		"## 1.58 当前迭代：P82 Windows/Android 平台验收与契约刷新",
		"5970d31",
		"ebfb4a2",
		"p82-par-platform.md",
		"4,815,060",
		"230.350 s",
		"TestP82ParPlatformContract",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}
	for _, h := range []string{
		"## 1.51 当前迭代：P79 V05-07 文档、迁移、发布与 tracekit 重新固定",
		"## 1.52 当前迭代：P79 Windows/Android 平台验收与契约刷新",
		"## 1.53 当前迭代：P80 V05-08 Windows/Android 平台闭环证据工具",
		"## 1.54 当前迭代：P80 Windows/Android 平台验收与契约刷新",
		"## 1.55 当前迭代：P81 V05-08 目标机证据采集接入",
		"## 1.56 当前迭代：P81 Windows/Android 平台验收与契约刷新",
		"## 1.57 当前迭代：P82 V05-08 证据 bundle 聚合与闭环报告",
		"## 1.58 当前迭代：P82 Windows/Android 平台验收与契约刷新",
	} {
		if c := strings.Count(roadmap, h); c != 1 {
			t.Errorf("docs/ROADMAP.md heading %q appears %d times, want 1", h, c)
		}
	}

	// Generated acceptance records are refreshed by this P82 run; pin their
	// branch/commit plus stable status/version vocabulary and keep the detailed
	// artifact numbers in the P82 record and benchmarks §37.
	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{
		"分支 `p82-par-platform`",
		"基线提交 `ebfb4a2adcc6`",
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
		"分支 `p82-par-platform`",
		"基线提交 `ebfb4a2adcc6`",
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
