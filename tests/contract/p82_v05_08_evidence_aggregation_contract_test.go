package contract_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type p82Report struct {
	Schema         string            `json:"schema"`
	GeneratedAt    string            `json:"generated_at"`
	BaselineStatus map[string]string `json:"baseline_status"`
	PlatformStatus map[string]string `json:"platform_status"`
	EvidenceStatus map[string]string `json:"evidence_status"`
	UpgradesStatus bool              `json:"upgrades_status"`
	ClosureReady   bool              `json:"closure_ready"`
	Errors         []string          `json:"errors"`
	Bundles        []struct {
		Path   string   `json:"path"`
		ID     string   `json:"id"`
		Status string   `json:"status"`
		Valid  bool     `json:"valid"`
		Errors []string `json:"errors"`
		Notes  []string `json:"notes"`
	} `json:"bundles"`
}

func readP82Report(t *testing.T, path string) p82Report {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read report %s: %v", path, err)
	}
	var report p82Report
	if err := json.Unmarshal(data, &report); err != nil {
		t.Fatalf("parse report %s: %v", path, err)
	}
	return report
}

func assertP82Baseline(t *testing.T, status map[string]string, label string) {
	t.Helper()
	want := map[string]string{"W7": "BLOCKED", "A9": "NOT RUN", "A10": "BLOCKED"}
	for id, w := range want {
		if status[id] != w {
			t.Errorf("%s[%s] = %q, want %q", label, id, status[id], w)
		}
	}
}

