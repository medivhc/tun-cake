// Package ackfilter implements CAKE's TCP ACK filter (design §9).
//
// On enqueue, the filter compares the new packet (the queue tail) with older
// pure ACKs in the same flow queue. It removes one redundant ACK per enqueue in
// Filter mode, or one adjacent ACK in Aggressive mode, following
// cake_ack_filter() in net/sched/sch_cake.c.
package ackfilter

import (
	"encoding/binary"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/pkt"
)

// Mode is the algorithm mode. It mirrors config.ACKFilterMode.
type Mode uint8

const (
	ModeNone Mode = iota
	ModeFilter
	ModeAggressive
)

// Queue is implemented by flowset.Flow. Keeping it as an interface lets the
// filter be unit-tested without importing flowset.
type Queue interface {
	Head() *pkt.Buffer
	Tail() *pkt.Buffer
	RemoveBetween(prev, victim *pkt.Buffer) // prev == nil removes the head
	Len() int
}

// Filter holds no per-flow state: all decisions look at the flow FIFO.
type Filter struct {
	Mode Mode
}

// TCP flags in host order, matching pkt.TCPInfo.Flags.
const (
	flagFIN uint16 = 1 << iota
	flagSYN
	flagRST
	flagPSH
	flagACK
	flagURG
	flagECE
	flagCWR
	flagNS
)

// kernelMayDropMask is the CAKE mask for "only ACK may be set". ECE/CWR are
// checked separately, so they are excluded from the mask.
const kernelMayDropMask = flagNS | flagURG | flagACK | flagPSH | flagRST | flagSYN | flagFIN

const (
	tcpOptEOL      = 0
	tcpOptNOP      = 1
	tcpOptMSS      = 2
	tcpOptWScale   = 3
	tcpOptSACKOK   = 4
	tcpOptSACK     = 5
	tcpOptTS       = 8
	tcpOptMD5      = 19
	tcpOptFastOpen = 34
	tcpOptExp      = 254
)

type sackBlock struct {
	start, end uint32
}

// opts is the subset of TCP options the filter needs.
type opts struct {
	hasTS   bool
	tsVal   uint32
	tsECR   uint32
	sacks   []sackBlock
	hasSACK bool
	ack     uint32
	known   bool // no MSS/WScale/SACK_PERM/FO/EXP/unknown options
	valid   bool // option lengths parsed successfully
}

// OnEnqueue is called after the triggering packet has been appended to q. In
// Filter/Aggressive mode it may return an older ACK that the caller must
// unlink, recycle and count as an ack drop. The triggering packet is never
// returned.
func (f *Filter) OnEnqueue(q Queue, cfg config.ACKFilterMode) *pkt.Buffer {
	if cfg == config.ACKNone || q == nil || q.Len() < 2 {
		return nil
	}
	trig := q.Tail()
	if !ensureParsed(trig) {
		return nil
	}
	tt := &trig.Info.TCP
	if !trig.Info.HasTCP || tt.Flags&flagACK == 0 || tt.Flags&flagSYN != 0 {
		return nil
	}
	trigOpts := parseOpts(trig)
	trigFlags := tt.Flags & (flagECE | flagCWR)
	aggressive := cfg == config.ACKAggressive

	var (
		cand      *pkt.Buffer
		candPrev  *pkt.Buffer
		candFlags uint16
		found     int
		prev      *pkt.Buffer
	)
	for cur := q.Head(); cur != nil && cur != trig; {
		next := cur.Next()
		if ensureParsed(cur) && sameTuple(cur, trig) {
			flags := cur.Info.TCP.Flags & (flagECE | flagCWR)
			// A change in ECE/CWR invalidates a previously chosen ACK:
			// dropping it would lose congestion information.
			if cand != nil && flags != candFlags {
				cand = nil
				candPrev = nil
				found--
			}
			if mayDrop(cur, trig, trigOpts) {
				if cand == nil {
					cand = cur
					candPrev = prev
					candFlags = flags
				}
				if found > 0 {
					q.RemoveBetween(candPrev, cand)
					return cand
				}
				found++
			}
		}
		prev = cur
		cur = next
	}

	// Filter mode needs two eligible ACKs. Aggressive mode may drop a single
	// eligible ACK when it is adjacent to the trigger and carries the same
	// ECE/CWR state.
	if cand != nil && aggressive && cand.Next() == trig && candFlags == trigFlags {
		q.RemoveBetween(candPrev, cand)
		return cand
	}
	return nil
}

func sameTuple(a, b *pkt.Buffer) bool {
	ai, bi := a.Info, b.Info
	return ai.Proto == bi.Proto &&
		ai.IPVersion == bi.IPVersion &&
		ai.HasPorts == bi.HasPorts &&
		ai.Src == bi.Src && ai.Dst == bi.Dst &&
		ai.SPort == bi.SPort && ai.DPort == bi.DPort
}

