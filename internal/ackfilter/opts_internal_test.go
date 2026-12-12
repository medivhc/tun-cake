package ackfilter

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/pkt"
)

// optBuf builds a buffer whose only interesting contents are a TCP option area
// at offset zero. parseOpts only reads Data[OptsOff:OptsOff+OptsLen].
func optBuf(opts []byte, off, length int) *pkt.Buffer {
	b := &pkt.Buffer{}
	b.SetData(opts)
	b.Info.TCP = pkt.TCPInfo{OptsOff: off, OptsLen: length, Ack: 100}
	b.Info.HasTCP = true
	return b
}

func TestParseOptsRejectsNilAndBadHeaders(t *testing.T) {
	if o := parseOpts(nil); o.valid || o.known {
		t.Fatalf("nil buffer = %+v", o)
	}
	b := &pkt.Buffer{}
	if o := parseOpts(b); o.valid || o.known {
		t.Fatalf("missing TCP info = %+v", o)
	}
	if o := parseOpts(optBuf([]byte{1, 2}, 0, 3)); o.valid || o.known {
		t.Fatalf("out-of-range options = %+v", o)
	}
	if o := parseOpts(optBuf([]byte{1, 2}, -1, 1)); o.valid || o.known {
		t.Fatalf("negative offset = %+v", o)
	}
	if o := parseOpts(optBuf([]byte{1, 2}, 0, -1)); o.valid || o.known {
		t.Fatalf("negative length = %+v", o)
	}
}

func TestParseOptsEOLAndNOP(t *testing.T) {
	o := parseOpts(optBuf([]byte{tcpOptNOP, tcpOptEOL, 0xff, 0xff}, 0, 4))
	if !o.valid || !o.known || o.ack != 100 {
		t.Fatalf("nop/eol = %+v", o)
	}
	if o.hasTS || o.hasSACK || len(o.sacks) != 0 {
		t.Fatalf("nop/eol parsed options: %+v", o)
	}
}

func TestParseOptsTruncatedAndInvalidLengths(t *testing.T) {
	// Kind with no length byte.
	if o := parseOpts(optBuf([]byte{tcpOptMSS}, 0, 1)); o.valid || o.known {
		t.Fatalf("missing length = %+v", o)
	}
	// Length smaller than the 2-byte header.
	if o := parseOpts(optBuf([]byte{tcpOptMSS, 1}, 0, 2)); o.valid || o.known {
		t.Fatalf("short length = %+v", o)
	}
	// Length larger than the option area.
	if o := parseOpts(optBuf([]byte{tcpOptMSS, 4, 0x05, 0xb4}, 0, 3)); o.valid || o.known {
		t.Fatalf("overlong option = %+v", o)
	}
}

func TestParseOptsTimestamps(t *testing.T) {
	opts := []byte{tcpOptTS, 10, 0, 0, 0, 1, 0, 0, 0, 2, 0, 0}
	o := parseOpts(optBuf(opts, 0, len(opts)))
	if !o.valid || !o.known || !o.hasTS {
		t.Fatalf("valid TS = %+v", o)
	}
	if o.tsVal != 1 || o.tsECR != 2 {
		t.Fatalf("TS values = %d/%d", o.tsVal, o.tsECR)
	}

	bad := []byte{tcpOptTS, 8, 0, 0, 0, 1, 0, 0}
	if o := parseOpts(optBuf(bad, 0, len(bad))); o.valid || o.known {
		t.Fatalf("short TS = %+v", o)
	}
}

func TestParseOptsSACK(t *testing.T) {
	opts := []byte{
		tcpOptSACK, 18,
		0, 0, 0, 10, 0, 0, 0, 20,
		0, 0, 0, 30, 0, 0, 0, 40,
	}
	o := parseOpts(optBuf(opts, 0, len(opts)))
	if !o.valid || !o.known || !o.hasSACK || len(o.sacks) != 2 {
		t.Fatalf("valid SACK = %+v", o)
	}
	if o.sacks[0] != (sackBlock{10, 20}) || o.sacks[1] != (sackBlock{30, 40}) {
		t.Fatalf("SACK blocks = %+v", o.sacks)
	}

	// A SACK option length that is not 2 (mod 8) is structurally invalid.
	bad := []byte{tcpOptSACK, 12, 0, 0, 0, 10, 0, 0, 0, 20, 0, 0}
	if o := parseOpts(optBuf(bad, 0, len(bad))); o.valid || o.known {
		t.Fatalf("bad SACK length = %+v", o)
	}
}

