package control

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
)

func TestHTTPServerHasConnectionTimeouts(t *testing.T) {
	p := NewPublisher(config.Default(), "/tmp/x.sock", "1.2.3", 1)
	srv := NewHTTPServer(p, "1.2.3")
	if srv.Handler == nil {
		t.Fatal("server has no handler")
	}
	for name, got := range map[string]time.Duration{
		"ReadHeaderTimeout": srv.ReadHeaderTimeout,
		"ReadTimeout":       srv.ReadTimeout,
		"WriteTimeout":      srv.WriteTimeout,
		"IdleTimeout":       srv.IdleTimeout,
	} {
		if got <= 0 {
			t.Errorf("%s = %s, want > 0", name, got)
		}
	}
	if srv.MaxHeaderBytes <= 0 {
		t.Errorf("MaxHeaderBytes = %d, want > 0", srv.MaxHeaderBytes)
	}
}

func TestHTTPHandlerNoSnapshot(t *testing.T) {
	p := NewPublisher(config.Default(), "/tmp/x.sock", "1.2.3", 1)
	h := NewHTTPHandler(p, "1.2.3")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("healthz before publish: %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("metrics before publish: %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "tun_cake_up 0") ||
		!strings.Contains(body, `tun_cake_build_info{version="1.2.3"} 1`) {
		t.Fatalf("metrics before publish:\n%s", body)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status before publish: %d", rec.Code)
	}
}

func TestHTTPHandlerMetricsAndStatus(t *testing.T) {
	cfg := config.Default()
	p := NewPublisher(cfg, "/tmp/x.sock", "9.9.9", 7)
	s := sampleSnapshot()
	// Fix the snapshot age so the metric is deterministic.
	p.PublishAt(s, time.Now())
	h := NewHTTPHandler(p, "9.9.9")

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ok") {
		t.Fatalf("healthz: %d %q", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("metrics content-type: %q", ct)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"tun_cake_up 1",
		"tun_cake_packets_total 100",
		"tun_cake_bytes_total 6400",
		"tun_cake_drops_total 4",
		`tun_cake_drop_reasons_total{reason="blue"} 0`,
		`tun_cake_classify_packets_total{result="hit"} 90`,
		"tun_cake_classify_hit_ratio 0.9",
		"tun_cake_active_queues 1",
		`tun_cake_flows{state="active"} 1`,
		`tun_cake_flows{state="idle"} 1`,
		`tun_cake_connections_total{event="new"} 0`,
		`tun_cake_connections_total{event="closed"} 0`,
		`tun_cake_connections_total{event="abnormal"} 0`,
		`tun_cake_tin_sent_packets_total{tin="0"} 100`,
		`tun_cake_tin_classify_packets_total{tin="0",result="miss"} 10`,
		`tun_cake_tin_active_flows{tin="0",state="bulk"} 0`,
		"tun_cake_queue_depth_packets 0",
		"tun_cake_queue_depth_bytes 0",
		"tun_cake_drop_ratio 0.038461538461538464",
		`# TYPE tun_cake_rtt_seconds histogram`,
		`tun_cake_rtt_seconds_bucket{le="+Inf"} 0`,
		"tun_cake_rtt_seconds_count 0",
		`tun_cake_tin_rtt_seconds_count{tin="0"} 0`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("metrics missing %q in:\n%s", want, body)
		}
	}
	// promFloat clamps NaN/Inf values to 0, so a bare " NaN" value is always a
	// bug. The only legitimate "+Inf" is the histogram's implicit overflow
	// bucket label, which is asserted separately above.
	if strings.Contains(body, " NaN") {
		t.Fatalf("invalid metric value in:\n%s", body)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status: %d", rec.Code)
	}
	var st Status
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if st.PID != 7 || st.Global.Packets != 100 || st.FlowCount != 2 || st.ActiveFlows != 1 {
		t.Fatalf("status payload: %+v", st)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/metrics", nil))
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, HEAD" {
		t.Fatalf("method guard: %d allow=%q", rec.Code, rec.Header().Get("Allow"))
	}
}
