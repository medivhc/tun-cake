package contract_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestAndroidE2EStatusLedgerContract keeps docs/android-e2e.md usable as the
// issue #11 coverage ledger: the high-level status, the covered/uncovered
// split and the next-step priorities must stay present, and the detailed
// acceptance runbook must keep linking back to it. The ledger is what release
// reviewers read before deciding whether Android can move past emulator PASS.
func TestAndroidE2EStatusLedgerContract(t *testing.T) {
	const rel = "docs/android-e2e.md"
	ledger := readContractText(t, rel)

	for _, want := range []string{
		"https://github.com/medivhc/tun-cake/issues/11",
		"acceptance/android-e2e.md",
		"## 1. 结论速览",
		"## 2. 已覆盖",
		"## 3. 未覆盖",
		"## 4. 下一步",
		"## 5. 复现入口",
		"PASS（模拟器）",
		"BLOCKED",
		"NOT RUN",
		"scripts/e2e-android-emulator.sh",
		"scripts/e2e-android.sh",
		"traffic_packets=3980",
		"traffic_packets=3753",
		"reconnect_traffic_packets=1998",
		"arm64 真机",
		"Doze",
		"fwdstack",
		"wait-for-device",
	} {
		if !strings.Contains(ledger, want) {
			t.Errorf("%s is missing %q", rel, want)
		}
	}

	// The emulator PASS must stay explicitly separated from the real-device
	// blocker; a future edit cannot turn the ledger into an arm64 PASS.
	if strings.Contains(ledger, "PASS（真机）") {
		t.Errorf("%s claims a real-device PASS without evidence", rel)
	}

	runbook := readContractText(t, filepath.Join("docs", "acceptance", "android-e2e.md"))
	if !strings.Contains(runbook, "../android-e2e.md") {
		t.Errorf("docs/acceptance/android-e2e.md must link back to the issue #11 ledger")
	}

	smoke := readContractText(t, filepath.Join("docs", "platform-smoke.md"))
	if !strings.Contains(smoke, "android-e2e.md") {
		t.Errorf("docs/platform-smoke.md must reference the Android issue #11 ledger")
	}

	platforms := readContractText(t, filepath.Join("docs", "PLATFORMS.md"))
	if !strings.Contains(platforms, "android-e2e.md") {
		t.Errorf("docs/PLATFORMS.md must reference the Android issue #11 ledger")
	}
}
