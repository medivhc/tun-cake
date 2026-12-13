package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestVendorPinGates guards the automation around the vendored tracekit copy.
//
// P31 added VERSION/UPSTREAM and a byte-for-byte comparison, but nothing ran
// that comparison on CI or in the release checklist. The original issue (#13)
// was exactly a stale copy that only a developer with a sibling checkout could
// notice, so the pin must be enforced by an automated gate.
func TestVendorPinGates(t *testing.T) {
	root := filepath.Join("..", "..")
	read := func(rel string) string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		return string(raw)
	}

	pin := strings.TrimSpace(read("third_party/tracekit/VERSION"))
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(pin) {
		t.Fatalf("third_party/tracekit/VERSION = %q, want X.Y.Z", pin)
	}

	versionGo := read("third_party/tracekit/version.go")
	if !strings.Contains(versionGo, `const Version = "`+pin+`"`) {
		t.Fatalf("third_party/tracekit/version.go does not declare Version = %q", pin)
	}

	upstream := strings.TrimSpace(read("third_party/tracekit/UPSTREAM"))
	if !regexp.MustCompile(`^[0-9a-f]{40,64}$`).MatchString(upstream) {
		t.Fatalf("third_party/tracekit/UPSTREAM = %q, want a commit hash", upstream)
	}

	script := read("scripts/check-vendored-tracekit.sh")
	for _, want := range []string{
		`refs/tags/$tag`,  // prefer the published release tag
		`$upstream_file`,  // fall back to the recorded commit
		"internal/tkwire", // recursive library snapshot check
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("scripts/check-vendored-tracekit.sh no longer references %q", want)
		}
	}

	makefile := read("Makefile")
	if !strings.Contains(makefile, "vendor-check:") ||
		!strings.Contains(makefile, "check-vendored-tracekit.sh") {
		t.Fatal("Makefile no longer exposes vendor-check via check-vendored-tracekit.sh")
	}

	checklist := read("scripts/release-checklist.sh")
	for _, want := range []string{
		"check_vendor",
		"run_check vendor-pin check_vendor",
		"check-vendored-tracekit.sh",
		"return 77",                              // offline hosts warn instead of failing the static gate
		"release gate needs a tracekit checkout", // --strict requires the compare
	} {
		if !strings.Contains(checklist, want) {
			t.Fatalf("scripts/release-checklist.sh no longer contains %q", want)
		}
	}

	ci := read(".github/workflows/ci.yml")
	for _, want := range []string{
		"vendored-tracekit:",
		"repository: medivhc/tracekit",
		"fetch-depth: 0",
		`TRACEKIT_SRC="$PWD/.upstream/tracekit"`,
		"check-vendored-tracekit.sh",
		`"p*-*"`, // iteration branches must run the gate, not only w*-*
	} {
		if !strings.Contains(ci, want) {
			t.Fatalf(".github/workflows/ci.yml no longer contains %q", want)
		}
	}
}
