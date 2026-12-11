package ackfilter_test

import (
	"encoding/binary"
	"testing"

	"github.com/medivhc/tun-cake/internal/ackfilter"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/pkt"
)

// queue is a minimal ackfilter.Queue backed by a slice plus the intrusive Next
// links so Aggressive mode can test adjacency exactly like flowset.Flow.
type queue struct {
	items []*pkt.Buffer
}

func newQueue(items ...*pkt.Buffer) *queue {
	for i, b := range items {
		if i+1 < len(items) {
			b.SetNext(items[i+1])
		} else {
			b.SetNext(nil)
		}
	}
	return &queue{items: items}
}

func (q *queue) Head() *pkt.Buffer {
	if len(q.items) == 0 {
		return nil
	}
	return q.items[0]
}

func (q *queue) Tail() *pkt.Buffer {
	if len(q.items) == 0 {
		return nil
	}
	return q.items[len(q.items)-1]
}

func (q *queue) RemoveBetween(prev, victim *pkt.Buffer) {
	i := -1
	for j, b := range q.items {
		if b == victim {
			i = j
			break
		}
	}
	if i < 0 {
		return
	}
	q.items = append(q.items[:i], q.items[i+1:]...)
	if prev != nil {
		prev.SetNext(victim.Next())
	}
	victim.SetNext(nil)
}

func (q *queue) Len() int { return len(q.items) }

const (
	fACK = 0x10
	fPSH = 0x08
	fECE = 0x40
	fCWR = 0x80
)

// tcpPacket builds a deterministic IPv4/TCP packet. flags uses the wire bits.
func tcpPacket(sport, dport uint16, seq, ack uint32, flags uint8, opts []byte, payload int) *pkt.Buffer {
	for len(opts)%4 != 0 {
		opts = append(opts, 0) // EOL padding
	}
	tcpLen := 20 + len(opts) + payload
	size := 20 + tcpLen
	p := make([]byte, size)
	p[0] = 0x45
	binary.BigEndian.PutUint16(p[2:4], uint16(size))
	p[8] = 64
	p[9] = 6
	copy(p[12:16], []byte{10, 0, 0, 1})
	copy(p[16:20], []byte{10, 0, 0, 2})
	binary.BigEndian.PutUint16(p[20:22], sport)
	binary.BigEndian.PutUint16(p[22:24], dport)
	binary.BigEndian.PutUint32(p[24:28], seq)
	binary.BigEndian.PutUint32(p[28:32], ack)
	p[32] = byte(5+len(opts)/4) << 4
	p[33] = flags
	binary.BigEndian.PutUint16(p[34:36], 65535)
	copy(p[40:], opts)
	b := &pkt.Buffer{}
	b.SetData(p)
	return b
}

func tsOpt(val, ecr uint32) []byte {
	o := []byte{8, 10, 0, 0, 0, 0, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(o[2:6], val)
	binary.BigEndian.PutUint32(o[6:10], ecr)
	return o
}

func sackOpt(blocks ...[2]uint32) []byte {
	o := make([]byte, 2, 2+8*len(blocks))
	o[0] = 5 // TCPOPT_SACK
	o[1] = byte(2 + 8*len(blocks))
	for _, blk := range blocks {
		var tmp [8]byte
		binary.BigEndian.PutUint32(tmp[0:4], blk[0])
		binary.BigEndian.PutUint32(tmp[4:8], blk[1])
		o = append(o, tmp[:]...)
	}
	return o
}

var (
	mssOpt = []byte{2, 4, 0x05, 0xb4}
)

func TestNoneModeNeverDrops(t *testing.T) {
	q := newQueue(tcpPacket(1, 2, 1, 100, fACK, nil, 0), tcpPacket(1, 2, 1, 200, fACK, nil, 0))
	f := &ackfilter.Filter{Mode: ackfilter.ModeNone}
	if got := f.OnEnqueue(q, config.ACKNone); got != nil {
		t.Fatalf("unexpected drop %p", got)
	}
	if q.Len() != 2 {
		t.Fatalf("queue length = %d", q.Len())
	}
}

func TestFilterDropsOneRedundantACK(t *testing.T) {
	a := tcpPacket(1000, 80, 10, 100, fACK, nil, 0)
	b := tcpPacket(1000, 80, 10, 150, fACK, nil, 0)
	trig := tcpPacket(1000, 80, 10, 200, fACK, nil, 0)
	q := newQueue(a, b, trig)
	got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKFilter)
	if got != a {
		t.Fatalf("dropped %p, want oldest eligible ACK %p", got, a)
	}
	if q.Len() != 2 || q.Head() != b || q.Tail() != trig {
		t.Fatalf("queue after drop: len=%d head=%p tail=%p", q.Len(), q.Head(), q.Tail())
	}
}

func TestFilterNeedsTwoEligibleACKs(t *testing.T) {
	a := tcpPacket(1000, 80, 10, 100, fACK, nil, 0)
	trig := tcpPacket(1000, 80, 10, 200, fACK, nil, 0)
	q := newQueue(a, trig)
	if got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKFilter); got != nil {
		t.Fatalf("filter dropped a single ACK: %p", got)
	}
	if q.Len() != 2 {
		t.Fatalf("queue length = %d", q.Len())
	}
}

func TestAggressiveDropsAdjacentACK(t *testing.T) {
	a := tcpPacket(1000, 80, 10, 100, fACK, nil, 0)
	trig := tcpPacket(1000, 80, 10, 200, fACK, nil, 0)
	q := newQueue(a, trig)
	got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKAggressive)
	if got != a {
		t.Fatalf("aggressive dropped %p, want %p", got, a)
	}
	if q.Len() != 1 || q.Tail() != trig {
		t.Fatalf("queue after aggressive drop: len=%d", q.Len())
	}
}

