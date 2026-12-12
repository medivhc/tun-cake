//go:build android

package contract_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/medivhc/tun-cake/internal/tunio"
)

// TestAndroidOpenContract pins the Android discovery error: Open must not try
// to open /dev/net/tun, because only VpnService can create the interface. The
// message tells integrators to use VpnService.establish() + OpenFD.
func TestAndroidOpenContract(t *testing.T) {
	_, err := tunio.Open(tunio.Config{Name: "android0", MTU: 1500})
	if !errors.Is(err, tunio.ErrUnsupported) {
		t.Fatalf("Open on Android = %v, want ErrUnsupported", err)
	}
	if !strings.Contains(err.Error(), "VpnService.establish() + OpenFD") {
		t.Fatalf("Android Open error = %v, want the VpnService hint", err)
	}
}
