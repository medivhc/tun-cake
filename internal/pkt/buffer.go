// Package pkt contains the pooled packet buffer and its IP/TCP accessors.
package pkt

import (
	"encoding/binary"
	"errors"
	"net/netip"

	"github.com/medivhc/tun-cake/internal/clock"
)

// ErrMalformed is returned for truncated or unsupported packets. Callers must
// treat it as a classify drop, never as a reason to panic.
var ErrMalformed = errors.New("pkt: malformed packet")

// Meta carries out-of-band information from the TUN/read layer.
type Meta struct {
	FwMark   uint32
	Priority uint32 // skb->priority analogue
	Segments uint16 // 1 unless IFF_VNET_HDR/GSO is enabled
}

// Info is the parsed view of a packet. It is filled by Parse and reused by the
// classifier; fields are zero when they do not apply.
type Info struct {
	Parsed    bool
	IPVersion uint8 // 4 or 6
	Proto     uint8
	Src, Dst  netip.Addr
	SPort     uint16
	DPort     uint16
	HasPorts  bool
	DSCP      uint8
	ECN       uint8 // 0..3
	TCP       TCPInfo
	HasTCP    bool // TCP is valid when true
	L4Off     int
	L4Len     int
}

// TCPInfo is the subset of the TCP header needed by classify/ackfilter.
type TCPInfo struct {
	Flags   uint16 // host-order flags (FIN..URG)
	Seq     uint32
	Ack     uint32
	HdrLen  int
	OptsOff int
	OptsLen int
}

// Buffer is a pooled packet. Valid packet bytes are Data[:Len]; Data may have
// spare capacity for the next read. Ownership moves to the queue on a
// successful Enqueue and returns to the Pool after write/drop.
type Buffer struct {
	Data        []byte
	Len         int
	AdjustedLen int // billable length after overhead/MPU/ATM
	EnqueueTS   clock.Timestamp
	Meta        Meta
	Info        Info

	next *Buffer // intrusive FIFO link, owned by flowset
	pool *Pool
}

// Bytes returns the valid packet bytes.
func (b *Buffer) Bytes() []byte { return b.Data[:b.Len] }

// Recycle returns the buffer to the pool it was obtained from. It is a no-op
// for buffers created outside a pool (tests, synthetic harnesses). Dropped
// packets (AQM or ACK filter) must be recycled to avoid churning the pool.
func (b *Buffer) Recycle() {
	if b != nil && b.pool != nil {
		b.pool.Put(b)
	}
}

// SetData copies p into the buffer and resets parsed state. It is a test/helper
// convenience; the TUN read path writes Data directly and sets Len.
func (b *Buffer) SetData(p []byte) {
	if cap(b.Data) < len(p) {
		b.Data = make([]byte, len(p))
	}
	b.Data = b.Data[:len(p)]
	copy(b.Data, p)
	b.Len = len(p)
	b.Info = Info{}
	b.AdjustedLen = 0
}

// Next returns the intrusive FIFO link. Only flowset may use it.
func (b *Buffer) Next() *Buffer { return b.next }

// SetNext sets the intrusive FIFO link. Only flowset may use it.
func (b *Buffer) SetNext(n *Buffer) { b.next = n }

// EnqueueTime returns the enqueue timestamp.
func (b *Buffer) EnqueueTime() clock.Timestamp { return b.EnqueueTS }

