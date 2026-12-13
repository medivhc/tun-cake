package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP48WindowsSmokeReviveRecord pins the evidence produced by the revived
// Windows build-host smoke. P43/P44 are already in main, so P48 adds a fresh
// run record instead of a second implementation: the doc must keep the branch,
// base commit, check statuses, artifact size/digest and the explicit W7
// BLOCKED / Wine SKIP boundary.
func TestP48WindowsSmokeReviveRecord(t *testing.T) {
	doc := readContractText(t, filepath.Join("docs", "platform-smoke.md"))
	for _, want := range []string{
		"P48",
		"p48-win-smoke-revive",
		"d2216df",
		"scripts/smoke-windows-build.sh",
		"PASS_WITH_BLOCKED",
		"4,072,394 B",
		"04c840ccce5afbb44e31719765e41e34977deeb6b0f4d05bf577877ebd1a8a7c",
		"wine-tests",
		"SKIP",
		"real-wintun",
		"BLOCKED",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("docs/platform-smoke.md is missing %q", want)
		}
	}

	// The revived record is only meaningful while the P43/P44 assets it ran
	// still exist in the tree.
	for _, rel := range []string{
		"scripts/smoke-windows-build.sh",
		"scripts/smoke-windows.ps1",
		"scripts/e2e-windows.ps1",
	} {
		if _, err := os.Stat(filepath.Join("..", "..", rel)); err != nil {
			t.Errorf("missing P43/P44 asset %s: %v", rel, err)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P48 Windows smoke revive",
		"TestP48WindowsSmokeReviveRecord",
		"4,072,394-byte",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"P48 Windows 冒烟复兴",
		"p48-win-smoke-revive",
		"d2216df",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	acceptance := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P48 / `p48-win-smoke-revive`",
		"platform-smoke.md",
		"4,072,394 B",
	} {
		if !strings.Contains(acceptance, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}
}
