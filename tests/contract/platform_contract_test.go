package contract_test

import (
	"go/build"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestPlatformMatrixContract keeps the user-facing platform matrix, the
// detailed PLATFORMS guide and the repository assets in sync. It intentionally
// checks substrings rather than whole tables so wording can change without
// weakening the platform coverage contract.
func TestPlatformMatrixContract(t *testing.T) {
	readme := readContractText(t, "README.md")
	for _, want := range []string{
		"| Linux | amd64 / arm64 | GA (0.5.0) |",
		"| macOS | amd64 / arm64 | W-32 package only |",
		"| Windows | amd64 | W-30 preview |",
		"| Android | arm64 | W-31 preview |",
		"| Other | — | unsupported |",
		"docs/PLATFORMS.md",
		"android/README.md",
	} {
		if !strings.Contains(readme, want) {
			t.Errorf("README.md platform section is missing %q", want)
		}
	}

	platforms := readContractText(t, filepath.Join("docs", "PLATFORMS.md"))
	for _, want := range []string{
		"| Linux | amd64 / arm64 | GA（0.5.0） |",
		"| macOS | amd64 / arm64 | W-32 仅打包 |",
		"| Windows | amd64 | W-30 预览",
		"| Android | arm64 | W-31 预览",
		"| 其他 | — | 不支持 |",
		"scripts/e2e-windows.ps1",
		"scripts/e2e-android.sh",
		"docs/acceptance/platform-acceptance.md",
	} {
		if !strings.Contains(platforms, want) {
			t.Errorf("docs/PLATFORMS.md is missing %q", want)
		}
	}
}

// TestPlatformCIContract pins the CI jobs that make the preview platforms
// buildable without a device: a real Windows runner plus a Windows cross
// compile, and an android/arm64 cross compile that at least compiles tests.
func TestPlatformCIContract(t *testing.T) {
	ci := readContractText(t, filepath.Join(".github", "workflows", "ci.yml"))
	for _, want := range []string{
		"windows-latest",
		"windows/amd64 cross-compile",
		"GOOS: windows",
		"GOARCH: amd64",
		"scripts/smoke-windows.ps1",
		"scripts/smoke-windows-build.sh",
		"Darwin cross-compile",
		"GOOS=darwin GOARCH=arm64",
	} {
		if !strings.Contains(ci, want) {
			t.Errorf(".github/workflows/ci.yml is missing %q", want)
		}
	}

	android := readContractText(t, filepath.Join(".github", "workflows", "android.yml"))
	for _, want := range []string{
		"GOOS: android",
		"GOARCH: arm64",
		"go test -exec=true",
	} {
		if !strings.Contains(android, want) {
			t.Errorf(".github/workflows/android.yml is missing %q", want)
		}
	}
}

// TestReleaseArtifactsContract pins the W-32 release surface: one `make dist`
// entry point for Linux, macOS, Windows and Android, a checklist that rejects
// version drift, and a CI job that uploads the artifacts.
func TestReleaseArtifactsContract(t *testing.T) {
	release := readContractText(t, filepath.Join("scripts", "release.sh"))
	for _, want := range []string{
		"darwin/amd64",
		"darwin/arm64",
		"windows/amd64",
		"tun-cake$ext",
		".zip",
		"build-android-aar.sh",
		".aar",
		"go version -m",
		"SHA256SUMS",
		"release-manifest.txt",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("scripts/release.sh is missing %q", want)
		}
	}

	makefile := readContractText(t, "Makefile")
	for _, want := range []string{
		"dist:",
		"scripts/release.sh",
		"release-check:",
	} {
		if !strings.Contains(makefile, want) {
			t.Errorf("Makefile is missing %q", want)
		}
	}

	checklist := readContractText(t, filepath.Join("scripts", "release-checklist.sh"))
	for _, want := range []string{
		"mobile/tuncake/tuncake.go",
		"android/app/build.gradle.kts",
		"windows-amd64.zip",
		"tun-cake.exe",
		"darwin-arm64.tar.gz",
	} {
		if !strings.Contains(checklist, want) {
			t.Errorf("scripts/release-checklist.sh is missing %q", want)
		}
	}

	workflow := readContractText(t, filepath.Join(".github", "workflows", "release.yml"))
	for _, want := range []string{
		"make dist",
		"actions/upload-artifact",
		"dist/*.zip",
		"dist/*.aar",
		"release-manifest.txt",
	} {
		if !strings.Contains(workflow, want) {
			t.Errorf(".github/workflows/release.yml is missing %q", want)
		}
	}

	doc := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"make dist",
		"tun-cake-<version>-darwin-amd64.tar.gz",
		"tun-cake-<version>-windows-amd64.zip",
		"tun-cake-<version>-android-arm64.aar",
		".github/workflows/release.yml",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}
}

