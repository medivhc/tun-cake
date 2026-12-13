package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// androidContractStage describes one row of docs/android-contract.md. The
// contract is intentionally data-driven so adding a stage to the doc without
// wiring the demo action, the device script or a host test fails loudly.
type androidContractStage struct {
	id     string
	action string
	token  string
	test   string
}

var androidContractStages = []androidContractStage{
	{"S1", "SMOKE_START", "started engine around fd=", "TestServiceCriticalPath"},
	{"S2", "SMOKE_START", "tunnel ready", "TestServiceCriticalPath"},
	{"S3", "SMOKE_TRAFFIC", "traffic probe complete", "TestServiceCriticalPath"},
	{"S4", "SMOKE_STATUS", "smoke status", "TestServiceCriticalPath"},
	{"S5", "SMOKE_DISCONNECT", "disconnected engine running=true", "TestReconnectAfterStreamLoss"},
	{"S6", "SMOKE_RECONNECT", "reconnected engine around fd=", "TestReconnectAfterStreamLoss"},
	{"S7", "SMOKE_REBUILD", "rebuilt engine around fd=", "TestEngineForwardsAcrossRebuild"},
	{"S8", "SMOKE_STOP", "stopped engine running=false", "TestServiceCriticalPath"},
}

// TestAndroidContractMatrix pins the P45 contract matrix to the assets it
// describes: the eight critical-path stages, their smoke actions, logcat
// tokens and host-side tests must all agree with scripts/e2e-android.sh.
func TestAndroidContractMatrix(t *testing.T) {
	doc := readContractText(t, filepath.Join("docs", "android-contract.md"))

	for _, want := range []string{
		"## 1. 契约范围与状态口径",
		"## 2. 关键路径阶段矩阵",
		"## 3. 主机侧契约/冒烟测试清单",
		"## 4. 执行入口",
		"## 5. 当前状态与缺口",
		"## 6. 维护规则",
		"PASS（主机/CI）",
		"PASS（模拟器）",
		"NOT RUN（arm64 真机）",
		"BLOCKED",
		"Google ATD",
		"Android 15",
		"sdk=35",
		"dist/android-emulator-report.md",
		"make android-contract",
		"make android-emulator-e2e",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("docs/android-contract.md is missing %q", want)
		}
	}

	script := readContractText(t, filepath.Join("scripts", "e2e-android.sh"))
	emulator := readContractText(t, filepath.Join("scripts", "e2e-android-emulator.sh"))
	for _, want := range []string{
		"$ANDROID_HOME",
		"e2e-android.sh",
		"dist/android-emulator-report.md",
	} {
		if !strings.Contains(emulator, want) {
			t.Errorf("scripts/e2e-android-emulator.sh is missing %q", want)
		}
	}

	if got := strings.Count(doc, "NOT RUN（arm64 真机）"); got < len(androidContractStages) {
		t.Fatalf("android contract marks only %d stages as arm64 NOT RUN, want at least %d", got, len(androidContractStages))
	}

	for _, stage := range androidContractStages {
		row := stage.id + " |"
		if !strings.Contains(doc, row) {
			t.Errorf("docs/android-contract.md is missing stage %s", stage.id)
			continue
		}
		for _, want := range []string{stage.action, stage.token, stage.test} {
			if !strings.Contains(doc, want) {
				t.Errorf("stage %s does not mention %q", stage.id, want)
			}
		}
		if !strings.Contains(script, stage.action) {
			t.Errorf("scripts/e2e-android.sh does not drive %s for stage %s", stage.action, stage.id)
		}
		if !strings.Contains(script, stage.token) {
			t.Errorf("scripts/e2e-android.sh does not assert %q for stage %s", stage.token, stage.id)
		}
	}

	// The negative traffic assertion is what distinguishes "supervisor alive"
	// from "data path usable"; keep it in the stream-loss stage.
	if !strings.Contains(doc, "forwarded=false") || !strings.Contains(script, "forwarded=false") {
		t.Error("stream-loss stage no longer pins the forwarded=false assertion")
	}
}

// TestAndroidContractReferencedAssets keeps the document's copy-paste entry
// points honest: every referenced Go test must still be defined in the named
// file, the scripts must exist, and the doc must be discoverable from the
// Android README and the P27/P42 acceptance page.
func TestAndroidContractReferencedAssets(t *testing.T) {
	const docPath = "docs/android-contract.md"
	doc := readContractText(t, docPath)
	root := filepath.Join("..", "..")

	tests := map[string]string{
		"TestServiceCriticalPath":                  "mobile/tuncake/critical_path_test.go",
		"TestReconnectAfterStreamLoss":             "mobile/tuncake/reconnect_test.go",
		"TestDisconnectReconnectLifecycle":         "mobile/tuncake/reconnect_test.go",
		"TestEngineForwardsAcrossRebuild":          "mobile/tuncake/tuncake_test.go",
		"TestAndroidFDEngineSmoke":                 "tests/integration/android_fd_smoke_test.go",
		"TestAndroidOpenContract":                  "tests/contract/tun_android_contract_test.go",
		"TestAndroidCriticalPathE2EAssetsContract": "tests/contract/platform_contract_test.go",
		"TestAndroidEmulatorE2EContract":           "tests/contract/android_emulator_contract_test.go",
		"TestAndroidContractMatrix":                "tests/contract/android_contract_matrix_test.go",
		"TestAndroidContractReferencedAssets":      "tests/contract/android_contract_matrix_test.go",
	}
	for name, rel := range tests {
		if !strings.Contains(doc, name) {
			t.Errorf("%s no longer references %s", docPath, name)
			continue
		}
		source := readContractText(t, rel)
		if !strings.Contains(source, "func "+name+"(") {
			t.Errorf("%s no longer defines %s referenced by %s", rel, name, docPath)
		}
	}

	for _, rel := range []string{
		"scripts/e2e-android.sh",
		"scripts/e2e-android-emulator.sh",
		"Makefile",
		"android/README.md",
		"docs/acceptance/android-e2e.md",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Errorf("android contract references missing asset %s: %v", rel, err)
		}
	}

	// A contract page nobody links to is easy to leave stale. Keep it reachable
	// from both the app README and the acceptance page.
	for _, rel := range []string{
		filepath.Join("android", "README.md"),
		filepath.Join("docs", "acceptance", "android-e2e.md"),
	} {
		if !strings.Contains(readContractText(t, rel), "android-contract.md") {
			t.Errorf("%s does not link to docs/android-contract.md", rel)
		}
	}

	makefile := readContractText(t, "Makefile")
	for _, want := range []string{
		"android-contract:",
		"./mobile/tuncake ./tests/integration ./tests/contract",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile is missing %q", want)
		}
	}
}
