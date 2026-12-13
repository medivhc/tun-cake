package contract_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/control"
)

// TestP67DaemonFlagExitTaxonomy fixes the two different failure paths in the
// daemon flag parser:
//
//   - flag.Func parse failures (enum names) are usage errors: exit 2.
//   - values that parse but fail config.Validate (MTU/rate/interval) or the
//     logging/export checks are runtime config errors: exit 1.
//
// Scripts distinguish these by exit code, so the split is part of the CLI
// contract documented in docs/contract.md.
func TestP67DaemonFlagExitTaxonomy(t *testing.T) {
	cases := []struct {
		name   string
		args   []string
		code   int
		stderr string
	}{
		{
			name:   "invalid log level is runtime config error",
			args:   []string{"-log-level", "bogus"},
			code:   1,
			stderr: `tun-cake: logging: unknown level "bogus" (want debug|info|warn|error)`,
		},
		{
			name:   "negative export interval is runtime config error",
			args:   []string{"-export-interval", "-1s"},
			code:   1,
			stderr: "tun-cake: export-interval must be >= 0",
		},
		{
			name:   "mtu below ipv4 minimum",
			args:   []string{"-mtu", "10"},
			code:   1,
			stderr: "tun-cake: config: MTU 10 is below the IPv4 minimum 68",
		},
		{
			name:   "rate that truncates to zero bytes per second",
			args:   []string{"-rate", "4"},
			code:   1,
			stderr: "tun-cake: config: rate 4 bit/s truncates to 0 B/s; use 0 or >= 8",
		},
		{
			name:   "zero interval",
			args:   []string{"-interval", "0s"},
			code:   1,
			stderr: "tun-cake: config: interval must be > 0",
		},
		{
			name:   "target exceeding interval",
			args:   []string{"-target", "200ms", "-interval", "100ms"},
			code:   1,
			stderr: "tun-cake: config: target 200ms exceeds interval 100ms",
		},
		{
			name:   "unknown flow mode is a flag parse error",
			args:   []string{"-flow", "bogus"},
			code:   2,
			stderr: `invalid value "bogus" for flag -flow: config: unknown flow mode "bogus"`,
		},
		{
			name:   "unknown tin mode is a flag parse error",
			args:   []string{"-tin", "bogus"},
			code:   2,
			stderr: `invalid value "bogus" for flag -tin: config: unknown tin mode "bogus"`,
		},
		{
			name:   "unknown ack filter is a flag parse error",
			args:   []string{"-ack-filter", "bogus"},
			code:   2,
			stderr: `invalid value "bogus" for flag -ack-filter: config: unknown ack-filter mode "bogus"`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stdout, stderr, code := run(t, daemonBin, tc.args...)
			if code != tc.code {
				t.Fatalf("exit = %d, want %d; stderr=%s", code, tc.code, stderr)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
			if !strings.Contains(stderr, tc.stderr) {
				t.Errorf("stderr missing %q:\n%s", tc.stderr, stderr)
			}
			// Enum parse errors are reported by the flag package, which also
			// prints the daemon usage block. Post-parse config errors do not.
			if tc.code == 2 && !strings.Contains(stderr, "Usage:") {
				t.Errorf("flag parse error did not print usage:\n%s", stderr)
			}
			if tc.code == 1 && strings.Contains(stderr, "Usage:") {
				t.Errorf("config validation error leaked usage:\n%s", stderr)
			}
		})
	}
}

// TestP67HTTPTransportExtras complements the handler-level tests with real
// net/http transport semantics: HEAD must not carry a body on any route, every
// registered route must reject non-GET/HEAD with the same 405 envelope, and a
// successful /status payload must not leak the internal flows table or the
// error envelope.
func TestP67HTTPTransportExtras(t *testing.T) {
	pub, _ := publishSample(t)
	srv := httptest.NewServer(control.NewHTTPHandler(pub, "9.9.9"))
	t.Cleanup(srv.Close)

	client := &http.Client{Timeout: 5 * time.Second}
	request := func(method, path string) (int, http.Header, string) {
		t.Helper()
		req, err := http.NewRequest(method, srv.URL+path, nil)
		if err != nil {
			t.Fatalf("new %s %s: %v", method, path, err)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read %s %s: %v", method, path, err)
		}
		return resp.StatusCode, resp.Header, string(body)
	}

	t.Run("HEAD carries headers but no body on every route", func(t *testing.T) {
		cases := []struct {
			path string
			ct   string
		}{
			{"/metrics", "text/plain; version=0.0.4; charset=utf-8"},
			{"/healthz", "text/plain; charset=utf-8"},
			{"/status", "application/json"},
		}
		for _, tc := range cases {
			code, hdr, body := request(http.MethodHead, tc.path)
			if code != http.StatusOK {
				t.Errorf("HEAD %s = %d, want 200", tc.path, code)
			}
			if got := hdr.Get("Content-Type"); got != tc.ct {
				t.Errorf("HEAD %s Content-Type = %q, want %q", tc.path, got, tc.ct)
			}
			if got := hdr.Get("Cache-Control"); got != "no-store" {
				t.Errorf("HEAD %s Cache-Control = %q, want no-store", tc.path, got)
			}
			if body != "" {
				t.Errorf("HEAD %s body = %q, want empty", tc.path, body)
			}
		}
	})

	t.Run("all registered routes share the 405 envelope", func(t *testing.T) {
		for _, path := range []string{"/metrics", "/healthz", "/status"} {
			for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
				code, hdr, body := request(method, path)
				if code != http.StatusMethodNotAllowed {
					t.Errorf("%s %s = %d, want 405", method, path, code)
				}
				if got := hdr.Get("Allow"); got != "GET, HEAD" {
					t.Errorf("%s %s Allow = %q, want GET, HEAD", method, path, got)
				}
				if !strings.HasPrefix(hdr.Get("Content-Type"), "text/plain") {
					t.Errorf("%s %s Content-Type = %q", method, path, hdr.Get("Content-Type"))
				}
				if body != "method not allowed\n" {
					t.Errorf("%s %s body = %q", method, path, body)
				}
			}
		}
	})

	t.Run("status success payload has no flows table or error envelope", func(t *testing.T) {
		code, hdr, body := request(http.MethodGet, "/status")
		if code != http.StatusOK {
			t.Fatalf("GET /status = %d, want 200", code)
		}
		if got := hdr.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", got)
		}
		var keys map[string]json.RawMessage
		if err := json.Unmarshal([]byte(body), &keys); err != nil {
			t.Fatalf("decode /status: %v\n%s", err, body)
		}
		for _, forbidden := range []string{"flows", "ok", "error"} {
			if _, ok := keys[forbidden]; ok {
				t.Errorf("/status success payload must not contain %q:\n%s", forbidden, body)
			}
		}
		for _, required := range []string{"version", "pid", "snapshot_at", "config", "global", "tins", "classify_hit_rate"} {
			if _, ok := keys[required]; !ok {
				t.Errorf("/status missing required key %q", required)
			}
		}
	})
}
