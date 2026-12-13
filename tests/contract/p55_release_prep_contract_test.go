package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP55ReleasePrepContract pins the 0.4.0 release-prep entry points: one
// executable script that wraps the existing Windows/Android smoke assets, the
// Makefile target, and a release checklist whose gates and platform statuses
// cannot drift away from issue #10/#11.
func TestP55ReleasePrepContract(t *testing.T) {
	const rel = "scripts/smoke-platforms.sh"
	source := readContractText(t, rel)

	for _, want := range []string{
		"--windows",
		"--android",
		"--no-release",
		"--android-emulator",
		"--android-serial",
		"--report",
		"--json",
		"scripts/smoke-windows-build.sh",
		"scripts/build-android-aar.sh",
		"scripts/e2e-android-emulator.sh",
		"scripts/e2e-android.sh",
		"platform-smoke-report.md",
		"platform-smoke-report.json",
		"PASS_WITH_BLOCKED",
		"windows-real-wintun",
		"android-real-device",
		"BLOCKED",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("%s is missing %q", rel, want)
		}
	}

	for _, asset := range []string{
		"scripts/smoke-windows-build.sh",
		"scripts/build-android-aar.sh",
		"scripts/e2e-android-emulator.sh",
		"scripts/e2e-android.sh",
		"scripts/e2e-windows.ps1",
	} {
		if _, err := os.Stat(filepath.Join("..", "..", asset)); err != nil {
			t.Errorf("platform smoke asset %s is missing: %v", asset, err)
		}
	}

	makefile := readContractText(t, "Makefile")
	for _, want := range []string{
		"smoke-platforms:",
		"./scripts/smoke-platforms.sh",
		"make smoke-platforms",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile is missing %q", want)
		}
	}

	checklist := readContractText(t, filepath.Join("docs", "release-checklist.md"))
	for _, want := range []string{
		"# 0.4.0 发布前清单",
		"issue #10",
		"issue #11",
		"## 3. Gate 0",
		"## 4. Gate 1",
		"## 5. Gate 2",
		"## 6. Gate 3",
		"## 7. Gate 4",
		"## 8. Gate 5",
		"## 9. Gate 6",
		"## 10. Gate 7",
		"scripts/smoke-platforms.sh",
		"platform-smoke-report.md",
		"platform-smoke-report.json",
		"platform-install-smoke.md",
		"release-notes/0.4.0.md",
		"versionCode",
		"NOT RUN",
		"BLOCKED",
		"W7",
		"A10",
		"v0.4.0",
	} {
		if !strings.Contains(checklist, want) {
			t.Errorf("docs/release-checklist.md is missing %q", want)
		}
	}

	docs := map[string][]string{
		filepath.Join("docs", "platform-smoke.md"): {
			"P55",
			"scripts/smoke-platforms.sh",
			"platform-smoke-report",
			"release-checklist.md",
			"W7",
			"BLOCKED",
			"A10",
		},
		filepath.Join("docs", "platform-acceptance.md"): {
			"P55",
			"issue #10",
			"Issue #11",
			"scripts/smoke-platforms.sh",
			"release-checklist.md",
			"BLOCKED",
		},
		filepath.Join("docs", "android-e2e.md"): {
			"P55",
			"scripts/smoke-platforms.sh",
			"release-checklist.md",
			"A10",
			"BLOCKED",
		},
		filepath.Join("docs", "acceptance", "README.md"): {
			"P55 / `p55-release-prep`",
			"release-checklist.md",
			"platform-smoke.md",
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
		"P55 0.4.0 release prep",
		"scripts/smoke-platforms.sh",
		"docs/release-checklist.md",
		"TestP55ReleasePrepContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"P55 0.4.0 发布准备",
		"p55-release-prep",
		"scripts/smoke-platforms.sh",
		"release-checklist.md",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}
}