func TestAggressiveRequiresAdjacency(t *testing.T) {
	a := tcpPacket(1000, 80, 10, 100, fACK, nil, 0)
	data := tcpPacket(1000, 80, 10, 190, fACK|fPSH, nil, 8)
	trig := tcpPacket(1000, 80, 10, 200, fACK, nil, 0)
	q := newQueue(a, data, trig)
	if got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKAggressive); got != nil {
		t.Fatalf("aggressive dropped non-adjacent ACK %p", got)
	}
}

func TestOlderCumulativeACKIsKept(t *testing.T) {
	a := tcpPacket(1000, 80, 10, 300, fACK, nil, 0)
	trig := tcpPacket(1000, 80, 10, 200, fACK, nil, 0)
	q := newQueue(a, trig)
	if got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKAggressive); got != nil {
		t.Fatalf("dropped ACK with a higher cumulative ACK: %p", got)
	}
}

func TestDifferentTupleOrDirectionIsIgnored(t *testing.T) {
	reverse := tcpPacket(80, 1000, 10, 100, fACK, nil, 0)
	trig := tcpPacket(1000, 80, 10, 200, fACK, nil, 0)
	q := newQueue(reverse, trig)
	if got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKAggressive); got != nil {
		t.Fatalf("dropped reverse-direction ACK: %p", got)
	}
}

func TestECECWRChangeResetsCandidate(t *testing.T) {
	marked := tcpPacket(1000, 80, 10, 100, fACK|fECE, nil, 0)
	plain := tcpPacket(1000, 80, 10, 150, fACK, nil, 0)
	trig := tcpPacket(1000, 80, 10, 200, fACK, nil, 0)
	q := newQueue(marked, plain, trig)
	got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKAggressive)
	if got != plain {
		t.Fatalf("dropped %p, want plain ACK %p (marked ACK must be kept)", got, plain)
	}
}

func TestTimestampMustNotMoveBackwards(t *testing.T) {
	// Candidate TS higher than the trigger's: dropping would corrupt the
	// receiver's RTT estimate.
	a := tcpPacket(1000, 80, 10, 100, fACK, tsOpt(200, 20), 0)
	trig := tcpPacket(1000, 80, 10, 200, fACK, tsOpt(100, 10), 0)
	q := newQueue(a, trig)
	if got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKAggressive); got != nil {
		t.Fatalf("dropped ACK with newer timestamp: %p", got)
	}

	// Older timestamp is safe.
	a = tcpPacket(1000, 80, 10, 100, fACK, tsOpt(100, 10), 0)
	trig = tcpPacket(1000, 80, 10, 200, fACK, tsOpt(200, 20), 0)
	q = newQueue(a, trig)
	if got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKAggressive); got != a {
		t.Fatalf("older timestamp not dropped: %p", got)
	}
}

func TestUnknownOptionIsConservative(t *testing.T) {
	a := tcpPacket(1000, 80, 10, 100, fACK, mssOpt, 0)
	trig := tcpPacket(1000, 80, 10, 200, fACK, nil, 0)
	q := newQueue(a, trig)
	if got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKAggressive); got != nil {
		t.Fatalf("dropped ACK with MSS option: %p", got)
	}
}

func TestSACKComparison(t *testing.T) {
	// Candidate SACKs a block the trigger does not cover: keep it.
	a := tcpPacket(1000, 80, 10, 100, fACK, sackOpt([2]uint32{1000, 2000}), 0)
	trig := tcpPacket(1000, 80, 10, 200, fACK, nil, 0)
	q := newQueue(a, trig)
	if got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKAggressive); got != nil {
		t.Fatalf("dropped ACK with unmatched SACK: %p", got)
	}

	// Trigger covers the candidate's SACK: drop the candidate.
	a = tcpPacket(1000, 80, 10, 100, fACK, sackOpt([2]uint32{1000, 2000}), 0)
	trig = tcpPacket(1000, 80, 10, 200, fACK, sackOpt([2]uint32{1000, 3000}), 0)
	q = newQueue(a, trig)
	if got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKAggressive); got != a {
		t.Fatalf("covered SACK not dropped: %p", got)
	}

	// A DSACK (range before the cumulative ACK) is never dropped.
	a = tcpPacket(1000, 80, 10, 500, fACK, sackOpt([2]uint32{400, 450}), 0)
	trig = tcpPacket(1000, 80, 10, 600, fACK, sackOpt([2]uint32{400, 450}), 0)
	q = newQueue(a, trig)
	if got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKAggressive); got != nil {
		t.Fatalf("dropped DSACK: %p", got)
	}
}

func TestPayloadAndNonACKPacketsAreNotEligible(t *testing.T) {
	withData := tcpPacket(1000, 80, 10, 100, fACK|fPSH, nil, 4)
	trig := tcpPacket(1000, 80, 10, 200, fACK, nil, 0)
	q := newQueue(withData, trig)
	if got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKAggressive); got != nil {
		t.Fatalf("dropped ACK carrying payload: %p", got)
	}

	syn := tcpPacket(1000, 80, 10, 100, 0x02, nil, 0)
	q = newQueue(syn, trig)
	if got := (&ackfilter.Filter{}).OnEnqueue(q, config.ACKAggressive); got != nil {
		t.Fatalf("dropped non-ACK packet: %p", got)
	}
}