// TestPlatformBuildTagContract protects the backend split that keeps
// GOOS=windows and GOOS=android builds working. A missing build tag here is
// exactly the class of regression that broke the Windows build after W-31.
func TestPlatformBuildTagContract(t *testing.T) {
	tests := []struct {
		file      string
		goos      string
		goarch    string
		wantMatch bool
		reason    string
	}{
		{"internal/tunio/fd.go", "linux", "amd64", true, "OpenFD is available on Linux"},
		{"internal/tunio/fd.go", "android", "arm64", true, "OpenFD is available on Android"},
		{"internal/tunio/fd.go", "windows", "amd64", false, "OpenFD is not a Windows backend"},
		{"internal/tunio/open_linux.go", "linux", "amd64", true, "Linux uses wireguard/tun"},
		{"internal/tunio/open_linux.go", "android", "arm64", false, "Android must not compile the Linux Open path"},
		{"internal/tunio/open_android.go", "android", "arm64", true, "Android has a dedicated unsupported Open stub"},
		{"internal/tunio/open_android.go", "linux", "amd64", false, "the Android stub must not affect Linux"},
		{"internal/tunio/open_windows.go", "windows", "amd64", true, "Windows uses Wintun"},
		{"internal/tunio/open_windows.go", "linux", "amd64", false, "Wintun must not leak into Linux builds"},
		{"mobile/tuncake/tuncake.go", "linux", "amd64", true, "the facade is testable on the Linux host"},
		{"mobile/tuncake/tuncake.go", "android", "arm64", true, "the facade is built for Android"},
		{"mobile/tuncake/tuncake.go", "windows", "amd64", false, "the facade must not break GOOS=windows builds"},
	}
	for _, tc := range tests {
		t.Run(tc.goos+"/"+filepath.Base(tc.file), func(t *testing.T) {
			ctx := build.Default
			ctx.GOOS = tc.goos
			ctx.GOARCH = tc.goarch
			ctx.CgoEnabled = false
			dir := filepath.Join("..", "..", filepath.Dir(tc.file))
			match, err := ctx.MatchFile(dir, filepath.Base(tc.file))
			if err != nil {
				t.Fatalf("MatchFile(%s) for %s/%s: %v", tc.file, tc.goos, tc.goarch, err)
			}
			if match != tc.wantMatch {
				t.Fatalf("%s matches %s/%s = %v, want %v (%s)",
					tc.file, tc.goos, tc.goarch, match, tc.wantMatch, tc.reason)
			}
		})
	}
}

// TestPlatformAcceptanceAssetsContract keeps the documented acceptance entry
// points real: the scripts exist and still contain the assertions the runbook
// tells operators to rely on.
func TestPlatformAcceptanceAssetsContract(t *testing.T) {
	windowsScript := readContractText(t, filepath.Join("scripts", "e2e-windows.ps1"))
	for _, want := range []string{
		"#Requires -RunAsAdministrator",
		"tun_cake_packets_total",
		"wintun.dll",
	} {
		if !strings.Contains(windowsScript, want) {
			t.Errorf("scripts/e2e-windows.ps1 is missing %q", want)
		}
	}

	androidScript := readContractText(t, filepath.Join("scripts", "e2e-android.sh"))
	for _, want := range []string{
		"TunCakeVpnService",
		"started engine around fd=",
		"rebuilt engine around fd=",
		"statusJSON",
		"tunnel ready",
		"traffic probe complete",
		"forwarded=true",
		"rebuild=true",
		"stopped engine running=false",
	} {
		if !strings.Contains(androidScript, want) {
			t.Errorf("scripts/e2e-android.sh is missing %q", want)
		}
	}

	runbook := readContractText(t, filepath.Join("docs", "acceptance", "platform-acceptance.md"))
	for _, want := range []string{
		"Issue #10",
		"Issue #11",
		"scripts/e2e-windows.ps1",
		"scripts/e2e-android.sh",
		"Evidence",
	} {
		if !strings.Contains(runbook, want) {
			t.Errorf("docs/acceptance/platform-acceptance.md is missing %q", want)
		}
	}
}

