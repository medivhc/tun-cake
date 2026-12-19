package contract_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type p84AuditReport struct {
	Schema         string            `json:"schema"`
	GeneratedAt    string            `json:"generated_at"`
	AuditStatus    string            `json:"audit_status"`
	SourceReport   map[string]any    `json:"source_report"`
	BackfillPacket map[string]any    `json:"backfill_packet"`
	BaselineStatus map[string]string `json:"baseline_status"`
	PlatformStatus map[string]string `json:"platform_status"`
	EvidenceStatus map[string]string `json:"evidence_status"`
	UpgradesStatus bool              `json:"upgrades_status"`
	Applied        bool              `json:"applied"`
	ReviewRequired bool              `json:"review_required"`
	ClosureReady   bool              `json:"closure_ready"`
	BundlesChecked []struct {
		ID             string `json:"id"`
		Path           string `json:"path"`
		ExpectedSHA256 string `json:"expected_sha256"`
		ActualSHA256   string `json:"actual_sha256"`
		OK             bool   `json:"ok"`
	} `json:"bundles_checked"`
	Issues []string `json:"issues"`
	Note   string   `json:"note"`
}

func readP84Audit(t *testing.T, path string) p84AuditReport {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read audit %s: %v", path, err)
	}
	var audit p84AuditReport
	if err := json.Unmarshal(data, &audit); err != nil {
		t.Fatalf("parse audit %s: %v", path, err)
	}
	return audit
}

func readP84JSONMap(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read JSON %s: %v", path, err)
	}
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatalf("parse JSON %s: %v", path, err)
	}
	return value
}

