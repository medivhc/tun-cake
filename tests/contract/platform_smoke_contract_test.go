package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestPlatformSmokeChecklistContract keeps docs/platform-smoke.md usable as a
// release checklist instead of a stale snapshot: the issue links, status
// legend and both platform tables must stay present, every checklist row must
// use a known status and keep an evidence/note cell, and the real-device
// blockers must remain explicit.
func TestPlatformSmokeChecklistContract(t *testing.T) {
	doc := readContractText(t, filepath.Join("docs", "platform-smoke.md"))

	for _, want := range []string{
		"https://github.com/medivhc/tun-cake/issues/10",
		"https://github.com/medivhc/tun-cake/issues/11",
		"## 1. 状态口径",
		"## 2. 总览",
		"## 3. Windows / wintun（对照 issue #10）",
		"## 4. Android / VpnService（对照 issue #11）",
		"## 5. 本轮执行环境",
		"## 6. 复现命令与全量结果",
		"## 7. 当前结论与解除条件",
		"## 8. 相关文档",
		"PASS（主机）",
		"PASS（交叉编译）",
		"PASS（打包）",
		"NOT RUN",
		"BLOCKED",
		"N/A",
		"scripts/smoke-windows-build.sh",
		"scripts/e2e-windows.ps1",
		"scripts/build-android-aar.sh",
		"scripts/e2e-android.sh",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("docs/platform-smoke.md is missing %q", want)
		}
	}

	overview := platformSmokeRows(t, doc, "总览", "## 2. 总览", "## 3. Windows")
	windows := platformSmokeRows(t, doc, "Windows 检查清单", "### 3.1 检查清单", "### 3.2")
	android := platformSmokeRows(t, doc, "Android 检查清单", "### 4.1 检查清单", "### 4.2")

	windowsIDs, androidIDs := 0, 0
	for _, row := range overview {
		switch {
		case strings.HasPrefix(row[0], "W"):
			windowsIDs++
		case strings.HasPrefix(row[0], "A"):
			androidIDs++
		}
	}
	if windowsIDs < 8 || androidIDs < 10 {
		t.Fatalf("overview table has %d Windows and %d Android rows, want >=8 and >=10",
			windowsIDs, androidIDs)
	}
	if len(windows) < 8 || len(android) < 9 {
		t.Fatalf("detailed tables have %d Windows and %d Android rows, want >=8 and >=9",
			len(windows), len(android))
	}

	// These rows document the parts that cannot be replaced by cross-compiling:
	// a real Wintun adapter, a real VpnService device and the performance
	// baseline. Keep their trigger/evidence terms in the overview so operators
	// can tell what is still missing.
	required := map[string]string{
		"W7": "wintun.dll",
		"A8": "adb devices",
		"A9": "Doze",
	}
	for id, want := range required {
		row := platformSmokeRowByID(overview, id)
		if row == nil {
			t.Errorf("overview table is missing %s", id)
			continue
		}
		if !strings.Contains(strings.Join(row, " "), want) {
			t.Errorf("overview row %s is missing %q", id, want)
		}
	}
}

