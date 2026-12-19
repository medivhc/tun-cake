package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP83ParPlatformContract pins the P83 Windows/Android platform acceptance,
// contract and documentation refresh:
//
//   - the record keeps the origin/main e38ebc3 baseline plus reconciliation
//     commit 17f0a45, refreshed Windows evidence (25 test binaries,
//     4,833,568 B / 134-entry zip, 14.18 s single run), the Android AAR/APK and
//     8-stage emulator counts (traffic_packets=3991,
//     reconnect_traffic_packets=1998, stream-loss send_errors=0, fd
//     110 -> 117 -> 119, 68.92 s) and the P82 comparison;
//   - docs/benchmarks.md §38 records the acceptance baseline as wall-clock
//     observations (not throughput benchmarks) and keeps §37 while restoring
//     the P82 aggregation/platform records and canonical numbering;
//   - docs/design/v05-m0.md §5/§6 platform matrix adds the P82 report
//     aggregation boundary (evidence_status/closure_ready only, platform_status
//     fixed, upgrades_status=false, no auto ledger backfill, tooling stays
//     outside AAR/CLI; host-only §33/§34/§35/§36/§37/§38 boundary);
//   - CHANGELOG / RELEASE / ROADMAP / known-issues / acceptance and contract
//     indexes point at the P83 record while restoring the clobbered V05
//     records/indexes and keeping the canonical numbering;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED; the live source stays at
//     0.5.0 with Android versionCode=8 and the generated records keep stable
//     status/version vocabulary.
func TestP83ParPlatformContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p83-par-platform.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P83",
		"p83-par-platform",
		"e38ebc3",
		"17f0a45",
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
		"§3.49",
		"§1.59",
		"§33",
		"§34",
		"§38",
		"PASS_WITH_BLOCKED",
		"4,833,568",
		"a76ceccc7b154c6774328c2e41b11e52a1d32340f1256e29e8e2e848c0c7b281",
		"134 条目",
		"11,571,385",
		"**25** 个 `windows/amd64` 测试二进制",
		"14.18 s",
		"7,046,656",
		"2,497,024",
		"4,435,634",
		"4,435,663",
		"dd5120d606a4b4c4eafa8e5451c560ea1763cc0c244b3242dbb5a5c599b671cd",
		"8,693,109",
		"da43ecbdba48b05045835c2b8adfb4f03461d191a69e8a6c48904e8abcb00c19",
		"com.medivhc.tuncake.demo",
		"traffic_packets=3991",
		"reconnect_traffic_packets=1998",
		"send_errors=0",
		"fd=110",
		"fd=117",
		"fd=119",
		"110→117→119",
		"68.92 s",
		"| A9 android-performance/Doze | **NOT RUN** |",
		"| A10 android-real-device | **BLOCKED** |",
		"W7",
		"BLOCKED",
		"TestP83ParPlatformContract",
		"V05 设计平台矩阵缺口复核",
		"Windows 真实 Wintun",
		"preflight",
		"emit",
		"report",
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
		"## 37. P82 跨平台验收基线：`main` `5970d31` + 重排 `ebfb4a2`（P81 平台与 V05-08 采集接入后）",
		"## 38. P83 跨平台验收基线：`main` `e38ebc3` + 重排 `17f0a45`（P82 平台与 V05-08 聚合后）",
		"e38ebc3",
		"17f0a45",
		"V05-08",
		"4,833,568",
		"a76ceccc7b154c6774328c2e41b11e52a1d32340f1256e29e8e2e848c0c7b281",
		"134 条目",
		"14.18 s",
		"25",
		"4,435,634",
		"4,435,663",
		"8,693,109",
		"dd5120d606a4b4c4eafa8e5451c560ea1763cc0c244b3242dbb5a5c599b671cd",
		"da43ecbdba48b05045835c2b8adfb4f03461d191a69e8a6c48904e8abcb00c19",
		"traffic_packets=3991",
		"reconnect_traffic_packets=1998",
		"110→117→119",
		"68.92 s",
		"BLOCKED / NOT RUN / BLOCKED",
		"不是吞吐基准",
		"验收基线观测",
		"§33",
		"§34/§35/§36/§37",
		"p83-par-platform.md",
	} {
		if !strings.Contains(bench, want) {
			t.Errorf("docs/benchmarks.md is missing %q", want)
		}
	}

	design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
	for _, want := range []string{
		"## 6. 平台说明（issue #10 / #11）",
		"P83 平台矩阵复核注记",
		"P83 平台矩阵注记",
		"P83 复核补充",
		"e38ebc3",
		"17f0a45",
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
		"§34/§35/§36/§37/§38",
		"V05-08 目标机证据轨道",
		"A8 模拟器证据不升级为 A10 真机 PASS",
		"V05-07 也不声明真机 GA",
		"W7 仍 `BLOCKED`",
		"A9 仍 `NOT RUN`、A10 仍 `BLOCKED`",
		"不产生任何平台状态升级",
		"evidence_status",
		"closure_ready",
		"platform_status",
	} {
		if !strings.Contains(design, want) {
			t.Errorf("docs/design/v05-m0.md is missing %q", want)
		}
	}

	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{
		"e38ebc3",
		"17f0a45",
		"P83 复核",
		"p83-par-platform.md",
		"p82-par-platform.md",
		"p82-v05-08-evidence-aggregation.md",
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
		"P83",
		"p83-par-platform.md",
		"4,833,568",
		"134 条目",
		"4,435,663",
		"4,435,634",
		"8,693,109",
		"traffic_packets=3991",
		"reconnect_traffic_packets=1998",
		"110→117→119",
		"14.18 s",
		"68.92 s",
		"p82-par-platform.md",
		"p82-v05-08-evidence-aggregation.md",
		"p81-v05-08-evidence-capture.md",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{
		"p82_v05_08_evidence_aggregation_contract_test.go",
		"p82_par_platform_contract_test.go",
		"p83_par_platform_contract_test.go",
		"P83 Windows/Android 平台验收与契约刷新",
		"P82 Windows/Android 平台验收与契约刷新",
		"P82 V05-08 证据聚合与闭环报告",
	} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"## [Unreleased]",
		"## [0.5.0] - 2026-12-19",
		"P83 Windows/Android platform acceptance and contract refresh",
		"P82 Windows/Android platform acceptance and contract refresh",
		"P82 V05-08 evidence bundle aggregation and closure report",
		"P81 V05-08 target-machine evidence capture integration",
		"P80 V05-08 Windows/Android platform closure evidence tooling",
		"P79 V05-07 docs, migration, release and tracekit v0.5.0 re-pin",
		"e38ebc3",
		"17f0a45",
		"p83-par-platform.md",
		"TestP83ParPlatformContract",
		"4,833,568",
		"68.92 s",
		"report",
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
		"### 3.49 P83 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"e38ebc3",
		"17f0a45",
		"p83-par-platform.md",
		"4,833,568",
		"68.92 s",
		"BLOCKED`/`NOT RUN`/`BLOCKED",
		"TestP83ParPlatformContract",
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
		"### 3.49 P83 Windows/Android platform acceptance and contract refresh (2026-12-19)",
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
		"## 1.59 当前迭代：P83 Windows/Android 平台验收与契约刷新",
		"e38ebc3",
		"17f0a45",
		"p83-par-platform.md",
		"4,833,568",
		"68.92 s",
		"TestP83ParPlatformContract",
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
		"## 1.59 当前迭代：P83 Windows/Android 平台验收与契约刷新",
	} {
		if c := strings.Count(roadmap, h); c != 1 {
			t.Errorf("docs/ROADMAP.md heading %q appears %d times, want 1", h, c)
		}
	}

	// Generated acceptance records are refreshed by this P83 run; pin their
	// branch/commit plus stable status/version vocabulary and keep the detailed
	// artifact numbers in the P83 record and benchmarks §38.
	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{
		"分支 `p83-par-platform`",
		"基线提交 `17f0a45d8d4a`",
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
		"分支 `p83-par-platform`",
		"基线提交 `17f0a45d8d4a`",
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
