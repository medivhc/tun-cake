package integration_test

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
)

// w14ACK builds a pure ACK (no payload) for the ACK-filter integration test.
func w14ACK(sport, dport uint16, ack uint32) *pkt.Buffer {
	return w14TCP(sport, dport, 1, ack, 0x10, 0)
}

// w14Data builds a TCP data segment carrying payload bytes.
func w14Data(sport, dport uint16, seq uint32, payload int) *pkt.Buffer {
	return w14TCP(sport, dport, seq, 1, 0x18 /* ACK|PSH */, payload)
}

func w14TCP(sport, dport uint16, seq, ack uint32, flags uint8, payload int) *pkt.Buffer {
	size := 40 + payload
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
	p[32] = 0x50
	p[33] = flags
	binary.BigEndian.PutUint16(p[34:36], 65535)
	for i := 40; i < size; i++ {
		p[i] = byte(i)
	}
	b := &pkt.Buffer{}
	b.SetData(p)
	return b
}

// drainUsefulBytes delivers packets under the virtual clock until horizon and
// returns the bytes of the data flow (dst port 9000) that made it through.
func drainUsefulBytes(t *testing.T, e *engine.Engine, horizon clock.Timestamp) uint64 {
	t.Helper()
	now := clock.Timestamp(0)
	var data uint64
	for i := 0; i < 10_000_000; i++ {
		b, err := e.Dequeue(now)
		if err != nil {
			t.Fatal(err)
		}
		if b != nil {
			if b.Info.HasPorts && b.Info.DPort == 9000 {
				data += uint64(b.Len)
			}
			continue
		}
		if e.QueueLen() == 0 {
			break
		}
		dl, ok := e.NextDeadline(now)
		if !ok || dl <= now {
			now++
		} else {
			now = dl
		}
		if now > horizon {
			break
		}
	}
	return data
}

// TestW14ACKFilterImprovesDataThroughput is the W-14 acceptance scenario: two
// directions share a shaped link; the ACK direction is redundant, so filtering
// must both report drops and let more data bytes through before a fixed
// deadline.
func TestW14ACKFilterImprovesDataThroughput(t *testing.T) {
	const (
		acks     = 100
		dataPkts = 20
		payload  = 260 // 300-byte data segments
		horizon  = 2 * time.Second
	)
	run := func(mode config.ACKFilterMode) (uint64, uint64, uint64, uint64) {
		cfg := config.Default()
		cfg.RateBits = 16_000 // 2000 B/s
		cfg.ACKFilter = mode
		cfg.Seed = 1
		e, err := engine.New(cfg, clock.NewVirtualClock(0), nil)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < acks; i++ {
			if _, err := e.Enqueue(w14ACK(40000, 80, uint32(100+i*10)), 0); err != nil {
				t.Fatal(err)
			}
		}
		for i := 0; i < dataPkts; i++ {
			if _, err := e.Enqueue(w14Data(40001, 9000, uint32(i*payload+1), payload), 0); err != nil {
				t.Fatal(err)
			}
		}
		queued := uint64(e.QueueLen())
		useful := drainUsefulBytes(t, e, clock.Timestamp(horizon))
		snap := e.SnapshotAt(clock.Timestamp(horizon))
		return useful, snap.Global.AckDrops, snap.Global.AckDropBytes, queued
	}

	base, baseAckDrops, baseAckBytes, baseQueued := run(config.ACKNone)
	filtered, ackDrops, ackBytes, filteredQueued := run(config.ACKFilter)
	t.Logf("data bytes by deadline: none=%d filter=%d; ack drops/bytes=%d/%d queued %d->%d",
		base, filtered, ackDrops, ackBytes, baseQueued, filteredQueued)

	if baseAckDrops != 0 || baseAckBytes != 0 {
		t.Fatalf("none mode ack drops/bytes = %d/%d", baseAckDrops, baseAckBytes)
	}
	if ackDrops != acks-2 {
		t.Fatalf("filter ack drops = %d, want %d", ackDrops, acks-2)
	}
	if ackBytes != ackDrops*40 {
		t.Fatalf("filter ack bytes = %d, want %d", ackBytes, ackDrops*40)
	}
	if filteredQueued != baseQueued-ackDrops {
		t.Fatalf("queued after filter = %d, want %d", filteredQueued, baseQueued-ackDrops)
	}
	if base == 0 {
		t.Fatal("baseline delivered no data")
	}
	// At least two extra data segments must fit before the deadline.
	if filtered < base+2*uint64(40+payload) {
		t.Fatalf("data bytes: filtered=%d baseline=%d (ack drops=%d)", filtered, base, ackDrops)
	}
}
