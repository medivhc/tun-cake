package contract_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
)

// p67HTTPDo performs a request against the contract test server and returns
// status, headers and body. The body is always drained and closed so the
// server's keep-alive accounting stays deterministic.
func p67HTTPDo(t *testing.T, method, url string) (int, http.Header, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		t.Fatalf("new request %s %s: %v", method, url, err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read %s %s: %v", method, url, err)
	}
	return resp.StatusCode, resp.Header, string(body)
}

// TestHTTPContract pins the read-only HTTP surface exposed by
// -metrics-listen: status codes, Content-Type, cache headers, JSON field names
// and the method/error responses. It uses a real net/http server so HEAD body
// suppression and ServeMux 404s are contract-relevant, not recorder artifacts.
func TestHTTPContract(t *testing.T) {
	cfg := config.Default()
	cfg.RateBits = 100_000_000
	cfg.Limit = 2048

	pub := control.NewPublisher(cfg, "/run/tun-cake.sock", "9.9.9-p67", 4242)
	srv := httptest.NewServer(control.NewHTTPHandler(pub, "9.9.9-p67"))
	t.Cleanup(srv.Close)

	t.Run("before first snapshot", func(t *testing.T) {
		code, hdr, body := p67HTTPDo(t, http.MethodGet, srv.URL+"/healthz")
		if code != http.StatusServiceUnavailable {
			t.Fatalf("healthz status = %d, want 503", code)
		}
		if ct := hdr.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
			t.Errorf("healthz Content-Type = %q", ct)
		}
		if body != "no snapshot published yet\n" {
			t.Errorf("healthz body = %q", body)
		}
		if cc := hdr.Get("Cache-Control"); cc != "no-store" {
			t.Errorf("healthz Cache-Control = %q", cc)
		}

		code, hdr, body = p67HTTPDo(t, http.MethodGet, srv.URL+"/status")
		if code != http.StatusServiceUnavailable {
			t.Fatalf("status code = %d, want 503", code)
		}
		if ct := hdr.Get("Content-Type"); ct != "application/json" {
			t.Errorf("status Content-Type = %q", ct)
		}
		var payload struct {
			OK    bool   `json:"ok"`
			Error string `json:"error"`
		}
		if err := json.Unmarshal([]byte(body), &payload); err != nil {
			t.Fatalf("status body is not JSON: %v\n%s", err, body)
		}
		if payload.OK || payload.Error != "no snapshot published yet" {
			t.Errorf("status error payload = %+v", payload)
		}

		code, hdr, body = p67HTTPDo(t, http.MethodGet, srv.URL+"/metrics")
		if code != http.StatusOK {
			t.Fatalf("metrics status = %d, want 200", code)
		}
		if ct := hdr.Get("Content-Type"); ct != "text/plain; version=0.0.4; charset=utf-8" {
			t.Errorf("metrics Content-Type = %q", ct)
		}
		for _, want := range []string{
			`tun_cake_build_info{version="9.9.9-p67"} 1`,
			"tun_cake_up 0",
			"# TYPE tun_cake_up gauge",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("metrics before publish missing %q:\n%s", want, body)
			}
		}
		if strings.Contains(body, "tun_cake_packets_total") {
			t.Errorf("metrics before publish must not expose counters:\n%s", body)
		}
	})

	t.Run("method guard and unknown route", func(t *testing.T) {
		for _, path := range []string{"/metrics", "/healthz", "/status"} {
			code, hdr, body := p67HTTPDo(t, http.MethodPost, srv.URL+path)
			if code != http.StatusMethodNotAllowed {
				t.Errorf("POST %s = %d, want 405", path, code)
			}
			if allow := hdr.Get("Allow"); allow != "GET, HEAD" {
				t.Errorf("POST %s Allow = %q, want %q", path, allow, "GET, HEAD")
			}
			if !strings.HasPrefix(hdr.Get("Content-Type"), "text/plain") || body != "method not allowed\n" {
				t.Errorf("POST %s body = %q, Content-Type = %q", path, body, hdr.Get("Content-Type"))
			}
		}
		code, _, body := p67HTTPDo(t, http.MethodGet, srv.URL+"/not-an-endpoint")
		if code != http.StatusNotFound || body != "404 page not found\n" {
			t.Errorf("unknown route = %d %q, want 404", code, body)
		}
	})

	// Publish after the pre-snapshot assertions so both states are covered by
	// the same handler and publisher.
	pub.PublishAt(contractP67Snapshot(), time.Now())

	t.Run("after publish", func(t *testing.T) {
		code, hdr, body := p67HTTPDo(t, http.MethodGet, srv.URL+"/healthz")
		if code != http.StatusOK || body != "ok\n" {
			t.Fatalf("healthz = %d %q, want 200 ok", code, body)
		}
		if ct := hdr.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
			t.Errorf("healthz Content-Type = %q", ct)
		}

		code, hdr, body = p67HTTPDo(t, http.MethodGet, srv.URL+"/status")
		if code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body=%s", code, body)
		}
		if ct := hdr.Get("Content-Type"); ct != "application/json" {
			t.Errorf("status Content-Type = %q", ct)
		}
		var st control.Status
		if err := json.Unmarshal([]byte(body), &st); err != nil {
			t.Fatalf("status body is not JSON: %v\n%s", err, body)
		}
		if st.Version != "9.9.9-p67" || st.PID != 4242 || st.Socket != "/run/tun-cake.sock" {
			t.Errorf("status identity = version=%q pid=%d socket=%q", st.Version, st.PID, st.Socket)
		}
		if st.Config.FlowMode != cfg.FlowMode.String() || st.Config.RateBits != cfg.RateBits {
			t.Errorf("status config = %+v", st.Config)
		}
		if st.Global.Packets != 10 || st.Global.Bytes != 1280 || st.Global.Drops != 2 {
			t.Errorf("status global = %+v", st.Global)
		}
		if len(st.Tins) != 2 || st.Tins[0].SentPackets != 7 || st.FlowCount != 2 || st.ActiveFlows != 1 {
			t.Errorf("status rows = tins=%d flows=%d active=%d", len(st.Tins), st.FlowCount, st.ActiveFlows)
		}
		if st.ActiveQueues != 1 || st.QueueDepthPackets != 5 || st.QueueDepthBytes != 640 {
			t.Errorf("status queue = active=%d packets=%d bytes=%d",
				st.ActiveQueues, st.QueueDepthPackets, st.QueueDepthBytes)
		}

		// Field names are part of the JSON contract; decoding into a map spots
		// accidental renames/omissions that a struct decode would tolerate.
		var raw map[string]json.RawMessage
		if err := json.Unmarshal([]byte(body), &raw); err != nil {
			t.Fatalf("status raw JSON: %v", err)
		}
		for _, key := range []string{"version", "pid", "started_at", "uptime_ns", "snapshot_at", "config", "global", "connections", "tins", "active_queues", "queue_depth_packets", "queue_depth_bytes", "rtt_histogram", "tun_frames", "flow_count", "active_flows", "classify_hit_rate"} {
			if _, ok := raw[key]; !ok {
				t.Errorf("status JSON missing top-level key %q", key)
			}
		}
		if _, ok := raw["flows"]; ok {
			t.Errorf("status JSON must not embed flow rows")
		}

		code, hdr, body = p67HTTPDo(t, http.MethodGet, srv.URL+"/metrics")
		if code != http.StatusOK {
			t.Fatalf("metrics = %d, want 200", code)
		}
		if ct := hdr.Get("Content-Type"); ct != "text/plain; version=0.0.4; charset=utf-8" {
			t.Errorf("metrics Content-Type = %q", ct)
		}
		if cc := hdr.Get("Cache-Control"); cc != "no-store" {
			t.Errorf("metrics Cache-Control = %q", cc)
		}
		for _, want := range []string{
			"tun_cake_up 1",
			"tun_cake_packets_total 10",
			"tun_cake_bytes_total 1280",
			"tun_cake_drops_total 2",
			"tun_cake_active_queues 1",
			`tun_cake_flows{state="active"} 1`,
			`tun_cake_flows{state="idle"} 1`,
			`tun_cake_tin_sent_packets_total{tin="0"} 7`,
			`tun_cake_tin_sent_packets_total{tin="1"} 3`,
			"# TYPE tun_cake_rtt_seconds histogram",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("metrics after publish missing %q:\n%s", want, body)
			}
		}

		// HEAD is explicitly allowed; net/http must suppress the body while
		// keeping the status and media type.
		code, hdr, body = p67HTTPDo(t, http.MethodHead, srv.URL+"/status")
		if code != http.StatusOK {
			t.Errorf("HEAD /status = %d, want 200", code)
		}
		if body != "" {
			t.Errorf("HEAD /status body = %q, want empty", body)
		}
		if ct := hdr.Get("Content-Type"); ct != "application/json" {
			t.Errorf("HEAD /status Content-Type = %q", ct)
		}
	})
}
