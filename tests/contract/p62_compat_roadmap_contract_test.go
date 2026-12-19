package contract_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type p62CompatSnapshot struct {
	Iteration string `json:"iteration"`
	Branch    string `json:"branch"`
	Baseline  string `json:"baseline"`
	Version   string `json:"version"`
	Canonical struct {
		Section  string            `json:"section"`
		Rows     int               `json:"rows"`
		Statuses map[string]string `json:"statuses"`
	} `json:"canonical"`
	Scenarios []struct {
		ID       string `json:"id"`
		Platform string `json:"platform"`
		Status   string `json:"status"`
		Evidence string `json:"evidence"`
	} `json:"scenarios"`
	V05 struct {
		WorkPackages []string `json:"work_packages"`
		Milestones   []string `json:"milestones"`
	} `json:"v05"`
}

// TestP62CompatRoadmapContract pins the P62 deliverables:
//
//   - the 19-item W/A smoke matrix stays intact and keeps W7/A9/A10 blocked,
//     not run, blocked;
//   - the 23 issue #10/#11 scenario rows in §2.1/§2.2 match the checked-in
//     snapshot, including status and evidence anchors;
//   - docs/ROADMAP.md carries the v0.5 work packages V05-01…V05-08 and the
//     M0–M3 milestones;
//   - the P62 record, CHANGELOG and acceptance index point at the same
//     evidence.
//
// A host or packaging PASS must never be rewritten as a target-device PASS;
// the snapshot deliberately encodes BLOCKED / NOT RUN for the target rows.
func TestP62CompatRoadmapContract(t *testing.T) {
	snapshotRel := filepath.Join("tests", "contract", "testdata", "p62_platform_compat_snapshot.json")
	raw, err := os.ReadFile(filepath.Join("..", "..", snapshotRel))
	if err != nil {
		t.Fatalf("read %s: %v", snapshotRel, err)
	}
	var snap p62CompatSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatalf("parse %s: %v", snapshotRel, err)
	}
	if snap.Iteration != "P62" || snap.Branch != "p62-compat-roadmap" {
		t.Fatalf("snapshot iteration/branch = %q/%q, want P62/p62-compat-roadmap", snap.Iteration, snap.Branch)
	}
	if snap.Canonical.Rows != 19 {
		t.Fatalf("snapshot canonical rows = %d, want 19", snap.Canonical.Rows)
	}

	daemon := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
	if snap.Version != "0.4.0" {
		t.Fatalf("P62 snapshot version = %q, want historical 0.4.0", snap.Version)
	}
	if !strings.Contains(daemon, `var version = "0.5.0"`) {
		t.Error(`cmd/tun-cake/main.go does not declare live version "0.5.0" (P62 snapshot stays 0.4.0)`)
	}

	matrix := readContractText(t, filepath.Join("docs", "platform-smoke-matrix.md"))
	if !strings.Contains(matrix, snap.Baseline) {
		t.Errorf("docs/platform-smoke-matrix.md is missing baseline %q", snap.Baseline)
	}

	canonical := platformSmokeRows(t, matrix, "platform smoke matrix",
		"## 2. 冒烟矩阵", "### 2.1")
	if len(canonical) != snap.Canonical.Rows {
		t.Fatalf("canonical matrix has %d rows, want %d", len(canonical), snap.Canonical.Rows)
	}
	for id, want := range snap.Canonical.Statuses {
		row := platformSmokeRowByID(canonical, id)
		if row == nil {
			t.Errorf("canonical matrix is missing %s", id)
			continue
		}
		if got := normalizeP62Status(row[3]); !strings.HasPrefix(got, want) {
			t.Errorf("canonical row %s status = %q, want prefix %s", id, got, want)
		}
	}

	windows := platformSmokeRows(t, matrix, "issue #10 scenarios",
		"### 2.1 issue #10 Windows/wintun 回归场景", "### 2.2")
	android := platformSmokeRows(t, matrix, "issue #11 scenarios",
		"### 2.2 issue #11 Android/VpnService 回归场景", "## 3.")
	scenarios := append(windows, android...)
	if len(scenarios) != len(snap.Scenarios) {
		t.Fatalf("scenario matrix has %d rows, want %d", len(scenarios), len(snap.Scenarios))
	}
	seen := make(map[string]bool, len(scenarios))
	for _, want := range snap.Scenarios {
		if seen[want.ID] {
			t.Fatalf("snapshot lists scenario %s twice", want.ID)
		}
		seen[want.ID] = true
		row := platformSmokeRowByID(scenarios, want.ID)
		if row == nil {
			t.Errorf("scenario matrix is missing %s", want.ID)
			continue
		}
		if !strings.Contains(row[1], want.Platform) {
			t.Errorf("scenario %s platform = %q, want %q", want.ID, row[1], want.Platform)
		}
		if got := normalizeP62Status(row[3]); !strings.HasPrefix(got, want.Status) {
			t.Errorf("scenario %s status = %q, want prefix %s", want.ID, got, want.Status)
		}
		if !strings.Contains(row[4], want.Evidence) {
			t.Errorf("scenario %s evidence = %q, want token %q", want.ID, row[4], want.Evidence)
		}
	}

	for _, blocked := range []string{"W-S1", "W-S2", "W-S3", "W-S8", "W-S9", "A-S11", "A-S12"} {
		row := platformSmokeRowByID(scenarios, blocked)
		if row == nil {
			t.Errorf("scenario matrix is missing blocked row %s", blocked)
			continue
		}
		if got := normalizeP62Status(row[3]); !strings.HasPrefix(got, "BLOCKED") {
			t.Errorf("scenario %s status = %q, want BLOCKED", blocked, got)
		}
	}
	for _, notRun := range []string{"A-S9", "A-S10"} {
		row := platformSmokeRowByID(scenarios, notRun)
		if row == nil {
			t.Errorf("scenario matrix is missing NOT RUN row %s", notRun)
			continue
		}
		if got := normalizeP62Status(row[3]); !strings.HasPrefix(got, "NOT RUN") {
			t.Errorf("scenario %s status = %q, want NOT RUN", notRun, got)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"1.27 当前迭代：P62 兼容回归矩阵与 v0.5 拆解",
		"3.1 v0.5 规划草案",
		"P62 拆解",
		"不纳入 v0.5",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}
	for _, id := range snap.V05.WorkPackages {
		if !strings.Contains(roadmap, id) {
			t.Errorf("docs/ROADMAP.md is missing work package %s", id)
		}
	}
	for _, milestone := range snap.V05.Milestones {
		if !strings.Contains(roadmap, milestone+" ") {
			t.Errorf("docs/ROADMAP.md is missing milestone %s", milestone)
		}
	}
	for _, want := range []string{"V05-01", "V05-08", "M0", "M1", "M2", "M3"} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	recordRel := filepath.Join("docs", "acceptance", "p62-compat-roadmap.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P62",
		"p62-compat-roadmap",
		snap.Baseline,
		"0.4.0",
		"19",
		"23",
		"W-S1",
		"A-S14",
		"V05-01",
		"V05-08",
		"TestP62CompatRoadmapContract",
		"p62_platform_compat_snapshot.json",
		"W7",
		"BLOCKED",
		"A9",
		"NOT RUN",
		"A10",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P62 compatibility regression matrix + v0.5 breakdown",
		"TestP62CompatRoadmapContract",
		"p62_platform_compat_snapshot.json",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{"P62", "p62-compat-roadmap.md"} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}
}

func normalizeP62Status(cell string) string {
	return strings.TrimSpace(strings.Trim(cell, "*"))
}