func TestParseOptsKnownFlagsAndMD5(t *testing.T) {
	// MD5 is tolerated and does not affect eligibility.
	o := parseOpts(optBuf([]byte{tcpOptMD5, 18, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, 0, 18))
	if !o.valid || !o.known {
		t.Fatalf("MD5 option = %+v", o)
	}
	for _, kind := range []byte{tcpOptMSS, tcpOptWScale, tcpOptSACKOK, tcpOptFastOpen, tcpOptExp, 0x7f} {
		opts := []byte{kind, 4, 0, 0}
		o := parseOpts(optBuf(opts, 0, len(opts)))
		if o.known {
			t.Errorf("option %d marked known", kind)
		}
	}
}

func TestCompareSACKMatrix(t *testing.T) {
	valid := opts{valid: true}
	invalid := opts{}
	cases := []struct {
		name string
		a, b opts
		want int
	}{
		{"invalid a", invalid, valid, -1},
		{"invalid b and a has SACK", opts{valid: true, hasSACK: true}, invalid, -1},
		{"invalid b without SACK", valid, invalid, 0},
		{"a SACK only", opts{valid: true, hasSACK: true}, valid, -1},
		{"b SACK only", valid, opts{valid: true, hasSACK: true}, 1},
		{"neither SACK", valid, valid, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := compareSACK(tc.a, tc.b); got != tc.want {
				t.Fatalf("compareSACK = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestCompareSACKBlocks(t *testing.T) {
	a := []sackBlock{{start: 100, end: 200}}
	b := []sackBlock{{start: 100, end: 300}}

	if got := compareSACKBlocks(a, b, 50); got != 1 {
		t.Fatalf("b reports more bytes = %d, want 1", got)
	}
	if got := compareSACKBlocks([]sackBlock{{start: 10, end: 20}}, b, 50); got != -1 {
		t.Fatalf("DSACK = %d, want -1", got)
	}
	if got := compareSACKBlocks(a, []sackBlock{{start: 100, end: 150}}, 50); got != -1 {
		t.Fatalf("b does not cover a = %d, want -1", got)
	}
	if got := compareSACKBlocks(b, a, 50); got != -1 {
		t.Fatalf("second argument does not cover the first = %d, want -1", got)
	}
	missing := []sackBlock{{start: 500, end: 600}}
	if got := compareSACKBlocks(a, missing, 50); got != -1 {
		t.Fatalf("uncovered a block = %d, want -1", got)
	}
	if got := compareSACKBlocks(nil, b, 50); got != 0 {
		t.Fatalf("empty a = %d, want 0", got)
	}
}

func TestEnsureParsed(t *testing.T) {
	if ensureParsed(nil) {
		t.Fatal("nil buffer parsed")
	}
	// Parsed packet without TCP (e.g. UDP) is ineligible.
	udp := &pkt.Buffer{}
	udp.SetData(make([]byte, 20))
	udp.Info.Parsed = true
	if ensureParsed(udp) {
		t.Fatal("parsed non-TCP buffer accepted")
	}
	// A malformed packet that fails Parse is rejected.
	bad := &pkt.Buffer{}
	bad.SetData([]byte{0x00, 0x01, 0x02})
	if ensureParsed(bad) {
		t.Fatal("malformed buffer parsed")
	}
}

func TestSeqHelpersWrap(t *testing.T) {
	if !seqAfter(1, 0) || seqAfter(0, 1) {
		t.Fatal("seqAfter basic comparison failed")
	}
	// 0 is after 0xffffffff in TCP's wrapping space.
	if !seqAfter(0, 0xffffffff) {
		t.Fatal("seqAfter wrap failed")
	}
	if !seqBefore(0xffffffff, 0) {
		t.Fatal("seqBefore wrap failed")
	}
	if seqAfter(5, 5) || seqBefore(5, 5) {
		t.Fatal("equal sequences compared as ordered")
	}
}
