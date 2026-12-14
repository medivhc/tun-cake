package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP71ReleaseRegressionContract pins the P71 release-regression iteration:
//
//   - the acceptance record keeps the 04b26a1 baseline, the Windows build-host
//     package evidence, the Android x86_64 8-stage counts, the real-TUN
//     scenarios and the 600 s quick-soak numbers, plus the P70 comparison;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED: build-host, emulator and quick
//     soak PASS are not target-device or 24 h full-soak PASS;
//   - CHANGELOG / RELEASE / ROADMAP / known-issues / the acceptance and
//     contract indexes point at the P71 record;
//   - the version stays 0.4.0 and Android versionCode stays 7.
func TestP71ReleaseRegressionContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p71-release-regression.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P71",
		"p71-release-regression",
		"04b26a1",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"4,244,838",
		"ebf1aee1cb30ac06454254b2ac56aa2dfafffb3eda7fde1b269039e3609fb910",
		"23 个 windows/amd64 测试二进制",
		"4,393,406",
		"8,623,553",
		"e1823046721137b6172b76e7ef3a5cfff8bfd77f5a111024284fbe7ae83e429a",
		"versionCode=7",
		"traffic_packets=1998",
		"reconnect_traffic_packets=1998",
		"fd=110",
		"fd=116",
		"fd=120",
		"1,004,361 B/s",
		"124",
		"1,421,836",
		"45,076",
		"65,536",
		"8 个 daemon generation",
		"604 samples",
		"| A9 android-performance/Doze | **NOT RUN** |",
		"| A10 android-real-device | **BLOCKED** |",
		"W7",
		"BLOCKED",
		"TestP71ReleaseRegressionContract",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{
		"04b26a1",
		"P71 复核",
		"p71-release-regression.md",
		"KI-01",
		"BLOCKED",
		"NOT RUN",
	} {
		if !strings.Contains(issues, want) {
			t.Errorf("docs/known-issues.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P71",
		"p71-release-regression.md",
		"4,244,838",
		"traffic_packets=1998",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P71 release regression",
		"04b26a1",
		"p71-release-regression.md",
		"TestP71ReleaseRegressionContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.28 P71 release regression",
		"04b26a1",
		"p71-release-regression.md",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.38 当前迭代：P71 发布回归",
		"p71-release-regression.md",
		"quick soak",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{"p71_release_regression_contract_test.go", "P71 发布回归"} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{"p71-release-regression", "04b26a1a06ad", "W7", "BLOCKED"} {
		if !strings.Contains(windows, want) {
			t.Errorf("docs/acceptance-windows.md is missing %q", want)
		}
	}
	android := readContractText(t, filepath.Join("docs", "acceptance-android.md"))
	for _, want := range []string{"p71-release-regression", "04b26a1a06ad", "A10", "BLOCKED"} {
		if !strings.Contains(android, want) {
			t.Errorf("docs/acceptance-android.md is missing %q", want)
		}
	}

	main := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
	if m := regexp.MustCompile(`(?m)^var version = "([^"]+)"`).FindStringSubmatch(main); m == nil || m[1] != "0.4.0" {
		t.Errorf("cmd/tun-cake/main.go version = %v, want 0.4.0", m)
	}
	gradle := readContractText(t, filepath.Join("android", "app", "build.gradle.kts"))
	if !strings.Contains(gradle, "versionCode = 7") || !strings.Contains(gradle, `versionName = "0.4.0"`) {
		t.Errorf("android/app/build.gradle.kts does not keep versionCode=7/versionName=0.4.0")
	}
}
