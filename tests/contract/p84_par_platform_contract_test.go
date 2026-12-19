package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP84ParPlatformContract pins the P84 Windows/Android platform acceptance,
// contract and append-only documentation refresh:
//
//   - the record keeps the latest origin/main 4190752 baseline (after the P83
//     V05-08 evidence backfill review packet), refreshed Windows evidence
//     (25 test binaries, 4,839,133 B / 135-entry zip, 27.09 s single run), the
//     Android AAR/APK and 8-stage emulator counts (traffic_packets=530,
//     reconnect_traffic_packets=1998, stream-loss send_errors=0, fd
//     112 -> 117 -> 121, 199.14 s) and the P82 comparison;
//   - docs/benchmarks.md appends §38 without rewriting §37, records the
//     acceptance baseline as wall-clock observations (not throughput
//     benchmarks) and keeps the existing §33-§37 host-only boundary;
//   - docs/RELEASE.md appends §3.50, docs/ROADMAP.md appends §1.60 and
//     docs/design/v05-m0.md appends §8 without rewriting existing §3.41-§3.49
//     / §1.51-§1.59 / §5-§6, adding the P83 backfill boundary
//     (review_required=true, applied=false, upgrades_status=false, fixed
//     platform_status, tooling stays outside AAR/CLI) and host-only §38;
//   - CHANGELOG, known-issues, acceptance and contract indexes only append
//     P84 entries while preserving existing entries/order;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED; the live source stays at 0.5.0
//     with Android versionCode=8 and generated records keep stable
//     status/version vocabulary.
func TestP84ParPlatformContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p84-par-platform.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P84",
		"p84-par-platform",
		"4190752",
		"append-only",
		"V05-07",
		"V05-08",
		"0.5.0",
		"versionCode=8",
		"§3.41",
		"§1.51",
		"§3.49",
		"§1.59",
		"§3.50",
		"§1.60",
		"§33",
		"§34",
		"§38",
		"PASS_WITH_BLOCKED",
		"4,839,133",
		"85ab47b2da7347934475255d3bd710840c255f2a0552bcb0ed95870370877dab",
		"135 条目",
		"11,591,194",
		"**25** 个 `windows/amd64` 测试二进制",
		"27.09 s",
		"7,046,656",
		"2,497,024",
		"4,435,672",
		"4,435,664",
		"489275311395228f59b1855bac01248edfcec1114c0852917699015d79af5c16",
		"8,693,077",
		"2dd59957b4b18e06885f9e4de48b94035742f68c581899d68cbe3b9293417514",
		"com.medivhc.tuncake.demo",
		"traffic_packets=530",
		"reconnect_traffic_packets=1998",
		"send_errors=0",
		"fd=112",
		"fd=117",
		"fd=121",
		"112→117→121",
		"199.14 s",
		"| A9 android-performance/Doze | **NOT RUN** |",
		"| A10 android-real-device | **BLOCKED** |",
		"W7",
		"BLOCKED",
		"TestP84ParPlatformContract",
		"V05 设计平台矩阵缺口复核",
		"Windows 真实 Wintun",
		"preflight",
		"validate",
		"emit",
		"report",
		"backfill",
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
		"## 38. P84 跨平台验收基线：`main` `4190752`（P83 V05-08 回填后，append-only）",
		"4190752",
		"append-only",
		"V05-08",
		"4,839,133",
		"85ab47b2da7347934475255d3bd710840c255f2a0552bcb0ed95870370877dab",
		"135 条目",
		"27.09 s",
		"25",
		"4,435,672",
		"4,435,664",
		"8,693,077",
		"489275311395228f59b1855bac01248edfcec1114c0852917699015d79af5c16",
		"2dd59957b4b18e06885f9e4de48b94035742f68c581899d68cbe3b9293417514",
		"traffic_packets=530",
		"reconnect_traffic_packets=1998",
		"112→117→121",
		"199.14 s",
		"BLOCKED / NOT RUN / BLOCKED",
		"不是吞吐基准",
		"验收基线观测",
		"§33",
		"§34/§35/§36/§37/§38",
		"p84-par-platform.md",
	} {
		if !strings.Contains(bench, want) {
			t.Errorf("docs/benchmarks.md is missing %q", want)
		}
	}

	design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
	for _, want := range []string{
		"## 6. 平台说明（issue #10 / #11）",
		"## 8. P84 平台矩阵复核（append-only）",
		"P84 平台矩阵复核",
		"4190752",
		"p84-par-platform",
		"V05-07",
		"V05-08",
		"append-only",
		"backfill",
		"review_required=true",
		"applied=false",
		"upgrades_status=false",
		"platform_status",
		"evidence_status",
		"closure_ready",
		"不进入 AAR/APK",
		"`versionCode=8`",
		"Linux 保持 GA",
		"preview",
		"§33",
		"§34/§35/§36/§37/§38",
		"V05-08 平台闭环轨道仍未完成",
		"A8 模拟器",
		"A10 真机 PASS",
		"W7 仍 `BLOCKED`",
		"A9 仍 `NOT RUN`、",
		"A10 仍 `BLOCKED`",
		"不产生任何平台状态升级",
		"TestP84ParPlatformContract",
	} {
		if !strings.Contains(design, want) {
			t.Errorf("docs/design/v05-m0.md is missing %q", want)
		}
	}

	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{
		"4190752",
		"P84 复核",
		"p84-par-platform.md",
		"p83-v05-08-evidence-backfill.md",
		"p82-par-platform.md",
		"p82-v05-08-evidence-aggregation.md",
		"p81-par-platform.md",
		"p80-par-platform.md",
		"P79 V05-07 复核",
		"backfill",
		"review_required=true",
		"applied=false",
		"upgrades_status=false",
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
		"P84",
		"p84-par-platform.md",
		"4,839,133",
		"135 条目",
		"4,435,664",
		"4,435,672",
		"8,693,077",
		"traffic_packets=530",
		"reconnect_traffic_packets=1998",
		"112→117→121",
		"27.09 s",
		"199.14 s",
		"p83-v05-08-evidence-backfill.md",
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
		"p83_v05_08_evidence_backfill_contract_test.go",
		"p82_v05_08_evidence_aggregation_contract_test.go",
		"p82_par_platform_contract_test.go",
		"p84_par_platform_contract_test.go",
		"P84 Windows/Android 平台验收与契约刷新（append-only）",
		"P83 V05-08 证据回填复核单",
		"P82 Windows/Android 平台验收与契约刷新",
	} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"## [Unreleased]",
		"## [0.5.0] - 2026-12-19",
		"P84 Windows/Android platform acceptance and contract refresh",
		"P83 V05-08 evidence backfill review packet",
		"P82 V05-08 evidence bundle aggregation and closure report",
		"P81 V05-08 target-machine evidence capture integration",
		"P80 V05-08 Windows/Android platform closure evidence tooling",
		"P79 V05-07 docs, migration, release and tracekit v0.5.0 re-pin",
		"4190752",
		"p84-par-platform.md",
		"TestP84ParPlatformContract",
		"4,839,133",
		"199.14 s",
		"backfill",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}
	// P84 is the newest Unreleased entry and must precede P83; existing entry
	// order below stays intact.
	if i84, i83 := strings.Index(changelog, "P84 Windows/Android platform acceptance and contract refresh"), strings.Index(changelog, "P83 V05-08 evidence backfill review packet"); i84 < 0 || i83 < 0 || i84 > i83 {
		t.Errorf("CHANGELOG.md must put the P84 entry before the preserved P83 entry (P84=%d P83=%d)", i84, i83)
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
		"### 3.48 P82 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.49 P83 V05-08 evidence backfill review packet (2026-12-19)",
		"### 3.50 P84 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"4190752",
		"p84-par-platform.md",
		"4,839,133",
		"199.14 s",
		"BLOCKED`/`NOT RUN`/`BLOCKED",
		"TestP84ParPlatformContract",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}
	for _, h := range []string{
		"### 3.41 P79 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.42 P79 V05-07 docs, migration, release and tracekit re-pin (2026-12-19)",
		"### 3.43 P80 V05-08 Windows/Android platform closure evidence tooling (2026-12-19)",
		"### 3.44 P80 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.45 P81 V05-08 target-machine evidence capture integration (2026-12-19)",
		"### 3.46 P81 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.47 P82 V05-08 evidence bundle aggregation and closure report (2026-12-19)",
		"### 3.48 P82 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		"### 3.49 P83 V05-08 evidence backfill review packet (2026-12-19)",
		"### 3.50 P84 Windows/Android platform acceptance and contract refresh (2026-12-19)",
	} {
		if c := strings.Count(release, h); c != 1 {
			t.Errorf("docs/RELEASE.md heading %q appears %d times, want 1", h, c)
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
		"## 1.58 当前迭代：P82 Windows/Android 平台验收与契约刷新",
		"## 1.59 当前迭代：P83 V05-08 证据回填复核单",
		"## 1.60 当前迭代：P84 Windows/Android 平台验收与契约刷新",
		"4190752",
		"p84-par-platform.md",
		"4,839,133",
		"199.14 s",
		"TestP84ParPlatformContract",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}
	for _, h := range []string{
		"## 1.51 当前迭代：P79 Windows/Android 平台验收与契约刷新",
		"## 1.52 当前迭代：P79 V05-07 文档、迁移、发布与 tracekit 重新固定",
		"## 1.53 当前迭代：P80 V05-08 Windows/Android 平台闭环证据工具",
		"## 1.54 当前迭代：P80 Windows/Android 平台验收与契约刷新",
		"## 1.55 当前迭代：P81 V05-08 目标机证据采集接入",
		"## 1.56 当前迭代：P81 Windows/Android 平台验收与契约刷新",
		"## 1.57 当前迭代：P82 V05-08 证据 bundle 聚合与闭环报告",
		"## 1.58 当前迭代：P82 Windows/Android 平台验收与契约刷新",
		"## 1.59 当前迭代：P83 V05-08 证据回填复核单",
		"## 1.60 当前迭代：P84 Windows/Android 平台验收与契约刷新",
	} {
		if c := strings.Count(roadmap, h); c != 1 {
			t.Errorf("docs/ROADMAP.md heading %q appears %d times, want 1", h, c)
		}
	}

	// Generated acceptance records are refreshed by this P84 run; pin their
	// branch/commit plus stable status/version vocabulary and keep the detailed
	// artifact numbers in the P84 record and benchmarks §38.
	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{
		"分支 `p84-par-platform`",
		"基线提交 `4190752838e2`",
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
		"分支 `p84-par-platform`",
		"基线提交 `4190752838e2`",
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
