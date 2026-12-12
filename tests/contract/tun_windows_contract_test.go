//go:build windows

package contract_test

import (
	"strings"
	"testing"

	"github.com/medivhc/tun-cake/internal/tunio"
)

// TestWintunAdapterNameContract pins the pre-driver name validation. The name
// limit is part of the Windows operator contract; a longer name must fail with
// a helpful error before wintun.dll is asked to create an adapter.
func TestWintunAdapterNameContract(t *testing.T) {
	name := strings.Repeat("a", 129)
	_, err := tunio.Open(tunio.Config{Name: name, MTU: 1500})
	if err == nil {
		t.Fatal("Open accepted a 129-character Wintun adapter name")
	}
	if !strings.Contains(err.Error(), "longer than") {
		t.Fatalf("overlong-name error = %v, want a length error", err)
	}
}
