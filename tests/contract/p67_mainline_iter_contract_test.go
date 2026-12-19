package contract_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestP67MainlineIterContract pins the P67 mainline iteration:
//
//   - Wintun adapter-GUID boundaries cover case folding, near-name
//     non-collisions, RFC 4122 version/variant bits, canonical UUID vectors
//     and the Windows GUID field layout;
//   - the README CLI quick reference matches the actual soak/release scripts
//     (quick is the default, full requires SOAK_PROFILE=full);
//   - the run record and documentation indexes stay linked;
//   - W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED; the P67 record stays at 0.4.0
//     while the live source version is 0.5.0.
func TestP67MainlineIterContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p67-mainline-iter.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P67",
		"p67-mainline-iter",
		"b3a4f60",
		"0.4.0",
		"TestWintunAdapterGUIDCaseFoldingBoundaries",
		"TestWintunAdapterGUIDNearNamesDoNotCollide",
		"TestWintunAdapterGUIDVersionAndVariant",
		"TestWintunAdapterGUIDCanonicalString",
		"TestWintunRequestedGUIDKnownLayout",
		"eb41fa0b-168b-54e9-8f8f-f8d71f528b11",
		"ffb50fe7-4c05-5612-85c7-f64a6ae91be8",
		"121/121",
		"122/122",
		"0 failed of 15 checks",
		"gofmt -l .",
		"bash -n scripts/*.sh",
		"go build ./...",
		"go vet ./...",
		"go test -count=1 ./...",
		"SOAK_PROFILE=full",
		"release-checklist.sh --full",
		"PASS",
		"W7",
		"BLOCKED",
		"A9",
		"NOT RUN",
		"A10",
		"TestP67MainlineIterContract",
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

	open := readContractText(t, filepath.Join("internal", "tunio", "open_windows.go"))
	if !strings.Contains(open, "wintun.CreateAdapter(name, wintunTunnelType, wintunRequestedGUID(name))") {
		t.Error("internal/tunio/open_windows.go must pass wintunRequestedGUID(name) to CreateAdapter")
	}
	if strings.Contains(open, "wintun.CreateAdapter(name, wintunTunnelType, nil)") {
		t.Error("internal/tunio/open_windows.go still passes nil as requestedGUID")
	}

	guidTest := readContractText(t, filepath.Join("internal", "tunio", "wintun_guid_test.go"))
	for _, want := range []string{
		"TestWintunAdapterGUIDCaseFoldingBoundaries",
		"TestWintunAdapterGUIDNearNamesDoNotCollide",
		"TestWintunAdapterGUIDVersionAndVariant",
		"TestWintunAdapterGUIDCanonicalString",
		"TÜN-CAKE0",
		"strings.Repeat(\"a\", 128)",
		"eb41fa0b-168b-54e9-8f8f-f8d71f528b11",
		"ffb50fe7-4c05-5612-85c7-f64a6ae91be8",
		"0x50",
		"0x80",
	} {
		if !strings.Contains(guidTest, want) {
			t.Errorf("internal/tunio/wintun_guid_test.go is missing %q", want)
		}
	}

	layoutTest := readContractText(t, filepath.Join("internal", "tunio", "open_windows_test.go"))
	for _, want := range []string{
		"TestWintunRequestedGUIDKnownLayout",
		"0x0bfa41eb",
		"0x168b",
		"0x54e9",
		"0x8f, 0x8f, 0xf8, 0xd7, 0x1f, 0x52, 0x8b, 0x11",
		"TUN-CAKE0",
	} {
		if !strings.Contains(layoutTest, want) {
			t.Errorf("internal/tunio/open_windows_test.go is missing %q", want)
		}
	}

	readme := readContractText(t, "README.md")
	for _, want := range []string{
		"### 2.1 命令速查",
		"SOAK_PROFILE=full scripts/soak-tun.sh",
		"release-checklist.sh --full",
		"默认 quick 约 2 分钟",
	} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md is missing %q", want)
		}
	}
	if strings.Contains(readme, "| 长稳/发布门禁 | `sudo scripts/soak-tun.sh`、`scripts/release-checklist.sh` | `full` soak 为 24 小时门禁 |") {
		t.Error("README.md still claims the default soak command is the 24-hour release gate")
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{
		"P67",
		"p67-mainline-iter.md",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P67 Wintun identity boundaries",
		"b3a4f60",
		"p67-mainline-iter.md",
		"TestP67MainlineIterContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.22 P67 mainline iteration",
		"b3a4f60",
		"p67-mainline-iter.md",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.32 当前迭代：P67 主线迭代",
		"p67-mainline-iter.md",
		"TestP67MainlineIterContract",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	if !strings.Contains(testIndex, "p67_mainline_iter_contract_test.go") {
		t.Error("tests/contract/README.md is missing the P67 contract row")
	}

	for file, want := range map[string]string{
		filepath.Join("cmd", "tun-cake", "main.go"):      `var version = "0.5.0"`,
		filepath.Join("mobile", "tuncake", "tuncake.go"): `const Version = "0.5.0"`,
	} {
		source := readContractText(t, file)
		if !strings.Contains(source, want) {
			t.Errorf("%s is missing %q", file, want)
		}
	}
}
