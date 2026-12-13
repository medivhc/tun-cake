package tunio

import (
	"crypto/sha1"
	"strings"
)

// wintunAdapterNamespace is a fixed RFC 4122 namespace for tun-cake Wintun
// adapter GUIDs. It is the standard DNS namespace plus a tun-cake prefix in
// the hashed name; the exact value is pinned by TestWintunAdapterGUIDKnownValue
// so an adapter keeps the same Windows network profile across restarts,
// upgrades and rollbacks (issue #10 W-S3/W-S8).
var wintunAdapterNamespace = [16]byte{
	0x6b, 0xa7, 0xb8, 0x10, 0x9d, 0xad, 0x11, 0xd1,
	0x80, 0xb4, 0x00, 0xc0, 0x4f, 0xd4, 0x30, 0xc8,
}

// wintunAdapterGUID derives a deterministic RFC 4122 version-5 UUID from the
// adapter name. Wintun uses requestedGUID for NLA/network-profile identity;
// passing nil makes Windows choose a random GUID, which creates a new profile
// every time the adapter is recreated on upgrade or rollback.
//
// Windows adapter names are case-insensitive, so the name is folded before
// hashing. A config that only changes the adapter-name casing keeps the same
// network profile instead of silently creating a second NLA entry.
func wintunAdapterGUID(name string) [16]byte {
	h := sha1.New()
	// Hash the namespace, a tun-cake domain separator and the adapter name.
	// The separator prevents collisions with arbitrary DNS names while the
	// namespace keeps the result inside tun-cake's own UUID space.
	_, _ = h.Write(wintunAdapterNamespace[:])
	_, _ = h.Write([]byte("tun-cake/wintun/adapter:"))
	_, _ = h.Write([]byte(strings.ToLower(name)))

	var b [16]byte
	copy(b[:], h.Sum(nil))
	b[6] = (b[6] & 0x0f) | 0x50 // version 5 (name-based, SHA-1)
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant
	return b
}