// TestPlatformSmokeReferencedAssetsContract checks that the commands and test
// names the checklist tells operators to trust still exist in the tree. This
// catches a moved script or renamed Go test that would make the document
// misleading even though its prose still looks correct.
func TestPlatformSmokeReferencedAssetsContract(t *testing.T) {
	doc := readContractText(t, filepath.Join("docs", "platform-smoke.md"))
	root := filepath.Join("..", "..")

	// Every inline backticked scripts/... path must resolve. The checklist uses
	// these as copy-paste entry points, so a typo is a documentation bug.
	scriptRefRE := regexp.MustCompile("`(scripts/[^`\\s]+)`")
	seen := make(map[string]bool)
	for _, m := range scriptRefRE.FindAllStringSubmatch(doc, -1) {
		rel := m[1]
		if seen[rel] {
			continue
		}
		seen[rel] = true
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Errorf("docs/platform-smoke.md references missing script %s: %v", rel, err)
		}
	}
	if len(seen) < 3 {
		t.Fatalf("only %d scripts/... references found; checklist asset contract not exercised", len(seen))
	}

	tests := map[string]string{
		"TestServiceCriticalPath":                   "mobile/tuncake/critical_path_test.go",
		"TestReconnectAfterStreamLoss":              "mobile/tuncake/reconnect_test.go",
		"TestDisconnectReconnectLifecycle":          "mobile/tuncake/reconnect_test.go",
		"TestEngineForwardsAcrossRebuild":           "mobile/tuncake/tuncake_test.go",
		"TestAndroidFDEngineSmoke":                  "tests/integration/android_fd_smoke_test.go",
		"TestOpenFDReadsRawFrameWithoutPacketInfo":  "internal/tunio/fd_test.go",
		"TestOpenFDWritesRawFrame":                  "internal/tunio/fd_test.go",
		"TestOpenFDShortBufferDoesNotConsumePacket": "internal/tunio/fd_test.go",
		"TestOpenFDDuplicatesDescriptor":            "internal/tunio/fd_test.go",
		"TestOpenFDCloseUnblocksRead":               "internal/tunio/fd_test.go",
		"TestWintunBurstLoopPreservesPackets":       "internal/tunio/wintun_test.go",
	}
	for name, rel := range tests {
		if !strings.Contains(doc, name) {
			t.Errorf("docs/platform-smoke.md no longer references %s", name)
			continue
		}
		source := readContractText(t, rel)
		if !strings.Contains(source, "func "+name+"(") {
			t.Errorf("%s no longer defines %s referenced by docs/platform-smoke.md", rel, name)
		}
	}
}

// platformSmokeRows parses one Markdown section and validates every checklist
// row. A checklist row has five cells: id/item, platform, check, status,
// evidence/note. Header and separator rows are skipped.
func platformSmokeRows(t *testing.T, doc, section, start, end string) [][]string {
	t.Helper()
	startIdx := strings.Index(doc, start)
	if startIdx < 0 {
		t.Fatalf("docs/platform-smoke.md is missing section %q", start)
	}
	baseLine := strings.Count(doc[:startIdx], "\n") + 1
	rest := doc[startIdx+len(start):]
	if endIdx := strings.Index(rest, end); endIdx >= 0 {
		rest = rest[:endIdx]
	}

	var rows [][]string
	for i, line := range strings.Split(rest, "\n") {
		cells := splitPlatformSmokeRow(line)
		if len(cells) != 5 || platformSmokeSeparator(cells) {
			continue
		}
		if cells[3] == "状态" || cells[3] == "本轮状态" {
			continue
		}
		status := strings.TrimSpace(strings.Trim(cells[3], "*"))
		if !platformSmokeStatus(status) {
			t.Errorf("%s row %q (line %d) has unknown status %q",
				section, cells[0], baseLine+i, status)
			continue
		}
		if strings.TrimSpace(cells[4]) == "" {
			t.Errorf("%s row %q (line %d) has an empty evidence/note cell",
				section, cells[0], baseLine+i)
			continue
		}
		rows = append(rows, cells)
	}
	if len(rows) == 0 {
		t.Fatalf("section %q has no checklist rows", section)
	}
	return rows
}

func splitPlatformSmokeRow(line string) []string {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "|") {
		return nil
	}
	parts := strings.Split(strings.Trim(line, "|"), "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func platformSmokeSeparator(cells []string) bool {
	for _, cell := range cells {
		if strings.Trim(cell, "-: ") != "" {
			return false
		}
	}
	return true
}

func platformSmokeStatus(status string) bool {
	switch {
	case status == "PASS", strings.HasPrefix(status, "PASS（"), strings.HasPrefix(status, "PASS("):
		return true
	case strings.HasPrefix(status, "CI"):
		return true
	case status == "NOT RUN", strings.HasPrefix(status, "NOT RUN"):
		return true
	case strings.HasPrefix(status, "BLOCKED"):
		return true
	case strings.HasPrefix(status, "N/A"):
		return true
	}
	return false
}

func platformSmokeRowByID(rows [][]string, id string) []string {
	for _, row := range rows {
		if row[0] == id {
			return row
		}
	}
	return nil
}
