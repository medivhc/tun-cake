package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP68DocsOnboardingContract pins the P68 new-user documentation walk:
//
//   - the P68 record stays at 0.4.0 while the live install page tracks the
//     current 0.5.0 artifacts (versions, manifest
//     location and the real Android demo APK path/package);
//   - the CLI page documents the status fields the daemon actually prints;
//   - the quickstart/manual status lines and release indexes mention P68;
//   - README points at the CLI/HTTP contract page.
func TestP68DocsOnboardingContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p68-docs-onboarding.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P68",
		"p68-docs",
		"cd1cf6e",
		"0.4.0",
		"e2e-tun.sh acceptance",
		"shape rtt ecn buffer",
		"release-manifest.txt",
		"com.medivhc.tuncake.demo",
		"app-debug.apk",
		"queue_depth_bytes",
		"D1",
		"D9",
		"TestP68DocsOnboardingContract",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	install := readContractText(t, filepath.Join("docs", "install.md"))
	for _, want := range []string{
		"VERSION=0.5.0",
		`$VERSION = "0.5.0"`,
		"cat release-manifest.txt",
		"com.medivhc.tuncake.demo",
		"android/app/build/outputs/apk/debug/app-debug.apk",
		":app:assembleDebug",
		"-metrics-listen 127.0.0.1:9090",
	} {
		if !strings.Contains(install, want) {
			t.Errorf("docs/install.md is missing %q", want)
		}
	}
	for _, stale := range []string{
		"VERSION=0.3.0",
		`$VERSION = "0.3.0"`,
		"tun-cake-${VERSION}-android-arm64.apk",
		"tun-cake-0.2.2-android-arm64.apk",
		"set com.medivhc.tuncake ACTIVATE",
		"cat \"tun-cake-${VERSION}-linux-${ARCH}/release-manifest.txt\"",
	} {
		if strings.Contains(install, stale) {
			t.Errorf("docs/install.md still contains stale %q", stale)
		}
	}

	cli := readContractText(t, filepath.Join("docs", "manual", "cli.md"))
	for _, want := range []string{
		"snapshot      ",
		"cobalt        ",
		"conn timeout  ",
		"ecn marks     ",
		"queue_depth_packets",
		"queue_depth_bytes",
		"rtt_histogram",
		"tun_frames",
		"(../contract.md)",
	} {
		if !strings.Contains(cli, want) {
			t.Errorf("docs/manual/cli.md is missing %q", want)
		}
	}

	for _, doc := range []string{
		filepath.Join("docs", "manual", "quickstart.md"),
		filepath.Join("docs", "manual", "README.md"),
	} {
		text := readContractText(t, doc)
		for _, want := range []string{"P67", "P68"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s is missing %q", doc, want)
			}
		}
	}

	readme := readContractText(t, "README.md")
	for _, want := range []string{"P68", "docs/contract.md"} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{"P68", "p68-docs-onboarding.md"} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P68 new-user docs walkthrough",
		"cd1cf6e",
		"p68-docs-onboarding.md",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.23 P68 new-user docs walkthrough",
		"cd1cf6e",
		"p68-docs-onboarding.md",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.33 当前迭代：P68 新用户上手走查",
		"p68-docs-onboarding.md",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	if !strings.Contains(testIndex, "p68_docs_onboarding_contract_test.go") {
		t.Errorf("tests/contract/README.md is missing the P68 contract row")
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
