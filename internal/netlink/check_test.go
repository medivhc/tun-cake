package netlink

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func TestCheckRequiresHealthMetricsAndTrace(t *testing.T) {
	dir := t.TempDir()
	traceID := "0x1234"
	doubles := map[string]*double{}
	var servers []*httptest.Server
	for _, name := range RequiredHops {
		d := &double{name: name, version: "test", requests: 1, p99: 1}
		d.healthy.Store(true)
		srv := httptest.NewServer(d.handler())
		d.url = srv.URL
		doubles[name] = d
		servers = append(servers, srv)
		appendTraceForTest(t, filepath.Join(dir, "traces", name), traceID, "netlink.hop.end")
	}
	defer func() {
		for _, s := range servers {
			s.Close()
		}
	}()

	reg := Registry{Chain: ChainI5, TraceID: traceID}
	for _, name := range RequiredHops {
		reg.Hops = append(reg.Hops, Hop{Name: name, URL: doubles[name].url, TraceDir: filepath.Join(dir, "traces", name), Required: true, Double: true})
	}
	NormalizeRegistry(&reg, dir)
	report := Check(context.Background(), reg, &http.Client{Timeout: 2 * time.Second})
	if !report.OK || len(report.Failed) != 0 {
		t.Fatalf("report = %+v", report)
	}
	for _, h := range report.Hops {
		// appendTrace emits the hop event plus tracekit's span.end, so the
		// checker reports at least one matching event rather than an exact count.
		if h.TraceEvents < 1 || !h.MetricsOK || !h.HealthOK {
			t.Fatalf("hop %s = %+v", h.Hop, h)
		}
	}

	doubles["certwarden"].healthy.Store(false)
	report = Check(context.Background(), reg, &http.Client{Timeout: 2 * time.Second})
	if report.OK {
		t.Fatal("faulty hop passed")
	}
	if len(report.Failed) != 1 || report.Failed[0] != "certwarden" {
		t.Fatalf("failed = %v", report.Failed)
	}
}

func TestCheckReportsMissingRequiredHop(t *testing.T) {
	dir := t.TempDir()
	reg := Registry{Chain: ChainI5, TraceID: "0x1", AllowPartial: true, Hops: []Hop{{
		Name: "tun-cake", URL: "http://127.0.0.1:1", TraceDir: dir, Required: true,
	}}}
	report := Check(context.Background(), reg, &http.Client{Timeout: 100 * time.Millisecond})
	if report.OK {
		t.Fatal("partial registry passed")
	}
	if len(report.Failed) == 0 {
		t.Fatal("missing required hops not reported")
	}
}

func appendTraceForTest(t *testing.T, dir, traceID, event string) {
	t.Helper()
	if err := appendTrace(dir, traceID, event); err != nil {
		t.Fatal(fmt.Errorf("append trace: %w", err))
	}
}
