package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestPlatformInstallSmokeChecklistContract keeps the P41 Windows/Android
// install checklist usable as a release gate. It pins the structure, the
// status vocabulary, the artifact/version evidence and the copy-paste script
// references, so an installation step cannot silently disappear or point at a
// moved script.
func TestPlatformInstallSmokeChecklistContract(t *testing.T) {
	doc := readContractText(t, filepath.Join("docs", "platform-install-smoke.md"))

	for _, want := range []string{
		"https://github.com/medivhc/tun-cake/issues/10",
		"https://github.com/medivhc/tun-cake/issues/11",
		"## 1. 状态口径",
		"## 2. 总览",
		"## 3. Windows 安装冒烟（issue #10）",
		"### 3.1 检查清单",
		"### 3.2 0.3.0 本轮证据",
		"### 3.3 目标机执行步骤",
		"### 3.4 Evidence 模板",
		"## 4. Android 安装冒烟（issue #11）",
		"### 4.1 检查清单",
		"### 4.2 0.3.0 本轮证据",
		"### 4.3 目标机执行步骤",
		"### 4.4 升级、回滚与清理",
		"## 5. 安装冒烟与发布门禁",
		"## 6. 本轮环境",
		"## 7. 相关文档",
		"PASS（构建机）",
		"PASS（打包）",
		"NOT RUN",
		"BLOCKED",
		"N/A",
		"scripts/smoke-windows.ps1",
		"scripts/e2e-windows.ps1",
		"scripts/build-android-aar.sh",
		"scripts/e2e-android.sh",
		"scripts/release-checklist.sh",
		"docs/PLATFORMS.md",
		"platform-smoke.md",
		"migration-0.3.0.md",
		"release-notes/0.3.0.md",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("docs/platform-install-smoke.md is missing %q", want)
		}
	}

	overview := platformSmokeRows(t, doc, "安装总览", "## 2. 总览", "## 3. Windows")
	windows := platformSmokeRows(t, doc, "Windows 安装检查清单", "### 3.1 检查清单", "### 3.2")
	android := platformSmokeRows(t, doc, "Android 安装检查清单", "### 4.1 检查清单", "### 4.2")

	windowsIDs, androidIDs := 0, 0
	for _, row := range overview {
		switch {
		case strings.HasPrefix(row[0], "W-I"):
			windowsIDs++
		case strings.HasPrefix(row[0], "A-I"):
			androidIDs++
		}
	}
	if windowsIDs < 8 || androidIDs < 8 {
		t.Fatalf("install overview has %d Windows and %d Android rows, want >=8 and >=8",
			windowsIDs, androidIDs)
	}
	if len(windows) < 8 || len(android) < 8 {
		t.Fatalf("install detailed tables have %d Windows and %d Android rows, want >=8 and >=8",
			len(windows), len(android))
	}

	// The rows that cannot be replaced by packaging must stay explicit and
	// keep their unblock condition / command in the overview.
	required := map[string]string{
		"W-I5": "smoke-windows.ps1",
		"W-I6": "wintun.dll",
		"A-I3": "adb install",
		"A-I4": "VPN",
		"A-I7": "adb install -d",
	}
	for id, want := range required {
		row := platformSmokeRowByID(overview, id)
		if row == nil {
			t.Errorf("install overview is missing %s", id)
			continue
		}
		if !strings.Contains(strings.Join(row, " "), want) {
			t.Errorf("install overview row %s is missing %q", id, want)
		}
	}
}

// TestPlatformInstallSmokeVersionContract ties the install checklist to the
// current version and Android versionCode, and proves that the scripts it
// tells operators to run still exist.
func TestPlatformInstallSmokeVersionContract(t *testing.T) {
	doc := readContractText(t, filepath.Join("docs", "platform-install-smoke.md"))
	main := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
	m := regexp.MustCompile(`(?m)^var version = "([^"]+)"`).FindStringSubmatch(main)
	if m == nil {
		t.Fatal("cmd/tun-cake/main.go has no var version")
	}
	version := m[1]
	if !strings.Contains(doc, version) {
		t.Errorf("docs/platform-install-smoke.md does not mention current version %s", version)
	}

	gradle := readContractText(t, filepath.Join("android", "app", "build.gradle.kts"))
	code := regexp.MustCompile(`(?m)^\s*versionCode = (\d+)`).FindStringSubmatch(gradle)
	if code == nil {
		t.Fatal("android/app/build.gradle.kts has no versionCode")
	}
	if !strings.Contains(doc, "versionCode="+code[1]) {
		t.Errorf("docs/platform-install-smoke.md does not mention Android versionCode=%s", code[1])
	}

	root := filepath.Join("..", "..")
	scripts := map[string]string{
		"scripts/smoke-windows.ps1":    "smoke-windows",
		"scripts/e2e-windows.ps1":      "e2e-windows",
		"scripts/build-android-aar.sh": "gomobile",
		"scripts/e2e-android.sh":       "e2e-android",
		"scripts/release-checklist.sh": "release-checklist",
	}
	for rel, marker := range scripts {
		path := filepath.Join(root, rel)
		if _, err := os.Stat(path); err != nil {
			t.Errorf("install checklist references missing %s: %v", rel, err)
			continue
		}
		source := readContractText(t, rel)
		if !strings.Contains(source, marker) {
			t.Errorf("%s no longer looks like the referenced script (missing %q)", rel, marker)
		}
	}

	// The install checklist must be reachable from the build-level smoke doc,
	// the release notes, and the migration guide.
	for _, rel := range []string{
		filepath.Join("docs", "platform-smoke.md"),
		filepath.Join("docs", "release-notes", version+".md"),
		filepath.Join("docs", "migration-"+version+".md"),
	} {
		source := readContractText(t, rel)
		if !strings.Contains(source, "platform-install-smoke.md") {
			t.Errorf("%s does not link to docs/platform-install-smoke.md", rel)
		}
	}
}
