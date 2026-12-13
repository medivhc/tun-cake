package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP58ReleaseVerificationContract pins the formal 0.4.0 release checks:
// one script proves source/CHANGELOG/artifact version agreement, the Windows
// acceptance record is refreshed for 0.4.0, and the target-device checks stay
// blocked. It also keeps the release record, checklist and changelog honest.
func TestP58ReleaseVerificationContract(t *testing.T) {
	script := filepath.Join("scripts", "verify-release-version.sh")
	source := readContractText(t, script)
	for _, want := range []string{
		"--dir",
		"--version",
		"--report",
		"CHANGELOG.md",
		"release-notes",
		"release-manifest.txt",
		"verify-release-artifacts.sh",
		"version-check: result:",
		"PASS",
		"FAIL",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("%s is missing %q", script, want)
		}
	}
	if info, err := os.Stat(filepath.Join("..", "..", script)); err != nil {
		t.Errorf("release version verifier is missing: %v", err)
	} else if info.Mode()&0o111 == 0 {
		t.Errorf("%s is not executable", script)
	}

	makefile := readContractText(t, "Makefile")
	for _, want := range []string{
		"verify-version:",
		"verify-release:",
		"scripts/verify-release-version.sh",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile is missing %q", want)
		}
	}

	record := readContractText(t, filepath.Join("docs", "acceptance", "p58-release-040.md"))
	for _, want := range []string{
		"P58",
		"p58-release-040",
		"0.4.0",
		"CHANGELOG",
		"release-manifest.txt",
		"verify-release-version.sh",
		"verify-release-artifacts.sh",
		"PASS_WITH_BLOCKED",
		"W7",
		"BLOCKED",
		"A9",
		"NOT RUN",
		"A10",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("docs/acceptance/p58-release-040.md is missing %q", want)
		}
	}

	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{
		"p58-release-040",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"| BLOCKED | W7 | real-wintun |",
	} {
		if !strings.Contains(windows, want) {
			t.Errorf("docs/acceptance-windows.md is missing %q", want)
		}
	}

	smoke := readContractText(t, filepath.Join("docs", "platform-smoke.md"))
	for _, want := range []string{"P58", "0.4.0", "W7", "BLOCKED"} {
		if !strings.Contains(smoke, want) {
			t.Errorf("docs/platform-smoke.md is missing %q", want)
		}
	}

	matrix := readContractText(t, filepath.Join("docs", "platform-smoke-matrix.md"))
	for _, want := range []string{"P58", "0.4.0", "W7", "BLOCKED"} {
		if !strings.Contains(matrix, want) {
			t.Errorf("docs/platform-smoke-matrix.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.19 P58 0.4.0 formal release verification",
		"verify-release-version.sh",
		"acceptance/p58-release-040.md",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	checklist := readContractText(t, filepath.Join("docs", "release-checklist.md"))
	for _, want := range []string{"P58", "verify-release-version.sh", "R3.9"} {
		if !strings.Contains(checklist, want) {
			t.Errorf("docs/release-checklist.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P58 0.4.0 formal release verification",
		"verify-release-version.sh",
		"TestP58ReleaseVerificationContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}
}