// TestAndroidCriticalPathE2EAssetsContract keeps the P27 critical-path
// automation, the host-side equivalent test and the acceptance/blocker docs in
// sync. The real device may be unavailable, but the reproducible assets must
// not rot.
func TestAndroidCriticalPathE2EAssetsContract(t *testing.T) {
	scriptPath := filepath.Join("..", "..", "scripts", "e2e-android.sh")
	script := readContractText(t, filepath.Join("scripts", "e2e-android.sh"))
	for _, want := range []string{
		"SMOKE_START",
		"SMOKE_TRAFFIC",
		"SMOKE_STATUS",
		"SMOKE_DISCONNECT",
		"SMOKE_RECONNECT",
		"SMOKE_REBUILD",
		"SMOKE_STOP",
		"tunnel ready",
		"traffic probe complete",
		"forwarded=true",
		"forwarded=false",
		"disconnected engine running=true",
		"reconnected engine around fd=",
		"reconnect=true",
		"rebuild=true",
		"stopped engine running=false",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("scripts/e2e-android.sh is missing critical-path token %q", want)
		}
	}
	info, err := os.Stat(scriptPath)
	if err != nil {
		t.Fatalf("stat scripts/e2e-android.sh: %v", err)
	}
	// Git for Windows does not preserve the POSIX executable bit; the script is
	// run through bash there, so only assert it on Unix hosts.
	if runtime.GOOS != "windows" && info.Mode()&0o111 == 0 {
		t.Error("scripts/e2e-android.sh is not executable")
	}

	hostTest := readContractText(t, filepath.Join("mobile", "tuncake", "critical_path_test.go"))
	for _, want := range []string{
		"TestServiceCriticalPath",
		"StatusJSON",
		"traffic",
		"OpenFD -> engine -> OpenFD",
	} {
		if !strings.Contains(hostTest, want) {
			t.Errorf("mobile/tuncake/critical_path_test.go is missing %q", want)
		}
	}

	reconnectTest := readContractText(t, filepath.Join("mobile", "tuncake", "reconnect_test.go"))
	for _, want := range []string{
		"TestReconnectAfterStreamLoss",
		"TestDisconnectReconnectLifecycle",
		"Disconnect()",
		"Rebuild(",
		"LastError",
	} {
		if !strings.Contains(reconnectTest, want) {
			t.Errorf("mobile/tuncake/reconnect_test.go is missing %q", want)
		}
	}

	doc := readContractText(t, filepath.Join("docs", "acceptance", "android-e2e.md"))
	for _, want := range []string{
		"scripts/e2e-android.sh",
		"TestServiceCriticalPath",
		"TestReconnectAfterStreamLoss",
		"SMOKE_DISCONNECT",
		"SMOKE_RECONNECT",
		"service start",
		"tunnel attach",
		"traffic forwarding",
		"断流",
		"重连",
		"ANDROID_HOME",
		"阻塞",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("docs/acceptance/android-e2e.md is missing %q", want)
		}
	}

	appReadme := readContractText(t, filepath.Join("android", "README.md"))
	for _, want := range []string{
		"scripts/e2e-android.sh",
		"docs/acceptance/android-e2e.md",
		"traffic probe complete",
		"Disconnect",
		"Reconnect",
		"disconnected engine running=true",
	} {
		if !strings.Contains(appReadme, want) {
			t.Errorf("android/README.md is missing %q", want)
		}
	}
}

func readContractText(t *testing.T, rel string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(raw)
}
