package contract_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type p83BackfillPacket struct {
	Schema         string            `json:"schema"`
	GeneratedAt    string            `json:"generated_at"`
	SourceReport   map[string]any    `json:"source_report"`
	BaselineStatus map[string]string `json:"baseline_status"`
	PlatformStatus map[string]string `json:"platform_status"`
	EvidenceStatus map[string]string `json:"evidence_status"`
	UpgradesStatus bool              `json:"upgrades_status"`
	Applied        bool              `json:"applied"`
	ReviewRequired bool              `json:"review_required"`
	ClosureReady   bool              `json:"closure_ready"`
	ReviewStatus   string            `json:"review_status"`
	Checklist      []string          `json:"checklist"`
	Entries        []struct {
		ID             string `json:"id"`
		CurrentStatus  string `json:"current_status"`
		EvidenceStatus string `json:"evidence_status"`
		ProposedStatus string `json:"proposed_status"`
		Action         string `json:"action"`
		Bundles        []struct {
			Path       string `json:"path"`
			Status     string `json:"status"`
			Valid      bool   `json:"valid"`
			FileSHA256 string `json:"file_sha256"`
		} `json:"bundles"`
	} `json:"entries"`
}

func readP83Packet(t *testing.T, path string) p83BackfillPacket {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read backfill packet %s: %v", path, err)
	}
	var packet p83BackfillPacket
	if err := json.Unmarshal(data, &packet); err != nil {
		t.Fatalf("parse backfill packet %s: %v", path, err)
	}
	return packet
}

