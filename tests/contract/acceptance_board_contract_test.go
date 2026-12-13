package contract_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestAcceptancePlatformBoardContract keeps the cross-platform acceptance
// board in docs/acceptance/README.md honest: every platform row must use a
// known status, link to its detailed checklist, and keep the real-device
// blockers visible. The board is the fast entry point operators use before
// diving into platform-smoke.md / platform-install-smoke.md.
func TestAcceptancePlatformBoardContract(t *testing.T) {
	doc := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))

	for _, want := range []string{
		"## 跨平台验收看板",
		"../platform-smoke.md",
		"../platform-install-smoke.md",
		"android-e2e.md",
		"platform-acceptance.md",
		"P41",
		"P40",
		"P38",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	rows := platformSmokeRows(t, doc, "跨平台验收看板", "## 跨平台验收看板", "## 场景")
	if len(rows) < 4 {
		t.Fatalf("cross-platform board has %d rows, want at least Linux/macOS/Windows/Android", len(rows))
	}

	required := map[string]string{
		"Linux":   "PASS",
		"macOS":   "N/A",
		"Windows": "../platform-smoke.md",
		"Android": "../platform-install-smoke.md",
	}
	for platform, want := range required {
		row := platformSmokeRowContaining(rows, platform)
		if row == nil {
			t.Errorf("cross-platform board is missing the %s row", platform)
			continue
		}
		if !strings.Contains(strings.Join(row, " "), want) {
			t.Errorf("%s board row is missing %q", platform, want)
		}
	}

	// The two real-device rows must keep both the build-level and install-level
	// checklist links; otherwise the board can look green while the unblock
	// steps disappear.
	for platform, want := range map[string]string{
		"Windows": "../platform-install-smoke.md",
		"Android": "android-e2e.md",
	} {
		row := platformSmokeRowContaining(rows, platform)
		if row == nil {
			continue
		}
		if !strings.Contains(strings.Join(row, " "), want) {
			t.Errorf("%s board row is missing %q", platform, want)
		}
	}
}

func platformSmokeRowContaining(rows [][]string, want string) []string {
	for _, row := range rows {
		if strings.Contains(row[0], want) {
			return row
		}
	}
	return nil
}
