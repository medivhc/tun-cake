package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestReleaseNotesContract keeps the release-notes file, its index and the
// user-facing links on the same version as cmd/tun-cake/main.go. A version bump
// must add/replace the notes instead of silently leaving stale links.
func TestReleaseNotesContract(t *testing.T) {
	main := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
	m := regexp.MustCompile(`(?m)^var version = "([^"]+)"`).FindStringSubmatch(main)
	if m == nil {
		t.Fatal("cmd/tun-cake/main.go has no var version")
	}
	version := m[1]

	notesRel := filepath.Join("docs", "release-notes", version+".md")
	if _, err := os.Stat(filepath.Join("..", "..", notesRel)); err != nil {
		t.Fatalf("%s is missing: %v", notesRel, err)
	}
	notes := readContractText(t, notesRel)
	for _, want := range []string{
		version,
		"Upgrade from",
		"tun-cake-" + version + "-linux-amd64.tar.gz",
		"SHA256SUMS",
		"release-manifest.txt",
		"Known limitations",
	} {
		if !strings.Contains(notes, want) {
			t.Errorf("%s is missing %q", notesRel, want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	if !strings.Contains(changelog, "## ["+version+"]") {
		t.Errorf("CHANGELOG.md has no '## [%s]' section", version)
	}

	index := readContractText(t, filepath.Join("docs", "release-notes", "README.md"))
	for _, want := range []string{
		version + ".md",
		"RELEASE.md",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/release-notes/README.md is missing %q", want)
		}
	}

	link := "release-notes/" + version + ".md"
	for _, rel := range []string{"README.md", filepath.Join("docs", "RELEASE.md"), filepath.Join("docs", "manual", "README.md")} {
		if !strings.Contains(readContractText(t, rel), link) {
			t.Errorf("%s does not link to %s", rel, link)
		}
	}
}
