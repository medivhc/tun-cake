package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP63DocsContract pins the pre-release documentation refresh: the user
// entry points must link the post-0.4.0 regression records, known issues and
// the expanded W/A scenario matrix, while keeping the version and the
// target-device status vocabulary unchanged.
func TestP63DocsContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p63-docs.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P63",
		"p63-docs",
		"09faafc",
		"0.4.0",
		"W-S1",
		"A-S14",
		"W7",
		"A10",
		"A9",
		"BLOCKED",
		"NOT RUN",
		"TestP63DocsContract",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	readme := readContractText(t, "README.md")
	for _, want := range []string{
		"docs/contracts.md",
		"docs/known-issues.md",
		"W-S/A-S",
		"F_DUPFD_CLOEXEC",
		"W7",
		"A10",
		"A9",
		"BLOCKED",
		"NOT RUN",
	} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md is missing %q", want)
		}
	}

	quickstart := readContractText(t, filepath.Join("docs", "manual", "quickstart.md"))
	for _, want := range []string{
		"P59–P62",
		"../contracts.md",
		"../known-issues.md",
		"../platform-smoke-matrix.md",
		"W7",
		"A10",
		"A9",
		"BLOCKED",
		"NOT RUN",
	} {
		if !strings.Contains(quickstart, want) {
			t.Errorf("docs/manual/quickstart.md is missing %q", want)
		}
	}

	manual := readContractText(t, filepath.Join("docs", "manual", "README.md"))
	for _, want := range []string{
		"P59–P62",
		"P63",
		"../contracts.md",
		"../known-issues.md",
	} {
		if !strings.Contains(manual, want) {
			t.Errorf("docs/manual/README.md is missing %q", want)
		}
	}

	platforms := readContractText(t, filepath.Join("docs", "PLATFORMS.md"))
	for _, want := range []string{
		"P63",
		"2026-12-14",
		"F_DUPFD_CLOEXEC",
		"io.ErrNoProgress",
		"errWintunShortRing",
		"W-S1",
		"A-S14",
		"known-issues.md",
		"W7",
		"A10",
		"A9",
		"BLOCKED",
		"NOT RUN",
	} {
		if !strings.Contains(platforms, want) {
			t.Errorf("docs/PLATFORMS.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"1.28 当前迭代：P63 发布前文档包",
		"p63-docs",
		"docs/acceptance/p63-docs.md",
		"TestP63DocsContract",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P63 pre-release documentation refresh",
		"p63-docs",
		"docs/acceptance/p63-docs.md",
		"TestP63DocsContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{"P63", "p63-docs.md"} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	// P63 is documentation-only: its record stays at 0.4.0, while the live
	// source version follows the current release (0.5.0).
	// baseline so the refreshed pages cannot silently announce a new release.
	daemon := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
	if !strings.Contains(daemon, `var version = "0.5.0"`) {
		t.Errorf("cmd/tun-cake/main.go must keep var version = \"0.5.0\"")
	}
}
