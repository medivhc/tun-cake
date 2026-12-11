package integration_test

import (
	"encoding/binary"
	"testing"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/stats"
	"github.com/medivhc/tun-cake/internal/testgen"
)

// p6TCPPacket builds a deterministic IPv4/TCP packet with explicit TCP flags
// and ACK number. testgen.BuildIPv4 fills the IP header (including a valid
// checksum), the TCP sequence number and the payload; the ACK number and flags
// are patched here so the ACK filter sees increasing acknowledgements.
func p6TCPPacket(fs testgen.FlowSpec, size, seq int, flags uint8, ack uint32) []byte {
	p := testgen.BuildIPv4(fs, size, seq)
	binary.BigEndian.PutUint32(p[28:32], ack)
	p[32] = 0x50 // data offset 5, no options
	p[33] = flags
	return p
}

// p6EnqueueBatch enqueues n data packets for one five-tuple at now and returns
// the next unused sequence number. The caller keeps the sequence monotonic
// across reconnects so per-flow FIFO checks remain meaningful.
func p6EnqueueBatch(t *testing.T, e *engine.Engine, fs testgen.FlowSpec, size, firstSeq, n int, now clock.Timestamp) int {
	t.Helper()
	for i := 0; i < n; i++ {
		b := &pkt.Buffer{}
		b.SetData(p6TCPPacket(fs, size, firstSeq+i, 0x18 /* ACK|PSH */, 1))
		res, err := e.Enqueue(b, now)
		if err != nil {
			t.Fatalf("enqueue %s:%d seq %d: %v", fs.Src, fs.SPort, firstSeq+i, err)
		}
		if !res.Queued {
			t.Fatalf("packet seq %d was not queued", firstSeq+i)
		}
	}
	return firstSeq + n
}

// p6DrainAll drains every packet the engine can deliver at now. It is used by
// the unshaped reconnect test, where all queued packets are immediately due.
func p6DrainAll(t *testing.T, e *engine.Engine, now clock.Timestamp) []*pkt.Buffer {
	t.Helper()
	var out []*pkt.Buffer
	for i := 0; i < 1_000_000; i++ {
		b, err := e.Dequeue(now)
		if err != nil {
			t.Fatalf("dequeue: %v", err)
		}
		if b == nil {
			if e.QueueLen() != 0 {
				t.Fatalf("dequeue returned nil with %d packets still queued", e.QueueLen())
			}
			return out
		}
		out = append(out, b)
	}
	t.Fatalf("dequeue made no progress with %d packets queued", e.QueueLen())
	return nil
}

// p6FlowByPort returns the snapshot row whose most recent source port is port.
// The reconnect test gives every connection a unique source port, which makes
// the row independent of the internal flow hash.
func p6FlowByPort(snap stats.Snapshot, port uint16) *stats.FlowSnapshot {
	for i := range snap.Flows {
		if snap.Flows[i].SPort == port {
			return &snap.Flows[i]
		}
	}
	return nil
}
