package contract_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/medivhc/tun-cake/internal/netlink"
)

// TestI5HTTPFleetSurfaceContract pins the W-I5 additions to the read-only HTTP
// surface: the JSON health shape, /version and the fleet metric aliases. The
// legacy /healthz text contract is asserted here too so a future JSON migration
// cannot silently break existing probes.
func TestI5HTTPFleetSurfaceContract(t *testing.T) {
	h := publishedSurfaceHandler(t)

	t.Run("healthz keeps the text contract by default", func(t *testing.T) {
		rec := serveGet(t, h, "/healthz")
		if rec.Code != http.StatusOK || rec.Body.String() != "ok\n" {
			t.Fatalf("/healthz = %d %q", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
			t.Fatalf("/healthz Content-Type = %q", got)
		}
	})

	t.Run("healthz json opt-in", func(t *testing.T) {
		rec := serveGet(t, h, "/healthz?format=json")
		if rec.Code != http.StatusOK {
			t.Fatalf("/healthz?format=json = %d", rec.Code)
		}
		var got struct {
			OK      bool   `json:"ok"`
			Status  string `json:"status"`
			Version string `json:"version"`
			Service string `json:"service"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if !got.OK || got.Status != "ready" || got.Version != "9.9.9" || got.Service != "tun-cake" {
			t.Fatalf("json health = %+v", got)
		}

		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		req.Header.Set("Accept", "application/json")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if !strings.Contains(rec.Body.String(), `"ok":true`) {
			t.Fatalf("Accept-driven health = %s", rec.Body.String())
		}
	})

	t.Run("health alias and version identity", func(t *testing.T) {
		rec := serveGet(t, h, "/health")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ready"`) {
			t.Fatalf("/health = %d %s", rec.Code, rec.Body.String())
		}
		rec = serveGet(t, h, "/version")
		var v struct {
			Service string `json:"service"`
			Version string `json:"version"`
			PID     int    `json:"pid"`
		}
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &v) != nil {
			t.Fatalf("/version = %d %s", rec.Code, rec.Body.String())
		}
		if v.Service != "tun-cake" || v.Version != "9.9.9" || v.PID != 4242 {
			t.Fatalf("version = %+v", v)
		}
	})

	t.Run("fleet metric aliases", func(t *testing.T) {
		body := serveGet(t, h, "/metrics").Body.String()
		for _, want := range []string{
			"tun_cake_requests_total 42",
			"tun_cake_errors_total 4",
			"tun_cake_latency_ms_p99 0",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("/metrics missing %q", want)
			}
		}
	})
}

// TestI5NetlinkCLIContract drives the real binary. The demo is a contract
// rehearsal, not an end-to-end fleet run: tun-cake is the only real hop and the
// report must say so.
func TestI5NetlinkCLIContract(t *testing.T) {
	t.Run("help and misuse", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "netlink")
		if code != 2 || !strings.Contains(stderr, "Usage:") {
			t.Fatalf("netlink = %d stdout=%q stderr=%q", code, stdout, stderr)
		}
		stdout, stderr, code = run(t, daemonBin, "help", "netlink")
		if code != 0 || !strings.Contains(stdout, "tun-cake netlink check") || stderr != "" {
			t.Fatalf("help netlink = %d stdout=%q stderr=%q", code, stdout, stderr)
		}
	})

	t.Run("demo detects a fault and labels doubles", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "netlink", "demo", "-json", "-dir", t.TempDir(), "-trace-id", "0xfeedface")
		if code != 0 {
			t.Fatalf("demo = %d stderr=%s", code, stderr)
		}
		var report netlink.DemoReport
		if err := json.Unmarshal([]byte(stdout), &report); err != nil {
			t.Fatalf("decode demo report: %v\n%s", err, stdout)
		}
		if !report.Initial.OK || !report.RealTunCake {
			t.Fatalf("initial report = %+v", report.Initial)
		}
		if !report.FaultDetected || !report.Redispatch {
			t.Fatalf("G-INT rehearsal = detected:%v redispatch:%v", report.FaultDetected, report.Redispatch)
		}
		doubles := 0
		sawTunCake := false
		for _, hop := range report.Initial.Hops {
			if hop.Double {
				doubles++
			}
			if hop.Hop == "tun-cake" {
				sawTunCake = !hop.Double
			}
			if hop.TraceEvents == 0 {
				t.Errorf("hop %s has no shared-trace evidence", hop.Hop)
			}
		}
		if doubles != 5 || !sawTunCake {
			t.Fatalf("doubles=%d real tun-cake=%v", doubles, sawTunCake)
		}
		if len(report.Notes) == 0 || !strings.Contains(strings.Join(report.Notes, " "), "design-only") {
			t.Fatalf("report does not label the simulated hops: %v", report.Notes)
		}
	})

	t.Run("check rejects a missing registry", func(t *testing.T) {
		t.Setenv("PLTN_NETLINK_REGISTRY", "")
		_, stderr, code := run(t, daemonBin, "netlink", "check", "-registry", "")
		if code != 1 || !strings.Contains(stderr, "no registry path") {
			t.Fatalf("check = %d stderr=%q", code, stderr)
		}
	})
}
