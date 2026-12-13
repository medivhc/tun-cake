package contract_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestPlatformAcceptanceReportContract pins the P45 single-page platform
// acceptance report. It must keep both platform checklists, their real-device
// blockers and the links to the detailed evidence in sync, so the summary
// cannot silently turn a cross-build into a platform PASS.
func TestPlatformAcceptanceReportContract(t *testing.T) {
	report := readContractText(t, filepath.Join("docs", "platform-acceptance.md"))

	for _, want := range []string{
		"P45",
		"Windows / wintun",
		"Android / VpnService",
		"acceptance/README.md",
		"acceptance/platform-acceptance.md",
		"platform-smoke.md",
		"platform-install-smoke.md",
		"W1", "W2", "W3", "W4", "W5", "W6", "W7", "W8",
		"A1", "A2", "A3", "A4", "A5", "A6", "A7", "A8", "A9", "A10", "A11",
		"BLOCKED",
		"wintun.dll",
		"adb devices",
		"Doze",
		"SOURCE_DATE_EPOCH",
		"e2e-android-emulator.sh",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("docs/platform-acceptance.md is missing %q", want)
		}
	}

	// The roll-up must not claim a target-platform PASS for the two items that
	// this environment cannot execute: real Wintun traffic and arm64 devices.
	blocked := map[string]string{
		"W7":  "BLOCKED",
		"A9":  "NOT RUN",
		"A10": "BLOCKED",
	}
	for id, status := range blocked {
		row := platformSmokeRowByID(platformSmokeRows(t, report, "验收总表", "## 2.", "## 3."), id)
		if row == nil {
			t.Errorf("platform acceptance report has no %s row", id)
			continue
		}
		if !strings.Contains(strings.Join(row, " "), status) {
			t.Errorf("%s row = %q, want %s", id, strings.Join(row, " | "), status)
		}
	}

	// P47 actually ran the x86_64 emulator with an explicit data image, so A8
	// must stay PASS instead of drifting back to the earlier disk BLOCKED.
	a8 := platformSmokeRowByID(platformSmokeRows(t, report, "验收总表", "## 2.", "## 3."), "A8")
	if a8 == nil {
		t.Fatalf("platform acceptance report has no A8 row")
	}
	if !strings.Contains(strings.Join(a8, " "), "PASS") {
		t.Errorf("A8 row = %q, want PASS from the P47 emulator run", strings.Join(a8, " | "))
	}
	if !strings.Contains(report, "--data-image") {
		t.Errorf("docs/platform-acceptance.md does not document the P47 --data-image bypass")
	}
}

// TestReleaseArtifactsAreReproducible pins the P45 release fix: two packaging
// runs over the same tree must produce identical archives, so release.sh has
// to stamp mtimes and keep archive metadata stable.
func TestReleaseArtifactsAreReproducible(t *testing.T) {
	source := readContractText(t, filepath.Join("scripts", "release.sh"))
	for _, want := range []string{
		"export TZ=UTC",
		"SOURCE_DATE_EPOCH",
		"STAMP_UTC",
		`touch -t "$STAMP_UTC"`,
		"zip -qrX",
		"--sort=name",
		`--mtime="@$STAMP_EPOCH"`,
	} {
		if !strings.Contains(source, want) {
			t.Errorf("scripts/release.sh does not keep artifacts reproducible: missing %q", want)
		}
	}
}

// TestAndroidEmulatorBootIsBounded pins the P45 emulator fix: when the AVD
// cannot start (for example, not enough disk for the user-data partition),
// `adb wait-for-device` would block forever and ignore --boot-timeout.
func TestAndroidEmulatorBootIsBounded(t *testing.T) {
	source := readContractText(t, filepath.Join("scripts", "e2e-android-emulator.sh"))
	for _, want := range []string{
		`get-state`,
		"did not attach within",
		"exited before attaching",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("scripts/e2e-android-emulator.sh is missing %q", want)
		}
	}
	if strings.Contains(source, "wait-for-device") {
		t.Errorf("scripts/e2e-android-emulator.sh still uses adb wait-for-device, which ignores --boot-timeout")
	}
}
