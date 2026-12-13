package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP56PlatformClosureContract pins the P56 closure deliverables:
//
//   - one artifact verifier that works for the current 0.x train and the
//     legacy 1.x packages in dist/;
//   - one cross-platform install guide;
//   - one smoke matrix that keeps every W/A item and its real status;
//   - one closure document with explicit definition-of-done criteria.
//
// The test deliberately re-asserts W7/A9/A10 so a docs rewrite cannot turn a
// blocked target-device check into PASS without evidence.
func TestP56PlatformClosureContract(t *testing.T) {
	const verifier = "scripts/verify-release-artifacts.sh"
	source := readContractText(t, verifier)
	for _, want := range []string{
		"--dir",
		"--version",
		"--report",
		"--json",
		"SHA256SUMS",
		"release-manifest.txt",
		"legacy",
		"1.x",
		"bin/tun-cake",
		"bin/tunbench",
		"-version",
		"wintun.dll",
		"classes.jar",
		"libgojni.so",
		"PASS",
		"FAIL",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("%s is missing %q", verifier, want)
		}
	}
	if info, err := os.Stat(filepath.Join("..", "..", verifier)); err != nil {
		t.Errorf("artifact verifier is missing: %v", err)
	} else if info.Mode()&0o111 == 0 {
		t.Errorf("%s is not executable", verifier)
	}

	makefile := readContractText(t, "Makefile")
	for _, want := range []string{
		"verify-release:",
		"scripts/verify-release-artifacts.sh",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile is missing %q", want)
		}
	}

	releaseWorkflow := readContractText(t, filepath.Join(".github", "workflows", "release.yml"))
	if !strings.Contains(releaseWorkflow, "verify-release-artifacts.sh") {
		t.Errorf("release workflow does not run scripts/verify-release-artifacts.sh")
	}

	install := readContractText(t, filepath.Join("docs", "install.md"))
	for _, want := range []string{
		"# 跨平台安装",
		"## 1. 支持矩阵",
		"Linux",
		"Windows",
		"Android",
		"macOS",
		"SHA256SUMS",
		"release-manifest.txt",
		"wintun.dll",
		"versionCode",
		"adb install -r",
		"adb install -d",
		"issue #10",
		"issue #11",
		"platform-smoke-matrix.md",
		"platform-closure.md",
		"platform-install-smoke.md",
	} {
		if !strings.Contains(install, want) {
			t.Errorf("docs/install.md is missing %q", want)
		}
	}

	matrix := readContractText(t, filepath.Join("docs", "platform-smoke-matrix.md"))
	// P62 appends issue-scenario tables in §2.1/§2.2; the P56 contract keeps
	// pinning exactly the 19 canonical W/A rows and ignores the scenario rows.
	rows := platformSmokeRows(t, matrix, "platform smoke matrix",
		"## 2. 冒烟矩阵", "### 2.1")
	if len(rows) != 19 {
		t.Fatalf("platform smoke matrix has %d rows, want 19 (W1-W8, A1-A11)", len(rows))
	}
	statuses := map[string]string{
		"W7":  "BLOCKED",
		"A9":  "NOT RUN",
		"A10": "BLOCKED",
	}
	for id, want := range statuses {
		row := platformSmokeRowByID(rows, id)
		if row == nil {
			t.Errorf("platform smoke matrix is missing %s", id)
			continue
		}
		if !strings.Contains(row[3], want) {
			t.Errorf("matrix row %s status = %q, want %s (blocked/target-device work must not become PASS)", id, row[3], want)
		}
	}
	for _, id := range []string{"W1", "W4", "W8", "A1", "A5", "A8", "A11"} {
		row := platformSmokeRowByID(rows, id)
		if row == nil {
			t.Errorf("platform smoke matrix is missing %s", id)
			continue
		}
		if !strings.Contains(row[3], "PASS") && !strings.Contains(row[3], "CI") {
			t.Errorf("matrix row %s status = %q, want PASS/CI", id, row[3])
		}
	}
	for _, want := range []string{
		"scripts/smoke-platforms.sh",
		"platform-smoke-report.md",
		"scripts/e2e-windows.ps1",
		"scripts/e2e-android.sh",
		"issue #10",
		"issue #11",
	} {
		if !strings.Contains(matrix, want) {
			t.Errorf("docs/platform-smoke-matrix.md is missing %q", want)
		}
	}

	closure := readContractText(t, filepath.Join("docs", "platform-closure.md"))
	for _, want := range []string{
		"# Windows / Android 平台支持闭环",
		"Definition of Done",
		"issue #10",
		"issue #11",
		"W7",
		"BLOCKED",
		"A9",
		"NOT RUN",
		"A10",
		"platform-smoke-matrix.md",
		"platform-install-smoke.md",
		"docs/install.md",
		"verify-release-artifacts.sh",
		"解除条件",
	} {
		if !strings.Contains(closure, want) {
			t.Errorf("docs/platform-closure.md is missing %q", want)
		}
	}

	report := readContractText(t, filepath.Join("docs", "acceptance", "p56-platform-closure.md"))
	for _, want := range []string{
		"P56",
		"p56-platform-closure",
		"1.2.0",
		"SHA-256",
		"verify-release-artifacts.sh",
		"platform-smoke-matrix.md",
		"W7",
		"A9",
		"A10",
		"BLOCKED",
		"NOT RUN",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("docs/acceptance/p56-platform-closure.md is missing %q", want)
		}
	}

	docs := map[string][]string{
		filepath.Join("docs", "release-checklist.md"): {
			"P56",
			"verify-release-artifacts.sh",
			"platform-closure.md",
			"platform-smoke-matrix.md",
			"docs/install.md",
		},
		filepath.Join("docs", "platform-smoke.md"): {
			"P56",
			"platform-smoke-matrix.md",
			"platform-closure.md",
		},
		filepath.Join("docs", "platform-install-smoke.md"): {
			"P56",
			"install.md",
			"platform-closure.md",
		},
		filepath.Join("docs", "platform-acceptance.md"): {
			"P56",
			"platform-closure.md",
			"platform-smoke-matrix.md",
		},
		filepath.Join("docs", "PLATFORMS.md"): {
			"install.md",
			"platform-closure.md",
		},
		"README.md": {
			"docs/install.md",
			"platform-closure.md",
		},
	}
	for file, wants := range docs {
		text := readContractText(t, file)
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s is missing %q", file, want)
			}
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P56",
		"verify-release-artifacts.sh",
		"docs/install.md",
		"platform-smoke-matrix.md",
		"platform-closure.md",
		"TestP56PlatformClosureContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"P56",
		"p56-platform-closure",
		"verify-release-artifacts.sh",
		"platform-closure.md",
		"platform-smoke-matrix.md",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	acceptanceIndex := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P56",
		"p56-platform-closure",
		"p56-platform-closure.md",
	} {
		if !strings.Contains(acceptanceIndex, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}
}
