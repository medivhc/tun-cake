package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP59PostReleaseContract pins the post-0.4.0 regression record, the
// Windows/Android status wording, and the v0.5 roadmap draft. It keeps the
// acceptance index and CHANGELOG pointing at the same evidence.
func TestP59PostReleaseContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p59-post-release.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P59",
		"p59-post-release",
		"0.4.0",
		"5a0628d",
		"109/109",
		"PASS_WITH_BLOCKED",
		"go test ./tests/contract -count=1 -v",
		"scripts/smoke-windows-build.sh --no-release",
		"scripts/smoke-platforms.sh --no-android-aar --no-release",
		"W7",
		"BLOCKED",
		"A5",
		"A8",
		"SKIP",
		"A9",
		"NOT RUN",
		"A10",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"P59 0.4.0 发布后回归与 v0.5 规划",
		"p59-post-release",
		"docs/acceptance/p59-post-release.md",
		"3.1 v0.5 规划草案",
		"SDK/缓存对齐",
		"批量导出对齐 tracekit",
		"json-array",
		"tracekit SDK",
		"golden",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P59 post-release regression",
		"docs/acceptance/p59-post-release.md",
		"docs/ROADMAP.md` §3.1",
		"TestP59PostReleaseContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P59",
		"p59-post-release",
		"p59-post-release.md",
		"109/109",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}
}
