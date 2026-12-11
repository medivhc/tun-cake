// Package trace records engine events for deterministic tests (design §3.3).
// Tests pass a Recorder and assert the event sequence; production passes Noop
// or a KitObserver, which forwards the same events to tracekit's NDJSON stream.
package trace

import (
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
)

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
}

// Observer receives events. It is called from the engine goroutine only.
type Observer interface{ OnEvent(Event) }

// Noop discards events.
type Noop struct{}

// OnEvent implements Observer.
func (Noop) OnEvent(Event) {}

// Recorder keeps events in order. It is not safe for concurrent use.
type Recorder struct {
	Events []Event
}

// OnEvent implements Observer.
func (r *Recorder) OnEvent(e Event) { r.Events = append(r.Events, e) }

// Reset drops all recorded events.
func (r *Recorder) Reset() { r.Events = r.Events[:0] }
