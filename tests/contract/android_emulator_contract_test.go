package contract_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestAndroidEmulatorE2EContract keeps the P42 x86_64 emulator path runnable:
// the wrapper must build both ABIs, boot/wait for an AVD, delegate to the same
// critical-path script as the physical-device run, and publish a report. The
// docs must point at that entry point and preserve the emulator PASS evidence.
func TestAndroidEmulatorE2EContract(t *testing.T) {
	const rel = "scripts/e2e-android-emulator.sh"
	source := readContractText(t, rel)
	for _, want := range []string{
		"android/arm64,android/amd64",
		"sys.boot_completed",
		"-no-window",
		"--auto-grant",
		"lib/x86_64/libgojni.so",
		"dist/android-emulator-report.md",
		"scripts/e2e-android.sh",
		"Critical path",
	} {
		if !strings.Contains(source, want) {
			t.Errorf("%s is missing %q", rel, want)
		}
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join("..", "..", rel))
		if err != nil {
			t.Fatalf("stat %s: %v", rel, err)
		}
		if info.Mode()&0o111 == 0 {
			t.Errorf("%s is not executable", rel)
		}
	}

	makefile := readContractText(t, "Makefile")
	for _, want := range []string{
		"android-emulator-e2e:",
		"./scripts/e2e-android-emulator.sh",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile is missing %q", want)
		}
	}

	// The wrapper is only a launcher: the critical-path assertions must stay in
	// the existing device script so both targets exercise the same path.
	device := readContractText(t, filepath.Join("scripts", "e2e-android.sh"))
	for _, want := range []string{
		"traffic probe complete",
		"forwarded=false",
		"forwarded=true",
		"SMOKE_DISCONNECT",
		"SMOKE_RECONNECT",
		"SMOKE_REBUILD",
		"post-reconnect traffic attempt",
		"for attempt in 1 2 3",
	} {
		if !strings.Contains(device, want) {
			t.Errorf("scripts/e2e-android.sh is missing critical-path token %q", want)
		}
	}

	docs := map[string][]string{
		filepath.Join("docs", "acceptance", "android-e2e.md"): {
			"e2e-android-emulator.sh",
			"Google ATD built for x86_64",
			"Android 15",
			"sdk=35",
			"PASS",
		},
		filepath.Join("android", "README.md"): {
			"e2e-android-emulator.sh",
			"android/arm64,android/amd64",
			"x86_64",
		},
		filepath.Join("docs", "platform-smoke.md"): {
			"PASS（模拟器）",
			"scripts/e2e-android-emulator.sh",
			"Google ATD",
		},
		filepath.Join("docs", "platform-install-smoke.md"): {
			"PASS（模拟器）",
			"e2e-android-emulator.sh",
			"x86_64",
		},
	}
	for file, wants := range docs {
		source := readContractText(t, file)
		for _, want := range wants {
			if !strings.Contains(source, want) {
				t.Errorf("%s is missing %q", file, want)
			}
		}
	}
}
