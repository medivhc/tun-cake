package contract_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestWindowsSmokeImplContract pins the P43 Windows automatable checklist. The
// build-host script must cover the source selection, pinned wintun module,
// host fake-ring tests, both PE images, the PowerShell operator flags, the
// release zip and a machine-readable report, while keeping the real-adapter
// item explicitly BLOCKED instead of turning a cross-build into a PASS.
func TestWindowsSmokeImplContract(t *testing.T) {
	const rel = "scripts/smoke-windows-build.sh"
	source := readContractText(t, rel)

	for _, want := range []string{
		"platform-sources",
		"open_windows.go",
		"system_windows.go",
		"golang.zx2c4.com/wintun",
		"wintun-module",
		"host-tests",
		"./internal/tunio ./internal/clock ./tests/contract",
		"windows-scripts",
		"tunbench-pe",
		"real-wintun",
		"BLOCKED",
		"windows-smoke-report.json",
		"SMOKE_JSON",
		"--json",
		"W1",
		"W8",
		"GOHOSTOS",
		"GOHOSTARCH",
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

	// The operator-facing PowerShell scripts must stay in the tree; the
	// static checks only assert their documented parameters and evidence
	// token, so execution continues to require Windows/Wine.
	for _, rel := range []string{
		"scripts/smoke-windows.ps1",
		"scripts/e2e-windows.ps1",
	} {
		if _, err := os.Stat(filepath.Join("..", "..", rel)); err != nil {
			t.Errorf("missing operator script %s: %v", rel, err)
		}
	}

	docs := map[string][]string{
		filepath.Join("docs", "platform-smoke.md"): {
			"P43",
			"windows-smoke-report.json",
			"platform-sources",
			"host-tests",
			"tunbench-pe",
			"real-wintun",
			"BLOCKED",
		},
		filepath.Join("docs", "PLATFORMS.md"): {
			"windows-smoke-report.json",
			"smoke-windows-build.sh",
		},
		filepath.Join("docs", "ROADMAP.md"): {
			"P43",
			"p43-win-smoke-impl",
		},
		filepath.Join("CHANGELOG.md"): {
			"P43",
			"windows-smoke-report.json",
		},
	}
	for file, wants := range docs {
		text := readContractText(t, file)
		for _, want := range wants {
			if !strings.Contains(text, want) {
				t.Errorf("%s is missing %q", file, want)
			}
		}
	}
}

// TestWindowsSmokeHostTestsUseHostToolchain pins the P44 fix for the
// windows/amd64 cross-compile CI job. That job exports GOOS=windows for the
// whole step; if the host-side `go test` inherits it, Go builds Windows test
// binaries and cannot execute them on the Linux runner ("exec format error"),
// so tests/contract is reported as a build failure. The check must pin
// GOOS/GOARCH back to the build host derived from `go env GOHOSTOS/GOHOSTARCH`.
func TestWindowsSmokeHostTestsUseHostToolchain(t *testing.T) {
	const rel = "scripts/smoke-windows-build.sh"
	source := readContractText(t, rel)

	start := strings.Index(source, "check_host_tests()")
	if start < 0 {
		t.Fatalf("%s has no check_host_tests function", rel)
	}
	body := source[start:]
	if end := strings.Index(body, "\n}\n"); end >= 0 {
		body = body[:end]
	}

	for _, want := range []string{
		`GOOS="$HOST_OS"`,
		`GOARCH="$HOST_ARCH"`,
		"CGO_ENABLED=0",
		"./internal/tunio ./internal/clock ./tests/contract",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("check_host_tests does not pin %q; CI's GOOS=windows would leak in:\n%s",
				want, body)
		}
	}
	if !strings.Contains(source, `HOST_OS=$("$GO" env GOHOSTOS)`) ||
		!strings.Contains(source, `HOST_ARCH=$("$GO" env GOHOSTARCH)`) {
		t.Errorf("%s must derive HOST_OS/HOST_ARCH from go env GOHOSTOS/GOHOSTARCH", rel)
	}

	// A failing check must surface its log, otherwise the GitHub annotation
	// only says "FAIL" (the last log line) with no way to see the cause.
	if !strings.Contains(source, `tail -n 20 "$WORK/$name.log"`) {
		t.Errorf("%s no longer prints the failing check log", rel)
	}
}
