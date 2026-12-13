package contract_test

import (
	"archive/zip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestAndroidEmulatorReuseDoesNotRequireEmulatorBinary covers the P46 boundary
// where --serial points at an already-attached device: reuse must only need
// adb and the APK, not the emulator package. A build host or CI runner that
// keeps a device farm attached often has platform-tools but no AVD/emulator.
func TestAndroidEmulatorReuseDoesNotRequireEmulatorBinary(t *testing.T) {
	bash := requireBashForAndroidScript(t)
	tmp := t.TempDir()
	sdk := filepath.Join(tmp, "sdk")
	writeExecutable(t, filepath.Join(sdk, "platform-tools", "adb"), `#!/bin/sh
case "$*" in
  *" get-state"*) exit 0 ;;
  *" shell getprop "*) echo fake-device ;;
esac
exit 0
`)
	apk := filepath.Join(tmp, "app-debug.apk")
	writeFakeAndroidAPK(t, apk)

	cmd := exec.Command(bash,
		filepath.Join("..", "..", "scripts", "e2e-android-emulator.sh"),
		"--serial", "emulator-5554",
		"--apk", apk,
		"--skip-build",
		"--timeout", "1",
		"--traffic-timeout", "1",
		"--boot-timeout", "1",
		"--report", filepath.Join(tmp, "report.md"),
	)
	cmd.Env = append(os.Environ(),
		"ANDROID_HOME="+sdk,
		"ANDROID_SERIAL=",
		"EMULATOR="+filepath.Join(sdk, "emulator", "emulator"),
	)
	out, err := cmd.CombinedOutput()
	text := string(out)
	if err == nil {
		t.Fatalf("expected the fake device E2E to fail after reuse, got success:\n%s", text)
	}
	if !strings.Contains(text, "reusing attached device emulator-5554") {
		t.Errorf("--serial reuse never reached the reuse branch (emulator binary should not be required):\n%s", text)
	}
	if strings.Contains(text, "emulator not found") {
		t.Errorf("--serial reuse still requires the emulator binary:\n%s", text)
	}
}

// TestAndroidEmulatorDataImageUsesItsOwnFilesystemForDiskGuard covers the P47
// boundary: an explicit --data-image is created next to the given path, so the
// free-disk floor must inspect that filesystem, not the default AVD home. The
// fake df makes the two paths report very different free space.
func TestAndroidEmulatorDataImageUsesItsOwnFilesystemForDiskGuard(t *testing.T) {
	bash := requireBashForAndroidScript(t)
	tmp := t.TempDir()
	sdk := filepath.Join(tmp, "sdk")
	writeExecutable(t, filepath.Join(sdk, "platform-tools", "adb"), "#!/bin/sh\nexit 1\n")
	writeExecutable(t, filepath.Join(sdk, "emulator", "emulator"), `#!/bin/sh
if [ "${1:-}" = "-list-avds" ]; then
  echo ci35
fi
exit 0
`)
	writeExecutable(t, filepath.Join(tmp, "bin", "df"), `#!/bin/sh
printf 'Filesystem 1048576-blocks Used Available Capacity Mounted on\n'
case "$*" in
  *LOWDISK*) printf 'fake 2000 0 100 95%% /low\n' ;;
  *) printf 'fake 200000 0 200000 0%% /high\n' ;;
esac
`)
	apk := filepath.Join(tmp, "app-debug.apk")
	writeFakeAndroidAPK(t, apk)

	avdHome := filepath.Join(tmp, "HIGH", "avd")
	if err := os.MkdirAll(avdHome, 0o755); err != nil {
		t.Fatalf("create AVD home: %v", err)
	}
	dataImage := filepath.Join(tmp, "LOWDISK", "userdata.img")

	cmd := exec.Command(bash,
		filepath.Join("..", "..", "scripts", "e2e-android-emulator.sh"),
		"--apk", apk,
		"--skip-build",
		"--data-image", dataImage,
		"--partition-size", "512",
		"--boot-timeout", "2",
		"--report", filepath.Join(tmp, "report.md"),
	)
	cmd.Env = append(os.Environ(),
		"ANDROID_HOME="+sdk,
		"ANDROID_AVD_HOME="+avdHome,
		"PATH="+filepath.Join(tmp, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"),
	)
	out, err := cmd.CombinedOutput()
	text := string(out)
	if err == nil {
		t.Fatalf("expected the data-image disk guard to stop before boot, got success:\n%s", text)
	}
	if !strings.Contains(text, "only 100 MB free on") || !strings.Contains(text, "LOWDISK") {
		t.Errorf("disk guard did not inspect the --data-image filesystem:\n%s", text)
	}
	if strings.Contains(text, "emulator exited before attaching") {
		t.Errorf("disk guard ran after the emulator launch:\n%s", text)
	}
}

func requireBashForAndroidScript(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("scripts/e2e-android-emulator.sh runs under bash")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not installed")
	}
	return bash
}

func writeExecutable(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func writeFakeAndroidAPK(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create APK: %v", err)
	}
	zw := zip.NewWriter(f)
	w, err := zw.Create("lib/x86_64/libgojni.so")
	if err != nil {
		t.Fatalf("create APK entry: %v", err)
	}
	if _, err := w.Write([]byte("fake-jni")); err != nil {
		t.Fatalf("write APK entry: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close APK zip: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close APK: %v", err)
	}
}
