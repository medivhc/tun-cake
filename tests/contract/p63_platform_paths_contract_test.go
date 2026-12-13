package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP63PlatformPathsContract pins the P63 platform-path hardening:
//
//   - Windows W-S1/W-S2 load wintun.dll explicitly before the Wintun lazy
//     proc lookup can panic, and return an elevation hint on ACCESS_DENIED;
//   - Android fd writes treat a full kernel queue as a deliberate drop, like
//     a full Wintun send ring, and Stop clears the facade's fd;
//   - the issue #10/#11 scenario rows stay at their true target-device states
//     (BLOCKED / NOT RUN), because host fixes do not replace device evidence;
//   - the test inventory, acceptance record, CHANGELOG, ROADMAP and index all
//     point at the same entry points.
func TestP63PlatformPathsContract(t *testing.T) {
	matrix := readContractText(t, filepath.Join("docs", "platform-smoke-matrix.md"))
	if !strings.Contains(matrix, "P63") {
		t.Error("docs/platform-smoke-matrix.md is missing the P63 note")
	}

	canonical := platformSmokeRows(t, matrix, "canonical matrix",
		"## 2. 冒烟矩阵", "### 2.1")
	if len(canonical) != 19 {
		t.Fatalf("canonical matrix has %d rows, want 19", len(canonical))
	}
	for id, want := range map[string]string{
		"W7":  "BLOCKED",
		"A9":  "NOT RUN",
		"A10": "BLOCKED",
	} {
		row := platformSmokeRowByID(canonical, id)
		if row == nil {
			t.Errorf("canonical matrix is missing %s", id)
			continue
		}
		if got := normalizeP62Status(row[3]); !strings.HasPrefix(got, want) {
			t.Errorf("canonical %s status = %q, want prefix %s", id, got, want)
		}
	}

	scenarios := append(
		platformSmokeRows(t, matrix, "issue #10 scenarios",
			"### 2.1 issue #10 Windows/wintun 回归场景", "### 2.2"),
		platformSmokeRows(t, matrix, "issue #11 scenarios",
			"### 2.2 issue #11 Android/VpnService 回归场景", "## 3.")...,
	)
	if len(scenarios) != 23 {
		t.Fatalf("scenario matrix has %d rows, want 23", len(scenarios))
	}
	for id, want := range map[string]string{
		"W-S1":  "BLOCKED",
		"W-S2":  "BLOCKED",
		"W-S3":  "BLOCKED",
		"W-S8":  "BLOCKED",
		"W-S9":  "BLOCKED",
		"A-S9":  "NOT RUN",
		"A-S10": "NOT RUN",
		"A-S11": "BLOCKED",
		"A-S12": "BLOCKED",
	} {
		row := platformSmokeRowByID(scenarios, id)
		if row == nil {
			t.Errorf("scenario matrix is missing %s", id)
			continue
		}
		if got := normalizeP62Status(row[3]); !strings.HasPrefix(got, want) {
			t.Errorf("scenario %s status = %q, want prefix %s", id, got, want)
		}
	}

	windows := readContractText(t, filepath.Join("internal", "tunio", "open_windows.go"))
	for _, want := range []string{
		"wintunDLLName",
		"func loadWintunDLL",
		"LOAD_LIBRARY_SEARCH_APPLICATION_DIR",
		"LOAD_LIBRARY_SEARCH_SYSTEM32",
		"elevated (Administrator)",
		"adapter is already in use",
		"wintun.CreateAdapter",
	} {
		if !strings.Contains(windows, want) {
			t.Errorf("internal/tunio/open_windows.go is missing %q", want)
		}
	}
	preflight := strings.Index(windows, "loadWintunDLL(wintunDLLName)")
	create := strings.Index(windows, "wintun.CreateAdapter")
	if preflight < 0 || create < 0 || preflight > create {
		t.Errorf("open_windows.go must call loadWintunDLL before wintun.CreateAdapter (preflight=%d create=%d)", preflight, create)
	}
	if strings.Contains(windows, `return nil, fmt.Errorf("tunio: create wintun adapter %q (wintun.dll next to the executable, elevated process): %w", name, err)`) {
		t.Error("open_windows.go still formats the adapter error inline instead of wintunAdapterError")
	}

	fd := readContractText(t, filepath.Join("internal", "tunio", "fd.go"))
	for _, want := range []string{
		"type fdFile interface",
		"func newFDDevice",
		"unix.EAGAIN",
		"unix.EWOULDBLOCK",
		"unix.ENOBUFS",
		"return len(p), nil",
	} {
		if !strings.Contains(fd, want) {
			t.Errorf("internal/tunio/fd.go is missing %q", want)
		}
	}

	mobile := readContractText(t, filepath.Join("mobile", "tuncake", "tuncake.go"))
	for _, want := range []string{
		"s.fd.Store(-1)",
		"svc.fd.Store(int64(fd))",
		"session.New accepted the config",
	} {
		if !strings.Contains(mobile, want) {
			t.Errorf("mobile/tuncake/tuncake.go is missing %q", want)
		}
	}

	service := readContractText(t, filepath.Join("android", "app", "src", "main", "java",
		"com", "medivhc", "tuncake", "demo", "TunCakeVpnService.kt"))
	for _, want := range []string{
		"override fun onRevoke()",
		"shutdown()",
		"ACTION_RECONNECT",
		"old?.close()",
	} {
		if !strings.Contains(service, want) {
			t.Errorf("TunCakeVpnService.kt is missing %q", want)
		}
	}

	inventory := map[string][]string{
		filepath.Join("internal", "tunio", "fd_test.go"): {
			"TestFDDeviceWriteDropsWhenQueueFull",
			"TestFDDeviceWriteKeepsRealErrors",
			"TestOpenFDRejectsEmptyWrite",
			"TestOpenFDDuplicateIsCloseOnExec",
		},
		filepath.Join("internal", "tunio", "wintun_test.go"): {
			"TestWintunReadWakesAndCloses",
			"TestWintunReadRejectsEmptyRingPacket",
			"TestWintunWriteRejectsShortSendRing",
			"TestWintunBurstLoopPreservesPackets",
		},
		filepath.Join("internal", "tunio", "open_windows_test.go"): {
			"TestLoadWintunDLLMissingReturnsError",
			"TestWintunAdapterErrorHintsElevation",
		},
		filepath.Join("mobile", "tuncake", "critical_path_test.go"): {
			"TestServiceCriticalPath",
			`stopped["fd"]`,
		},
		filepath.Join("mobile", "tuncake", "reconnect_test.go"): {
			"TestReconnectAfterStreamLoss",
			"TestDisconnectReconnectLifecycle",
		},
		filepath.Join("mobile", "tuncake", "tuncake_test.go"): {
			"TestEngineForwardsAcrossRebuild",
		},
		filepath.Join("tests", "contract", "tun_fd_contract_test.go"): {
			"TestOpenFDDuplicateIsCloseOnExecContract",
		},
	}
	for file, wants := range inventory {
		text := readContractText(t, file)
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s is missing %q", file, want)
			}
		}
	}

	recordRel := filepath.Join("docs", "acceptance", "p63-platform-paths.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P63",
		"main-dev",
		"09faafc",
		"0.4.0",
		"W-S1",
		"W-S2",
		"A-S3",
		"A-S9",
		"loadWintunDLL",
		"unix.EAGAIN",
		"TestFDDeviceWriteDropsWhenQueueFull",
		"TestLoadWintunDLLMissingReturnsError",
		"TestP63PlatformPathsContract",
		"W7",
		"BLOCKED",
		"A9",
		"NOT RUN",
		"A10",
		"V05-08",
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
		"P63 platform path hardening",
		"loadWintunDLL",
		"TestFDDeviceWriteDropsWhenQueueFull",
		"TestP63PlatformPathsContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"1.28 当前迭代：P63 Win/Android 平台路径修复与契约补齐",
		"P63 平台路径修复",
		"V05-08",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	for _, file := range []string{
		filepath.Join("docs", "platform-smoke.md"),
		filepath.Join("docs", "platform-closure.md"),
	} {
		text := readContractText(t, file)
		for _, want := range []string{"P63", "W7", "BLOCKED", "A9", "NOT RUN", "A10"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s is missing %q", file, want)
			}
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{"P63", "p63-platform-paths.md"} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	readme := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{"p63_platform_paths_contract_test.go", "W-S1"} {
		if !strings.Contains(readme, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}
}
