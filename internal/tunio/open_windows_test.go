//go:build windows

package tunio

import (
	"encoding/binary"
	"errors"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wintun"
)

func TestWintunRequestedGUIDLayout(t *testing.T) {
	const name = "tun-cake0"
	b := wintunAdapterGUID(name)
	g := wintunRequestedGUID(name)
	if g == nil {
		t.Fatal("wintunRequestedGUID returned nil")
	}
	if got, want := g.Data1, binary.LittleEndian.Uint32(b[0:4]); got != want {
		t.Fatalf("Data1 = %#x, want %#x", got, want)
	}
	if got, want := g.Data2, binary.LittleEndian.Uint16(b[4:6]); got != want {
		t.Fatalf("Data2 = %#x, want %#x", got, want)
	}
	if got, want := g.Data3, binary.LittleEndian.Uint16(b[6:8]); got != want {
		t.Fatalf("Data3 = %#x, want %#x", got, want)
	}
	wantData4 := [8]byte{b[8], b[9], b[10], b[11], b[12], b[13], b[14], b[15]}
	if g.Data4 != wantData4 {
		t.Fatalf("Data4 = %x, want %x", g.Data4, wantData4)
	}
}

// TestWintunRequestedGUIDKnownLayout pins the exact Windows GUID fields for the
// default adapter name. The byte order is easy to regress: an RFC 4122 UUID
// string is big-endian, while GUID.Data1/Data2/Data3 are little-endian.
func TestWintunRequestedGUIDKnownLayout(t *testing.T) {
	want := windows.GUID{
		Data1: 0x0bfa41eb,
		Data2: 0x168b,
		Data3: 0x54e9,
		Data4: [8]byte{0x8f, 0x8f, 0xf8, 0xd7, 0x1f, 0x52, 0x8b, 0x11},
	}
	got := wintunRequestedGUID("tun-cake0")
	if got == nil {
		t.Fatal("wintunRequestedGUID returned nil")
	}
	if *got != want {
		t.Fatalf("wintunRequestedGUID(tun-cake0) = %#v, want %#v", *got, want)
	}
	// The Windows adapter name is case-insensitive, so the GUID passed to
	// CreateAdapter must be too.
	if folded := wintunRequestedGUID("TUN-CAKE0"); *folded != want {
		t.Fatalf("wintunRequestedGUID(TUN-CAKE0) = %#v, want %#v", *folded, want)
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
