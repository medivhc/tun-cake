package netlink

import "testing"

func TestParseHealthJSONAndText(t *testing.T) {
	h, err := ParseHealth([]byte(`{"ok":true,"status":"ready","uptime":12.5,"version":"0.4.0","service":"tun-cake"}`))
	if err != nil {
		t.Fatal(err)
	}
	if !h.OK || h.Status != "ready" || h.Uptime != 12.5 || h.Version != "0.4.0" || h.Service != "tun-cake" {
		t.Fatalf("health = %+v", h)
	}
	h, err = ParseHealth([]byte("ok\n"))
	if err != nil || !h.OK || h.Status != "ready" {
		t.Fatalf("text health = %+v, %v", h, err)
	}
	if _, err := ParseHealth([]byte("nope\n")); err == nil {
		t.Fatal("unrecognized body accepted")
	}
}

func TestParseMetricsFleetAliases(t *testing.T) {
	body := `# HELP tun_cake_requests_total x
# TYPE tun_cake_requests_total counter
tun_cake_requests_total 42
# TYPE tun_cake_errors_total counter
tun_cake_errors_total 3
# TYPE tun_cake_latency_ms_p99 gauge
tun_cake_latency_ms_p99 12.5
# TYPE tun_cake_rtt_seconds histogram
tun_cake_rtt_seconds_bucket{le="1"} 1
`
	m := ParseMetrics([]byte(body))
	if v, ok := m.RequestsTotal(); !ok || v != 42 {
		t.Fatalf("requests = %v, %v", v, ok)
	}
	if v, ok := m.ErrorsTotal(); !ok || v != 3 {
		t.Fatalf("errors = %v, %v", v, ok)
	}
	if v, ok := m.LatencyP99MS(); !ok || v != 12.5 {
		t.Fatalf("p99 = %v, %v", v, ok)
	}
	// A service may use its own prefix; the suffix lookup keeps the checker
	// usable while each project migrates to the fleet names.
	m = ParseMetrics([]byte("quicktunnel_requests_total 7\nquicktunnel_errors_total 1\nquicktunnel_latency_ms_p99 8\n"))
	if v, ok := m.RequestsTotal(); !ok || v != 7 {
		t.Fatalf("prefixed requests = %v, %v", v, ok)
	}
	if _, ok := ParseMetrics([]byte("tun_cake_packets_total 1\n")).RequestsTotal(); ok {
		t.Fatal("unrelated metric accepted as requests_total")
	}
}
