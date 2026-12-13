package contract_test

import (
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

// TestDocsRelativeLinksAndAnchors keeps Markdown navigation honest: every
// relative link must point at a file that exists, and every "#fragment" must
// match a heading (or an explicit <a name>/<a id>) in the target document.
//
// The failure mode this guards against is the one fixed by P34: a heading is
// renamed, but README/manual/acceptance links keep the old fragment and land
// on the top of the page. External http(s) links are intentionally not
// fetched, so the test stays offline and deterministic.
func TestDocsRelativeLinksAndAnchors(t *testing.T) {
	root := filepath.Join("..", "..")
	var docs []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if skipDocsDir(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.EqualFold(filepath.Ext(path), ".md") {
			docs = append(docs, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk Markdown files: %v", err)
	}
	if len(docs) < 20 {
		t.Fatalf("found only %d Markdown files under %s; link contract not exercised", len(docs), root)
	}

	anchorCache := make(map[string]map[string]bool)
	for _, doc := range docs {
		raw, err := os.ReadFile(doc)
		if err != nil {
			t.Fatalf("read %s: %v", doc, err)
		}
		for _, link := range extractMarkdownLinks(string(raw)) {
			checkMarkdownLink(t, root, doc, link, anchorCache)
		}
	}
}

type markdownLink struct {
	line   int
	target string
}

// skipDocsDir excludes vendored sources and build output so a local build does
// not create Markdown that is not part of the reviewed tree.
func skipDocsDir(name string) bool {
	switch name {
	case ".git", ".gradle", ".idea", "node_modules", "third_party", "vendor",
		"dist", "out", "bin", "build":
		return true
	}
	return false
}

var (
	inlineLinkRE = regexp.MustCompile(`!?\[[^\]]*\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	inlineCodeRE = regexp.MustCompile("`[^`]*`")
	headingRE    = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	htmlAnchorRE = regexp.MustCompile(`(?i)<a\s+[^>]*(?:name|id)="([^"]+)"`)
	schemeRE     = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
)

// extractMarkdownLinks returns inline links/images with their 1-based line
// numbers. Fenced code blocks, HTML comments and inline code spans are masked
// so examples such as `[text](missing.md)` do not fail the contract.
func extractMarkdownLinks(text string) []markdownLink {
	var links []markdownLink
	var fenceChar byte
	var fenceLen int
	inComment := false

	for i, line := range strings.Split(text, "\n") {
		if ch, n := fenceMarker(line); ch != 0 {
			switch {
			case fenceChar == 0:
				fenceChar, fenceLen = ch, n
			case ch == fenceChar && n >= fenceLen:
				fenceChar, fenceLen = 0, 0
			}
			continue
		}
		if fenceChar != 0 {
			continue
		}
		line = stripHTMLComments(line, &inComment)
		line = inlineCodeRE.ReplaceAllString(line, "")
		for _, m := range inlineLinkRE.FindAllStringSubmatch(line, -1) {
			links = append(links, markdownLink{line: i + 1, target: m[1]})
		}
	}
	return links
}

// fenceMarker reports the fence character and run length when line starts a
// fenced code block (``` or ~~~, indented up to three spaces).
func fenceMarker(line string) (byte, int) {
	line = strings.TrimLeft(line, " ")
	if len(line) < 3 {
		return 0, 0
	}
	ch := line[0]
	if ch != '`' && ch != '~' {
		return 0, 0
	}
	n := 0
	for n < len(line) && line[n] == ch {
		n++
	}
	if n < 3 {
		return 0, 0
	}
	return ch, n
}

// stripHTMLComments removes <!-- ... --> across lines and returns the visible
// remainder of the line.
func stripHTMLComments(line string, inComment *bool) string {
	var b strings.Builder
	for {
		if *inComment {
			end := strings.Index(line, "-->")
			if end < 0 {
				return b.String()
			}
			line = line[end+3:]
			*inComment = false
			continue
		}
		start := strings.Index(line, "<!--")
		if start < 0 {
			b.WriteString(line)
			return b.String()
		}
		b.WriteString(line[:start])
		line = line[start+4:]
		*inComment = true
	}
}

func checkMarkdownLink(t *testing.T, root, doc string, link markdownLink, cache map[string]map[string]bool) {
	t.Helper()
	raw := strings.TrimSpace(link.target)
	if raw == "" {
		return
	}
	if strings.HasPrefix(raw, "<") && strings.HasSuffix(raw, ">") {
		raw = raw[1 : len(raw)-1]
	}
	if strings.HasPrefix(raw, "//") || schemeRE.MatchString(raw) {
		return // external URL or mailto:/tel: — not fetched
	}
	if i := strings.IndexByte(raw, '?'); i >= 0 {
		raw = raw[:i] // query strings do not affect file/anchor lookup
	}
	pathPart, fragment, hasFragment := strings.Cut(raw, "#")
	if unescaped, err := url.PathUnescape(pathPart); err == nil {
		pathPart = unescaped
	}
	if unescaped, err := url.PathUnescape(fragment); err == nil {
		fragment = unescaped
	}

	target := doc
	if pathPart != "" {
		if filepath.IsAbs(pathPart) {
			target = pathPart
		} else {
			target = filepath.Join(filepath.Dir(doc), pathPart)
		}
	}
	target = filepath.Clean(target)

	info, err := os.Stat(target)
	if err != nil {
		t.Errorf("%s:%d: link target %q does not exist (%v)",
			relPath(root, doc), link.line, link.target, err)
		return
	}
	if !hasFragment || fragment == "" || info.IsDir() ||
		!strings.EqualFold(filepath.Ext(target), ".md") {
		return
	}

	anchors, ok := cache[target]
	if !ok {
		anchorRaw, err := os.ReadFile(target)
		if err != nil {
			t.Errorf("%s:%d: read anchor target %s: %v", relPath(root, doc), link.line, relPath(root, target), err)
			return
		}
		anchors = markdownAnchors(string(anchorRaw))
		cache[target] = anchors
	}
	if !anchors[fragment] {
		t.Errorf("%s:%d: anchor %q not found in %s",
			relPath(root, doc), link.line, fragment, relPath(root, target))
	}
}

func relPath(root, path string) string {
	if rel, err := filepath.Rel(root, path); err == nil {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(path)
}

// markdownAnchors reproduces GitHub heading slugs closely enough for this
// repository: lowercase, drop punctuation/symbols (keep '-', '_', spaces),
// then replace spaces with '-'. Repeated headings get -1, -2, ... like
// github-slugger. Explicit <a name="...">/<a id="..."> anchors are included.
func markdownAnchors(text string) map[string]bool {
	anchors := make(map[string]bool)
	occurrences := make(map[string]int)
	var fenceChar byte
	var fenceLen int
	inComment := false

	for _, line := range strings.Split(text, "\n") {
		if ch, n := fenceMarker(line); ch != 0 {
			switch {
			case fenceChar == 0:
				fenceChar, fenceLen = ch, n
			case ch == fenceChar && n >= fenceLen:
				fenceChar, fenceLen = 0, 0
			}
			continue
		}
		if fenceChar != 0 {
			continue
		}
		line = stripHTMLComments(line, &inComment)
		for _, m := range htmlAnchorRE.FindAllStringSubmatch(line, -1) {
			anchors[m[1]] = true
		}
		m := headingRE.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		base := githubSlug(m[2])
		if base == "" {
			continue
		}
		// github-slugger assigns the un-suffixed slug first, then -1, -2.
		slug := base
		if n, seen := occurrences[base]; seen {
			occurrences[base] = n + 1
			slug = fmt.Sprintf("%s-%d", base, n)
		} else {
			occurrences[base] = 0
		}
		anchors[slug] = true
	}
	return anchors
}

func githubSlug(heading string) string {
	s := strings.ToLower(strings.TrimSpace(heading))
	s = strings.TrimSpace(strings.TrimRight(s, "#"))
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_':
			b.WriteRune(r)
		case unicode.IsLetter(r) || unicode.IsNumber(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}
