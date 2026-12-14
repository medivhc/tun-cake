package netlink

import (
	"context"
	"path/filepath"
	"testing"
)

func TestRunDemoChecksChainAndDetectsFault(t *testing.T) {
	report, err := RunDemo(context.Background(), DemoOptions{
		Dir:     t.TempDir(),
		TraceID: "0xfeedface",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !report.Initial.OK {
		t.Fatalf("initial report = %+v", report.Initial)
	}
	if !report.FaultDetected || !report.Redispatch {
		t.Fatalf("fault detection = %+v", report)
	}
	if report.FaultHop != "quicktunnel" {
		t.Fatalf("fault hop = %q", report.FaultHop)
	}
	for _, h := range report.Initial.Hops {
		if h.TraceEvents == 0 {
			t.Errorf("%s has no trace evidence", h.Hop)
		}
	}
	if report.Initial.Hops[1].Hop != "tun-cake" || report.Initial.Hops[1].Double {
		t.Fatalf("tun-cake hop is not real: %+v", report.Initial.Hops[1])
	}

	// The audit hop must contain the detect and redispatch events under the
	// same trace id, otherwise G-INT cannot locate the fault from logboat.
	logboat := filepath.Join(report.Dir, "traces", "logboat")
	summary, err := ScanTrace(logboat, report.TraceID)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, name := range summary.Names {
		names[name] = true
	}
	for _, want := range []string{"audit.chain", "audit.fault", "netlink.redispatch"} {
		if !names[want] {
			t.Errorf("logboat trace missing %q (have %v)", want, summary.Names)
		}
	}
}