// Parse fills Info from the IP header. IPv6 extension headers are intentionally
// not followed in the MVP; such packets are treated as portless. Non-first IP
// fragments are also treated as portless because their L4 header is absent.
func (b *Buffer) Parse() error {
	if b == nil || b.Len < 1 || len(b.Data) < b.Len {
		return ErrMalformed
	}
	b.Info = Info{}
	p := b.Data[:b.Len]
	info := Info{Parsed: true}
	transportable := true

	switch p[0] >> 4 {
	case 4:
		if len(p) < 20 {
			return ErrMalformed
		}
		ihl := int(p[0]&0x0f) * 4
		if ihl < 20 || ihl > len(p) {
			return ErrMalformed
		}
		total := int(binary.BigEndian.Uint16(p[2:4]))
		if total != 0 {
			if total < ihl || total > len(p) {
				return ErrMalformed
			}
			p = p[:total]
		}
		frag := binary.BigEndian.Uint16(p[6:8])
		transportable = frag&0x1fff == 0 // offset != 0 means non-first fragment

		info.IPVersion = 4
		info.Proto = p[9]
		info.DSCP = p[1] >> 2
		info.ECN = p[1] & 0x03
		var src, dst [4]byte
		copy(src[:], p[12:16])
		copy(dst[:], p[16:20])
		info.Src = netip.AddrFrom4(src)
		info.Dst = netip.AddrFrom4(dst)
		info.L4Off = ihl

	case 6:
		if len(p) < 40 {
			return ErrMalformed
		}
		plen := int(binary.BigEndian.Uint16(p[4:6]))
		if plen != 0 {
			if 40+plen > len(p) {
				return ErrMalformed
			}
			p = p[:40+plen]
		}
		tc := (p[0]&0x0f)<<4 | p[1]>>4
		info.IPVersion = 6
		info.Proto = p[6]
		info.DSCP = tc >> 2
		info.ECN = tc & 0x03
		var src, dst [16]byte
		copy(src[:], p[8:24])
		copy(dst[:], p[24:40])
		info.Src = netip.AddrFrom16(src)
		info.Dst = netip.AddrFrom16(dst)
		info.L4Off = 40

	default:
		return ErrMalformed
	}

	info.L4Len = len(p) - info.L4Off
	if transportable && (info.Proto == 6 || info.Proto == 17) && info.L4Len >= 4 {
		info.HasPorts = true
		info.SPort = binary.BigEndian.Uint16(p[info.L4Off : info.L4Off+2])
		info.DPort = binary.BigEndian.Uint16(p[info.L4Off+2 : info.L4Off+4])
	}
	if transportable && info.Proto == 6 && info.L4Len >= 20 {
		t := &info.TCP
		t.HdrLen = int(p[info.L4Off+12]>>4) * 4
		if t.HdrLen < 20 || t.HdrLen > info.L4Len {
			return ErrMalformed
		}
		t.Seq = binary.BigEndian.Uint32(p[info.L4Off+4 : info.L4Off+8])
		t.Ack = binary.BigEndian.Uint32(p[info.L4Off+8 : info.L4Off+12])
		t.Flags = uint16(p[info.L4Off+13]) | uint16(p[info.L4Off+12]&1)<<8
		t.OptsOff = info.L4Off + 20
		t.OptsLen = t.HdrLen - 20
		info.HasTCP = true
	}

	b.Info = info
	return nil
}

// CanMarkECN reports whether SetCE would succeed: ECT(0), ECT(1) and CE all
// qualify (CE is idempotent). Not-ECT and malformed packets return false.
func (b *Buffer) CanMarkECN() bool {
	_, ecn, ok := b.ecn()
	return ok && ecn != 0
}

// SetCE sets the CE codepoint. IPv4 checksums are recomputed; IPv6 has no
// header checksum. It returns false for Not-ECT or malformed packets.
func (b *Buffer) SetCE() bool {
	version, ecn, ok := b.ecn()
	if !ok || ecn == 0 {
		return false
	}
	if ecn == 3 {
		return true
	}
	p := b.Data[:b.Len]
	switch version {
	case 4:
		p[1] = (p[1] &^ 0x03) | 0x03
		b.recalcIPv4Checksum(int(p[0]&0x0f) * 4)
	case 6:
		tc := (p[0]&0x0f)<<4 | p[1]>>4
		setIPv6TC(p, (tc&^0x03)|0x03)
	}
	if b.Info.Parsed {
		b.Info.ECN = 3
	}
	return true
}

// ClearDSCP zeroes the DSCP field while preserving ECN (CAKE "wash"). It
// returns false for malformed packets. Classification must still use the
// original DSCP returned by the caller's parse step.
func (b *Buffer) ClearDSCP() bool {
	version, _, ok := b.ecn()
	if !ok {
		return false
	}
	p := b.Data[:b.Len]
	switch version {
	case 4:
		p[1] &= 0x03
		b.recalcIPv4Checksum(int(p[0]&0x0f) * 4)
	case 6:
		tc := (p[0]&0x0f)<<4 | p[1]>>4
		setIPv6TC(p, tc&0x03)
	}
	if b.Info.Parsed {
		b.Info.DSCP = 0
	}
	return true
}

func (b *Buffer) ecn() (version uint8, ecn uint8, ok bool) {
	if b == nil || b.Len < 1 || len(b.Data) < b.Len {
		return 0, 0, false
	}
	p := b.Data[:b.Len]
	switch p[0] >> 4 {
	case 4:
		if len(p) < 20 || int(p[0]&0x0f)*4 > len(p) {
			return 0, 0, false
		}
		return 4, p[1] & 0x03, true
	case 6:
		if len(p) < 40 {
			return 0, 0, false
		}
		tc := (p[0]&0x0f)<<4 | p[1]>>4
		return 6, tc & 0x03, true
	default:
		return 0, 0, false
	}
}

func setIPv6TC(p []byte, tc uint8) {
	p[0] = (p[0] & 0xf0) | (tc >> 4)
	p[1] = (tc << 4) | (p[1] & 0x0f)
}

func (b *Buffer) recalcIPv4Checksum(ihl int) {
	if ihl < 20 || ihl > b.Len {
		return
	}
	p := b.Data[:ihl]
	p[10], p[11] = 0, 0
	var sum uint32
	for i := 0; i+1 < ihl; i += 2 {
		sum += uint32(binary.BigEndian.Uint16(p[i : i+2]))
	}
	if ihl&1 != 0 {
		sum += uint32(p[ihl-1]) << 8
	}
	for sum>>16 != 0 {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	binary.BigEndian.PutUint16(p[10:12], ^uint16(sum))
}
