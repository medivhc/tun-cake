package tunio

import "testing"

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