func fileSHA256Hex(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// TestP83V0508EvidenceBackfillContract pins the P83 V05-08 deliverable:
//
//   - the P82 V05-08 aggregation record and canonical numbering clobbered by
//     the P82 platform squash merge (e38ebc3) are restored (P79 platform
//     RELEASE §3.41 / ROADMAP §1.51 through P82 aggregation §3.47 / §1.57),
//     P82 platform moves to §3.48 / §1.58 and P83 is §3.49 / §1.59;
//   - scripts/v05-platform-evidence.sh backfill consumes a
//     tun-cake.v05-platform-evidence-report/v1 report and writes
//     tun-cake.v05-platform-evidence-backfill/v1 JSON/Markdown review packets
//     with applied=false, review_required=true, upgrades_status=false and
//     fixed platform_status; it refuses unsafe reports, returns 0 only for
//     closure_ready reports, returns 1 for INCOMPLETE packets, and never edits
//     the platform matrix or coverage ledger;
//   - schema/closure/design/CHANGELOG/RELEASE/ROADMAP/known-issues/acceptance/
//     contract indexes stay aligned; version stays 0.5.0/versionCode=8, Linux
//     GA, Windows/Android preview, W7/A9/A10 BLOCKED/NOT RUN/BLOCKED.
func TestP83V0508EvidenceBackfillContract(t *testing.T) {
	work, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	recordRel := filepath.Join("docs", "acceptance", "p83-v05-08-evidence-backfill.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P83", "V05-08", "p83-next", "e38ebc3", "62e036e", "0.5.0", "versionCode=8",
		"TestP83V0508EvidenceBackfillContract",
		"scripts/v05-platform-evidence.sh", "scripts/v05-platform-evidence.py",
		"preflight", "emit", "validate", "report", "backfill",
		"--report", "--json", "--markdown",
		"tun-cake.v05-platform-evidence-report/v1",
		"tun-cake.v05-platform-evidence-backfill/v1",
		"platform_status", "baseline_status", "evidence_status",
		"upgrades_status=false", "applied=false", "review_required=true",
		"closure_ready", "READY_FOR_REVIEW", "INCOMPLETE",
		"W7", "A9", "A10", "BLOCKED", "NOT RUN",
		"§3.41", "§3.42", "§3.43", "§3.44", "§3.45", "§3.46", "§3.47", "§3.48", "§3.49",
		"§1.51", "§1.52", "§1.53", "§1.54", "§1.55", "§1.56", "§1.57", "§1.58", "§1.59",
		"v05-platform-evidence-schema.md", "platform-closure.md",
		"p82-v05-08-evidence-aggregation.md", "p82-par-platform.md",
		"p81-v05-08-evidence-capture.md", "p80-v05-08-platform-evidence.md",
		"platform-smoke-matrix.md", "platform-coverage-ledger.md",
		"未生成目标机证据", "Linux", "GA", "preview",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	t.Run("scripts syntax and backfill entrypoints", func(t *testing.T) {
		cmd := exec.Command("bash", "-n", filepath.Join(work, "scripts", "v05-platform-evidence.sh"))
		cmd.Dir = work
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("bash -n failed: %v: %s", err, out)
		}
		py := filepath.Join(work, "scripts", "v05-platform-evidence.py")
		pycmd := exec.Command("python3", "-c", "import ast,sys; ast.parse(open(sys.argv[1]).read())", py)
		if out, err := pycmd.CombinedOutput(); err != nil {
			t.Errorf("python syntax check failed: %v: %s", err, out)
		}
		pyText := readContractText(t, filepath.Join("scripts", "v05-platform-evidence.py"))
		for _, want := range []string{
			`SCHEMA_BACKFILL = "tun-cake.v05-platform-evidence-backfill/v1"`,
			"def cmd_backfill", `"backfill"`, `"applied"`, `"review_required"`,
			`"review_status"`, `"READY_FOR_REVIEW"`, `"INCOMPLETE"`,
		} {
			if !strings.Contains(pyText, want) {
				t.Errorf("scripts/v05-platform-evidence.py is missing %q", want)
			}
		}
		wrapper := readContractText(t, filepath.Join("scripts", "v05-platform-evidence.sh"))
		for _, want := range []string{"backfill --report REPORT.json", "--json PATH", "--markdown PATH"} {
			if !strings.Contains(wrapper, want) {
				t.Errorf("scripts/v05-platform-evidence.sh is missing %q", want)
			}
		}
	})

	t.Run("backfill reads a closure report and never applies status", func(t *testing.T) {
		dir := t.TempDir()
		var bundlePaths []string
		for _, id := range []string{"W7", "A9", "A10"} {
			bundlePaths = append(bundlePaths, writeP80Bundle(t, dir, id+".json", validP80Bundle(id)))
		}
		reportPath := filepath.Join(dir, "report.json")
		reportArgs := []string{"report", "--allow-synthetic", "--json", reportPath}
		for _, path := range bundlePaths {
			reportArgs = append(reportArgs, "--bundle", path)
		}
		stdout, stderr, code := runP80Evidence(t, work, nil, reportArgs...)
		if code != 0 {
			t.Fatalf("report --allow-synthetic exit=%d want 0 (stdout=%q stderr=%q)", code, stdout, stderr)
		}

		ledgerPath := filepath.Join(work, "docs", "acceptance", "platform-coverage-ledger.md")
		matrixPath := filepath.Join(work, "docs", "platform-smoke-matrix.md")
		ledgerBefore := fileSHA256Hex(t, ledgerPath)
		matrixBefore := fileSHA256Hex(t, matrixPath)

		packetPath := filepath.Join(dir, "backfill.json")
		mdPath := filepath.Join(dir, "backfill.md")
		stdout, stderr, code = runP80Evidence(t, work, nil,
			"backfill", "--report", reportPath, "--json", packetPath, "--markdown", mdPath)
		if code != 0 {
			t.Fatalf("backfill exit=%d want 0 (stdout=%q stderr=%q)", code, stdout, stderr)
		}
		for _, want := range []string{
			"backfill review_status=READY_FOR_REVIEW",
			"applied=false", "upgrades_status=false",
			"baseline W7=BLOCKED A9=NOT RUN A10=BLOCKED",
			"evidence W7=PASS A9=PASS A10=PASS",
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("backfill stdout missing %q: %q", want, stdout)
			}
		}
		packet := readP83Packet(t, packetPath)
		if packet.Schema != "tun-cake.v05-platform-evidence-backfill/v1" {
			t.Errorf("schema = %q", packet.Schema)
		}
		if packet.Applied || !packet.ReviewRequired || packet.UpgradesStatus {
			t.Errorf("packet must keep applied=false review_required=true upgrades_status=false: %+v", packet)
		}
		if !packet.ClosureReady || packet.ReviewStatus != "READY_FOR_REVIEW" {
			t.Errorf("review status = %q closure=%v, want READY_FOR_REVIEW/true", packet.ReviewStatus, packet.ClosureReady)
		}
		assertP82Baseline(t, packet.PlatformStatus, "platform_status")
		assertP82Baseline(t, packet.BaselineStatus, "baseline_status")
		for _, id := range []string{"W7", "A9", "A10"} {
			if packet.EvidenceStatus[id] != "PASS" {
				t.Errorf("evidence_status[%s] = %q, want PASS", id, packet.EvidenceStatus[id])
			}
		}
		if got := packet.SourceReport["file_sha256"]; got != fileSHA256Hex(t, reportPath) {
			t.Errorf("source_report.file_sha256 = %v, want report file hash", got)
		}
		if len(packet.Entries) != 3 {
			t.Fatalf("entries = %d, want 3", len(packet.Entries))
		}
		for _, entry := range packet.Entries {
			if entry.Action != "manual-review-and-backfill" || entry.ProposedStatus != "PASS" {
				t.Errorf("entry %s action/proposed = %q/%q, want manual-review-and-backfill/PASS", entry.ID, entry.Action, entry.ProposedStatus)
			}
			if len(entry.Bundles) != 1 || entry.Bundles[0].Path == "" || len(entry.Bundles[0].FileSHA256) != 64 {
				t.Errorf("entry %s bundles = %+v, want one bundle with path and sha256", entry.ID, entry.Bundles)
			}
		}
		if len(packet.Checklist) == 0 {
			t.Error("checklist must not be empty")
		}
		md, err := os.ReadFile(mdPath)
		if err != nil {
			t.Fatalf("read backfill markdown: %v", err)
		}
		for _, want := range []string{
			"# V05-08 platform evidence backfill review packet",
			"Review status: `READY_FOR_REVIEW`",
			"Applied: `false`",
			"## Review checklist", "- [ ]", "upgrades_status=false",
		} {
			if !strings.Contains(string(md), want) {
				t.Errorf("backfill markdown missing %q", want)
			}
		}
		if got := fileSHA256Hex(t, ledgerPath); got != ledgerBefore {
			t.Error("backfill must not modify platform-coverage-ledger.md")
		}
		if got := fileSHA256Hex(t, matrixPath); got != matrixBefore {
			t.Error("backfill must not modify platform-smoke-matrix.md")
		}
	})

	t.Run("incomplete report writes INCOMPLETE packet and exits 1", func(t *testing.T) {
		dir := t.TempDir()
		reportPath := filepath.Join(dir, "empty-report.json")
		stdout, stderr, code := runP80Evidence(t, work, nil, "report", "--json", reportPath)
		if code != 0 {
			t.Fatalf("empty report exit=%d want 0 (stdout=%q stderr=%q)", code, stdout, stderr)
		}
		packetPath := filepath.Join(dir, "backfill.json")
		mdPath := filepath.Join(dir, "backfill.md")
		stdout, stderr, code = runP80Evidence(t, work, nil,
			"backfill", "--report", reportPath, "--json", packetPath, "--markdown", mdPath)
		if code != 1 {
			t.Fatalf("incomplete backfill exit=%d want 1 (stdout=%q stderr=%q)", code, stdout, stderr)
		}
		if !strings.Contains(stderr, "INCOMPLETE") {
			t.Errorf("incomplete backfill stderr missing INCOMPLETE: %q", stderr)
		}
		packet := readP83Packet(t, packetPath)
		if packet.ReviewStatus != "INCOMPLETE" || packet.ClosureReady || packet.Applied || !packet.ReviewRequired || packet.UpgradesStatus {
			t.Errorf("incomplete packet flags wrong: %+v", packet)
		}
		assertP82Baseline(t, packet.PlatformStatus, "platform_status")
		assertP82Baseline(t, packet.BaselineStatus, "baseline_status")
		assertP82Baseline(t, packet.EvidenceStatus, "evidence_status")
		for _, entry := range packet.Entries {
			if entry.Action != "keep-baseline" || entry.ProposedStatus != entry.CurrentStatus || len(entry.Bundles) != 0 {
				t.Errorf("incomplete entry %s = %+v, want keep-baseline with no bundles", entry.ID, entry)
			}
		}
		if _, err := os.Stat(mdPath); err != nil {
			t.Errorf("incomplete packet markdown should still be written: %v", err)
		}
	})

	t.Run("unsafe reports are refused", func(t *testing.T) {
		dir := t.TempDir()
		reportPath := filepath.Join(dir, "report.json")
		stdout, stderr, code := runP80Evidence(t, work, nil, "report", "--json", reportPath)
		if code != 0 {
			t.Fatalf("empty report exit=%d want 0 (stdout=%q stderr=%q)", code, stdout, stderr)
		}
		var report map[string]any
		data, err := os.ReadFile(reportPath)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &report); err != nil {
			t.Fatal(err)
		}
		report["upgrades_status"] = true
		unsafe := filepath.Join(dir, "unsafe-upgrades.json")
		raw, _ := json.MarshalIndent(report, "", "  ")
		if err := os.WriteFile(unsafe, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(dir, "should-not-exist.json")
		_, stderr, code = runP80Evidence(t, work, nil, "backfill", "--report", unsafe, "--json", out)
		if code != 2 {
			t.Fatalf("unsafe upgrades_status exit=%d want 2 (stderr=%q)", code, stderr)
		}
		if !strings.Contains(stderr, "refusing unsafe backfill packet") {
			t.Errorf("unsafe stderr missing refusal: %q", stderr)
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Errorf("unsafe report should not write packet (stat err=%v)", err)
		}

		report["upgrades_status"] = false
		report["platform_status"] = map[string]any{"W7": "PASS", "A9": "NOT RUN", "A10": "BLOCKED"}
		unsafeBase := filepath.Join(dir, "unsafe-baseline.json")
		raw, _ = json.MarshalIndent(report, "", "  ")
		if err := os.WriteFile(unsafeBase, raw, 0o644); err != nil {
			t.Fatal(err)
		}
		_, stderr, code = runP80Evidence(t, work, nil, "backfill", "--report", unsafeBase, "--json", out)
		if code != 2 {
			t.Fatalf("unsafe platform_status exit=%d want 2 (stderr=%q)", code, stderr)
		}
		if !strings.Contains(stderr, "platform_status must stay") {
			t.Errorf("unsafe baseline stderr missing refusal: %q", stderr)
		}
	})

	t.Run("docs indexes and version invariants", func(t *testing.T) {
		schema := readContractText(t, filepath.Join("docs", "acceptance", "v05-platform-evidence-schema.md"))
		for _, want := range []string{
			"tun-cake.v05-platform-evidence-backfill/v1", "backfill --report REPORT.json",
			"applied=false", "review_required=true", "READY_FOR_REVIEW", "INCOMPLETE",
			"P83", "p83-v05-08-evidence-backfill.md",
		} {
			if !strings.Contains(schema, want) {
				t.Errorf("v05-platform-evidence-schema.md missing %q", want)
			}
		}
		closure := readContractText(t, "docs/platform-closure.md")
		for _, want := range []string{
			"backfill --report REPORT.json", "tun-cake.v05-platform-evidence-backfill/v1",
			"applied=false", "upgrades_status=false", "platform-coverage-ledger.md",
		} {
			if !strings.Contains(closure, want) {
				t.Errorf("platform-closure.md missing %q", want)
			}
		}
		design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
		for _, want := range []string{
			"P83 证据回填复核单注记", "P83 平台矩阵注记", "P83 复核补充",
			"backfill", "tun-cake.v05-platform-evidence-backfill/v1",
			"p83-v05-08-evidence-backfill.md", "upgrades_status=false",
		} {
			if !strings.Contains(design, want) {
				t.Errorf("docs/design/v05-m0.md missing %q", want)
			}
		}
		changelog := readContractText(t, "CHANGELOG.md")
		for _, want := range []string{
			"P83 V05-08 evidence backfill review packet",
			"P82 Windows/Android platform acceptance and contract refresh",
			"P82 V05-08 evidence bundle aggregation and closure report",
			"tun-cake.v05-platform-evidence-backfill/v1",
			"TestP83V0508EvidenceBackfillContract",
			"e38ebc3", "0.5.0", "versionCode=8",
		} {
			if !strings.Contains(changelog, want) {
				t.Errorf("CHANGELOG.md missing %q", want)
			}
		}
		release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
		for _, want := range []string{
			"### 3.47 P82 V05-08 evidence bundle aggregation and closure report (2026-12-19)",
			"### 3.48 P82 Windows/Android platform acceptance and contract refresh (2026-12-19)",
			"### 3.49 P83 V05-08 evidence backfill review packet (2026-12-19)",
			"tun-cake.v05-platform-evidence-backfill/v1",
			"TestP83V0508EvidenceBackfillContract",
		} {
			if !strings.Contains(release, want) {
				t.Errorf("docs/RELEASE.md missing %q", want)
			}
		}
		roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
		for _, want := range []string{
			"## 1.57 当前迭代：P82 V05-08 证据 bundle 聚合与闭环报告",
			"## 1.58 当前迭代：P82 Windows/Android 平台验收与契约刷新",
			"## 1.59 当前迭代：P83 V05-08 证据回填复核单",
			"tun-cake.v05-platform-evidence-backfill/v1",
			"TestP83V0508EvidenceBackfillContract",
		} {
			if !strings.Contains(roadmap, want) {
				t.Errorf("docs/ROADMAP.md missing %q", want)
			}
		}
		issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
		for _, want := range []string{
			"P83", "p83-v05-08-evidence-backfill.md", "P82 复核",
			"p82-par-platform.md", "p82-v05-08-evidence-aggregation.md",
			"e38ebc3", "ebfb4a2", "upgrades_status=false", "BLOCKED", "NOT RUN",
		} {
			if !strings.Contains(issues, want) {
				t.Errorf("docs/known-issues.md missing %q", want)
			}
		}
		index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
		for _, want := range []string{
			"P83 / `p83-next`", "p83-v05-08-evidence-backfill.md",
			"P82 / `p82-par-platform`", "p82-par-platform.md",
			"P82 / `p82-next`", "p82-v05-08-evidence-aggregation.md",
		} {
			if !strings.Contains(index, want) {
				t.Errorf("docs/acceptance/README.md missing %q", want)
			}
		}
		testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
		for _, want := range []string{
			"p83_v05_08_evidence_backfill_contract_test.go",
			"p82_par_platform_contract_test.go",
			"p82_v05_08_evidence_aggregation_contract_test.go",
			"P83 V05-08 证据回填复核单",
		} {
			if !strings.Contains(testIndex, want) {
				t.Errorf("tests/contract/README.md missing %q", want)
			}
		}
		stdout, stderr, code := runP75(t, work, "version")
		if code != 0 || stderr != "" || stdout != "0.5.0\n" {
			t.Fatalf("version exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		gradle := readContractText(t, filepath.Join("android", "app", "build.gradle.kts"))
		if !strings.Contains(gradle, "versionCode = 8") || !strings.Contains(gradle, `versionName = "0.5.0"`) {
			t.Error("android/app/build.gradle.kts does not keep versionCode=8/versionName=0.5.0")
		}
	})
}
