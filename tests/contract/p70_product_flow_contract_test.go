package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP70ProductFlowContract pins the P70 install-to-first-capture walkthrough:
//
//   - docs/acceptance/p70-product-flow.md keeps both platform journeys, the
//     first-capture definition, the W-P1..W-P8 / A-P1..A-P6 screenshot
//     checklist and the honest note that the emulator framebuffer read back
//     all black (so no screenshot is committed);
//   - docs/install.md keeps the Windows §3.4 and Android §4.6 first-capture
//     sections and links back to the record anchors;
//   - known-issues keeps the P69 tokens and adds the P70 re-check without
//     upgrading KI-01..KI-04;
//   - CHANGELOG / RELEASE / ROADMAP / the acceptance and contract indexes
//     point at the P70 record, W7/A9/A10 keep BLOCKED/NOT RUN/BLOCKED and the
//     version stays 0.4.0.
func TestP70ProductFlowContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p70-product-flow.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P70",
		"p70-product-flow",
		"d09da8e",
		"0.4.0",
		"com.medivhc.tuncake.demo",
		"versionCode=7",
		"tun-cake0",
		"udp.port == 9999",
		"10.99.0.2:9999",
		"10.8.0.1:9",
		"packets=200/200",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"forwarded=true",
		"4,235,980",
		"27a41c96",
		"uiautomator",
		"screencap",
		"screenrecord",
		"W-P1",
		"W-P2",
		"W-P3",
		"W-P4",
		"W-P5",
		"W-P6",
		"W-P7",
		"W-P8",
		"A-P1",
		"A-P2",
		"A-P3",
		"A-P4",
		"A-P5",
		"A-P6",
		"BLOCKED",
		"NOT RUN",
		"`BLOCKED`/`NOT RUN`/`BLOCKED`",
		"x86_64 模拟器 PASS 不升级为真机 PASS",
		"TestP70ProductFlowContract",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	install := readContractText(t, filepath.Join("docs", "install.md"))
	for _, want := range []string{
		"### 3.4 首次抓包与截图（目标机）",
		"### 4.6 首次抓包与截图（模拟器/真机）",
		"acceptance/p70-product-flow.md#windows",
		"acceptance/p70-product-flow.md#android",
		"tun_cake_packets_total",
		"adb exec-out screencap -p",
		"10.99.0.2:9999",
		"10.8.0.1:9",
		"com.medivhc.tuncake.demo",
	} {
		if !strings.Contains(install, want) {
			t.Errorf("docs/install.md is missing %q", want)
		}
	}

	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{
		"d09da8e",
		"371def4",
		"P69 复核",
		"P70 复核",
		"p69-bench-iter.md",
		"p70-product-flow.md",
		"KI-01",
		"KI-04",
	} {
		if !strings.Contains(issues, want) {
			t.Errorf("docs/known-issues.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P70",
		"p70-product-flow.md",
		"4,235,980",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P70",
		"p70-product-flow.md",
		"TestP70ProductFlowContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	for file, wants := range map[string][]string{
		filepath.Join("docs", "RELEASE.md"): {
			"### 3.27 P70",
			"p70-product-flow.md",
		},
		filepath.Join("docs", "ROADMAP.md"): {
			"## 1.37 当前迭代：P70",
			"p70-product-flow.md",
		},
		filepath.Join("tests", "contract", "README.md"): {
			"p70_product_flow_contract_test.go",
		},
	} {
		text := readContractText(t, file)
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s is missing %q", file, want)
			}
		}
	}
}
