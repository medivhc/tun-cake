package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP61ReleaseRegressionContract pins the 0.4.0 release-regression record,
// the consolidated known-issues list, and every documentation entry that
// points at them. If a future release changes the version or one of the
// regression results, the record, index, CHANGELOG and RELEASE entries must
// move together.
func TestP61ReleaseRegressionContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p61-release-regression.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P61",
		"p61-release-regression",
		"7368519",
		"0.4.0",
		"24 个包",
		"115/115",
		"116/116",
		"0 failed of 15 checks",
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
		"docs/known-issues.md",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}

	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{
		"KI-01",
		"KI-14",
		"W7",
		"A9",
		"A10",
		"BLOCKED",
		"NOT RUN",
		"SKIP",
		"p61-release-regression.md",
		"关闭规则",
		"scripts/smoke-windows-build.sh --no-release",
		"scripts/smoke-platforms.sh --no-android-aar --no-release",
	} {
		if !strings.Contains(issues, want) {
			t.Errorf("docs/known-issues.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.20 P61 0.4.0 release regression",
		"docs/known-issues.md",
		"acceptance/p61-release-regression.md",
		"TestP61ReleaseRegressionContract",
		"116/116",
		"PASS_WITH_BLOCKED",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P61 0.4.0 release regression + known-issues index",
		"docs/known-issues.md",
		"docs/acceptance/p61-release-regression.md",
		"TestP61ReleaseRegressionContract",
		"115/115",
		"116/116",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P61",
		"p61-release-regression.md",
		"known-issues.md",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"1.26 P61 0.4.0 发布回归（已合入）",
		"docs/known-issues.md",
		"acceptance/p61-release-regression.md",
		"TestP61ReleaseRegressionContract",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	readme := readContractText(t, "README.md")
	if !strings.Contains(readme, "docs/known-issues.md") {
		t.Errorf("README.md does not link docs/known-issues.md")
	}
}
