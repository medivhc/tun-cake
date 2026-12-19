// Package trace records engine events for deterministic tests (design §3.3).
// Tests pass a Recorder and assert the event sequence; production passes Noop
// or a KitObserver, which forwards the same events to tracekit's NDJSON stream.
package trace

import (
	"net/netip"

	"github.com/medivhc/tun-cake/internal/aqm"
	"github.com/medivhc/tun-cake/internal/clock"
)

// EventKind identifies what happened.
type EventKind uint8

const (
	EvEnqueue EventKind = iota
	EvDeliver
	EvDrop
	EvMark
	EvQueueEmpty
	EvTinSelect
	// Connection-level events. They are emitted once per flow lifecycle (or
	// per filtered ACK) and carry a ConnInfo snapshot.
	EvFlowNew
	EvFlowClose
	EvAckDrop
)

// ConnInfo describes a connection at the moment a connection-level event is
// emitted. The engine reuses a scratch snapshot for EvFlowNew/EvFlowClose/
// EvAckDrop, so observers must copy values they retain beyond OnEvent.
type ConnInfo struct {
	IPVersion uint8
	Proto     uint8
	Src, Dst  netip.Addr
	SPort     uint16
	DPort     uint16
	Packets   uint64
	Bytes     uint64
	FirstSeen clock.Timestamp
	LastSeen  clock.Timestamp
	State     string
}

// Event is a single observation. Zero fields are unused for that kind.
type Event struct {
	Kind     EventKind
	At       clock.Timestamp
	Len      int
	FlowHash uint32
	Tin      uint8
	Reason   aqm.DropReason
	Sojourn  clock.Timestamp
	Deficit  int32
	Conn     *ConnInfo
}

// Observer receives events. It is called from the engine goroutine only.
type Observer interface{ OnEvent(Event) }

// ConnObserver is implemented by observers that consume connection-level
// events. The engine uses it to avoid allocating a ConnInfo on the no-op path.
type ConnObserver interface{ WantsConn() bool }

// Noop discards events.
type Noop struct{}

// OnEvent implements Observer.
func (Noop) OnEvent(Event) {}

// WantsConn implements ConnObserver.
func (Noop) WantsConn() bool { return false }

// Recorder keeps events in order. It is not safe for concurrent use.
type Recorder struct {
	Events []Event
}

// OnEvent implements Observer. Connection snapshots are cloned because the
// engine recycles ConnInfo pointers after the synchronous observer call.
func (r *Recorder) OnEvent(e Event) {
	if e.Conn != nil {
		c := *e.Conn
		e.Conn = &c
	}
	r.Events = append(r.Events, e)
}

// WantsConn implements ConnObserver.
func (r *Recorder) WantsConn() bool { return true }

// Reset drops all recorded events.
func (r *Recorder) Reset() { r.Events = r.Events[:0] }
