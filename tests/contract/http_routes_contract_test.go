package contract_test

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
	"github.com/medivhc/tun-cake/internal/stats"
)

// httpContractPublisher builds the snapshot the route tests serve. The numbers
// are fixed so payload assertions do not depend on engine timing.
func httpContractPublisher() *control.Publisher {
	pub := control.NewPublisher(config.Default(), "/tmp/contract.sock", "9.9.9", 4242)
	pub.PublishAt(stats.Snapshot{
		Global: stats.CounterSnapshot{
			Packets: 90, Bytes: 5400, Drops: 3, IngressDrops: 1,
			ClassifyHits: 90, ClassifyMisses: 10,
		},
		Connections:  stats.ConnectionSnapshot{New: 2, Closed: 1, Abnormal: 0},
		ActiveQueues: 1,
		Flows: []stats.FlowSnapshot{
			{Tin: 0, Hash: 1, State: "bulk", Active: true, QLen: 2},
			{Tin: 0, Hash: 2, State: "idle"},
		},
	}, time.Now())
	return pub
}

func serveHTTP(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

// TestHTTPHealthAndStatusContract pins the routes documented in
// docs/manual/observability.md §2: /healthz flips 503→200 after the first
// snapshot, /status serves the same JSON object as `status -json`, and neither
// endpoint is cached.
func TestHTTPHealthAndStatusContract(t *testing.T) {
	empty := control.NewHTTPHandler(
		control.NewPublisher(config.Default(), "/tmp/contract.sock", "9.9.9", 4242), "9.9.9")

	t.Run("healthz before first snapshot", func(t *testing.T) {
		rec := serveHTTP(empty, http.MethodGet, "/healthz")
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
			t.Errorf("Content-Type = %q, want text/plain", ct)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("Cache-Control = %q, want no-store", cc)
		}
		if got := rec.Body.String(); got != "no snapshot published yet\n" {
			t.Errorf("body = %q", got)
		}
	})

	t.Run("status before first snapshot", func(t *testing.T) {
		rec := serveHTTP(empty, http.MethodGet, "/status")
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("Content-Type = %q, want application/json", ct)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("Cache-Control = %q, want no-store", cc)
		}
		var body struct {
			OK    bool   `json:"ok"`
			Error string `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("invalid JSON: %v\n%s", err, rec.Body.String())
		}
		if body.OK || body.Error != "no snapshot published yet" {
			t.Errorf("body = %+v", body)
		}
	})

	h := control.NewHTTPHandler(httpContractPublisher(), "9.9.9")

	t.Run("healthz after first snapshot", func(t *testing.T) {
		rec := serveHTTP(h, http.MethodGet, "/healthz")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if got := rec.Body.String(); got != "ok\n" {
			t.Errorf("body = %q, want ok\\n", got)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("Cache-Control = %q, want no-store", cc)
		}
	})

	t.Run("status serves the documented JSON object", func(t *testing.T) {
		rec := serveHTTP(h, http.MethodGet, "/status")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("Content-Type = %q, want application/json", ct)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("Cache-Control = %q, want no-store", cc)
		}

		var raw map[string]json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatalf("invalid JSON: %v\n%s", err, rec.Body.String())
		}
		for _, key := range []string{
			"version", "pid", "started_at", "uptime_ns", "socket", "snapshot_at",
			"config", "global", "connections", "tins", "active_queues",
			"queue_depth_packets", "queue_depth_bytes", "rtt_histogram",
			"tun_frames", "flow_count", "active_flows", "classify_hit_rate",
		} {
			if _, ok := raw[key]; !ok {
				t.Errorf("top-level field %q missing", key)
			}
		}

		var st control.Status
		if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
			t.Fatalf("decode status: %v", err)
		}
		if st.Version != "9.9.9" || st.PID != 4242 || st.Socket != "/tmp/contract.sock" {
			t.Errorf("identity = version=%q pid=%d socket=%q", st.Version, st.PID, st.Socket)
		}
		if st.StartedAt.IsZero() || st.SnapshotAt.IsZero() {
			t.Errorf("timestamps missing: started_at=%v snapshot_at=%v", st.StartedAt, st.SnapshotAt)
		}
		if st.FlowCount != 2 || st.ActiveFlows != 1 || st.ActiveQueues != 1 {
			t.Errorf("flow counters = flow_count=%d active_flows=%d active_queues=%d",
				st.FlowCount, st.ActiveFlows, st.ActiveQueues)
		}
		if st.Global.Packets != 90 || st.Global.Bytes != 5400 || st.Global.Drops != 3 {
			t.Errorf("global counters = %+v", st.Global)
		}
		if st.Connections.New != 2 || st.Connections.Closed != 1 || st.Connections.Abnormal != 0 {
			t.Errorf("connections = %+v", st.Connections)
		}
		if math.Abs(st.ClassifyHitRate-90) > 1e-9 {
			t.Errorf("classify_hit_rate = %v, want 90 (percent)", st.ClassifyHitRate)
		}

		var global map[string]json.RawMessage
		if err := json.Unmarshal(raw["global"], &global); err != nil {
			t.Fatalf("global: %v", err)
		}
		for _, key := range []string{
			"packets", "bytes", "drops", "ecn_marks", "overlimits", "ack_drops",
			"ack_drop_bytes", "blue_drops", "buffer_drops", "ingress_drops",
			"classify_hits", "classify_misses",
		} {
			if _, ok := global[key]; !ok {
				t.Errorf("global.%s missing", key)
			}
		}

		var connections map[string]json.RawMessage
		if err := json.Unmarshal(raw["connections"], &connections); err != nil {
			t.Fatalf("connections: %v", err)
		}
		for _, key := range []string{"new", "closed", "abnormal"} {
			if _, ok := connections[key]; !ok {
				t.Errorf("connections.%s missing", key)
			}
		}

		var cfg map[string]json.RawMessage
		if err := json.Unmarshal(raw["config"], &cfg); err != nil {
			t.Fatalf("config: %v", err)
		}
		for _, key := range []string{
			"tun", "mtu", "rate_bits", "flow_mode", "tin_mode", "interval_ns",
			"target_ns", "rtt_auto", "ecn", "wash", "limit",
			"conn_timeout_ns", "stats_interval_ns",
		} {
			if _, ok := cfg[key]; !ok {
				t.Errorf("config.%s missing", key)
			}
		}
	})

	t.Run("metrics keeps its content type and build info", func(t *testing.T) {
		rec := serveHTTP(h, http.MethodGet, "/metrics")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain; version=0.0.4") {
			t.Errorf("Content-Type = %q", ct)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("Cache-Control = %q, want no-store", cc)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`tun_cake_build_info{version="9.9.9"} 1`,
			"tun_cake_up 1",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("metrics missing %q", want)
			}
		}
	})

	t.Run("unknown route is 404", func(t *testing.T) {
		if rec := serveHTTP(h, http.MethodGet, "/not-a-route"); rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
}

// TestHTTPMethodContract pins the read-only method guard from
// docs/manual/observability.md §2: GET/HEAD only, every other method gets 405
// with Allow: GET, HEAD.
func TestHTTPMethodContract(t *testing.T) {
	h := control.NewHTTPHandler(httpContractPublisher(), "9.9.9")

	for _, path := range []string{"/metrics", "/healthz", "/status"} {
		path := path
		t.Run("POST "+path, func(t *testing.T) {
			rec := serveHTTP(h, http.MethodPost, path)
			if rec.Code != http.StatusMethodNotAllowed {
				t.Fatalf("status = %d, want 405", rec.Code)
			}
			if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
				t.Errorf("Allow = %q, want GET, HEAD", allow)
			}
			if !strings.Contains(rec.Body.String(), "method not allowed") {
				t.Errorf("body = %q", rec.Body.String())
			}
		})

		t.Run("HEAD "+path, func(t *testing.T) {
			if rec := serveHTTP(h, http.MethodHead, path); rec.Code != http.StatusOK {
				t.Errorf("status = %d, want 200", rec.Code)
			}
		})
	}
}
