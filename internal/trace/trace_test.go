package trace_test

import (
	"net/netip"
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

func TestRecorderClonesConnSnapshot(t *testing.T) {
	c := &trace.ConnInfo{
		IPVersion: 4, Proto: 6,
		Src: netip.MustParseAddr("10.0.0.1"), Dst: netip.MustParseAddr("10.0.0.2"),
		SPort: 1234, DPort: 80, Packets: 3, Bytes: 120, State: "sparse",
	}
	r := &trace.Recorder{}
	r.OnEvent(trace.Event{Kind: trace.EvFlowNew, Conn: c})
	if len(r.Events) != 1 || r.Events[0].Conn == c {
		t.Fatalf("event did not clone ConnInfo: %+v", r.Events)
	}
	c.State = "mutated"
	c.Bytes = 999
	if got := r.Events[0].Conn; got.State != "sparse" || got.Bytes != 120 {
		t.Fatalf("recorded ConnInfo changed with source: %+v", got)
	}
}
