package contract_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestTCNextPlatformCoverageContract pins the issue #10/#11 coverage ledger
// added on tc-next-platform:
//
//   - the 19 canonical rows, 23 scenario rows and 17 install rows are all
//     present exactly once, with a 7-cell row (command, assertion, evidence,
//     status, unblock condition);
//   - canonical/scenario statuses match the checked-in P62 snapshot and every
//     scenario keeps its evidence token;
//   - target-device rows stay BLOCKED/NOT RUN and keep a real unblock
//     condition;
//   - the matrix, install checklist, closure D5 and acceptance index link to
//     the ledger and the tc-next-platform record.
func TestTCNextPlatformCoverageContract(t *testing.T) {
	ledgerRel := filepath.Join("docs", "acceptance", "platform-coverage-ledger.md")
	ledger := readContractText(t, ledgerRel)

	for _, want := range []string{
		"https://github.com/medivhc/tun-cake/issues/10",
		"https://github.com/medivhc/tun-cake/issues/11",
		"## 2. Canonical 接入冒烟（19 行）",
		"## 3. issue #10/#11 场景行（23 行）",
		"## 4. 安装/升级/回滚（17 行）",
		"## 5. 目标机缺口与解除条件",
		"## 6. 与本轮基线绑定的产物快照",
		"d3abb86",
		"0.4.0",
		"versionCode=7",
	} {
		if !strings.Contains(ledger, want) {
			t.Errorf("%s is missing %q", ledgerRel, want)
		}
	}

	rows := coverageLedgerRows(t, ledger)
	byID := make(map[string][]string, len(rows))
	for _, row := range rows {
		if _, dup := byID[row[0]]; dup {
			t.Errorf("coverage ledger lists %s twice", row[0])
		}
		byID[row[0]] = row
	}

	snapshotRel := filepath.Join("tests", "contract", "testdata", "p62_platform_compat_snapshot.json")
	raw, err := os.ReadFile(filepath.Join("..", "..", snapshotRel))
	if err != nil {
		t.Fatalf("read %s: %v", snapshotRel, err)
	}
	var snap p62CompatSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatalf("parse %s: %v", snapshotRel, err)
	}

	canonical, scenarios, installs := 0, 0, 0
	for id, row := range byID {
		switch {
		case strings.HasPrefix(id, "W-I") || strings.HasPrefix(id, "A-I"):
			installs++
		case strings.Contains(id, "-S"):
			scenarios++
		default:
			canonical++
		}
		if len(row) != 7 {
			t.Errorf("ledger row %s has %d cells, want 7", id, len(row))
			continue
		}
		for i, cell := range row {
			if strings.TrimSpace(cell) == "" {
				t.Errorf("ledger row %s cell %d is empty", id, i)
			}
		}
	}
	if canonical != 19 {
		t.Errorf("ledger has %d canonical rows, want 19", canonical)
	}
	if scenarios != 23 || len(snap.Scenarios) != 23 {
		t.Errorf("ledger has %d scenario rows and snapshot has %d, want 23/23", scenarios, len(snap.Scenarios))
	}
	if installs != 17 {
		t.Errorf("ledger has %d install rows, want 17", installs)
	}

	for id, want := range snap.Canonical.Statuses {
		row := byID[id]
		if row == nil {
			t.Errorf("ledger is missing canonical row %s", id)
			continue
		}
		if got := strings.TrimSpace(strings.Trim(row[5], "*")); !strings.HasPrefix(got, want) {
			t.Errorf("ledger canonical %s status = %q, want prefix %s", id, got, want)
		}
	}
	for _, want := range snap.Scenarios {
		row := byID[want.ID]
		if row == nil {
			t.Errorf("ledger is missing scenario row %s", want.ID)
			continue
		}
		if got := strings.TrimSpace(strings.Trim(row[5], "*")); !strings.HasPrefix(got, want.Status) {
			t.Errorf("ledger scenario %s status = %q, want prefix %s", want.ID, got, want.Status)
		}
		if !strings.Contains(strings.Join(row, " "), want.Evidence) {
			t.Errorf("ledger scenario %s does not keep evidence token %q", want.ID, want.Evidence)
		}
	}

	for _, id := range []string{
		"W7", "W-S1", "W-S2", "W-S3", "W-S8", "W-S9",
		"W-I5", "W-I6", "W-I7", "W-I8",
		"A-S11", "A-S12", "A-I4", "A-I6", "A-I7", "A-I8",
	} {
		row := byID[id]
		if row == nil {
			t.Errorf("ledger is missing blocked row %s", id)
			continue
		}
		if got := strings.TrimSpace(strings.Trim(row[5], "*")); !strings.HasPrefix(got, "BLOCKED") {
			t.Errorf("ledger %s status = %q, want BLOCKED", id, got)
		}
		if !coverageHasUnblock(row[6]) {
			t.Errorf("ledger %s must keep a concrete unblock condition", id)
		}
	}
	for _, id := range []string{"A9", "A-S9", "A-S10"} {
		row := byID[id]
		if row == nil {
			t.Errorf("ledger is missing not-run row %s", id)
			continue
		}
		if got := strings.TrimSpace(strings.Trim(row[5], "*")); !strings.HasPrefix(got, "NOT RUN") {
			t.Errorf("ledger %s status = %q, want NOT RUN", id, got)
		}
		if !coverageHasUnblock(row[6]) {
			t.Errorf("ledger %s must keep a concrete unblock condition", id)
		}
	}
	for _, id := range []string{"A10", "A-I3", "A-I5", "A-I9"} {
		if byID[id] == nil {
			t.Errorf("ledger is missing install/scenario row %s", id)
		}
	}

	matrix := readContractText(t, filepath.Join("docs", "platform-smoke-matrix.md"))
	for _, want := range []string{
		"acceptance/platform-coverage-ledger.md",
		"d3abb86",
		"63b42be",
		"4,393,777",
		"12,576,385",
	} {
		if !strings.Contains(matrix, want) {
			t.Errorf("docs/platform-smoke-matrix.md is missing %q", want)
		}
	}

	install := readContractText(t, filepath.Join("docs", "platform-install-smoke.md"))
	for _, want := range []string{
		"acceptance/platform-coverage-ledger.md",
		"### 3.5 0.4.0 本轮证据",
		"### 4.5 0.4.0 本轮证据",
		"### 3.2 0.3.0 本轮证据",
		"### 4.2 0.3.0 本轮证据",
		"4,393,777",
		"12,576,385",
		"versionCode=7",
	} {
		if !strings.Contains(install, want) {
			t.Errorf("docs/platform-install-smoke.md is missing %q", want)
		}
	}

	closure := readContractText(t, filepath.Join("docs", "platform-closure.md"))
	for _, want := range []string{
		"acceptance/platform-coverage-ledger.md",
		"W-I1",
		"A-I1",
		"W-I5–W-I8",
		"A-I4/A-I6–A-I8",
	} {
		if !strings.Contains(closure, want) {
			t.Errorf("docs/platform-closure.md is missing %q", want)
		}
	}

	record := readContractText(t, filepath.Join("docs", "acceptance", "tc-next-platform.md"))
	for _, want := range []string{
		"tc-next-platform",
		"d3abb86",
		"PASS_WITH_BLOCKED",
		"traffic_packets=1998",
		"reconnect_traffic_packets=3992",
		"W7",
		"A9",
		"A10",
		"BLOCKED",
		"NOT RUN",
		"platform-coverage-ledger.md",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("docs/acceptance/tc-next-platform.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"platform-coverage-ledger.md",
		"tc-next-platform.md",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	// acceptance-windows.md / acceptance-android.md are regenerated by every
	// platform iteration, so this contract pins only the stable vocabulary.
	// The tc-next baseline and artifact sizes stay in the historical
	// docs/acceptance/tc-next-platform.md record and the coverage ledger.
	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{"0.5.0", "PASS_WITH_BLOCKED", "| BLOCKED | W7 | real-wintun |"} {
		if !strings.Contains(windows, want) {
			t.Errorf("docs/acceptance-windows.md is missing %q", want)
		}
	}
	android := readContractText(t, filepath.Join("docs", "acceptance-android.md"))
	for _, want := range []string{"0.5.0", "PASS_WITH_BLOCKED", "| PASS | A8 | android-emulator |", "| BLOCKED | A10 | android-real-device |"} {
		if !strings.Contains(android, want) {
			t.Errorf("docs/acceptance-android.md is missing %q", want)
		}
	}
}

var coverageLedgerRowRE = regexp.MustCompile(`^\|\s*(W-S\d+|A-S\d+|W-I\d+|A-I\d+|W\d+|A\d+)\s*\|`)

// coverageLedgerRows extracts the 7-cell rows of the coverage ledger. It
// ignores prose, headers and separator rows.
func coverageLedgerRows(t *testing.T, doc string) [][]string {
	t.Helper()
	var rows [][]string
	for _, line := range strings.Split(doc, "\n") {
		if !coverageLedgerRowRE.MatchString(line) {
			continue
		}
		cells := splitPlatformSmokeRow(line)
		if len(cells) != 7 {
			t.Errorf("unexpected coverage ledger row shape (%d cells): %s", len(cells), line)
			continue
		}
		rows = append(rows, cells)
	}
	if len(rows) < 59 {
		t.Fatalf("coverage ledger has %d rows, want at least 59", len(rows))
	}
	return rows
}

func coverageHasUnblock(cell string) bool {
	cell = strings.TrimSpace(cell)
	return cell != "" && cell != "—" && cell != "已满足"
}
