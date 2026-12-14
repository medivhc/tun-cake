package control

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/stats"
)

func TestHealthJSONAndVersionSurface(t *testing.T) {
	pub := NewPublisher(config.Default(), "", "0.4.0", 4242)
	h := NewHTTPHandler(pub, "0.4.0")

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz?format=json", nil)
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("starting healthz = %d", rec.Code)
	}
	var got Health
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.OK || got.Status != "starting" || got.Version != "0.4.0" || got.Service != "tun-cake" || got.PID != 4242 {
		t.Fatalf("starting health = %+v", got)
	}

	hist := stats.NewRTTHistogram()
	hist.Observe(10 * time.Millisecond)
	hist.Observe(20 * time.Millisecond)
	pub.Publish(stats.Snapshot{
		Global: stats.CounterSnapshot{Packets: 11, Drops: 2, IngressDrops: 1},
		RTT:    hist.Snapshot(),
		TUN:    stats.TunFrameSnapshot{RxErrors: 3, TxErrors: 4},
	})

	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("Accept", "application/json")
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("ready healthz = %d %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !got.OK || got.Status != "ready" || got.PID != 4242 || got.Uptime <= 0 {
		t.Fatalf("ready health = %+v", got)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"ok":true`) {
		t.Fatalf("/health = %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/version", nil))
	var v VersionInfo
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &v) != nil {
		t.Fatalf("/version = %d %s", rec.Code, rec.Body.String())
	}
	if v.Service != "tun-cake" || v.Version != "0.4.0" || v.PID != 4242 {
		t.Fatalf("version = %+v", v)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := rec.Body.String()
	for _, want := range []string{
		"tun_cake_requests_total 11",
		"tun_cake_errors_total 10",
		"tun_cake_latency_ms_p99 20",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/metrics missing %q", want)
		}
	}
}
