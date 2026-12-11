package classify

import (
	"encoding/binary"
	"hash/maphash"
	"net/netip"
)

// Hasher produces the three hashes CAKE needs (design §4.2 item 5). Production
// uses maphash with a per-process random seed; tests can inject a fixed hasher
// through NewWithHasher.
//
// SrcHost and DstHost are deliberately not interchangeable: like
// flow_hash_from_keys() on host_keys, they hash a structure with one address
// zeroed, so the same address hashes differently in the source and destination
// positions.
type Hasher interface {
	Flow(FlowKey) uint32
	SrcHost(FlowKey) uint32
	DstHost(FlowKey) uint32
}

// NewHasher returns a hasher for the configured seed. A zero seed asks for a
// fresh random seed (the production default); a non-zero seed is deterministic
// so tests and reproducible runs can pin it.
func NewHasher(seed uint64) Hasher {
	if seed == 0 {
		return &mapHasher{seed: maphash.MakeSeed()}
	}
	return &fixedHasher{seed: seed}
}

// mapHasher is the production hasher. maphash is collision-resistant against
// adversarial packets because its seed is chosen by the runtime.
type mapHasher struct {
	seed maphash.Seed
}

func (h *mapHasher) Flow(k FlowKey) uint32 {
	b, n := encodeFlow(k)
	return uint32(maphash.Bytes(h.seed, b[:n]))
}
func (h *mapHasher) SrcHost(k FlowKey) uint32 {
	b, n := encodeHost(k.Src, [16]byte{})
	return uint32(maphash.Bytes(h.seed, b[:n]))
}
func (h *mapHasher) DstHost(k FlowKey) uint32 {
	b, n := encodeHost([16]byte{}, k.Dst)
	return uint32(maphash.Bytes(h.seed, b[:n]))
}

// fixedHasher is used when Config.Seed is pinned. It is a simple 64-bit mix,
// not a cryptographic hash; tests only require determinism and a reasonable
// avalanche, not a specific algorithm.
type fixedHasher struct {
	seed uint64
}

func (h *fixedHasher) Flow(k FlowKey) uint32 {
	b, n := encodeFlow(k)
	return h.sum(b[:n])
}

func (h *fixedHasher) SrcHost(k FlowKey) uint32 {
	b, n := encodeHost(k.Src, [16]byte{})
	return h.sum(b[:n])
}

func (h *fixedHasher) DstHost(k FlowKey) uint32 {
	b, n := encodeHost([16]byte{}, k.Dst)
	return h.sum(b[:n])
}

func (h *fixedHasher) sum(b []byte) uint32 {
	x := h.seed ^ 0x9e3779b97f4a7c15 ^ uint64(len(b))<<32
	for _, c := range b {
		x ^= uint64(c)
		x *= 0x100000001b3
		x ^= x >> 29
	}
	x ^= x >> 33
	x *= 0xff51afd7ed558ccd
	x ^= x >> 33
	return uint32(x)
}

// encodeFlow serializes proto | addrlen | src | dst | sport | dport. The
// direction is preserved: src and dst are never swapped or sorted.
//
// It returns the backing array by value together with the used length so the
// caller can pass b[:n] to maphash without the array escaping to the heap. This
// keeps the per-packet hash path allocation-free (W-15).
func encodeFlow(k FlowKey) ([38]byte, int) {
	var b [38]byte
	b[0] = k.Proto

	n := 2
	if isIPv4(k.Src) || isIPv4(k.Dst) {
		b[1] = 4
		src := k.Src
		dst := k.Dst
		if isIPv4(src) {
			src = v4AsMapped(src)
		}
		if isIPv4(dst) {
			dst = v4AsMapped(dst)
		}
		copy(b[n:n+4], src[12:16])
		copy(b[n+4:n+8], dst[12:16])
		n += 8
	} else {
		b[1] = 6
		copy(b[n:n+16], k.Src[:])
		copy(b[n+16:n+32], k.Dst[:])
		n += 32
	}
	binary.BigEndian.PutUint16(b[n:n+2], k.SPort)
	binary.BigEndian.PutUint16(b[n+2:n+4], k.DPort)
	return b, n + 4
}

// encodeHost serializes addrlen | src | dst. Callers zero exactly one address,
// matching the kernel's host_keys treatment (ports/proto/flow label excluded).
// Like encodeFlow it returns the array by value to stay on the stack.
func encodeHost(src, dst [16]byte) ([33]byte, int) {
	var b [33]byte
	if isIPv4(src) || isIPv4(dst) {
		b[0] = 4
		s, d := src, dst
		if isIPv4(s) {
			s = v4AsMapped(s)
		}
		if isIPv4(d) {
			d = v4AsMapped(d)
		}
		copy(b[1:5], s[12:16])
		copy(b[5:9], d[12:16])
		return b, 9
	}
	b[0] = 6
	copy(b[1:17], src[:])
	copy(b[17:33], dst[:])
	return b, 33
}

func isIPv4(a [16]byte) bool {
	return netip.AddrFrom16(a).Is4In6()
}

// v4AsMapped normalizes a 4-byte address stored in the first bytes of a
// 16-byte slot to its IPv4-mapped form, so raw test keys and netip v4 addresses
// hash identically.
func v4AsMapped(a [16]byte) [16]byte {
	var out [16]byte
	out[10], out[11] = 0xff, 0xff
	copy(out[12:16], a[12:16])
	return out
}
