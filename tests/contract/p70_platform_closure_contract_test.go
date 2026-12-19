package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP70PlatformClosureContract pins the P70 platform-closure iteration:
//
//   - the acceptance record keeps the d09da8e baseline, the GitHub issue
//     closed state and the refreshed Windows/Android/TUN/soak evidence;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED: a GitHub close is not a target
//     device PASS;
//   - the closure, smoke, matrix, install, known-issues, release-notes and
//     index documents point at the P70 record;
//   - the record stays at 0.4.0 while the live source is 0.5.0/versionCode=8.
func TestP70PlatformClosureContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p70-platform-closure.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P70",
		"p70-platform-closure",
		"d09da8e",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"4,225,500",
		"f65b28d082282180c9cfee292030d142fa39a48609bd20d1f19770fc80368cfd",
		"4,393,360",
		"8,623,457",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"1,003,390 B/s",
		"124",
		"44,548",
		"65,536",
		"closed",
		"2026-12-12",
		"KI-01",
		"W7",
		"BLOCKED",
		"A9",
		"NOT RUN",
		"A10",
		"TestP70PlatformClosureContract",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	closure := readContractText(t, filepath.Join("docs", "platform-closure.md"))
	for _, want := range []string{
		"p70-platform-closure",
		"acceptance/p70-platform-closure.md",
		"2026-12-12",
		"closed",
		"W7",
		"BLOCKED",
		"A9",
		"NOT RUN",
		"A10",
	} {
		if !strings.Contains(closure, want) {
			t.Errorf("docs/platform-closure.md is missing %q", want)
		}
	}

	smoke := readContractText(t, filepath.Join("docs", "platform-smoke.md"))
	for _, want := range []string{
		"P70",
		"acceptance/p70-platform-closure.md",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"W7",
		"BLOCKED",
	} {
		if !strings.Contains(smoke, want) {
			t.Errorf("docs/platform-smoke.md is missing %q", want)
		}
	}

	matrix := readContractText(t, filepath.Join("docs", "platform-smoke-matrix.md"))
	for _, want := range []string{
		"P70",
		"acceptance/p70-platform-closure.md",
		"4,393,360",
		"8,623,457",
		"2026-12-12",
	} {
		if !strings.Contains(matrix, want) {
			t.Errorf("docs/platform-smoke-matrix.md is missing %q", want)
		}
	}

	install := readContractText(t, filepath.Join("docs", "platform-install-smoke.md"))
	for _, want := range []string{
		"### 3.6 0.4.0 P70 复跑证据",
		"### 4.6 0.4.0 P70 复跑证据",
		"acceptance/p70-platform-closure.md",
		"4,225,500",
		"4,393,360",
		"8,623,457",
	} {
		if !strings.Contains(install, want) {
			t.Errorf("docs/platform-install-smoke.md is missing %q", want)
		}
	}

	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{
		"d09da8e",
		"p70-platform-closure.md",
		"P70 收尾",
		"KI-01",
		"BLOCKED",
		"NOT RUN",
	} {
		if !strings.Contains(issues, want) {
			t.Errorf("docs/known-issues.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{"P70", "p70-platform-closure.md"} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P70 platform closure",
		"d09da8e",
		"p70-platform-closure.md",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.27 P70 platform closure",
		"d09da8e",
		"p70-platform-closure.md",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.37 当前迭代：P70 平台收尾与 TUN 数据面回归",
		"p70-platform-closure.md",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	notes := readContractText(t, filepath.Join("docs", "release-notes", "0.4.0.md"))
	for _, want := range []string{
		"Post-release closure (P70",
		"2026-12-12",
		"1,003,390 B/s",
		"BLOCKED",
		"NOT RUN",
	} {
		if !strings.Contains(notes, want) {
			t.Errorf("docs/release-notes/0.4.0.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{"p70_platform_closure_contract_test.go", "P70 平台收尾"} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	main := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
	if m := regexp.MustCompile(`(?m)^var version = "([^"]+)"`).FindStringSubmatch(main); m == nil || m[1] != "0.5.0" {
		t.Errorf("cmd/tun-cake/main.go version = %v, want 0.5.0", m)
	}
	gradle := readContractText(t, filepath.Join("android", "app", "build.gradle.kts"))
	if !strings.Contains(gradle, "versionCode = 8") || !strings.Contains(gradle, `versionName = "0.5.0"`) {
		t.Errorf("android/app/build.gradle.kts does not keep versionCode=8/versionName=0.5.0")
	}
}
