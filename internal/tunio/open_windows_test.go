//go:build windows

package tunio

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wintun"
)

func TestLoadWintunDLLMissingReturnsError(t *testing.T) {
	const missing = "tun-cake-no-such-wintun-test.dll"
	err := loadWintunDLL(missing)
	if err == nil {
		t.Fatalf("loadWintunDLL(%q) succeeded, want a not-found error", missing)
	}
	for _, want := range []string{missing, "tun-cake.exe", "elevated"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("missing-DLL error = %v, want %q", err, want)
		}
	}
}

func TestWintunAdapterErrorHintsElevation(t *testing.T) {
	err := wintunAdapterError("tun-cake0", windows.ERROR_ACCESS_DENIED)
	if !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		t.Fatalf("access-denied error does not wrap the original: %v", err)
	}
	for _, want := range []string{"access denied", "elevated", "Administrator"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("access-denied error = %v, want %q", err, want)
		}
	}

	generic := wintunAdapterError("tun-cake0", windows.ERROR_INVALID_PARAMETER)
	if !strings.Contains(generic.Error(), "wintun.dll") || !strings.Contains(generic.Error(), "elevated") {
		t.Fatalf("generic adapter error lost the DLL/elevation hint: %v", generic)
	}
}

func TestOpenWindowsValidatesBeforeLoadingDriver(t *testing.T) {
	if _, err := Open(Config{MultiQueue: true}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("multi-queue error = %v, want ErrUnsupported", err)
	}
	if _, err := Open(Config{MTU: 67}); !errors.Is(err, ErrInvalidMTU) {
		t.Fatalf("low MTU error = %v, want ErrInvalidMTU", err)
	}
	if _, err := Open(Config{MTU: wintunPacketSizeMax + 1}); !errors.Is(err, ErrInvalidMTU) {
		t.Fatalf("high MTU error = %v, want ErrInvalidMTU", err)
	}
	longName := strings.Repeat("a", wintun.AdapterNameMax+1)
	if _, err := Open(Config{Name: longName}); err == nil {
		t.Fatal("overlong adapter name was accepted")
	} else if !strings.Contains(err.Error(), "longer than") {
		t.Fatalf("overlong name error = %v, want a length error", err)
	}
}
