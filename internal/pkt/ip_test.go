package pkt_test

import (
	"encoding/binary"
	"net/netip"
	"testing"

	"github.com/medivhc/tun-cake/internal/pkt"
)

func ipv6UDP(dscp, ecn byte, payloadLen int) []byte {
	p := make([]byte, 48)
	tc := dscp<<2 | ecn
	p[0] = 0x60 | tc>>4
	p[1] = tc << 4 // low TC nibble; flow label remains zero
	binary.BigEndian.PutUint16(p[4:6], uint16(payloadLen))
	p[6] = 17
	p[7] = 64
	src := netip.MustParseAddr("2001:db8::1").As16()
	dst := netip.MustParseAddr("2001:db8::2").As16()
	copy(p[8:24], src[:])
	copy(p[24:40], dst[:])
	binary.BigEndian.PutUint16(p[40:42], 5353)
	binary.BigEndian.PutUint16(p[42:44], 53)
	binary.BigEndian.PutUint16(p[44:46], 8)
	return p
}

func TestParseIPv6Minimal(t *testing.T) {
	b := &pkt.Buffer{}
	b.SetData(ipv6UDP(46, 2, 8))
	if err := b.Parse(); err != nil {
		t.Fatal(err)
	}
	if b.Info.IPVersion != 6 || b.Info.Proto != 17 {
		t.Fatalf("info = %+v", b.Info)
	}
	if b.Info.DSCP != 46 || b.Info.ECN != 2 {
		t.Fatalf("dscp/ecn = %d/%d", b.Info.DSCP, b.Info.ECN)
	}
	if !b.Info.HasPorts || b.Info.SPort != 5353 || b.Info.DPort != 53 {
		t.Fatalf("ports = %+v", b.Info)
	}
	if b.Info.L4Len != 8 {
		t.Fatalf("L4Len = %d, want payload length 8", b.Info.L4Len)
	}
	if !b.CanMarkECN() || !b.SetCE() {
		t.Fatal("IPv6 ECT should be markable")
	}
	if got := (b.Bytes()[0]&0x0f)<<4 | b.Bytes()[1]>>4; got&0x03 != 3 {
		t.Fatalf("IPv6 CE not set: %#x", got)
	}
}

func TestParseIPv6TruncatedPayload(t *testing.T) {
	p := ipv6UDP(0, 0, 100)
	b := &pkt.Buffer{}
	b.SetData(p)
	if err := b.Parse(); err == nil {
		t.Fatal("expected truncated IPv6 payload error")
	}
}

func TestParseIPv4Options(t *testing.T) {
	p := make([]byte, 24+20)
	p[0] = 0x46 // version 4, IHL 6
	binary.BigEndian.PutUint16(p[2:4], uint16(len(p)))
	p[9] = 6
	copy(p[12:16], []byte{10, 0, 0, 1})
	copy(p[16:20], []byte{10, 0, 0, 2})
	binary.BigEndian.PutUint16(p[24:26], 1234)
	binary.BigEndian.PutUint16(p[26:28], 80)
	p[36] = 0x50 // TCP data offset at L4Off+12
	b := &pkt.Buffer{}
	b.SetData(p)
	if err := b.Parse(); err != nil {
		t.Fatal(err)
	}
	if b.Info.L4Off != 24 || b.Info.SPort != 1234 || b.Info.DPort != 80 {
		t.Fatalf("info = %+v", b.Info)
	}
}

func TestParseNonFirstFragmentIsPortless(t *testing.T) {
	p := ipv4TCP(0, 0)
	binary.BigEndian.PutUint16(p[6:8], 1) // fragment offset 1
	b := &pkt.Buffer{}
	b.SetData(p)
	if err := b.Parse(); err != nil {
		t.Fatal(err)
	}
	if b.Info.HasPorts || b.Info.TCP != nil {
		t.Fatalf("fragment parsed as transport: %+v", b.Info)
	}
}

func TestParseIPv4TruncatedTotalLength(t *testing.T) {
	p := ipv4TCP(0, 0)
	binary.BigEndian.PutUint16(p[2:4], uint16(len(p)+20))
	b := &pkt.Buffer{}
	b.SetData(p)
	if err := b.Parse(); err == nil {
		t.Fatal("expected total-length error")
	}
}
