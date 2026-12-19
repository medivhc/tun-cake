package trace

import (
	"net/netip"
	"time"
	"unsafe"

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

	// Connection-level events. W-14 adds flow lifecycle and ACK-filter
	// observations so operators can follow one connection end to end.
	EventFlowNew   = "flow.new"
	EventFlowClose = "flow.close"
	EventAckFilter = "ack.filter"

	// Session and fatal-error events are emitted by cmd/tun-cake around the
	// runner lifecycle. They share the same vocabulary as the packet events so
	// docs and tests can enumerate one list.
	EventSessionStart  = "session.start"
	EventSessionStop   = "session.stop"
	EventSessionError  = "session.error"
	EventEngineError   = "engine.error"
	EventControlError  = "control.error"
	EventMetricsError  = "metrics.error"
	EventRunnerError   = "runner.error"
	EventRuntimeExport = "runtime.export"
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

var (
	_ Observer     = (*KitObserver)(nil)
	_ ConnObserver = (*KitObserver)(nil)
)

// NewKitObserver returns an observer that attaches events to span.
func NewKitObserver(tracer *tk.Tracer, span tk.Span) *KitObserver {
	return &KitObserver{Tracer: tracer, Span: span}
}

// WantsConn implements ConnObserver. A nil tracer has nothing to emit.
func (k *KitObserver) WantsConn() bool { return k != nil && k.Tracer != nil }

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

	var fields [16]tk.Field
	var addrBufs [2][64]byte
	n := 0
	add := func(f tk.Field) {
		if n < len(fields) {
			fields[n] = f
			n++
		}
	}
	add(tk.Uint("flow", uint64(ev.FlowHash)))
	add(tk.Uint("tin", uint64(ev.Tin)))

	level := tk.LevelInfo
	name := ""
	switch ev.Kind {
	case EvEnqueue:
		name = EventQueueEnqueue
		add(tk.Int("len", int64(ev.Len)))
		add(tk.Int("deficit", int64(ev.Deficit)))
	case EvDeliver:
		name = EventQueueDequeue
		add(tk.Int("len", int64(ev.Len)))
		add(tk.Dur("sojourn", time.Duration(ev.Sojourn)))
		add(tk.Int("deficit", int64(ev.Deficit)))
	case EvDrop:
		name = EventQueueDrop
		level = tk.LevelWarn
		add(tk.Int("len", int64(ev.Len)))
		add(tk.Str("reason", reasonName(ev.Reason)))
		add(tk.Dur("sojourn", time.Duration(ev.Sojourn)))
	case EvMark:
		name = EventQueueMark
		add(tk.Int("len", int64(ev.Len)))
		add(tk.Dur("sojourn", time.Duration(ev.Sojourn)))
	case EvQueueEmpty:
		name = EventQueueEmpty
	case EvTinSelect:
		name = EventTinSelect
		level = tk.LevelDebug
		add(tk.Int("deficit", int64(ev.Deficit)))
	case EvFlowNew, EvFlowClose, EvAckDrop:
		switch ev.Kind {
		case EvFlowNew:
			name = EventFlowNew
		case EvFlowClose:
			name = EventFlowClose
		case EvAckDrop:
			name = EventAckFilter
			add(tk.Int("len", int64(ev.Len)))
			add(tk.Dur("sojourn", time.Duration(ev.Sojourn)))
		}
		// Connection fields are appended inline (not via a helper) so the
		// address formatting buffers stay on the stack.
		if c := ev.Conn; c != nil {
			add(tk.Str("proto", protoName(c.Proto)))
			if c.Src.IsValid() {
				add(tk.Str("src", addrText(c.Src, addrBufs[0][:0])))
			}
			if c.Dst.IsValid() {
				add(tk.Str("dst", addrText(c.Dst, addrBufs[1][:0])))
			}
			if c.Proto == 6 || c.Proto == 17 {
				add(tk.Uint("sport", uint64(c.SPort)))
				add(tk.Uint("dport", uint64(c.DPort)))
			}
			add(tk.Uint("packets", c.Packets))
			add(tk.Uint("bytes", c.Bytes))
			if c.FirstSeen != 0 || c.LastSeen != 0 {
				add(tk.Dur("age", time.Duration(ev.At-c.FirstSeen)))
			}
			if c.State != "" {
				add(tk.Str("state", c.State))
			}
		}
	default:
		return
	}

	k.Tracer.EmitSpan(k.Span, level, name, fields[:n]...)
}

// addrText formats addr into buf without allocating. The returned string is
// consumed synchronously by tracekit's EmitSpan, which copies bytes into its
// fixed ring slot before OnEvent returns; the caller's buffer must stay live
// until then.
func addrText(addr netip.Addr, buf []byte) string {
	b := addr.AppendTo(buf)
	return unsafe.String(unsafe.SliceData(b), len(b))
}

func protoName(proto uint8) string {
	switch proto {
	case 1:
		return "icmp"
	case 6:
		return "tcp"
	case 17:
		return "udp"
	case 58:
		return "icmpv6"
	case 0:
		return ""
	default:
		return "other"
	}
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
	case aqm.ReasonBuffer:
		return "buffer"
	default:
		return "none"
	}
}