func writeP84JSONMap(t *testing.T, path string, value any) {
	t.Helper()
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func makeP84ReportAndPacket(t *testing.T, work, dir string) ([]string, string, string) {
	t.Helper()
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
	packetPath := filepath.Join(dir, "backfill.json")
	stdout, stderr, code = runP80Evidence(t, work, nil,
		"backfill", "--report", reportPath, "--json", packetPath)
	if code != 0 {
		t.Fatalf("backfill exit=%d want 0 (stdout=%q stderr=%q)", code, stdout, stderr)
	}
	return bundlePaths, reportPath, packetPath
}

// TestP84V0508EvidenceAuditContract pins the P84 V05-08 deliverable:
//
//   - scripts/v05-platform-evidence.sh audit re-checks a saved
//     tun-cake.v05-platform-evidence-report/v1 report (and optional
//     tun-cake.v05-platform-evidence-backfill/v1 packet) against bundle files
//     on disk, detecting missing files/hash drift and unsafe report/packet
//     invariants, and writes tun-cake.v05-platform-evidence-audit/v1
//     JSON/Markdown with applied=false, review_required=true,
//     upgrades_status=false and fixed baseline platform_status;
//   - clean closure-ready inputs return 0 (PASS), drift/unsafe inputs still
//     write FAIL output and return 1, unreadable/wrong-schema inputs return 2;
//   - audit never edits platform-smoke-matrix.md or
//     platform-coverage-ledger.md;
//   - appended P84 records in schema/closure/design/CHANGELOG/RELEASE/
//     ROADMAP/known-issues/acceptance/contract indexes preserve existing
//     numbering; version stays 0.5.0/versionCode=8, Linux GA,
//     Windows/Android preview, W7/A9/A10 BLOCKED/NOT RUN/BLOCKED.
func TestP84V0508EvidenceAuditContract(t *testing.T) {
	work, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	recordRel := filepath.Join("docs", "acceptance", "p84-v05-08-evidence-audit.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P84", "V05-08", "p84-next", "4190752", "0.5.0", "versionCode=8",
		"TestP84V0508EvidenceAuditContract",
		"scripts/v05-platform-evidence.sh", "scripts/v05-platform-evidence.py",
		"preflight", "emit", "validate", "report", "backfill", "audit",
		"--report", "--packet", "--json", "--markdown",
		"tun-cake.v05-platform-evidence-report/v1",
		"tun-cake.v05-platform-evidence-backfill/v1",
		"tun-cake.v05-platform-evidence-audit/v1",
		"platform_status", "baseline_status", "evidence_status",
		"upgrades_status=false", "applied=false", "review_required=true",
		"closure_ready", "PASS", "FAIL", "READY_FOR_REVIEW", "INCOMPLETE",
		"hash drift", "bundle", "W7", "A9", "A10", "BLOCKED", "NOT RUN",
		"platform-smoke-matrix.md", "platform-coverage-ledger.md",
		"v05-platform-evidence-schema.md", "platform-closure.md",
		"p83-v05-08-evidence-backfill.md", "p82-v05-08-evidence-aggregation.md",
		"p80-v05-08-platform-evidence.md", "未生成目标机证据",
		"Linux", "GA", "preview",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	t.Run("scripts syntax and audit entrypoints", func(t *testing.T) {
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
			`SCHEMA_AUDIT = "tun-cake.v05-platform-evidence-audit/v1"`,
			"def cmd_audit", `"audit"`, `"audit_status"`, `"bundles_checked"`,
			"bundle hash drift", `"issues"`,
		} {
			if !strings.Contains(pyText, want) {
				t.Errorf("scripts/v05-platform-evidence.py is missing %q", want)
			}
		}
		wrapper := readContractText(t, filepath.Join("scripts", "v05-platform-evidence.sh"))
		for _, want := range []string{
			"audit --report REPORT.json", "--packet BACKFILL.json",
			"--json PATH", "--markdown PATH",
		} {
			if !strings.Contains(wrapper, want) {
				t.Errorf("scripts/v05-platform-evidence.sh is missing %q", want)
			}
		}
	})

	t.Run("clean audit verifies report packet and bundle hashes", func(t *testing.T) {
		dir := t.TempDir()
		bundlePaths, reportPath, packetPath := makeP84ReportAndPacket(t, work, dir)
		ledgerPath := filepath.Join(work, "docs", "acceptance", "platform-coverage-ledger.md")
		matrixPath := filepath.Join(work, "docs", "platform-smoke-matrix.md")
		ledgerBefore := fileSHA256Hex(t, ledgerPath)
		matrixBefore := fileSHA256Hex(t, matrixPath)
		reportBefore := fileSHA256Hex(t, reportPath)
		packetBefore := fileSHA256Hex(t, packetPath)

		auditPath := filepath.Join(dir, "audit.json")
		mdPath := filepath.Join(dir, "audit.md")
		stdout, stderr, code := runP80Evidence(t, work, nil,
			"audit", "--report", reportPath, "--packet", packetPath,
			"--json", auditPath, "--markdown", mdPath)
		if code != 0 {
			t.Fatalf("audit exit=%d want 0 (stdout=%q stderr=%q)", code, stdout, stderr)
		}
		if stderr != "" {
			t.Errorf("clean audit should not write stderr: %q", stderr)
		}
		for _, want := range []string{
			"audit status=PASS issues=0",
			"applied=false", "upgrades_status=false",
			"audit baseline W7=BLOCKED A9=NOT RUN A10=BLOCKED",
			"evidence W7=PASS A9=PASS A10=PASS",
			"audit-json=", "audit-markdown=",
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("audit stdout missing %q: %q", want, stdout)
			}
		}
		audit := readP84Audit(t, auditPath)
		if audit.Schema != "tun-cake.v05-platform-evidence-audit/v1" {
			t.Errorf("schema = %q", audit.Schema)
		}
		if audit.AuditStatus != "PASS" || len(audit.Issues) != 0 {
			t.Errorf("audit status/issues = %q/%v, want PASS/empty", audit.AuditStatus, audit.Issues)
		}
		if audit.Applied || !audit.ReviewRequired || audit.UpgradesStatus {
			t.Errorf("audit must keep applied=false review_required=true upgrades_status=false: %+v", audit)
		}
		if !audit.ClosureReady {
			t.Error("audit closure_ready = false, want true")
		}
		assertP82Baseline(t, audit.PlatformStatus, "platform_status")
		assertP82Baseline(t, audit.BaselineStatus, "baseline_status")
		for _, id := range []string{"W7", "A9", "A10"} {
			if audit.EvidenceStatus[id] != "PASS" {
				t.Errorf("evidence_status[%s] = %q, want PASS", id, audit.EvidenceStatus[id])
			}
		}
		if got := audit.SourceReport["file_sha256"]; got != fileSHA256Hex(t, reportPath) {
			t.Errorf("source_report.file_sha256 = %v, want report hash", got)
		}
		if got := audit.BackfillPacket["file_sha256"]; got != fileSHA256Hex(t, packetPath) {
			t.Errorf("backfill_packet.file_sha256 = %v, want packet hash", got)
		}
		if len(audit.BundlesChecked) != 3 {
			t.Fatalf("bundles_checked = %d, want 3", len(audit.BundlesChecked))
		}
		wantHashes := map[string]string{}
		for _, path := range bundlePaths {
			wantHashes[filepath.Base(path)] = fileSHA256Hex(t, path)
		}
		for _, item := range audit.BundlesChecked {
			if !item.OK || item.ActualSHA256 != item.ExpectedSHA256 {
				t.Errorf("bundle check %s = %+v, want OK with matching hashes", item.ID, item)
			}
			if item.ExpectedSHA256 != wantHashes[filepath.Base(item.Path)] {
				t.Errorf("bundle %s expected hash does not match disk file", item.ID)
			}
		}
		md, err := os.ReadFile(mdPath)
		if err != nil {
			t.Fatalf("read audit markdown: %v", err)
		}
		for _, want := range []string{
			"# V05-08 platform evidence audit",
			"Audit status: `PASS`",
			"Applied: `false`",
			"| ID | Path | Expected SHA-256 | Actual SHA-256 | OK |",
			"| W7 |", "## Issues", "- none", "upgrades_status=false",
		} {
			if !strings.Contains(string(md), want) {
				t.Errorf("audit markdown missing %q", want)
			}
		}
		if got := fileSHA256Hex(t, ledgerPath); got != ledgerBefore {
			t.Error("audit must not modify platform-coverage-ledger.md")
		}
		if got := fileSHA256Hex(t, matrixPath); got != matrixBefore {
			t.Error("audit must not modify platform-smoke-matrix.md")
		}
		if got := fileSHA256Hex(t, reportPath); got != reportBefore {
			t.Error("audit must not modify the source report")
		}
		if got := fileSHA256Hex(t, packetPath); got != packetBefore {
			t.Error("audit must not modify the backfill packet")
		}
	})

	t.Run("hash drift and missing bundles fail but still write audit", func(t *testing.T) {
		dir := t.TempDir()
		bundlePaths, reportPath, _ := makeP84ReportAndPacket(t, work, dir)
		f, err := os.OpenFile(bundlePaths[0], os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteString("\n"); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		auditPath := filepath.Join(dir, "drift-audit.json")
		stdout, stderr, code := runP80Evidence(t, work, nil,
			"audit", "--report", reportPath, "--json", auditPath)
		if code != 1 {
			t.Fatalf("drift audit exit=%d want 1 (stdout=%q stderr=%q)", code, stdout, stderr)
		}
		if !strings.Contains(stderr, "bundle hash drift") {
			t.Errorf("drift audit stderr missing hash drift: %q", stderr)
		}
		if !strings.Contains(stdout, "audit status=FAIL") {
			t.Errorf("drift audit stdout missing FAIL: %q", stdout)
		}
		audit := readP84Audit(t, auditPath)
		if audit.AuditStatus != "FAIL" || len(audit.Issues) == 0 {
			t.Errorf("drift audit status/issues = %q/%v, want FAIL/non-empty", audit.AuditStatus, audit.Issues)
		}
		assertP82Baseline(t, audit.PlatformStatus, "platform_status")
		if audit.UpgradesStatus || audit.Applied || !audit.ReviewRequired {
			t.Errorf("drift audit flags wrong: %+v", audit)
		}
		foundDrift := false
		for _, item := range audit.BundlesChecked {
			if item.ID == "W7" && !item.OK && item.ActualSHA256 != item.ExpectedSHA256 && item.ActualSHA256 != "" {
				foundDrift = true
			}
		}
		if !foundDrift {
			t.Errorf("drift audit bundles_checked did not record mismatch: %+v", audit.BundlesChecked)
		}

		if err := os.Remove(bundlePaths[1]); err != nil {
			t.Fatal(err)
		}
		auditMissing := filepath.Join(dir, "missing-audit.json")
		stdout, stderr, code = runP80Evidence(t, work, nil,
			"audit", "--report", reportPath, "--json", auditMissing)
		if code != 1 {
			t.Fatalf("missing-bundle audit exit=%d want 1 (stdout=%q stderr=%q)", code, stdout, stderr)
		}
		if !strings.Contains(stderr, "cannot read bundle") {
			t.Errorf("missing-bundle audit stderr missing cannot read bundle: %q", stderr)
		}
		missingAudit := readP84Audit(t, auditMissing)
		if missingAudit.AuditStatus != "FAIL" {
			t.Errorf("missing-bundle audit status = %q, want FAIL", missingAudit.AuditStatus)
		}
		for _, item := range missingAudit.BundlesChecked {
			if item.ID == "A9" && (item.OK || item.ActualSHA256 != "") {
				t.Errorf("missing A9 bundle check = %+v, want not OK with empty actual", item)
			}
		}
	})

	t.Run("incomplete report audits as FAIL and keeps baseline", func(t *testing.T) {
		dir := t.TempDir()
		reportPath := filepath.Join(dir, "empty-report.json")
		stdout, stderr, code := runP80Evidence(t, work, nil, "report", "--json", reportPath)
		if code != 0 {
			t.Fatalf("empty report exit=%d want 0 (stdout=%q stderr=%q)", code, stdout, stderr)
		}
		auditPath := filepath.Join(dir, "incomplete-audit.json")
		stdout, stderr, code = runP80Evidence(t, work, nil,
			"audit", "--report", reportPath, "--json", auditPath)
		if code != 1 {
			t.Fatalf("incomplete audit exit=%d want 1 (stdout=%q stderr=%q)", code, stdout, stderr)
		}
		if !strings.Contains(stderr, "report is not closure_ready") {
			t.Errorf("incomplete audit stderr missing closure_ready issue: %q", stderr)
		}
		audit := readP84Audit(t, auditPath)
		if audit.AuditStatus != "FAIL" || audit.ClosureReady {
			t.Errorf("incomplete audit status/closure = %q/%v, want FAIL/false", audit.AuditStatus, audit.ClosureReady)
		}
		assertP82Baseline(t, audit.PlatformStatus, "platform_status")
		assertP82Baseline(t, audit.BaselineStatus, "baseline_status")
		assertP82Baseline(t, audit.EvidenceStatus, "evidence_status")
		if audit.UpgradesStatus || audit.Applied || !audit.ReviewRequired {
			t.Errorf("incomplete audit flags wrong: %+v", audit)
		}
	})

	t.Run("unsafe reports and tampered packets are flagged", func(t *testing.T) {
		dir := t.TempDir()
		_, reportPath, packetPath := makeP84ReportAndPacket(t, work, dir)

		report := readP84JSONMap(t, reportPath)
		report["upgrades_status"] = true
		report["platform_status"] = map[string]any{"W7": "PASS", "A9": "NOT RUN", "A10": "BLOCKED"}
		unsafeReport := filepath.Join(dir, "unsafe-report.json")
		writeP84JSONMap(t, unsafeReport, report)
		unsafeAuditPath := filepath.Join(dir, "unsafe-audit.json")
		stdout, stderr, code := runP80Evidence(t, work, nil,
			"audit", "--report", unsafeReport, "--json", unsafeAuditPath)
		if code != 1 {
			t.Fatalf("unsafe report audit exit=%d want 1 (stdout=%q stderr=%q)", code, stdout, stderr)
		}
		if !strings.Contains(stderr, "report.upgrades_status must be false") ||
			!strings.Contains(stderr, "report.platform_status must stay") {
			t.Errorf("unsafe report audit stderr missing invariant issues: %q", stderr)
		}
		unsafeAudit := readP84Audit(t, unsafeAuditPath)
		if unsafeAudit.AuditStatus != "FAIL" {
			t.Errorf("unsafe report audit status = %q, want FAIL", unsafeAudit.AuditStatus)
		}
		assertP82Baseline(t, unsafeAudit.PlatformStatus, "platform_status")
		if unsafeAudit.UpgradesStatus || unsafeAudit.Applied || !unsafeAudit.ReviewRequired {
			t.Errorf("unsafe audit output flags wrong: %+v", unsafeAudit)
		}

		packet := readP84JSONMap(t, packetPath)
		packet["applied"] = true
		packet["review_status"] = "INCOMPLETE"
		if evidence, ok := packet["evidence_status"].(map[string]any); ok {
			evidence["A9"] = "NOT RUN"
		}
		if source, ok := packet["source_report"].(map[string]any); ok {
			source["file_sha256"] = strings.Repeat("0", 64)
		}
		if entries, ok := packet["entries"].([]any); ok && len(entries) > 0 {
			if first, ok := entries[0].(map[string]any); ok {
				if bundles, ok := first["bundles"].([]any); ok && len(bundles) > 0 {
					if bundle, ok := bundles[0].(map[string]any); ok {
						bundle["path"] = "/tmp/not-the-supplied-bundle.json"
					}
				}
			}
		}
		badPacket := filepath.Join(dir, "tampered-packet.json")
		writeP84JSONMap(t, badPacket, packet)
		badPacketAuditPath := filepath.Join(dir, "bad-packet-audit.json")
		stdout, stderr, code = runP80Evidence(t, work, nil,
			"audit", "--report", reportPath, "--packet", badPacket,
			"--json", badPacketAuditPath)
		if code != 1 {
			t.Fatalf("tampered packet audit exit=%d want 1 (stdout=%q stderr=%q)", code, stdout, stderr)
		}
		for _, want := range []string{
			"packet.applied must be false",
			"packet.review_status must be READY_FOR_REVIEW",
			"packet.evidence_status[A9] does not match report",
			"packet.source_report.file_sha256 does not match",
			"bundles do not match the supplied report",
		} {
			if !strings.Contains(stderr, want) {
				t.Errorf("tampered packet audit stderr missing %q: %q", want, stderr)
			}
		}
		badPacketAudit := readP84Audit(t, badPacketAuditPath)
		if badPacketAudit.AuditStatus != "FAIL" {
			t.Errorf("tampered packet audit status = %q, want FAIL", badPacketAudit.AuditStatus)
		}
		assertP82Baseline(t, badPacketAudit.PlatformStatus, "platform_status")
		if badPacketAudit.UpgradesStatus || badPacketAudit.Applied || !badPacketAudit.ReviewRequired {
			t.Errorf("tampered packet audit output flags wrong: %+v", badPacketAudit)
		}

		badSchemaPath := filepath.Join(dir, "bad-schema.json")
		if err := os.WriteFile(badSchemaPath, []byte(`{"schema":"wrong"}`), 0o644); err != nil {
			t.Fatal(err)
		}
		out := filepath.Join(dir, "should-not-exist.json")
		_, stderr, code = runP80Evidence(t, work, nil,
			"audit", "--report", badSchemaPath, "--json", out)
		if code != 2 {
			t.Fatalf("wrong-schema audit exit=%d want 2 (stderr=%q)", code, stderr)
		}
		if !strings.Contains(stderr, "report schema must be") {
			t.Errorf("wrong-schema audit stderr missing schema error: %q", stderr)
		}
		if _, err := os.Stat(out); !os.IsNotExist(err) {
			t.Errorf("wrong-schema audit should not write output (stat err=%v)", err)
		}
	})

	t.Run("appended docs and version invariants", func(t *testing.T) {
		schema := readContractText(t, filepath.Join("docs", "acceptance", "v05-platform-evidence-schema.md"))
		for _, want := range []string{
			"P84", "tun-cake.v05-platform-evidence-audit/v1",
			"audit --report REPORT.json", "--packet BACKFILL.json",
			"audit_status", "bundles_checked", "hash drift",
			"applied=false", "review_required=true", "upgrades_status=false",
			"p84-v05-08-evidence-audit.md",
			"tun-cake.v05-platform-evidence-backfill/v1",
		} {
			if !strings.Contains(schema, want) {
				t.Errorf("v05-platform-evidence-schema.md missing %q", want)
			}
		}
		closure := readContractText(t, "docs/platform-closure.md")
		for _, want := range []string{
			"P84", "audit --report REPORT.json", "--packet BACKFILL.json",
			"tun-cake.v05-platform-evidence-audit/v1", "hash drift",
			"applied=false", "upgrades_status=false",
			"platform-coverage-ledger.md", "platform-smoke-matrix.md",
		} {
			if !strings.Contains(closure, want) {
				t.Errorf("platform-closure.md missing %q", want)
			}
		}
		design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
		for _, want := range []string{
			"P84 证据报告审计注记", "audit",
			"tun-cake.v05-platform-evidence-audit/v1",
			"p84-v05-08-evidence-audit.md", "upgrades_status=false",
		} {
			if !strings.Contains(design, want) {
				t.Errorf("docs/design/v05-m0.md missing %q", want)
			}
		}
		changelog := readContractText(t, "CHANGELOG.md")
		for _, want := range []string{
			"P84 V05-08 evidence report audit",
			"tun-cake.v05-platform-evidence-audit/v1",
			"TestP84V0508EvidenceAuditContract",
			"4190752", "0.5.0", "versionCode=8",
			"P83 V05-08 evidence backfill review packet",
		} {
			if !strings.Contains(changelog, want) {
				t.Errorf("CHANGELOG.md missing %q", want)
			}
		}
		release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
		for _, want := range []string{
			"### 3.50 P84 V05-08 evidence report audit (2026-12-20)",
			"### 3.49 P83 V05-08 evidence backfill review packet (2026-12-19)",
			"tun-cake.v05-platform-evidence-audit/v1",
			"TestP84V0508EvidenceAuditContract",
		} {
			if !strings.Contains(release, want) {
				t.Errorf("docs/RELEASE.md missing %q", want)
			}
		}
		roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
		for _, want := range []string{
			"## 1.60 当前迭代：P84 V05-08 证据报告审计",
			"## 1.59 当前迭代：P83 V05-08 证据回填复核单",
			"tun-cake.v05-platform-evidence-audit/v1",
			"TestP84V0508EvidenceAuditContract",
		} {
			if !strings.Contains(roadmap, want) {
				t.Errorf("docs/ROADMAP.md missing %q", want)
			}
		}
		issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
		for _, want := range []string{
			"P84", "p84-v05-08-evidence-audit.md", "4190752",
			"audit", "tun-cake.v05-platform-evidence-audit/v1",
			"upgrades_status=false", "BLOCKED", "NOT RUN",
		} {
			if !strings.Contains(issues, want) {
				t.Errorf("docs/known-issues.md missing %q", want)
			}
		}
		index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
		for _, want := range []string{
			"P84 / `p84-next`", "p84-v05-08-evidence-audit.md",
			"P83 / `p83-next`", "p83-v05-08-evidence-backfill.md",
		} {
			if !strings.Contains(index, want) {
				t.Errorf("docs/acceptance/README.md missing %q", want)
			}
		}
		testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
		for _, want := range []string{
			"p84_v05_08_evidence_audit_contract_test.go",
			"P84 V05-08 证据报告审计",
			"p83_v05_08_evidence_backfill_contract_test.go",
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
