package contract_test

import (
	"encoding/json"
	"io"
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

// surfaceSnapshot is a small but complete snapshot used by the HTTP surface
// contract. It is intentionally separate from metrics_contract_test.go's
// publishSample so the two files can evolve without sharing fixtures.
func surfaceSnapshot() stats.Snapshot {
	return stats.Snapshot{
		Global: stats.CounterSnapshot{
			Packets:        42,
			Bytes:          67200,
			Drops:          3,
			IngressDrops:   1,
			ClassifyHits:   40,
			ClassifyMisses: 2,
		},
		Connections: stats.ConnectionSnapshot{New: 6, Closed: 4, Abnormal: 1},
		Tins: []stats.TinSnapshot{{
			SentPackets: 42,
			SentBytes:   67200,
			Target:      5 * time.Millisecond,
			Interval:    100 * time.Millisecond,
		}},
		Flows: []stats.FlowSnapshot{{
			Tin:    0,
			Hash:   0x89abcdef,
			State:  "bulk",
			Active: true,
			QLen:   2,
		}},
		ActiveQueues:      1,
		QueueDepthPackets: 2,
		QueueDepthBytes:   128,
		TUN:               stats.TunFrameSnapshot{RxPackets: 5, TxPackets: 4},
	}
}

func publishedSurfaceHandler(t *testing.T) http.Handler {
	t.Helper()
	pub := control.NewPublisher(config.Default(), "./out/tun-cake.sock", "9.9.9", 4242)
	pub.PublishAt(surfaceSnapshot(), time.Now())
	return control.NewHTTPHandler(pub, "9.9.9")
}

func emptySurfaceHandler() http.Handler {
	pub := control.NewPublisher(config.Default(), "./out/tun-cake.sock", "9.9.9", 4242)
	return control.NewHTTPHandler(pub, "9.9.9")
}

func serveGet(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// TestHTTPSurfaceContract pins the read-only HTTP surface documented in
// docs/contract.md and docs/manual/observability.md: exact routes, method
// guards, status codes, Content-Type/Cache-Control headers and the JSON
// envelope. The handler is driven directly; no TCP listener is needed.
func TestHTTPSurfaceContract(t *testing.T) {
	t.Run("routes are exact", func(t *testing.T) {
		h := publishedSurfaceHandler(t)
		for _, path := range []string{"/metrics", "/healthz", "/status"} {
			if rec := serveGet(t, h, path); rec.Code != http.StatusOK {
				t.Errorf("GET %s = %d, want 200", path, rec.Code)
			}
		}
		for _, path := range []string{"/", "/nope", "/metrics/", "/healthz/", "/status/"} {
			rec := serveGet(t, h, path)
			if rec.Code != http.StatusNotFound {
				t.Errorf("GET %s = %d, want 404", path, rec.Code)
			}
			if !strings.Contains(rec.Body.String(), "404 page not found") {
				t.Errorf("GET %s body = %q", path, rec.Body.String())
			}
		}
	})

	t.Run("method guard", func(t *testing.T) {
		h := publishedSurfaceHandler(t)
		for _, path := range []string{"/metrics", "/healthz", "/status"} {
			for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader("x")))
				if rec.Code != http.StatusMethodNotAllowed {
					t.Errorf("%s %s = %d, want 405", method, path, rec.Code)
				}
				if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
					t.Errorf("%s %s Allow = %q, want %q", method, path, got, "GET, HEAD")
				}
				if !strings.Contains(rec.Body.String(), "method not allowed") {
					t.Errorf("%s %s body = %q", method, path, rec.Body.String())
				}
			}
		}
	})

	t.Run("healthz lifecycle", func(t *testing.T) {
		before := serveGet(t, emptySurfaceHandler(), "/healthz")
		if before.Code != http.StatusServiceUnavailable {
			t.Fatalf("healthz before publish = %d, want 503", before.Code)
		}
		if got := before.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
			t.Errorf("healthz 503 Content-Type = %q", got)
		}
		if got := before.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("healthz 503 Cache-Control = %q, want no-store", got)
		}
		if before.Body.String() != "no snapshot published yet\n" {
			t.Errorf("healthz 503 body = %q", before.Body.String())
		}

		after := serveGet(t, publishedSurfaceHandler(t), "/healthz")
		if after.Code != http.StatusOK {
			t.Fatalf("healthz after publish = %d, want 200", after.Code)
		}
		if got := after.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
			t.Errorf("healthz 200 Content-Type = %q", got)
		}
		if after.Body.String() != "ok\n" {
			t.Errorf("healthz 200 body = %q, want %q", after.Body.String(), "ok\\n")
		}
	})

	t.Run("status lifecycle", func(t *testing.T) {
		before := serveGet(t, emptySurfaceHandler(), "/status")
		if before.Code != http.StatusServiceUnavailable {
			t.Fatalf("status before publish = %d, want 503", before.Code)
		}
		if got := before.Header().Get("Content-Type"); got != "application/json" {
			t.Errorf("status 503 Content-Type = %q, want application/json", got)
		}
		if got := before.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("status 503 Cache-Control = %q, want no-store", got)
		}
		if strings.TrimSpace(before.Body.String()) != `{"ok":false,"error":"no snapshot published yet"}` {
			t.Errorf("status 503 body = %q", before.Body.String())
		}

		after := serveGet(t, publishedSurfaceHandler(t), "/status")
		if after.Code != http.StatusOK {
			t.Fatalf("status after publish = %d, want 200", after.Code)
		}
		if got := after.Header().Get("Content-Type"); got != "application/json" {
			t.Errorf("status 200 Content-Type = %q, want application/json", got)
		}
		if got := after.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("status 200 Cache-Control = %q, want no-store", got)
		}
	})

	t.Run("status json fields", func(t *testing.T) {
		rec := serveGet(t, publishedSurfaceHandler(t), "/status")
		var st struct {
			Version    string `json:"version"`
			PID        int    `json:"pid"`
			StartedAt  string `json:"started_at"`
			UptimeNS   int64  `json:"uptime_ns"`
			Socket     string `json:"socket"`
			SnapshotAt string `json:"snapshot_at"`
			Config     struct {
				Tun             string `json:"tun"`
				MTU             int    `json:"mtu"`
				RateBits        uint64 `json:"rate_bits"`
				FlowMode        string `json:"flow_mode"`
				TinMode         string `json:"tin_mode"`
				IntervalNS      int64  `json:"interval_ns"`
				TargetNS        int64  `json:"target_ns"`
				ECN             bool   `json:"ecn"`
				Limit           int    `json:"limit"`
				StatsIntervalNS int64  `json:"stats_interval_ns"`
			} `json:"config"`
			Global struct {
				Packets      uint64 `json:"packets"`
				Bytes        uint64 `json:"bytes"`
				Drops        uint64 `json:"drops"`
				IngressDrops uint64 `json:"ingress_drops"`
			} `json:"global"`
			Connections struct {
				New      uint64 `json:"new"`
				Closed   uint64 `json:"closed"`
				Abnormal uint64 `json:"abnormal"`
			} `json:"connections"`
			Tins []struct {
				SentPackets uint64 `json:"sent_packets"`
				SentBytes   uint64 `json:"sent_bytes"`
			} `json:"tins"`
			ActiveQueues      int `json:"active_queues"`
			QueueDepthPackets int `json:"queue_depth_packets"`
			QueueDepthBytes   int `json:"queue_depth_bytes"`
			RTT               struct {
				Count uint64 `json:"count"`
			} `json:"rtt_histogram"`
			TUN struct {
				RxPackets uint64 `json:"rx_packets"`
				TxPackets uint64 `json:"tx_packets"`
			} `json:"tun_frames"`
			FlowCount       int     `json:"flow_count"`
			ActiveFlows     int     `json:"active_flows"`
			ClassifyHitRate float64 `json:"classify_hit_rate"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
			t.Fatalf("decode /status: %v\n%s", err, rec.Body.String())
		}
		if st.Version != "9.9.9" || st.PID != 4242 || st.Socket != "./out/tun-cake.sock" {
			t.Errorf("identity fields = version=%q pid=%d socket=%q", st.Version, st.PID, st.Socket)
		}
		if st.StartedAt == "" || st.SnapshotAt == "" || st.UptimeNS < 0 {
			t.Errorf("timing fields = started_at=%q snapshot_at=%q uptime_ns=%d", st.StartedAt, st.SnapshotAt, st.UptimeNS)
		}
		if st.Config.Tun != "tun-cake0" || st.Config.MTU != 0 || st.Config.FlowMode != "triple" ||
			st.Config.TinMode != "besteffort" || !st.Config.ECN || st.Config.Limit != 10240 ||
			st.Config.IntervalNS != int64(100*time.Millisecond) || st.Config.TargetNS != int64(5*time.Millisecond) ||
			st.Config.StatsIntervalNS != int64(time.Second) {
			t.Errorf("config view = %+v", st.Config)
		}
		if st.Global.Packets != 42 || st.Global.Bytes != 67200 || st.Global.Drops != 3 || st.Global.IngressDrops != 1 {
			t.Errorf("global = %+v", st.Global)
		}
		if st.Connections.New != 6 || st.Connections.Closed != 4 || st.Connections.Abnormal != 1 {
			t.Errorf("connections = %+v", st.Connections)
		}
		if len(st.Tins) != 1 || st.Tins[0].SentPackets != 42 || st.Tins[0].SentBytes != 67200 {
			t.Errorf("tins = %+v", st.Tins)
		}
		if st.ActiveQueues != 1 || st.QueueDepthPackets != 2 || st.QueueDepthBytes != 128 {
			t.Errorf("queue fields = active=%d packets=%d bytes=%d", st.ActiveQueues, st.QueueDepthPackets, st.QueueDepthBytes)
		}
		if st.TUN.RxPackets != 5 || st.TUN.TxPackets != 4 {
			t.Errorf("tun_frames = %+v", st.TUN)
		}
		if st.FlowCount != 1 || st.ActiveFlows != 1 || math.Abs(st.ClassifyHitRate-40.0/42.0*100) > 1e-9 {
			t.Errorf("flow fields = count=%d active=%d hit_rate=%v", st.FlowCount, st.ActiveFlows, st.ClassifyHitRate)
		}
	})

	t.Run("metrics before publish", func(t *testing.T) {
		rec := serveGet(t, emptySurfaceHandler(), "/metrics")
		if rec.Code != http.StatusOK {
			t.Fatalf("metrics before publish = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); got != "text/plain; version=0.0.4; charset=utf-8" {
			t.Errorf("metrics Content-Type = %q", got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("metrics Cache-Control = %q, want no-store", got)
		}
		body := rec.Body.String()
		for _, want := range []string{
			"tun_cake_up 0",
			`tun_cake_build_info{version="9.9.9"} 1`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("metrics before publish missing %q:\n%s", want, body)
			}
		}
		if strings.Contains(body, "tun_cake_packets_total") {
			t.Errorf("metrics before publish must not advertise counters:\n%s", body)
		}
	})

	t.Run("metrics after publish", func(t *testing.T) {
		rec := serveGet(t, publishedSurfaceHandler(t), "/metrics")
		if rec.Code != http.StatusOK {
			t.Fatalf("metrics after publish = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{
			"tun_cake_up 1",
			"tun_cake_packets_total 42",
			"tun_cake_bytes_total 67200",
			"tun_cake_drops_total 3",
			`tun_cake_flows{state="active"} 1`,
			`tun_cake_connections_total{event="new"} 6`,
			`tun_cake_tin_sent_packets_total{tin="0"} 42`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("metrics after publish missing %q:\n%s", want, body)
			}
		}
	})

	t.Run("query string ignored", func(t *testing.T) {
		// Handlers match on path only, so monitoring systems may add cache
		// busters without breaking liveness.
		rec := serveGet(t, publishedSurfaceHandler(t), "/healthz?probe=1&x=y")
		if rec.Code != http.StatusOK || rec.Body.String() != "ok\n" {
			t.Fatalf("healthz with query = %d %q", rec.Code, rec.Body.String())
		}
	})

	t.Run("head has no body", func(t *testing.T) {
		// Use a real server: net/http strips the body for HEAD responses,
		// which a bare ResponseRecorder would not model.
		srv := httptest.NewServer(publishedSurfaceHandler(t))
		defer srv.Close()
		for _, path := range []string{"/metrics", "/healthz", "/status"} {
			resp, err := http.Head(srv.URL + path)
			if err != nil {
				t.Fatalf("HEAD %s: %v", path, err)
			}
			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			if err != nil {
				t.Fatalf("HEAD %s read: %v", path, err)
			}
			if resp.StatusCode != http.StatusOK {
				t.Errorf("HEAD %s = %d, want 200", path, resp.StatusCode)
			}
			if len(body) != 0 {
				t.Errorf("HEAD %s body = %q, want empty", path, body)
			}
			if resp.Header.Get("Content-Type") == "" {
				t.Errorf("HEAD %s has no Content-Type", path)
			}
		}
	})

	t.Run("server timeouts", func(t *testing.T) {
		srv := control.NewHTTPServer(control.NewPublisher(config.Default(), "", "9.9.9", 1), "9.9.9")
		if srv.Handler == nil {
			t.Fatal("NewHTTPServer returned a nil handler")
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
		if srv.MaxHeaderBytes != 16<<10 {
			t.Errorf("MaxHeaderBytes = %d, want %d", srv.MaxHeaderBytes, 16<<10)
		}
	})
}
