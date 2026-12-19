package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP64PlatformSupportContract pins the P64 Wintun adapter-identity work:
//
//   - the Windows backend derives a deterministic RFC 4122 version-5 GUID
//     from the adapter name (case-insensitive) and passes it to
//     wintun.CreateAdapter instead of nil;
//   - host tests pin the known GUID value and Windows GUID field layout;
//   - PLATFORMS/matrix/ROADMAP/CHANGELOG/acceptance index describe the
//     identity guarantee without upgrading W-S3/W-S8 or W7/A9/A10;
//   - the record stays at 0.4.0 while the live daemon version is 0.5.0.
func TestP64PlatformSupportContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p64-platform-support.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P64",
		"p64-next",
		"5cf0e9b",
		"0.4.0",
		"RFC 4122",
		"W-S3",
		"W-S8",
		"BLOCKED（目标机）",
		"W7",
		"BLOCKED",
		"A9",
		"A10",
		"NOT RUN",
		"119 PASS / 0 FAIL",
		"PASS_WITH_BLOCKED",
		"TestP64PlatformSupportContract",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	guid := readContractText(t, filepath.Join("internal", "tunio", "wintun_guid.go"))
	for _, want := range []string{
		"wintunAdapterNamespace",
		"tun-cake/wintun/adapter:",
		"strings.ToLower(name)",
		"| 0x50",
		"| 0x80",
	} {
		if !strings.Contains(guid, want) {
			t.Errorf("internal/tunio/wintun_guid.go is missing %q", want)
		}
	}

	layout := readContractText(t, filepath.Join("internal", "tunio", "wintun_guid_windows.go"))
	for _, want := range []string{
		"binary.LittleEndian.Uint32(b[0:4])",
		"binary.LittleEndian.Uint16(b[4:6])",
		"binary.LittleEndian.Uint16(b[6:8])",
		"Data4",
	} {
		if !strings.Contains(layout, want) {
			t.Errorf("internal/tunio/wintun_guid_windows.go is missing %q", want)
		}
	}

	open := readContractText(t, filepath.Join("internal", "tunio", "open_windows.go"))
	if !strings.Contains(open, "wintun.CreateAdapter(name, wintunTunnelType, wintunRequestedGUID(name))") {
		t.Error("internal/tunio/open_windows.go must pass wintunRequestedGUID(name) to CreateAdapter")
	}
	if strings.Contains(open, "wintun.CreateAdapter(name, wintunTunnelType, nil)") {
		t.Error("internal/tunio/open_windows.go still passes nil as requestedGUID")
	}

	for file, wants := range map[string][]string{
		filepath.Join("internal", "tunio", "wintun_guid_test.go"): {
			"TestWintunAdapterGUIDDeterministic",
			"TestWintunAdapterGUIDKnownValue",
			"Tun-Cake0",
			"0xeb, 0x41, 0xfa, 0x0b",
		},
		filepath.Join("internal", "tunio", "open_windows_test.go"): {
			"TestWintunRequestedGUIDLayout",
			"wintunRequestedGUID(name)",
		},
	} {
		body := readContractText(t, file)
		for _, want := range wants {
			if !strings.Contains(body, want) {
				t.Errorf("%s is missing %q", file, want)
			}
		}
	}

	readme := readContractText(t, "README.md")
	for _, want := range []string{"P64", "确定性 GUID", "配置文件"} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md is missing %q", want)
		}
	}

	platforms := readContractText(t, filepath.Join("docs", "PLATFORMS.md"))
	for _, want := range []string{
		"P64",
		"RFC 4122",
		"v5",
		"wintun.CreateAdapter",
		"W7/W-S3/W-S8",
		"BLOCKED",
	} {
		if !strings.Contains(platforms, want) {
			t.Errorf("docs/PLATFORMS.md is missing %q", want)
		}
	}

	matrix := readContractText(t, filepath.Join("docs", "platform-smoke-matrix.md"))
	for _, want := range []string{
		"P64 适配器身份",
		"v5 GUID",
		"W-S3/W-S8",
		"BLOCKED（目标机）",
	} {
		if !strings.Contains(matrix, want) {
			t.Errorf("docs/platform-smoke-matrix.md is missing %q", want)
		}
	}
	scenarios := append(
		platformSmokeRows(t, matrix, "issue #10 scenarios", "### 2.1", "### 2.2"),
		platformSmokeRows(t, matrix, "issue #11 scenarios", "### 2.2", "## 3.")...,
	)
	for _, id := range []string{"W-S3", "W-S8", "W-S1", "W-S2"} {
		row := platformSmokeRowByID(scenarios, id)
		if row == nil {
			t.Errorf("scenario matrix is missing %s", id)
			continue
		}
		if got := normalizeP62Status(row[3]); !strings.HasPrefix(got, "BLOCKED") {
			t.Errorf("scenario %s status = %q, want BLOCKED (P64 is host-side preparation only)", id, got)
		}
	}
	for _, id := range []string{"A-S9", "A-S10"} {
		row := platformSmokeRowByID(scenarios, id)
		if row == nil {
			t.Errorf("scenario matrix is missing %s", id)
			continue
		}
		if got := normalizeP62Status(row[3]); !strings.HasPrefix(got, "NOT RUN") {
			t.Errorf("scenario %s status = %q, want NOT RUN", id, got)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"1.29 当前迭代：P64 Wintun 适配器身份稳定性",
		"p64-next",
		"docs/acceptance/p64-platform-support.md",
		"TestP64PlatformSupportContract",
		"W-S3",
		"W-S8",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P64 Wintun adapter identity",
		"RFC 4122 version-5 GUID",
		"docs/acceptance/p64-platform-support.md",
		"TestP64PlatformSupportContract",
		"W-S3",
		"W-S8",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{"P64", "p64-platform-support.md"} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	contractIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{"p64_platform_support_contract_test.go", "P64 Wintun"} {
		if !strings.Contains(contractIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	daemon := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
	if !strings.Contains(daemon, `var version = "0.5.0"`) {
		t.Error(`cmd/tun-cake/main.go must keep var version = "0.5.0"`)
	}
}
