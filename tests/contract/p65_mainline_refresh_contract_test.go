package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP65MainlineRefreshContract pins the P65 mainline refresh:
//
//   - Windows build-host/package smoke and Android x86_64 emulator E2E were
//     rerun on origin/main 6b02bff after P64 merged;
//   - the generated acceptance records and 0.4.x release checklist carry the
//     new baseline, the A8 PASS evidence and the traffic counters;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED and the version stays 0.4.0.
func TestP65MainlineRefreshContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p65-mainline-refresh.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P65",
		"p65-mainline-refresh",
		"6b02bff",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"traffic_packets=3196",
		"reconnect_traffic_packets=1998",
		"A8",
		"W7",
		"A9",
		"A10",
		"BLOCKED",
		"NOT RUN",
		"120 PASS / 0 FAIL",
		"TestP65MainlineRefreshContract",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	readme := readContractText(t, "README.md")
	for _, want := range []string{"P65", "Android x86_64", "验收记录"} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md is missing %q", want)
		}
	}

	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{
		"p65-mainline-refresh",
		"6b02bff1b7b6",
		"0.4.0",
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
		"p65-mainline-refresh",
		"6b02bff1b7b6",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"| PASS | A8 | android-emulator |",
		"| BLOCKED | A10 | android-real-device |",
	} {
		if !strings.Contains(android, want) {
			t.Errorf("docs/acceptance-android.md is missing %q", want)
		}
	}

	checklist := readContractText(t, filepath.Join("docs", "release-checklist.md"))
	for _, want := range []string{
		"0.4.x 线",
		"p65-mainline-refresh",
		"6b02bff",
		"13. P65 主线续段复核证据",
		"PASS_WITH_BLOCKED",
		"A8",
		"traffic_packets=3196",
		"reconnect_traffic_packets=1998",
		"W7",
		"A9",
		"A10",
		"NOT RUN",
		"BLOCKED",
	} {
		if !strings.Contains(checklist, want) {
			t.Errorf("docs/release-checklist.md is missing %q", want)
		}
	}

	smoke := readContractText(t, filepath.Join("docs", "platform-smoke.md"))
	for _, want := range []string{
		"P65",
		"6b02bff",
		"A8",
		"traffic_packets=3196",
		"reconnect_traffic_packets=1998",
		"W7",
		"A10",
		"BLOCKED",
	} {
		if !strings.Contains(smoke, want) {
			t.Errorf("docs/platform-smoke.md is missing %q", want)
		}
	}

	acceptance := readContractText(t, filepath.Join("docs", "platform-acceptance.md"))
	for _, want := range []string{
		"P65",
		"6b02bff",
		"A8",
		"traffic_packets=3196",
		"BLOCKED",
	} {
		if !strings.Contains(acceptance, want) {
			t.Errorf("docs/platform-acceptance.md is missing %q", want)
		}
	}

	matrix := readContractText(t, filepath.Join("docs", "platform-smoke-matrix.md"))
	for _, want := range []string{
		"P65 主线续段",
		"6b02bff",
		"A-S14",
		"traffic_packets=3196",
	} {
		if !strings.Contains(matrix, want) {
			t.Errorf("docs/platform-smoke-matrix.md is missing %q", want)
		}
	}
	rows := platformSmokeRows(t, matrix, "platform smoke matrix",
		"## 2. 冒烟矩阵", "### 2.1")
	for id, want := range map[string]string{
		"W7":  "BLOCKED",
		"A8":  "PASS",
		"A9":  "NOT RUN",
		"A10": "BLOCKED",
	} {
		row := platformSmokeRowByID(rows, id)
		if row == nil {
			t.Errorf("canonical matrix is missing %s", id)
			continue
		}
		if got := normalizeP62Status(row[3]); !strings.HasPrefix(got, want) {
			t.Errorf("canonical row %s status = %q, want prefix %s", id, got, want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"1.30 当前迭代：P65 主线续段回归",
		"p65-mainline-refresh",
		"docs/acceptance/p65-mainline-refresh.md",
		"TestP65MainlineRefreshContract",
		"W7/A9/A10",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P65 mainline refresh",
		"6b02bff",
		"traffic_packets=3196",
		"reconnect_traffic_packets=1998",
		"docs/acceptance/p65-mainline-refresh.md",
		"TestP65MainlineRefreshContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{"P65", "p65-mainline-refresh.md"} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	contractIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{"p65_mainline_refresh_contract_test.go", "P65 主线续段"} {
		if !strings.Contains(contractIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	daemon := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
	if !strings.Contains(daemon, `var version = "0.4.0"`) {
		t.Error(`cmd/tun-cake/main.go must keep var version = "0.4.0"`)
	}
}
