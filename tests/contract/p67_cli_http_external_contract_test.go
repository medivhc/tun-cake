package contract_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
)

// TestP67CLIExternalContract pins the operator-visible command-line surface
// that scripts and runbooks depend on: exit codes, the dry-run line format,
// flag pass-through, version/help output, and the fact that query filters are
// validated before any socket dial. It reuses the real binaries built by
// TestMain in cli_contract_test.go and never opens a device or a listener.
func TestP67CLIExternalContract(t *testing.T) {
	t.Run("version flag matches version subcommand", func(t *testing.T) {
		flagOut, flagErr, code := run(t, daemonBin, "-version")
		if code != 0 {
			t.Fatalf("-version exit = %d, want 0; stderr=%s", code, flagErr)
		}
		subOut, subErr, code := run(t, daemonBin, "version")
		if code != 0 {
			t.Fatalf("version exit = %d, want 0; stderr=%s", code, subErr)
		}
		if flagOut != subOut {
			t.Errorf("-version output %q != version output %q", flagOut, subOut)
		}
		if strings.TrimSpace(flagErr) != "" || strings.TrimSpace(subErr) != "" {
			t.Errorf("version wrote to stderr: %q / %q", flagErr, subErr)
		}
		got := strings.TrimSpace(flagOut)
		if got == "" || strings.ContainsAny(got, " \t") {
			t.Fatalf("version must be a single non-empty token, got %q", got)
		}
		if strings.Count(flagOut, "\n") != 1 {
			t.Errorf("version output must be exactly one line, got %q", flagOut)
		}
	})

	t.Run("dry-run line contract", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin)
		if code != 0 {
			t.Fatalf("dry-run exit = %d, want 0; stderr=%s", code, stderr)
		}
		if strings.TrimSpace(stderr) != "" {
			t.Errorf("dry-run wrote to stderr: %s", stderr)
		}
		for _, prefix := range []string{
			"tun-cake configuration: ",
			"internal rate: ",
			"control socket: ",
			"metrics listen: ",
			"runtime export: ",
		} {
			if n := strings.Count(stdout, prefix); n != 1 {
				t.Errorf("%q appears %d times, want exactly once:\n%s", prefix, n, stdout)
			}
		}
		if n := strings.Count(stdout, "\n"); n != 5 {
			t.Errorf("dry-run has %d lines, want 5:\n%s", n, stdout)
		}
		for _, token := range []string{
			"tun=tun-cake0", "mtu=0", "rate=0bit/s", "flow=triple",
			"tin=besteffort", "ecn=true", "wash=false",
			"stats_interval=1s", "conn_timeout=30s",
		} {
			if !strings.Contains(stdout, token) {
				t.Errorf("dry-run configuration missing %q:\n%s", token, stdout)
			}
		}
		if !strings.Contains(stdout, "control socket: "+control.DefaultSocketPath) {
			t.Errorf("dry-run must report the default socket %q:\n%s", control.DefaultSocketPath, stdout)
		}
	})

	t.Run("dry-run echoes flags without binding anything", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin,
			"-tun", "cake9", "-rate", "8000000", "-flow", "dual-dst", "-tin", "diffserv4",
			"-stats-interval", "2s", "-conn-timeout", "45s",
			"-socket", "/run/tun-cake.sock",
			"-metrics-listen", "127.0.0.1:19090",
			"-export-json", "/tmp/tun-cake-contract.jsonl",
		)
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		for _, want := range []string{
			"tun=cake9", "rate=8000000bit/s", "flow=dual-dst", "tin=diffserv4",
			"stats_interval=2s", "conn_timeout=45s",
			"internal rate: 1000000 B/s",
			"control socket: /run/tun-cake.sock",
			"metrics listen: 127.0.0.1:19090",
			"runtime export: /tmp/tun-cake-contract.jsonl",
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("dry-run missing %q:\n%s", want, stdout)
			}
		}
	})

	t.Run("missing config file fails with config prefix", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing.json")
		_, stderr, code := run(t, daemonBin, "-config", path)
		if code != 1 {
			t.Fatalf("exit = %d, want 1; stderr=%s", code, stderr)
		}
		if !strings.Contains(stderr, "tun-cake: config: read "+path) {
			t.Errorf("stderr must name the unreadable path with the config: prefix:\n%s", stderr)
		}
	})

	t.Run("status without a daemon exits 1 with the run hint", func(t *testing.T) {
		sock := filepath.Join(t.TempDir(), "absent.sock")
		_, stderr, code := run(t, daemonBin, "status", "-socket", sock)
		if code != 1 {
			t.Fatalf("exit = %d, want 1; stderr=%s", code, stderr)
		}
		for _, want := range []string{
			"tun-cake status: control: connect " + sock,
			"is `tun-cake -run` active?",
		} {
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr missing %q:\n%s", want, stderr)
			}
		}
	})

	t.Run("flows validates filters before dialing", func(t *testing.T) {
		sock := filepath.Join(t.TempDir(), "absent.sock")
		_, stderr, code := run(t, daemonBin, "flows", "-socket", sock, "-sort", "bogus")
		if code != 2 {
			t.Fatalf("exit = %d, want 2 (usage error); stderr=%s", code, stderr)
		}
		if !strings.Contains(stderr, "tun-cake flows: -sort must be one of") {
			t.Errorf("stderr missing the -sort contract:\n%s", stderr)
		}
		if strings.Contains(stderr, "control: connect") {
			t.Errorf("filter validation must happen before the socket dial:\n%s", stderr)
		}
	})

	t.Run("help version documents both spellings", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "help", "version")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		versionOut, _, code := run(t, daemonBin, "version")
		if code != 0 {
			t.Fatalf("version exit = %d", code)
		}
		for _, want := range []string{
			"Usage: tun-cake version",
			"tun-cake -version",
			strings.TrimSpace(versionOut),
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("help version missing %q:\n%s", want, stdout)
			}
		}
	})

	t.Run("help rejects unknown commands with exit 2", func(t *testing.T) {
		_, stderr, code := run(t, daemonBin, "help", "bogus")
		if code != 2 {
			t.Fatalf("exit = %d, want 2; stderr=%s", code, stderr)
		}
		if !strings.Contains(stderr, `tun-cake help: unknown command "bogus" (want status|flows|version)`) {
			t.Errorf("unexpected stderr:\n%s", stderr)
		}
	})
}

