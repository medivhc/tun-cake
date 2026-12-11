package pkt_test

import (
	"encoding/binary"
	"testing"

	"github.com/medivhc/tun-cake/internal/pkt"
)

func ipv4TCP(dscp, ecn byte) []byte {
	p := make([]byte, 40)
	p[0] = 0x45
	p[1] = dscp<<2 | ecn
	binary.BigEndian.PutUint16(p[2:4], uint16(len(p)))
	p[8] = 64
	p[9] = 6
	copy(p[12:16], []byte{10, 0, 0, 1})
	copy(p[16:20], []byte{10, 0, 0, 2})
	binary.BigEndian.PutUint16(p[20:22], 1234)
	binary.BigEndian.PutUint16(p[22:24], 80)
	p[32] = 0x50 // data offset 5
	return p
}

func TestParseECNAndDSCP(t *testing.T) {
	b := &pkt.Buffer{}
	b.SetData(ipv4TCP(46, 2)) // EF, ECT(0)
	if err := b.Parse(); err != nil {
		t.Fatal(err)
	}
	if b.Info.IPVersion != 4 || b.Info.Proto != 6 {
		t.Fatalf("bad info: %+v", b.Info)
	}
	if b.Info.DSCP != 46 || b.Info.ECN != 2 {
		t.Fatalf("dscp/ecn = %d/%d", b.Info.DSCP, b.Info.ECN)
	}
	if !b.Info.HasPorts || b.Info.SPort != 1234 || b.Info.DPort != 80 {
		t.Fatalf("ports: %+v", b.Info)
	}
	if !b.CanMarkECN() {
		t.Fatal("ECT(0) must be markable")
	}
	if !b.SetCE() {
		t.Fatal("SetCE failed")
	}
	if got := b.Bytes()[1] & 0x03; got != 3 {
		t.Fatalf("CE = %d, want 3", got)
	}
}

func TestCanMarkECNRejectsNotECT(t *testing.T) {
	b := &pkt.Buffer{}
	b.SetData(ipv4TCP(0, 0))
	if err := b.Parse(); err != nil {
		t.Fatal(err)
	}
	if b.CanMarkECN() {
		t.Fatal("Not-ECT must not be markable")
	}
	if b.SetCE() {
		t.Fatal("SetCE must fail for Not-ECT")
	}
}

func TestClearDSCPPreservesECN(t *testing.T) {
	b := &pkt.Buffer{}
	b.SetData(ipv4TCP(46, 2))
	if err := b.Parse(); err != nil {
		t.Fatal(err)
	}
	if !b.ClearDSCP() {
		t.Fatal("ClearDSCP failed")
	}
	if got := b.Bytes()[1]; got != 2 {
		t.Fatalf("TOS = %#x, want ECN-only 0x2", got)
	}
}

func TestPoolRecyclesAndResets(t *testing.T) {
	p := pkt.NewPool(128)
	b := p.Get()
	if len(b.Data) != 128 || b.Len != 0 {
		t.Fatalf("bad fresh buffer: len(data)=%d len=%d", len(b.Data), b.Len)
	}
	b.SetData(ipv4TCP(0, 0))
	p.Put(b)
	b = p.Get()
	if b.Len != 0 || b.Info.Parsed {
		t.Fatalf("buffer not reset: len=%d parsed=%v", b.Len, b.Info.Parsed)
	}
}

func TestRecycleReturnsToPool(t *testing.T) {
	p := pkt.NewPool(128)
	b := p.Get()
	b.SetData(ipv4TCP(0, 0))
	b.Recycle()
	if got := p.Get(); got.Len != 0 || got.Info.Parsed {
		t.Fatalf("recycled buffer not reset: len=%d parsed=%v", got.Len, got.Info.Parsed)
	}

	// Buffers created outside a pool (tests, synthetic harness) are a no-op.
	var raw pkt.Buffer
	raw.Recycle()
}

func TestParseMalformed(t *testing.T) {
	b := &pkt.Buffer{}
	b.SetData([]byte{0x45, 0})
	if err := b.Parse(); err == nil {
		t.Fatal("expected malformed error")
	}
}
