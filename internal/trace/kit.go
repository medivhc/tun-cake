package trace

import (
	"time"

	"github.com/medivhc/tun-cake/internal/aqm"
	tk "medivhc/tracekit"
)

// Event names emitted through tracekit. They are kept here so the bridge, the
// smoke tests and the operator docs agree on one vocabulary.
const (
	EventQueueEnqueue = "queue.enqueue"
	EventQueueDequeue = "queue.dequeue"
	EventQueueDrop    = "queue.drop"
	EventQueueMark    = "queue.mark"
	EventQueueEmpty   = "queue.empty"
	EventTinSelect    = "tin.select"
)

// KitObserver bridges deterministic engine observations to the fleet-wide
// tracekit stream.
//
// Every event is emitted with the session span, so its NDJSON line carries the
// trace id (and span id) used by `tracekit query --span`. OnEvent stays on the
// hot path: it only builds a fixed-size Field array and tracekit's Emit copies
// it into a pre-allocated ring without blocking the engine goroutine.
type KitObserver struct {
	Tracer *tk.Tracer
	Span   tk.Span
}

var _ Observer = (*KitObserver)(nil)

// NewKitObserver returns an observer that attaches events to span.
func NewKitObserver(tracer *tk.Tracer, span tk.Span) *KitObserver {
	return &KitObserver{Tracer: tracer, Span: span}
}

// TraceID returns the trace id shared by all events from this observer.
func (k *KitObserver) TraceID() uint64 {
	if k == nil {
		return 0
	}
	return k.Span.TraceID
}

// OnEvent implements Observer.
func (k *KitObserver) OnEvent(ev Event) {
	if k == nil || k.Tracer == nil {
		return
	}

	var fields [6]tk.Field
	fields[0] = tk.Uint("flow", uint64(ev.FlowHash))
	fields[1] = tk.Uint("tin", uint64(ev.Tin))
	fields[2] = tk.Int("len", int64(ev.Len))
	n := 3

	level := tk.LevelInfo
	name := ""
	switch ev.Kind {
	case EvEnqueue:
		name = EventQueueEnqueue
		fields[n] = tk.Int("deficit", int64(ev.Deficit))
		n++
	case EvDeliver:
		name = EventQueueDequeue
		fields[n] = tk.Dur("sojourn", time.Duration(ev.Sojourn))
		n++
		fields[n] = tk.Int("deficit", int64(ev.Deficit))
		n++
	case EvDrop:
		name = EventQueueDrop
		level = tk.LevelWarn
		fields[n] = tk.Str("reason", reasonName(ev.Reason))
		n++
		fields[n] = tk.Dur("sojourn", time.Duration(ev.Sojourn))
		n++
	case EvMark:
		name = EventQueueMark
		fields[n] = tk.Dur("sojourn", time.Duration(ev.Sojourn))
		n++
	case EvQueueEmpty:
		name = EventQueueEmpty
	case EvTinSelect:
		name = EventTinSelect
		level = tk.LevelDebug
		fields[n] = tk.Int("deficit", int64(ev.Deficit))
		n++
	default:
		return
	}

	k.Tracer.EmitSpan(k.Span, level, name, fields[:n]...)
}

func reasonName(r aqm.DropReason) string {
	switch r {
	case aqm.ReasonCongested:
		return "congested"
	case aqm.ReasonBlue:
		return "blue"
	case aqm.ReasonOverlimit:
		return "overlimit"
	case aqm.ReasonAckFilter:
		return "ack_filter"
	default:
		return "none"
	}
}
