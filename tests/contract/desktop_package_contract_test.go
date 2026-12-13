package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDesktopPackageContract pins the P47 desktop packager: the script must be
// a focused wrapper over the reproducible release.sh path, emit a dedicated
// Windows/macOS artifact manifest, and keep the real-device blockers explicit.
// The contract also keeps the P45–P47 CHANGELOG entries from silently
// disappearing during release preparation.
func TestDesktopPackageContract(t *testing.T) {
	const rel = "scripts/build-desktop.sh"
	source := readContractText(t, rel)

	for _, want := range []string{
		"--os",
		"--targets",
		"--check",
		"--manifest",
		"windows/amd64",
		"darwin/amd64",
		"darwin/arm64",
		"ANDROID=0",
		`./scripts/release.sh`,
		"desktop-manifest.txt",
		"desktop-manifest.json",
		"artifact_sha256",
		"artifact_verify",
		"artifact_executable",
		"PE32+",
		"Mach-O",
		"wintun.dll",
		"sha256sum -c",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("%s is missing %q", rel, want)
		}
	}

	info, err := os.Stat(filepath.Join("..", "..", rel))
	if err != nil {
		t.Fatalf("stat %s: %v", rel, err)
	}
	if info.Mode()&0o111 == 0 {
		t.Errorf("%s is not executable", rel)
	}

	makefile := readContractText(t, "Makefile")
	for _, want := range []string{
		"desktop:",
		"desktop-check:",
		"./scripts/build-desktop.sh",
		"make desktop",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile is missing %q", want)
		}
	}

	doc := readContractText(t, filepath.Join("docs", "desktop-packaging.md"))
	for _, want := range []string{
		"# 桌面端打包",
		"dist/desktop/",
		"desktop-manifest.txt",
		"desktop-manifest.json",
		"artifact_os",
		"artifact_arch",
		"PE32+",
		"Mach-O",
		"BLOCKED",
		"RELEASE.md",
		"PLATFORMS.md",
		"platform-smoke.md",
		"scripts/build-desktop.sh",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("docs/desktop-packaging.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"Desktop-only packaging (P47)",
		"make desktop",
		"desktop-manifest.txt",
		"desktop-manifest.json",
		"desktop-packaging.md",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	platforms := readContractText(t, filepath.Join("docs", "PLATFORMS.md"))
	if !strings.Contains(platforms, "desktop-packaging.md") {
		t.Errorf("docs/PLATFORMS.md does not link the desktop packaging page")
	}

	workflow := readContractText(t, filepath.Join(".github", "workflows", "release.yml"))
	for _, want := range []string{
		"build-desktop.sh --check --out dist",
		"desktop-manifest.txt",
		"desktop-manifest.json",
	} {
		if !strings.Contains(workflow, want) {
			t.Errorf(".github/workflows/release.yml is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P45 Android critical-path contract matrix",
		"P46 Android emulator preflight",
		"P47 Android emulator E2E",
		"P47 desktop packaging",
		"desktop-manifest.txt",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}
}
