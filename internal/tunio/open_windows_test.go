//go:build windows

package tunio

import (
	"errors"
	"strings"
	"testing"

	"golang.zx2c4.com/wintun"
)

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
