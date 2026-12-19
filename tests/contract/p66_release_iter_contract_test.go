package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP66ReleaseIterContract pins the P66 release iteration:
//
//   - the 0.4.0 release gate was rerun on origin/main 9a58bd9 after P65 merged;
//   - README keeps the user-journey section order and gains a CLI quick
//     reference under "first run" that links to the full CLI manual;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED; the P66 record stays at 0.4.0
//     while the live source version is 0.5.0.
func TestP66ReleaseIterContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p66-release-iter.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P66",
		"p66-release-iter",
		"9a58bd9",
		"0.4.0",
		"24 个测试包",
		"120/120",
		"121/121",
		"0 failed of 15 checks",
		"gofmt -l .",
		"go build ./...",
		"go vet ./...",
		"go test -count=1 ./...",
		"go test ./tests/contract -count=1 -v",
		"make verify-version",
		"scripts/smoke-windows-build.sh --no-release",
		"scripts/smoke-platforms.sh --no-android-aar --no-release",
		"PASS_WITH_BLOCKED",
		"W7",
		"BLOCKED",
		"A9",
		"NOT RUN",
		"A10",
		"2.1 命令速查",
		"TestP66ReleaseIterContract",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	readme := readContractText(t, "README.md")

	// The journey order is the README's top-level table of contents.
	journey := []string{
		"## 1. 安装",
		"## 2. 首次运行",
		"## 3. 核心场景与示例",
		"## 4. Windows / Android / macOS 接入",
		"## 5. 故障排查",
		"## 6. 长稳、发布与版本",
		"## 7. 文档地图",
	}
	prev := -1
	for _, heading := range journey {
		idx := strings.Index(readme, heading)
		if idx < 0 {
			t.Fatalf("README.md is missing journey heading %q", heading)
		}
		if idx <= prev {
			t.Errorf("README.md journey heading %q is out of order", heading)
		}
		prev = idx
	}

	// CLI quick reference sits in the first-run section, before the config
	// check, and keeps the sub-section numbering contiguous.
	if !strings.Contains(readme, "### 2.1 命令速查") {
		t.Errorf("README.md is missing the CLI quick reference heading")
	}
	if !strings.Contains(readme, "### 2.2 先校验配置") {
		t.Errorf("README.md is missing the renumbered config-check heading")
	}
	if strings.Count(readme, "### 2.1 ") != 1 {
		t.Errorf("README.md must have exactly one 2.1 subsection")
	}
	quick := strings.Index(readme, "### 2.1 命令速查")
	if check := strings.Index(readme, "### 2.2 先校验配置"); quick < 0 || check < 0 || quick > check {
		t.Errorf("README.md CLI quick reference must precede the config check")
	}
	for _, want := range []string{
		"tun-cake version",
		"tun-cake help",
		"tun-cake status",
		"tun-cake flows",
		"scripts/e2e-tun.sh acceptance",
		"scripts/user-acceptance.sh",
		"scripts/soak-tun.sh",
		"scripts/release-checklist.sh",
		"docs/manual/cli.md",
		"P66",
	} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md is missing %q", want)
		}
	}
	if strings.Contains(readme, "### 2.2 一条命令跑真实 TUN") ||
		strings.Contains(readme, "### 2.5 停止与清理") ||
		strings.Contains(readme, "### 2.4 用 JSON 配置启动") {
		t.Errorf("README.md kept a stale first-run subsection number")
	}
	for _, anchor := range []string{
		"<a name=\"first-run\"></a>",
		"<a name=\"scenarios\"></a>",
		"<a name=\"tracing\"></a>",
		"<a name=\"release\"></a>",
		"<a name=\"docs-map\"></a>",
	} {
		if !strings.Contains(readme, anchor) {
			t.Errorf("README.md lost journey anchor %s", anchor)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P66",
		"p66-release-iter.md",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P66 release iteration",
		"9a58bd9",
		"p66-release-iter.md",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.21 P66 release iteration",
		"9a58bd9",
		"p66-release-iter.md",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.31 当前迭代：P66 发布迭代",
		"p66-release-iter.md",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	if !strings.Contains(testIndex, "p66_release_iter_contract_test.go") {
		t.Errorf("tests/contract/README.md is missing the P66 contract row")
	}

	for file, want := range map[string]string{
		filepath.Join("cmd", "tun-cake", "main.go"):      `var version = "0.5.0"`,
		filepath.Join("mobile", "tuncake", "tuncake.go"): `const Version = "0.5.0"`,
	} {
		source := readContractText(t, file)
		if !strings.Contains(source, want) {
			t.Errorf("%s is missing %q", file, want)
		}
	}
}
