package trace_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/trace"
)

func TestRecorderAndNoop(t *testing.T) {
	r := &trace.Recorder{}
	r.OnEvent(trace.Event{Kind: trace.EvEnqueue, Len: 10})
	r.OnEvent(trace.Event{Kind: trace.EvDeliver, Len: 10})
	if len(r.Events) != 2 || r.Events[1].Kind != trace.EvDeliver {
		t.Fatalf("events = %+v", r.Events)
	}
	r.Reset()
	if len(r.Events) != 0 {
		t.Fatal("reset failed")
	}
	trace.Noop{}.OnEvent(trace.Event{})
}