// TestP82V0508EvidenceAggregationContract pins the P82 V05-08 deliverable:
//
//   - the P81 V05-08 and P79/P80/P81 records clobbered by the P81 platform
//     squash merge (5970d31) are restored at canonical numbering: P79 V05-07
//     RELEASE §3.41 / ROADMAP §1.51, P79 platform §3.42 / §1.52, P80 V05-08
//     §3.43 / §1.53, P80 platform §3.44 / §1.54, P81 V05-08 §3.45 / §1.55,
//     P81 platform §3.46 / §1.56, P82 aggregation §3.47 / §1.57 and P82
//     platform §3.48 / §1.58;
//   - scripts/v05-platform-evidence.sh report validates one or more bundles
//     (--bundle/--directory) with the existing validate_bundle rules, writes
//     tun-cake.v05-platform-evidence-report/v1 JSON and Markdown, derives
//     evidence_status/closure_ready, keeps platform_status fixed at
//     W7=BLOCKED/A9=NOT RUN/A10=BLOCKED and upgrades_status=false, rejects
//     synthetic PASS by default, and handles duplicate/invalid/missing
//     bundles without upgrading status;
//   - schema/closure/design/CHANGELOG/RELEASE/ROADMAP/known-issues/acceptance/
//     contract indexes stay aligned; version stays 0.5.0/versionCode=8, Linux
//     GA, Windows/Android preview, W7/A9/A10 BLOCKED/NOT RUN/BLOCKED.
func TestP82V0508EvidenceAggregationContract(t *testing.T) {
	work, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	recordRel := filepath.Join("docs", "acceptance", "p82-v05-08-evidence-aggregation.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P82", "V05-08", "p82-next", "5970d31", "0.5.0", "versionCode=8",
		"TestP82V0508EvidenceAggregationContract",
		"scripts/v05-platform-evidence.sh", "scripts/v05-platform-evidence.py",
		"preflight", "emit", "validate", "report",
		"--bundle", "--directory", "--json", "--markdown", "--allow-synthetic",
		"tun-cake.v05-platform-evidence-report/v1",
		"evidence_status", "closure_ready", "platform_status", "upgrades_status",
		"baseline_status", "W7", "A9", "A10", "BLOCKED", "NOT RUN",
		"§3.41", "§3.42", "§3.43", "§3.44", "§3.45", "§3.46", "§3.47", "§3.48",
		"§1.51", "§1.52", "§1.53", "§1.54", "§1.55", "§1.56", "§1.57", "§1.58",
		"v05-platform-evidence-schema.md", "platform-closure.md",
		"p81-v05-08-evidence-capture.md", "p81-par-platform.md",
		"p80-v05-08-platform-evidence.md", "platform-smoke-matrix.md",
		"platform-coverage-ledger.md", "未生成目标机证据", "Linux", "GA", "preview",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	t.Run("scripts syntax and report entrypoints", func(t *testing.T) {
		for _, script := range []string{
			filepath.Join("scripts", "v05-platform-evidence.sh"),
		} {
			cmd := exec.Command("bash", "-n", filepath.Join(work, script))
			cmd.Dir = work
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("bash -n %s failed: %v: %s", script, err, out)
			}
		}
		py := filepath.Join(work, "scripts", "v05-platform-evidence.py")
		cmd := exec.Command("python3", "-c", "import ast,sys; ast.parse(open(sys.argv[1]).read())", py)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("python syntax check failed: %v: %s", err, out)
		}
		pyText := readContractText(t, filepath.Join("scripts", "v05-platform-evidence.py"))
		for _, want := range []string{
			"SCHEMA_REPORT = \"tun-cake.v05-platform-evidence-report/v1\"",
			"BASELINE_STATUS", "def cmd_report", "\"report\"",
			"\"closure_ready\"", "\"upgrades_status\"",
		} {
			if !strings.Contains(pyText, want) {
				t.Errorf("scripts/v05-platform-evidence.py is missing %q", want)
			}
		}
		wrapper := readContractText(t, filepath.Join("scripts", "v05-platform-evidence.sh"))
		for _, want := range []string{"report [--bundle", "--directory DIR", "--json PATH", "--markdown PATH"} {
			if !strings.Contains(wrapper, want) {
				t.Errorf("scripts/v05-platform-evidence.sh is missing %q", want)
			}
		}
	})

	t.Run("report requires valid bundles and never upgrades status", func(t *testing.T) {
		dir := t.TempDir()
		var bundlePaths []string
		for _, id := range []string{"W7", "A9", "A10"} {
			bundlePaths = append(bundlePaths, writeP80Bundle(t, dir, id+".json", validP80Bundle(id)))
		}
		jsonPath := filepath.Join(dir, "report.json")
		mdPath := filepath.Join(dir, "report.md")
		args := []string{"report", "--json", jsonPath, "--markdown", mdPath}
		for _, path := range bundlePaths {
			args = append(args, "--bundle", path)
		}

		// Synthetic PASS bundles are rejected by default.
		stdout, stderr, code := runP80Evidence(t, work, nil, args...)
		if code != 1 {
			t.Fatalf("report synthetic default exit=%d want 1 (stdout=%q stderr=%q)", code, stdout, stderr)
		}
		if !strings.Contains(stderr, "synthetic evidence cannot be marked PASS") {
			t.Errorf("report default stderr missing synthetic rejection: %q", stderr)
		}
		if !strings.Contains(stdout, "report baseline W7=BLOCKED A9=NOT RUN A10=BLOCKED (upgrades_status=false)") {
			t.Errorf("report stdout missing fixed baseline line: %q", stdout)
		}
		report := readP82Report(t, jsonPath)
		if report.Schema != "tun-cake.v05-platform-evidence-report/v1" {
			t.Errorf("schema = %q", report.Schema)
		}
		if report.UpgradesStatus {
			t.Error("report must keep upgrades_status=false")
		}
		if report.ClosureReady {
			t.Error("report with rejected synthetic bundles must not be closure_ready")
		}
		assertP82Baseline(t, report.PlatformStatus, "platform_status")
		assertP82Baseline(t, report.BaselineStatus, "baseline_status")
		assertP82Baseline(t, report.EvidenceStatus, "evidence_status")
		if len(report.Errors) == 0 {
			t.Error("rejected synthetic bundles should be listed in errors")
		}

		// With --allow-synthetic all three valid bundles close evidence only.
		allowArgs := append(append([]string{}, args...), "--allow-synthetic")
		stdout, stderr, code = runP80Evidence(t, work, nil, allowArgs...)
		if code != 0 || stderr != "" {
			t.Fatalf("report --allow-synthetic exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		if !strings.Contains(stdout, "report evidence W7=PASS A9=PASS A10=PASS closure_ready=true") {
			t.Errorf("report allow stdout missing evidence summary: %q", stdout)
		}
		report = readP82Report(t, jsonPath)
		if report.UpgradesStatus {
			t.Error("report --allow-synthetic must keep upgrades_status=false")
		}
		if !report.ClosureReady {
			t.Error("three validated bundles should set closure_ready=true")
		}
		assertP82Baseline(t, report.PlatformStatus, "platform_status")
		for _, id := range []string{"W7", "A9", "A10"} {
			if report.EvidenceStatus[id] != "PASS" {
				t.Errorf("evidence_status[%s] = %q, want PASS", id, report.EvidenceStatus[id])
			}
		}
		mdBytes, err := os.ReadFile(mdPath)
		if err != nil {
			t.Fatal(err)
		}
		md := string(mdBytes)
		for _, want := range []string{
			"# V05-08 platform evidence closure report",
			"W7=`BLOCKED` A9=`NOT RUN` A10=`BLOCKED` (upgrades_status=false)",
			"Closure ready: `true`",
			"| W7 | BLOCKED | PASS | yes |", "| A9 | NOT RUN | PASS | yes |", "| A10 | BLOCKED | PASS | yes |",
		} {
			if !strings.Contains(md, want) {
				t.Errorf("markdown report missing %q:\n%s", want, md)
			}
		}
	})

	t.Run("partial duplicate invalid and informational bundles", func(t *testing.T) {
		dir := t.TempDir()
		w7 := writeP80Bundle(t, dir, "W7.json", validP80Bundle("W7"))
		a9 := writeP80Bundle(t, dir, "A9.json", validP80Bundle("A9"))
		out := filepath.Join(dir, "partial.json")
		stdout, stderr, code := runP80Evidence(t, work, nil, "report", "--bundle", w7, "--bundle", a9, "--allow-synthetic", "--json", out)
		if code != 0 || stderr != "" {
			t.Fatalf("partial report exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		report := readP82Report(t, out)
		if report.ClosureReady {
			t.Error("partial report must not be closure_ready")
		}
		if report.EvidenceStatus["W7"] != "PASS" || report.EvidenceStatus["A9"] != "PASS" || report.EvidenceStatus["A10"] != "BLOCKED" {
			t.Errorf("partial evidence_status = %+v", report.EvidenceStatus)
		}
		assertP82Baseline(t, report.PlatformStatus, "platform_status")

		// Duplicate bundle for one ID keeps that ID at baseline and exits 1.
		dup := writeP80Bundle(t, dir, "W7-dup.json", validP80Bundle("W7"))
		a10 := writeP80Bundle(t, dir, "A10.json", validP80Bundle("A10"))
		dupOut := filepath.Join(dir, "dup.json")
		_, stderr, code = runP80Evidence(t, work, nil, "report",
			"--bundle", w7, "--bundle", dup, "--bundle", a9, "--bundle", a10,
			"--allow-synthetic", "--json", dupOut)
		if code != 1 || !strings.Contains(stderr, "duplicate bundle for W7") {
			t.Fatalf("duplicate report exit=%d stderr=%q", code, stderr)
		}
		report = readP82Report(t, dupOut)
		if report.ClosureReady || report.EvidenceStatus["W7"] != "BLOCKED" {
			t.Errorf("duplicate report should keep W7 baseline: closure=%v status=%+v", report.ClosureReady, report.EvidenceStatus)
		}

		// Invalid JSON is reported and prevents closure_ready.
		badPath := filepath.Join(dir, "bad.json")
		if err := os.WriteFile(badPath, []byte("{not json"), 0o644); err != nil {
			t.Fatal(err)
		}
		badOut := filepath.Join(dir, "bad-report.json")
		_, stderr, code = runP80Evidence(t, work, nil, "report",
			"--bundle", w7, "--bundle", a9, "--bundle", a10, "--bundle", badPath,
			"--allow-synthetic", "--json", badOut)
		if code != 1 || !strings.Contains(stderr, "cannot parse bundle") {
			t.Fatalf("invalid bundle report exit=%d stderr=%q", code, stderr)
		}
		report = readP82Report(t, badOut)
		if report.ClosureReady {
			t.Error("invalid bundle must prevent closure_ready")
		}
		assertP82Baseline(t, report.PlatformStatus, "platform_status")

		// Non-PASS informational bundle validates without upgrading status.
		infoPath := writeP80Bundle(t, dir, "A10-blocked.json", map[string]any{"id": "A10", "status": "BLOCKED"})
		infoOut := filepath.Join(dir, "info-report.json")
		stdout, stderr, code = runP80Evidence(t, work, nil, "report", "--bundle", infoPath, "--json", infoOut)
		if code != 0 || stderr != "" {
			t.Fatalf("informational report exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		report = readP82Report(t, infoOut)
		if report.ClosureReady || report.EvidenceStatus["A10"] != "BLOCKED" {
			t.Errorf("informational bundle should not upgrade: %+v", report)
		}
		if len(report.Bundles) != 1 || !report.Bundles[0].Valid || report.Bundles[0].Status != "BLOCKED" {
			t.Errorf("informational bundle record = %+v", report.Bundles)
		}
		assertP82Baseline(t, report.PlatformStatus, "platform_status")
	})

	t.Run("directory scan ignores generated report files", func(t *testing.T) {
		dir := t.TempDir()
		for _, id := range []string{"W7", "A9", "A10"} {
			writeP80Bundle(t, dir, id+".json", validP80Bundle(id))
		}
		jsonPath := filepath.Join(dir, "report.json")
		mdPath := filepath.Join(dir, "report.md")
		for attempt := 0; attempt < 2; attempt++ {
			stdout, stderr, code := runP80Evidence(t, work, nil, "report",
				"--directory", dir, "--allow-synthetic", "--json", jsonPath, "--markdown", mdPath)
			if code != 0 || stderr != "" || !strings.Contains(stdout, "closure_ready=true") {
				t.Fatalf("directory report attempt %d exit=%d stdout=%q stderr=%q", attempt, code, stdout, stderr)
			}
			report := readP82Report(t, jsonPath)
			if !report.ClosureReady || len(report.Errors) != 0 {
				t.Fatalf("directory report attempt %d closure=%v errors=%v", attempt, report.ClosureReady, report.Errors)
			}
			assertP82Baseline(t, report.PlatformStatus, "platform_status")
		}
		// Empty selection returns a baseline report with exit 0.
		emptyDir := t.TempDir()
		emptyOut := filepath.Join(emptyDir, "empty.json")
		stdout, stderr, code := runP80Evidence(t, work, nil, "report", "--directory", emptyDir, "--json", emptyOut)
		if code != 0 || stderr != "" || !strings.Contains(stdout, "closure_ready=false") {
			t.Fatalf("empty report exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		report := readP82Report(t, emptyOut)
		if report.ClosureReady || len(report.Bundles) != 0 {
			t.Errorf("empty report = %+v", report)
		}
		assertP82Baseline(t, report.PlatformStatus, "platform_status")
	})

	t.Run("docs indexes and canonical numbering stay aligned", func(t *testing.T) {
		release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
		for _, want := range []string{
			"### 3.41 P79 V05-07 docs, migration, release and tracekit re-pin (2026-12-19)",
			"### 3.42 P79 Windows/Android platform acceptance and contract refresh (2026-12-19)",
			"### 3.43 P80 V05-08 Windows/Android platform closure evidence tooling (2026-12-19)",
			"### 3.44 P80 Windows/Android platform acceptance and contract refresh (2026-12-19)",
			"### 3.45 P81 V05-08 target-machine evidence capture integration (2026-12-19)",
			"### 3.46 P81 Windows/Android platform acceptance and contract refresh (2026-12-19)",
			"### 3.47 P82 V05-08 evidence bundle aggregation and closure report (2026-12-19)",
			"TestP82V0508EvidenceAggregationContract",
		} {
			if !strings.Contains(release, want) {
				t.Errorf("docs/RELEASE.md is missing %q", want)
			}
		}
		roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
		for _, want := range []string{
			"## 1.51 当前迭代：P79 V05-07 文档、迁移、发布与 tracekit 重新固定",
			"## 1.52 当前迭代：P79 Windows/Android 平台验收与契约刷新",
			"## 1.53 当前迭代：P80 V05-08 Windows/Android 平台闭环证据工具",
			"## 1.54 当前迭代：P80 Windows/Android 平台验收与契约刷新",
			"## 1.55 当前迭代：P81 V05-08 目标机证据采集接入",
			"## 1.56 当前迭代：P81 Windows/Android 平台验收与契约刷新",
			"## 1.57 当前迭代：P82 V05-08 证据 bundle 聚合与闭环报告",
			"TestP82V0508EvidenceAggregationContract",
			"P82 恢复与聚合",
		} {
			if !strings.Contains(roadmap, want) {
				t.Errorf("docs/ROADMAP.md is missing %q", want)
			}
		}
		changelog := readContractText(t, "CHANGELOG.md")
		for _, want := range []string{
			"P82 V05-08 evidence bundle aggregation and closure report",
			"P81 V05-08 target-machine evidence capture integration",
			"P80 V05-08 Windows/Android platform closure evidence tooling",
			"TestP82V0508EvidenceAggregationContract",
			"tun-cake.v05-platform-evidence-report/v1",
			"## [0.5.0] - 2026-12-19",
		} {
			if !strings.Contains(changelog, want) {
				t.Errorf("CHANGELOG.md is missing %q", want)
			}
		}
		issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
		for _, want := range []string{"P82 复核", "p82-v05-08-evidence-aggregation.md", "5970d31", "upgrades_status=false", "P81 平台复核"} {
			if !strings.Contains(issues, want) {
				t.Errorf("docs/known-issues.md is missing %q", want)
			}
		}
		acceptance := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
		for _, want := range []string{"P82 / `p82-next`", "p82-v05-08-evidence-aggregation.md", "P82", "p81-par-platform.md"} {
			if !strings.Contains(acceptance, want) {
				t.Errorf("docs/acceptance/README.md is missing %q", want)
			}
		}
		testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
		for _, want := range []string{"p82_v05_08_evidence_aggregation_contract_test.go", "P82 V05-08 证据聚合与闭环报告", "p81_par_platform_contract_test.go"} {
			if !strings.Contains(testIndex, want) {
				t.Errorf("tests/contract/README.md is missing %q", want)
			}
		}
		design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
		for _, want := range []string{
			"P82 证据聚合注记", "P82 平台矩阵注记", "P82 复核补充",
			"report", "upgrades_status=false", "p82-v05-08-evidence-aggregation.md",
			"P81 合并重排与平台复核注记", "P81 平台矩阵复核",
		} {
			if !strings.Contains(design, want) {
				t.Errorf("docs/design/v05-m0.md is missing %q", want)
			}
		}
		schema := readContractText(t, filepath.Join("docs", "acceptance", "v05-platform-evidence-schema.md"))
		for _, want := range []string{
			"tun-cake.v05-platform-evidence-report/v1", "--bundle FILE", "--directory DIR",
			"--json PATH", "--markdown PATH", "evidence_status", "closure_ready",
			"upgrades_status", "platform_status", "P82",
		} {
			if !strings.Contains(schema, want) {
				t.Errorf("v05-platform-evidence-schema.md is missing %q", want)
			}
		}
		closure := readContractText(t, filepath.Join("docs", "platform-closure.md"))
		for _, want := range []string{
			"report --bundle FILE", "upgrades_status=false", "preflight 不算解除",
			"platform-coverage-ledger.md",
		} {
			if !strings.Contains(closure, want) {
				t.Errorf("docs/platform-closure.md is missing %q", want)
			}
		}
	})

	t.Run("version and platform state stay unchanged", func(t *testing.T) {
		stdout, stderr, code := runP75(t, work, "version")
		if code != 0 || stderr != "" || stdout != "0.5.0\n" {
			t.Fatalf("version exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		gradle := readContractText(t, filepath.Join("android", "app", "build.gradle.kts"))
		if !strings.Contains(gradle, "versionCode = 8") || !strings.Contains(gradle, `versionName = "0.5.0"`) {
			t.Error("android/app/build.gradle.kts does not keep versionCode=8/versionName=0.5.0")
		}
		combined := readContractText(t, "docs/RELEASE.md") + readContractText(t, "docs/ROADMAP.md") + readContractText(t, recordRel)
		for _, want := range []string{"W7", "A9", "A10", "BLOCKED", "NOT RUN", "upgrades_status=false"} {
			if !strings.Contains(combined, want) {
				t.Errorf("P82 docs are missing platform token %q", want)
			}
		}
	})
}
