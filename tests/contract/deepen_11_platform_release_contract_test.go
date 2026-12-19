package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDeepen11PlatformReleaseContract pins the deepen-11 platform closure:
//
//   - the Windows build-host smoke and Android x86_64 emulator E2E were rerun
//     on origin/main cd1cf6e after P67 merged;
//   - the real-TUN acceptance and quick soak evidence is recorded;
//   - docs/contract.md carries the CLI/HTTP surface entries that P67's
//     contract tests require;
//   - the release notes, release checklist and documentation indexes link the
//     new record;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED; the deepen-11 record stays at
//     0.4.0 while the live source moves to 0.5.0.
func TestDeepen11PlatformReleaseContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "deepen-11-platform-release.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"深化-11",
		"deepen-11-platform-release",
		"cd1cf6e",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"1,003,861",
		"+0.4%",
		"ecn_marks=124",
		"buffer_drops=1758",
		"43,600",
		"65,536",
		"scripts/e2e-tun.sh acceptance",
		"scripts/soak-tun.sh",
		"W7",
		"BLOCKED",
		"A9",
		"NOT RUN",
		"A10",
		"TestDeepen11PlatformReleaseContract",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	// P67's contract tests require the external-surface page to list the CLI
	// and HTTP surface tests plus the three read-only routes.
	external := readContractText(t, filepath.Join("docs", "contract.md"))
	for _, want := range []string{
		"cli_surface_contract_test.go",
		"http_surface_contract_test.go",
		"GET /metrics",
		"GET /healthz",
		"GET /status",
		"tun-cake flows",
		"-min-qlen",
		"no-store",
	} {
		if !strings.Contains(external, want) {
			t.Errorf("docs/contract.md is missing %q", want)
		}
	}

	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"| PASS | W5 | package |",
		"| BLOCKED | W7 | real-wintun |",
	} {
		if !strings.Contains(windows, want) {
			t.Errorf("docs/acceptance-windows.md is missing %q", want)
		}
	}

	android := readContractText(t, filepath.Join("docs", "acceptance-android.md"))
	for _, want := range []string{
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"| PASS | A8 | android-emulator |",
		"| BLOCKED | A10 | android-real-device |",
	} {
		if !strings.Contains(android, want) {
			t.Errorf("docs/acceptance-android.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"Deepen-11 platform acceptance + TUN data-plane regression",
		"P67 external-contract doc drift",
		"docs/acceptance/deepen-11-platform-release.md",
		"TestDeepen11PlatformReleaseContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.24 Deepen-11 platform acceptance and data-plane regression",
		"cd1cf6e",
		"deepen-11-platform-release.md",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.34 当前迭代：深化-11 平台验收与数据面回归",
		"deepen-11-platform-release.md",
		"TestDeepen11PlatformReleaseContract",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"深化-11",
		"deepen-11-platform-release.md",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	notes := readContractText(t, filepath.Join("docs", "release-notes", "0.4.0.md"))
	for _, want := range []string{
		"Post-release verification (deepen-11",
		"cd1cf6e",
		"deepen-11-platform-release.md",
	} {
		if !strings.Contains(notes, want) {
			t.Errorf("docs/release-notes/0.4.0.md is missing %q", want)
		}
	}

	checklist := readContractText(t, filepath.Join("docs", "release-checklist.md"))
	for _, want := range []string{
		"## 14. 深化-11 平台收尾与数据面回归证据",
		"cd1cf6e",
		"traffic_packets=1998",
	} {
		if !strings.Contains(checklist, want) {
			t.Errorf("docs/release-checklist.md is missing %q", want)
		}
	}

	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{
		"cd1cf6e",
		"deepen-11-platform-release.md",
	} {
		if !strings.Contains(issues, want) {
			t.Errorf("docs/known-issues.md is missing %q", want)
		}
	}

	for file, want := range map[string]string{
		filepath.Join("docs", "platform-smoke.md"):      "cd1cf6e",
		filepath.Join("docs", "platform-acceptance.md"): "cd1cf6e",
	} {
		if source := readContractText(t, file); !strings.Contains(source, want) {
			t.Errorf("%s is missing %q", file, want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	if !strings.Contains(testIndex, "deepen_11_platform_release_contract_test.go") {
		t.Error("tests/contract/README.md is missing the deepen-11 contract row")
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
