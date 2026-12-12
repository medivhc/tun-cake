package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tracekit "medivhc/tracekit"
)

// TestVendoredTracekitVersion keeps the source copy, its pin file and the
// operator-facing README on the same release. The bug this guards against is a
// vendored v0.1.0 copy still being described as v0.2.0.
func TestVendoredTracekitVersion(t *testing.T) {
	root := filepath.Join("..", "..")
	pinPath := filepath.Join(root, "third_party", "tracekit", "VERSION")
	raw, err := os.ReadFile(pinPath)
	if err != nil {
		t.Fatalf("read %s: %v", pinPath, err)
	}
	pin := strings.TrimSpace(string(raw))
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(pin) {
		t.Fatalf("%s = %q, want X.Y.Z", pinPath, pin)
	}

	if tracekit.Version != pin {
		t.Fatalf("vendored tracekit.Version = %q, %s pins %q",
			tracekit.Version, pinPath, pin)
	}

	versionGo := filepath.Join(root, "third_party", "tracekit", "version.go")
	if _, err := os.Stat(versionGo); err != nil {
		t.Fatalf("vendored copy has no version.go: %v", err)
	}

	goMod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	if !strings.Contains(string(goMod), "replace medivhc/tracekit => ./third_party/tracekit") {
		t.Fatal("go.mod no longer replaces medivhc/tracekit with the vendored copy")
	}

	readme, err := os.ReadFile(filepath.Join(root, "third_party", "tracekit", "README.tun-cake.md"))
	if err != nil {
		t.Fatalf("read vendored README: %v", err)
	}
	if !strings.Contains(string(readme), "v"+pin) {
		t.Fatalf("vendored README does not mention pinned tag v%s", pin)
	}
}
