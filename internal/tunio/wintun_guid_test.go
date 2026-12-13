package tunio

import (
	"fmt"
	"strings"
	"testing"
)

// TestWintunAdapterGUIDDeterministic pins the adapter identity contract: the
// same adapter name always maps to the same GUID, different names do not
// collide, and the result is a valid RFC 4122 version-5 UUID.
func TestWintunAdapterGUIDDeterministic(t *testing.T) {
	first := wintunAdapterGUID("tun-cake0")
	second := wintunAdapterGUID("tun-cake0")
	if first != second {
		t.Fatalf("same adapter name produced different GUIDs: %x != %x", first, second)
	}
	if first == wintunAdapterGUID("tun-cake1") {
		t.Fatal("different adapter names produced the same GUID")
	}
	if first != wintunAdapterGUID("Tun-Cake0") {
		t.Fatal("adapter-name casing changed the GUID (Windows names are case-insensitive)")
	}
	if first == ([16]byte{}) {
		t.Fatal("adapter GUID is all zero")
	}
	if got := first[6] >> 4; got != 5 {
		t.Fatalf("GUID version = %d, want 5", got)
	}
	if got := first[8] >> 6; got != 2 {
		t.Fatalf("GUID variant bits = %d, want RFC 4122 (2)", got)
	}
}

// TestWintunAdapterGUIDKnownValue prevents an accidental namespace/name change
// from silently creating a new Windows network profile on upgrade.
func TestWintunAdapterGUIDKnownValue(t *testing.T) {
	want := [16]byte{
		0xeb, 0x41, 0xfa, 0x0b, 0x16, 0x8b, 0x54, 0xe9,
		0x8f, 0x8f, 0xf8, 0xd7, 0x1f, 0x52, 0x8b, 0x11,
	}
	if got := wintunAdapterGUID("tun-cake0"); got != want {
		t.Fatalf("wintunAdapterGUID(tun-cake0) = %x, want %x", got, want)
	}
}

// TestWintunAdapterGUIDCaseFoldingBoundaries widens the case-insensitive
// identity check beyond a single mixed-case sample. Windows adapter names are
// UTF-16 and case-insensitive, so only changing the casing must not create a
// second NLA/network profile.
func TestWintunAdapterGUIDCaseFoldingBoundaries(t *testing.T) {
	want := wintunAdapterGUID("tun-cake0")
	for _, name := range []string{
		"tun-cake0",
		"Tun-Cake0",
		"TUN-CAKE0",
		"tUn-CaKe0",
	} {
		if got := wintunAdapterGUID(name); got != want {
			t.Errorf("wintunAdapterGUID(%q) = %x, want %x (case fold)", name, got, want)
		}
	}

	// strings.ToLower is Unicode-aware; exercise a non-ASCII uppercase letter
	// so an ASCII-only fold cannot silently pass this boundary.
	if got, upper := wintunAdapterGUID("TÜN-CAKE0"), wintunAdapterGUID("tün-cake0"); got != upper {
		t.Errorf("Unicode case fold mismatch: %x != %x", got, upper)
	}

	// Guard against folding too much: a longer name is a different adapter.
	if wintunAdapterGUID("tun-cake0") == wintunAdapterGUID("tun-cake00") {
		t.Error("tun-cake0 and tun-cake00 collide; name folding is not exact")
	}
}

// TestWintunAdapterGUIDNearNamesDoNotCollide covers names that differ by one
// character, hyphenation or the empty string. A collision here would make two
// adapters share a Windows network profile.
func TestWintunAdapterGUIDNearNamesDoNotCollide(t *testing.T) {
	names := []string{
		"",
		"tun-cake",
		"tun-cake0",
		"tun-cake1",
		"tun-cake00",
		"tun-cake-0",
		"tuncake0",
		"tun_cake0",
	}
	seen := make(map[[16]byte]string, len(names))
	for _, name := range names {
		guid := wintunAdapterGUID(name)
		if other, ok := seen[guid]; ok {
			t.Errorf("adapter names %q and %q share GUID %x", other, name, guid)
			continue
		}
		seen[guid] = name
	}
	if wintunAdapterGUID("") == wintunAdapterGUID("tun-cake0") {
		t.Error("the empty name aliases the default adapter name")
	}
}

// TestWintunAdapterGUIDVersionAndVariant checks the RFC 4122 bits for every
// boundary input, including the empty name and a name at Wintun's 128-character
// adapter-name limit. The version/variant nibbles must be exact, not just
// non-zero.
func TestWintunAdapterGUIDVersionAndVariant(t *testing.T) {
	names := []string{
		"",
		"tun-cake0",
		"Tun-Cake0",
		"tün-cake0",
		strings.Repeat("a", 128),
	}
	for _, name := range names {
		guid := wintunAdapterGUID(name)
		if guid == ([16]byte{}) {
			t.Errorf("wintunAdapterGUID(%q) is all zero", name)
			continue
		}
		if got := guid[6] & 0xf0; got != 0x50 {
			t.Errorf("wintunAdapterGUID(%q) version nibble = %#x, want 0x50", name, got)
		}
		if got := guid[8] & 0xc0; got != 0x80 {
			t.Errorf("wintunAdapterGUID(%q) variant bits = %#x, want 0x80 (RFC 4122)", name, got)
		}
	}
}

// TestWintunAdapterGUIDCanonicalString pins the RFC 4122 text form for the
// default and empty names. The default vector is the one Windows stores as the
// adapter GUID; the empty-name vector proves the namespace/domain separator is
// applied even when the name has no bytes.
func TestWintunAdapterGUIDCanonicalString(t *testing.T) {
	cases := map[string]string{
		"tun-cake0": "eb41fa0b-168b-54e9-8f8f-f8d71f528b11",
		"":          "ffb50fe7-4c05-5612-85c7-f64a6ae91be8",
	}
	for name, want := range cases {
		if got := formatWintunAdapterGUID(wintunAdapterGUID(name)); got != want {
			t.Errorf("wintunAdapterGUID(%q) = %s, want %s", name, got, want)
		}
	}
}

// formatWintunAdapterGUID renders the platform-neutral UUID bytes in the
// canonical 8-4-4-4-12 RFC 4122 form used by Windows tools and docs.
func formatWintunAdapterGUID(b [16]byte) string {
	return fmt.Sprintf("%02x%02x%02x%02x-%02x%02x-%02x%02x-%02x%02x-%02x%02x%02x%02x%02x%02x",
		b[0], b[1], b[2], b[3], b[4], b[5], b[6], b[7],
		b[8], b[9], b[10], b[11], b[12], b[13], b[14], b[15])
}
