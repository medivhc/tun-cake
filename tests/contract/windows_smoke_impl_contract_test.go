package contract_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestWindowsSmokeImplContract pins the P43 Windows automatable checklist. The
// build-host script must cover the source selection, pinned wintun module,
// host fake-ring tests, both PE images, the PowerShell operator flags, the
// release zip and a machine-readable report, while keeping the real-adapter
// item explicitly BLOCKED instead of turning a cross-build into a PASS.
func TestWindowsSmokeImplContract(t *testing.T) {
	const rel = "scripts/smoke-windows-build.sh"
	source := readContractText(t, rel)

	for _, want := range []string{
		"platform-sources",
		"open_windows.go",
		"system_windows.go",
		"golang.zx2c4.com/wintun",
		"wintun-module",
		"host-tests",
		"./internal/tunio ./internal/clock ./tests/contract",
		"windows-scripts",
		"tunbench-pe",
		"real-wintun",
		"BLOCKED",
		"windows-smoke-report.json",
		"SMOKE_JSON",
		"--json",
		"W1",
		"W8",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("%s is missing %q", rel, want)
		}
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join("..", "..", rel))
		if err != nil {
			t.Fatalf("stat %s: %v", rel, err)
		}
		if info.Mode()&0o111 == 0 {
			t.Errorf("%s is not executable", rel)
		}
	}

	// The operator-facing PowerShell scripts must stay in the tree; the
	// static checks only assert their documented parameters and evidence
	// token, so execution continues to require Windows/Wine.
	for _, rel := range []string{
		"scripts/smoke-windows.ps1",
		"scripts/e2e-windows.ps1",
	} {
		if _, err := os.Stat(filepath.Join("..", "..", rel)); err != nil {
			t.Errorf("missing operator script %s: %v", rel, err)
		}
	}

	docs := map[string][]string{
		filepath.Join("docs", "platform-smoke.md"): {
			"P43",
			"windows-smoke-report.json",
			"platform-sources",
			"host-tests",
			"tunbench-pe",
			"real-wintun",
			"BLOCKED",
		},
		filepath.Join("docs", "PLATFORMS.md"): {
			"windows-smoke-report.json",
			"smoke-windows-build.sh",
		},
		filepath.Join("docs", "ROADMAP.md"): {
			"P43",
			"p43-win-smoke-impl",
		},
		filepath.Join("CHANGELOG.md"): {
			"P43",
			"windows-smoke-report.json",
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
}