// TestP67HTTPExternalContract pins the read-only HTTP endpoints exposed by
// -metrics-listen. It drives control.NewHTTPHandler directly with
// httptest.ResponseRecorder, so no TCP listener or external network is needed,
// and reuses publishSample from metrics_contract_test.go for a deterministic
// snapshot.
func TestP67HTTPExternalContract(t *testing.T) {
	pub, prom := publishSample(t)
	handler := control.NewHTTPHandler(pub, "9.9.9")

	t.Run("metrics headers and exposition", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("/metrics status = %d, want 200", rec.Code)
		}
		if got, want := rec.Header().Get("Content-Type"), "text/plain; version=0.0.4; charset=utf-8"; got != want {
			t.Errorf("/metrics Content-Type = %q, want %q", got, want)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("/metrics Cache-Control = %q, want no-store", got)
		}
		body := rec.Body.String()
		if !strings.HasSuffix(body, "\n") {
			t.Error("/metrics body must end with a newline")
		}
		if !strings.Contains(body, `tun_cake_build_info{version="9.9.9"} 1`) {
			t.Errorf("/metrics missing build_info for version 9.9.9:\n%s", body)
		}
		if got := prom.mustSeries(t, "tun_cake_up", nil); got != 1 {
			t.Errorf("tun_cake_up = %v, want 1", got)
		}
		if got := prom.mustSeries(t, "tun_cake_packets_total", nil); got != 100 {
			t.Errorf("tun_cake_packets_total = %v, want 100", got)
		}
	})

	t.Run("healthz contract", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("/healthz status = %d, want 200", rec.Code)
		}
		if got, want := rec.Header().Get("Content-Type"), "text/plain; charset=utf-8"; got != want {
			t.Errorf("/healthz Content-Type = %q, want %q", got, want)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("/healthz Cache-Control = %q, want no-store", got)
		}
		if got := rec.Body.String(); got != "ok\n" {
			t.Errorf("/healthz body = %q, want %q", got, "ok\n")
		}
	})

	t.Run("status reflects the published snapshot", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("/status status = %d, want 200", rec.Code)
		}
		if got, want := rec.Header().Get("Content-Type"), "application/json"; got != want {
			t.Errorf("/status Content-Type = %q, want %q", got, want)
		}
		body := rec.Body.Bytes()
		if !bytes.HasSuffix(body, []byte("\n")) {
			t.Error("/status body must end with a newline")
		}
		// The encoder is configured with a two-space indent so operators can
		// read `curl /status` directly.
		if !strings.Contains(string(body), "\n  \"version\": \"9.9.9\"") {
			t.Errorf("/status is not indented JSON:\n%s", body)
		}
		var st control.Status
		if err := json.Unmarshal(body, &st); err != nil {
			t.Fatalf("decode /status: %v", err)
		}
		if st.Version != "9.9.9" || st.PID != 7 || st.Socket != "/tmp/x.sock" {
			t.Errorf("/status identity = version %q pid %d socket %q", st.Version, st.PID, st.Socket)
		}
		if st.Config.Tun != config.Default().TunName || st.Global.Packets != 100 {
			t.Errorf("/status payload = config.tun %q packets %d", st.Config.Tun, st.Global.Packets)
		}
		if len(st.Tins) != 1 || st.QueueDepthBytes != 640 {
			t.Errorf("/status tins=%d queue_depth_bytes=%d", len(st.Tins), st.QueueDepthBytes)
		}

		var keys map[string]json.RawMessage
		if err := json.Unmarshal(body, &keys); err != nil {
			t.Fatalf("decode /status keys: %v", err)
		}
		for _, key := range []string{
			"version", "pid", "started_at", "uptime_ns", "socket", "snapshot_at",
			"config", "global", "connections", "tins", "active_queues",
			"queue_depth_packets", "queue_depth_bytes", "rtt_histogram",
			"tun_frames", "flow_count", "active_flows", "classify_hit_rate",
		} {
			if _, ok := keys[key]; !ok {
				t.Errorf("/status missing required key %q", key)
			}
		}
	})

	t.Run("status payload equals CLI status -json", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status", nil))

		cli := &bytes.Buffer{}
		if err := control.WriteStatus(cli, pub.Status(), control.FormatJSON); err != nil {
			t.Fatalf("WriteStatus: %v", err)
		}
		var fromHTTP, fromCLI any
		if err := json.Unmarshal(rec.Body.Bytes(), &fromHTTP); err != nil {
			t.Fatalf("decode HTTP status: %v", err)
		}
		if err := json.Unmarshal(cli.Bytes(), &fromCLI); err != nil {
			t.Fatalf("decode CLI status: %v", err)
		}
		if !reflect.DeepEqual(fromHTTP, fromCLI) {
			t.Errorf("/status and `tun-cake status -json` diverged:\nHTTP: %s\nCLI:  %s", rec.Body, cli)
		}
	})

	t.Run("only GET and HEAD are allowed", func(t *testing.T) {
		for _, path := range []string{"/metrics", "/healthz", "/status"} {
			for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader("{}")))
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

	t.Run("HEAD is accepted", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, "/healthz", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("HEAD /healthz = %d, want 200", rec.Code)
		}
		if allow := rec.Header().Get("Allow"); allow != "" {
			t.Errorf("HEAD /healthz set Allow = %q", allow)
		}
	})

	t.Run("unknown path is 404", func(t *testing.T) {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/nope", nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET /nope = %d, want 404", rec.Code)
		}
	})

	t.Run("pre-publish endpoints degrade explicitly", func(t *testing.T) {
		cold := control.NewPublisher(config.Default(), "/tmp/cold.sock", "9.9.9", 1)
		coldHandler := control.NewHTTPHandler(cold, "9.9.9")

		rec := httptest.NewRecorder()
		coldHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("/healthz before publish = %d, want 503", rec.Code)
		}
		if got := rec.Body.String(); got != "no snapshot published yet\n" {
			t.Errorf("/healthz before publish body = %q", got)
		}

		rec = httptest.NewRecorder()
		coldHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status", nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("/status before publish = %d, want 503", rec.Code)
		}
		if got, want := rec.Header().Get("Content-Type"), "application/json"; got != want {
			t.Errorf("/status before publish Content-Type = %q, want %q", got, want)
		}
		var errBody struct {
			OK    bool   `json:"ok"`
			Error string `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil {
			t.Fatalf("decode pre-publish /status: %v", err)
		}
		if errBody.OK || errBody.Error != "no snapshot published yet" {
			t.Errorf("pre-publish /status = %+v", errBody)
		}

		rec = httptest.NewRecorder()
		coldHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		if rec.Code != http.StatusOK {
			t.Errorf("/metrics before publish = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "tun_cake_up 0") {
			t.Errorf("/metrics before publish must report up=0:\n%s", body)
		}
		if strings.Contains(body, "tun_cake_packets_total") {
			t.Errorf("/metrics before publish must not expose snapshot counters:\n%s", body)
		}
	})
}
