package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP69BenchIterContract pins the P69 benchmark iteration:
//
//   - the benchmark record keeps the 5-repeat means and the P69 baseline;
//   - docs/benchmarks.md §26 pins the same means and the comparison anchors;
//   - docs/known-issues.md keeps KI-01..KI-14 (no silent status upgrade), the
//     benchmark caveats and the v0.5 work-package mapping;
//   - CHANGELOG / RELEASE / ROADMAP / the acceptance and contract indexes
//     point at the P69 record; the P69 record stays at 0.4.0 while the
//     live source version is 0.5.0.
func TestP69BenchIterContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p69-bench-iter.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P69",
		"p69-bench-iter",
		"371def4",
		"0.4.0",
		"BENCH_REPEATS=5",
		"1,003,394 B/s",
		"124 marks / 0 drops",
		"1962.798 Mbit",
		"965.274 Mbit",
		"0 allocs/op",
		"V05-01",
		"V05-08",
		"KI-01",
		"KI-14",
		"BLOCKED",
		"NOT RUN",
		"TestP69BenchIterContract",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	bench := readContractText(t, filepath.Join("docs", "benchmarks.md"))
	for _, want := range []string{
		"## 26. P69 基准迭代：`main` `371def4`",
		"9.700",
		"96.948",
		"484.288",
		"965.274",
		"1962.798",
		"1,003,394",
		"124 / 0",
		"12.9",
		"305.5",
	} {
		if !strings.Contains(bench, want) {
			t.Errorf("docs/benchmarks.md is missing %q", want)
		}
	}

	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{
		"371def4",
		"p69-bench-iter.md",
		"KI-01",
		"KI-14",
		"P69 复核",
		"scripts/bench-tun.sh",
		"TestPerfRegressionBudget",
		"轻载 p99",
		"## 5. v0.5 索引",
		"V05-06",
		"V05-08",
		"关闭规则",
	} {
		if !strings.Contains(issues, want) {
			t.Errorf("docs/known-issues.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{"P69", "p69-bench-iter.md"} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P69 benchmark iteration",
		"371def4",
		"p69-bench-iter.md",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.26 P69 benchmark iteration",
		"371def4",
		"p69-bench-iter.md",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.36 当前迭代：P69 基准迭代与 v0.5 已知问题索引",
		"p69-bench-iter.md",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	if !strings.Contains(testIndex, "p69_bench_iter_contract_test.go") {
		t.Errorf("tests/contract/README.md is missing the P69 contract row")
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
