package contract_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestContractDocCoversSurface keeps docs/contract.md aligned with the CLI and
// HTTP surface pinned by the executable tests. It is deliberately a token
// check: the document is the human-facing index, not generated output.
func TestContractDocCoversSurface(t *testing.T) {
	body := readContractText(t, filepath.Join("docs", "contract.md"))
	for _, want := range []string{
		"tun-cake status",
		"tun-cake flows",
		"tun-cake help",
		"tun-cake version",
		"connections",
		"conntrack",
		"-format",
		"-json",
		"-min-qlen",
		"-sort",
		"GET, HEAD",
		"/metrics",
		"/healthz",
		"/status",
		"404",
		"405",
		"503",
		"application/json",
		"text/plain; version=0.0.4; charset=utf-8",
		"Cache-Control: no-store",
		"no snapshot published yet",
		"tests/contract/cli_surface_contract_test.go",
		"tests/contract/http_surface_contract_test.go",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("docs/contract.md is missing %q", want)
		}
	}
}
