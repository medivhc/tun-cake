package contract_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestWindowsBuildSmokeAssetsContract keeps the P29 Windows build/packaging
// entry points, the packaged operator payload and the acceptance doc in sync.
// Every assertion is file-based, so this test runs on Linux and Windows alike.
func TestWindowsBuildSmokeAssetsContract(t *testing.T) {
	build := readContractText(t, filepath.Join("scripts", "smoke-windows-build.sh"))
	for _, want := range []string{
		"windows/amd64",
		"go vet ./...",
		"test -c -o",
		"PE32+",
		"8664",
		"release.sh",
		"wintun.dll",
		"WINDOWS.txt",
		"e2e-windows.ps1",
	} {
		if !strings.Contains(build, want) {
			t.Errorf("scripts/smoke-windows-build.sh is missing %q", want)
		}
	}

	native := readContractText(t, filepath.Join("scripts", "smoke-windows.ps1"))
	for _, want := range []string{
		"-version",
		"wintun.dll",
		"go test",
		"e2e-windows.ps1",
		"windows-smoke-report.md",
	} {
		if !strings.Contains(native, want) {
			t.Errorf("scripts/smoke-windows.ps1 is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("scripts", "release.sh"))
	for _, want := range []string{
		"smoke-windows.ps1",
		"e2e-windows.ps1",
		"WINDOWS.txt",
		"elevated prompt",
		"-WintunDll",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("scripts/release.sh is missing Windows payload %q", want)
		}
	}

	checklist := readContractText(t, filepath.Join("scripts", "release-checklist.sh"))
	for _, want := range []string{
		"pe_machine",
		"smoke-windows.ps1",
		"e2e-windows.ps1",
		"WINDOWS.txt",
		"p29-win-smoke.md",
	} {
		if !strings.Contains(checklist, want) {
			t.Errorf("scripts/release-checklist.sh is missing %q", want)
		}
	}

	ci := readContractText(t, filepath.Join(".github", "workflows", "ci.yml"))
	for _, want := range []string{
		"scripts/smoke-windows.ps1",
		"scripts/smoke-windows-build.sh",
	} {
		if !strings.Contains(ci, want) {
			t.Errorf(".github/workflows/ci.yml is missing %q", want)
		}
	}

	makefile := readContractText(t, "Makefile")
	for _, want := range []string{
		"windows-smoke:",
		"scripts/smoke-windows-build.sh",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile is missing %q", want)
		}
	}

	doc := readContractText(t, filepath.Join("docs", "acceptance", "p29-win-smoke.md"))
	for _, want := range []string{
		"scripts/smoke-windows-build.sh",
		"scripts/smoke-windows.ps1",
		"scripts/e2e-windows.ps1",
		"WINDOWS.txt",
		"wintun.dll",
		"PE32+",
		"BLOCKED",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("docs/acceptance/p29-win-smoke.md is missing %q", want)
		}
	}
}
