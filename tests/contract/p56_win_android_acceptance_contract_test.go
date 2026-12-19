package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP56WinAndroidAcceptance pins the P56 acceptance deliverables: the
// per-platform wrappers over the P55 smoke entry points, the Makefile targets,
// the committed Windows/Android records and their index/CHANGELOG/ROADMAP
// entries. It also keeps BLOCKED/SKIP target-device rows from being rewritten
// as PASS just because the build host passed.
func TestP56WinAndroidAcceptance(t *testing.T) {
	scripts := map[string][]string{
		filepath.Join("scripts", "acceptance-platforms.sh"): {
			"--windows",
			"--android",
			"--emulator",
			"--serial",
			"--no-release",
			"--no-aar",
			"--out-dir",
			"scripts/smoke-windows-build.sh",
			"scripts/smoke-platforms.sh",
			"scripts/render-acceptance-report.py",
			"acceptance-windows.md",
			"acceptance-android.md",
		},
		filepath.Join("scripts", "acceptance-windows.sh"): {
			"scripts/acceptance-platforms.sh",
			"--windows",
		},
		filepath.Join("scripts", "acceptance-android.sh"): {
			"scripts/acceptance-platforms.sh",
			"--android",
		},
		filepath.Join("scripts", "render-acceptance-report.py"): {
			"BLOCKED",
			"SKIP",
			"display_path",
			"工作区",
			"dist/",
		},
	}
	for file, wants := range scripts {
		if _, err := os.Stat(filepath.Join("..", "..", file)); err != nil {
			t.Errorf("%s is missing: %v", file, err)
			continue
		}
		text := readContractText(t, file)
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s is missing %q", file, want)
			}
		}
	}

	makefile := readContractText(t, "Makefile")
	for _, want := range []string{
		"acceptance-platforms:",
		"acceptance-windows:",
		"acceptance-android:",
		"./scripts/acceptance-platforms.sh",
		"./scripts/acceptance-windows.sh",
		"./scripts/acceptance-android.sh",
		"make acceptance-platforms",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile is missing %q", want)
		}
	}

	records := map[string][]string{
		filepath.Join("docs", "acceptance-windows.md"): {
			"P56",
			"## 1. 环境",
			"## 2. 冒烟结果",
			"## 3. 阻塞与未覆盖项",
			"## 4. 口径",
			"PASS_WITH_BLOCKED",
			"scripts/acceptance-windows.sh",
			"scripts/smoke-windows-build.sh",
			"W7",
			"BLOCKED",
			"wine-tests",
			"dist/",
		},
		filepath.Join("docs", "acceptance-android.md"): {
			"P56",
			"## 1. 环境",
			"## 2. 冒烟结果",
			"## 3. 阻塞与未覆盖项",
			"## 4. 口径",
			"PASS_WITH_BLOCKED",
			"scripts/acceptance-android.sh",
			"scripts/smoke-platforms.sh",
			"A8",
			"SKIP",
			"A10",
			"BLOCKED",
			"dist/",
		},
	}
	for file, wants := range records {
		text := readContractText(t, file)
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s is missing %q", file, want)
			}
		}
		if strings.Contains(text, "/home/") {
			t.Errorf("%s leaks a host-specific absolute path", file)
		}
	}

	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	if !strings.Contains(windows, "| BLOCKED | W7 | real-wintun |") {
		t.Errorf("docs/acceptance-windows.md must keep W7 BLOCKED in the result table")
	}
	android := readContractText(t, filepath.Join("docs", "acceptance-android.md"))
	if !strings.Contains(android, "| BLOCKED | A10 | android-real-device |") {
		t.Errorf("docs/acceptance-android.md must keep A10 BLOCKED in the result table")
	}
	if !strings.Contains(android, "| SKIP | A8 | android-emulator |") &&
		!strings.Contains(android, "| PASS | A8 | android-emulator |") {
		t.Errorf("docs/acceptance-android.md must record A8 as SKIP when not requested or PASS when the emulator ran")
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P56",
		"P56 / `p56-win-android-acceptance`",
		"acceptance-windows.md",
		"acceptance-android.md",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P56 Windows/Android acceptance records",
		"docs/acceptance-windows.md",
		"docs/acceptance-android.md",
		"TestP56WinAndroidAcceptance",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"P56 Windows/Android 冒烟验收",
		"p56-win-android-acceptance",
		"scripts/acceptance-platforms.sh",
		"docs/acceptance-windows.md",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}
}

// TestVersionReferencesAgree re-checks the version claims that P56 was asked
// to audit. The daemon, mobile facade, Android app, current release notes and
// user-facing links must agree; the 0.4.0 checklist is explicitly a future
// release gate and must not be presented as the current release.
func TestVersionReferencesAgree(t *testing.T) {
	main := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
	m := regexp.MustCompile(`(?m)^var version = "([^"]+)"`).FindStringSubmatch(main)
	if m == nil {
		t.Fatal("cmd/tun-cake/main.go has no var version")
	}
	version := m[1]

	mobile := readContractText(t, filepath.Join("mobile", "tuncake", "tuncake.go"))
	if !strings.Contains(mobile, `const Version = "`+version+`"`) {
		t.Errorf("mobile/tuncake Version does not match %q", version)
	}

	gradle := readContractText(t, filepath.Join("android", "app", "build.gradle.kts"))
	if !strings.Contains(gradle, `versionName = "`+version+`"`) {
		t.Errorf("android versionName does not match %q", version)
	}

	notesRel := filepath.Join("docs", "release-notes", version+".md")
	if _, err := os.Stat(filepath.Join("..", "..", notesRel)); err != nil {
		t.Errorf("%s is missing: %v", notesRel, err)
	}
	notesIndex := readContractText(t, filepath.Join("docs", "release-notes", "README.md"))
	if !strings.Contains(notesIndex, "("+version+".md)") {
		t.Errorf("docs/release-notes/README.md has no row for %s", version)
	}
	if !strings.Contains(notesIndex, "当前代码版本仍是 **"+version+"**") {
		t.Errorf("docs/release-notes/README.md does not state the current version is %s", version)
	}
	if !strings.Contains(notesIndex, "0.4.0") {
		t.Errorf("docs/release-notes/README.md must keep 0.4.0 as a future release gate")
	}

	link := "release-notes/" + version + ".md"
	for _, rel := range []string{
		"README.md",
		filepath.Join("docs", "RELEASE.md"),
		filepath.Join("docs", "manual", "README.md"),
	} {
		if !strings.Contains(readContractText(t, rel), link) {
			t.Errorf("%s does not link to %s", rel, link)
		}
	}

	checklist := readContractText(t, filepath.Join("docs", "release-checklist.md"))
	if !strings.Contains(checklist, "# 0.5.0 发布前清单") {
		t.Errorf("docs/release-checklist.md no longer targets 0.5.0")
	}
	if !strings.Contains(checklist, "当前代码版本：`"+version+"`") {
		t.Errorf("docs/release-checklist.md current version does not match %s", version)
	}
	if !strings.Contains(checklist, "docs/release-notes/0.5.0.md` 与索引行存在") {
		t.Errorf("docs/release-checklist.md does not keep the 0.5.0 notes item as a release-cut task")
	}
}