// mayDrop reports whether the older pure ACK cur can be dropped in favour of
// trig, mirroring cake_tcph_may_drop() plus the SACK comparison.
func mayDrop(cur, trig *pkt.Buffer, trigOpts opts) bool {
	if !cur.Info.HasTCP {
		return false
	}
	ct := &cur.Info.TCP
	// Only pure ACKs: ACK set, SYN/FIN/RST/PSH/URG/NS clear, no payload.
	if ct.Flags&kernelMayDropMask != flagACK {
		return false
	}
	if cur.Info.L4Len-ct.HdrLen != 0 {
		return false
	}
	typical := parseOpts(cur)
	if !typical.valid || !typical.known {
		return false
	}
	// Timestamps must not move backwards: a lower TS would corrupt the
	// receiver's RTT estimate.
	if typical.hasTS {
		var newTS, newECR uint32
		if trigOpts.valid && trigOpts.hasTS {
			newTS, newECR = trigOpts.tsVal, trigOpts.tsECR
		}
		if seqAfter(typical.tsVal, newTS) || seqAfter(typical.tsECR, newECR) {
			return false
		}
	}

	// The trigger must acknowledge at least as much as the candidate.
	if seqAfter(ct.Ack, trig.Info.TCP.Ack) {
		return false
	}
	sack := compareSACK(typical, trigOpts)
	if sack < 0 || (ct.Ack == trig.Info.TCP.Ack && sack == 0) {
		return false
	}
	return true
}

// compareSACK mirrors cake_tcph_sack_compare: returns -1 if a is "greater"
// (must not be dropped), 0 if equal, +1 if b SACKs strictly more.
func compareSACK(a, b opts) int {
	if !a.valid {
		return -1
	}
	if !b.valid {
		if a.hasSACK {
			return -1
		}
		return 0
	}
	if a.hasSACK && !b.hasSACK {
		return -1
	}
	if !a.hasSACK && b.hasSACK {
		return 1
	}
	if !a.hasSACK {
		return 0
	}
	return compareSACKBlocks(a.sacks, b.sacks, a.ack)
}

func compareSACKBlocks(a, b []sackBlock, ack uint32) int {
	var bytesA, bytesB int
	first := true
	for _, ab := range a {
		if seqBefore(ab.start, ack) {
			return -1 // DSACK: never drop
		}
		bytesA += int(ab.end - ab.start)
		found := false
		for _, bb := range b {
			if first {
				bytesB += int(bb.end - bb.start)
			}
			if !seqAfter(bb.start, ab.start) && !seqBefore(bb.end, ab.end) {
				found = true
				if !first {
					break
				}
			}
		}
		if !found {
			return -1
		}
		first = false
	}
	if bytesB > bytesA {
		return 1
	}
	return 0
}

// parseOpts walks the TCP option area. Unknown or structurally invalid options
// make the packet ineligible (conservative: never drop when unsure).
func parseOpts(b *pkt.Buffer) opts {
	o := opts{known: true, valid: true}
	if b == nil || !b.Info.HasTCP {
		o.known = false
		o.valid = false
		return o
	}
	t := &b.Info.TCP
	p := b.Bytes()
	end := t.OptsOff + t.OptsLen
	if t.OptsOff < 0 || t.OptsLen < 0 || end > len(p) {
		o.known = false
		o.valid = false
		return o
	}
	o.ack = t.Ack
	for i := t.OptsOff; i < end; {
		kind := p[i]
		i++
		if kind == tcpOptEOL {
			break
		}
		if kind == tcpOptNOP {
			continue
		}
		if i >= end {
			o.known = false
			o.valid = false
			break
		}
		l := int(p[i])
		i++
		if l < 2 || i+l-2 > end {
			o.known = false
			o.valid = false
			break
		}
		body := p[i : i+l-2]
		i += l - 2
		switch kind {
		case tcpOptMD5:
			// MD5 signature does not influence ACK state.
		case tcpOptSACK:
			o.hasSACK = true
			if l%8 != 2 {
				o.known = false
				o.valid = false
				break
			}
			for j := 0; j+8 <= len(body); j += 8 {
				o.sacks = append(o.sacks, sackBlock{
					start: binary.BigEndian.Uint32(body[j : j+4]),
					end:   binary.BigEndian.Uint32(body[j+4 : j+8]),
				})
			}
		case tcpOptTS:
			if l != 10 {
				o.known = false
				o.valid = false
				break
			}
			o.hasTS = true
			o.tsVal = binary.BigEndian.Uint32(body[0:4])
			o.tsECR = binary.BigEndian.Uint32(body[4:8])
		case tcpOptMSS, tcpOptWScale, tcpOptSACKOK, tcpOptFastOpen, tcpOptExp:
			o.known = false
		default:
			o.known = false
		}
	}
	return o
}

func ensureParsed(b *pkt.Buffer) bool {
	if b == nil {
		return false
	}
	if !b.Info.Parsed {
		if err := b.Parse(); err != nil {
			return false
		}
	}
	return b.Info.HasTCP
}

// seqAfter reports whether a is after b in TCP's serial-number space.
func seqAfter(a, b uint32) bool { return int32(a-b) > 0 }

// seqBefore reports whether a is before b in TCP's serial-number space.
func seqBefore(a, b uint32) bool { return int32(a-b) < 0 }
