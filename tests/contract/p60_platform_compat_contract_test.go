package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP60PlatformCompatContract pins the P60 Windows/Android compatibility
// close-out: the Wintun corrupt-ring guards, the Android fd CLOEXEC/empty-write
// guards, their host tests, and the build-host evidence. Target-device items
// must stay BLOCKED / NOT RUN; build-host PASS is not a target PASS.
func TestP60PlatformCompatContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p60-win-android-compat.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}

	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P60",
		"p60-win-android-compat",
		"8c3e1c1",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"W7",
		"BLOCKED",
		"A9",
		"NOT RUN",
		"A10",
		"TestWintunReadRejectsEmptyRingPacket",
		"TestWintunWriteRejectsShortSendRing",
		"TestDupCloseOnExecSetsCloseOnExec",
		"TestOpenFDDuplicateIsCloseOnExec",
		"TestOpenFDRejectsEmptyWrite",
		"scripts/acceptance-windows.sh",
		"scripts/smoke-platforms.sh",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	sources := map[string][]string{
		filepath.Join("internal", "tunio", "fd.go"): {
			"F_DUPFD_CLOEXEC",
			"dupCloseOnExec",
			"io.ErrShortBuffer",
		},
		filepath.Join("internal", "tunio", "wintun.go"): {
			"errWintunShortRing",
			"io.ErrNoProgress",
			"len(packet) != len(p)",
		},
		filepath.Join("internal", "tunio", "fd_test.go"): {
			"TestDupCloseOnExecSetsCloseOnExec",
			"TestOpenFDDuplicateIsCloseOnExec",
			"TestOpenFDRejectsEmptyWrite",
		},
		filepath.Join("internal", "tunio", "wintun_test.go"): {
			"TestWintunReadRejectsEmptyRingPacket",
			"TestWintunWriteRejectsShortSendRing",
		},
		filepath.Join("tests", "contract", "tun_fd_contract_test.go"): {
			"TestOpenFDDuplicateIsCloseOnExecContract",
			"FD_CLOEXEC",
		},
	}
	for file, wants := range sources {
		text := readContractText(t, file)
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s is missing %q", file, want)
			}
		}
	}

	windows := readContractText(t, filepath.Join("docs", "acceptance-windows.md"))
	for _, want := range []string{
		"p60-win-android-compat",
		"8c3e1c1",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"| BLOCKED | W7 | real-wintun |",
	} {
		if !strings.Contains(windows, want) {
			t.Errorf("docs/acceptance-windows.md is missing %q", want)
		}
	}

	android := readContractText(t, filepath.Join("docs", "acceptance-android.md"))
	for _, want := range []string{
		"p60-win-android-compat",
		"8c3e1c1",
		"0.4.0",
		"PASS_WITH_BLOCKED",
		"A1",
		"A5",
		"A8",
		"SKIP",
		"A9",
		"NOT RUN",
		"A10",
		"BLOCKED",
	} {
		if !strings.Contains(android, want) {
			t.Errorf("docs/acceptance-android.md is missing %q", want)
		}
	}

	for _, file := range []string{
		filepath.Join("docs", "platform-smoke.md"),
		filepath.Join("docs", "platform-smoke-matrix.md"),
		filepath.Join("docs", "platform-closure.md"),
	} {
		text := readContractText(t, file)
		for _, want := range []string{"P60", "W7", "BLOCKED", "A9", "NOT RUN", "A10"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s is missing %q", file, want)
			}
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P60 Windows/Android compatibility hardening",
		"F_DUPFD_CLOEXEC",
		"errWintunShortRing",
		"TestP60PlatformCompatContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{"P60", "1.25", "p60-win-android-compat"} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{"P60", "p60-win-android-compat.md"} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	readme := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{"p60_platform_compat_contract_test.go", "CLOEXEC"} {
		if !strings.Contains(readme, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}
}
