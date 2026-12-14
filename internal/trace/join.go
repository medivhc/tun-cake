package trace

import (
	"fmt"
	"strconv"
	"strings"

	tk "medivhc/tracekit"
)

// ParseID parses a trace/span id from a CLI or environment value.
//
// tracekit writes ids as hexadecimal strings without a prefix in NDJSON, while
// `tracekit query --span` prints and accepts 0x-prefixed values. Operators also
// paste decimal ids from internal dashboards, so accept both spellings and
// reject empty or non-numeric input instead of silently starting a new trace.
func ParseID(s string) (uint64, error) {
	v := strings.TrimSpace(s)
	if v == "" {
		return 0, fmt.Errorf("trace: empty id")
	}
	neg := strings.HasPrefix(v, "-")
	if neg {
		return 0, fmt.Errorf("trace: id %q must be unsigned", s)
	}
	if strings.HasPrefix(v, "0x") || strings.HasPrefix(v, "0X") {
		id, err := strconv.ParseUint(v[2:], 16, 64)
		if err == nil {
			return id, nil
		}
		return 0, fmt.Errorf("trace: id %q: %w", s, err)
	}
	if id, err := strconv.ParseUint(v, 10, 64); err == nil {
		return id, nil
	}
	id, err := strconv.ParseUint(v, 16, 64)
	if err != nil {
		return 0, fmt.Errorf("trace: id %q: want decimal or hexadecimal", s)
	}
	return id, nil
}

// JoinSpan creates a span that inherits an upstream trace id and, optionally,
// a parent span id. It is used when a fleet hop (quicktunnel, platoon, ...)
// passes PLTN_TRACE_ID/PLTN_PARENT_SPAN_ID to tun-cake so every queue event
// lands in the caller's trace instead of starting a disconnected one.
func JoinSpan(tr *tk.Tracer, traceID, parentID uint64) tk.Span {
	s := tr.NewSpan(tk.Span{})
	if traceID != 0 {
		s.TraceID = traceID
	}
	if parentID != 0 {
		s.ParentID = parentID
	}
	return s
}
