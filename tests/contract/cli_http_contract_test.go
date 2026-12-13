package contract_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
	"github.com/medivhc/tun-cake/internal/stats"
)

// TestDaemonCLIConfigAndErrorContract pins the operator-visible daemon CLI
// behavior that docs/contract.md lists as stable: config precedence, the
// stdout/stderr split, and the 0/1/2 exit-code taxonomy.
func TestDaemonCLIConfigAndErrorContract(t *testing.T) {
	t.Run("version spellings agree", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "version")
		if code != 0 {
			t.Fatalf("version exit = %d, want 0; stderr=%s", code, stderr)
		}
		if stderr != "" {
			t.Fatalf("version stderr = %q, want empty", stderr)
		}
		flagsOut, flagsErr, flagsCode := run(t, daemonBin, "-version")
		if flagsCode != 0 {
			t.Fatalf("-version exit = %d, want 0; stderr=%s", flagsCode, flagsErr)
		}
		if flagsErr != "" {
			t.Fatalf("-version stderr = %q, want empty", flagsErr)
		}
		if strings.TrimSpace(stdout) == "" || stdout != flagsOut {
			t.Fatalf("version output mismatch: %q vs %q", stdout, flagsOut)
		}
	})

	t.Run("file defaults are overridden by explicit flags", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := filepath.Join(dir, "config.json")
		if err := os.WriteFile(cfgPath, []byte(`{
			"tun": "contract0",
			"rate_bits": 100000000,
			"flow_mode": "hosts",
			"tin_mode": "diffserv4"
		}`), 0o600); err != nil {
			t.Fatal(err)
		}

		stdout, stderr, code := run(t, daemonBin, "-config", cfgPath, "-rate", "200000000", "-tin", "besteffort")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		for _, want := range []string{
			"tun-cake configuration:",
			"tun=contract0",
			"rate=200000000bit/s",
			"flow=hosts",
			"tin=besteffort",
			"internal rate: 25000000 B/s",
			"control socket: ./out/tun-cake.sock",
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("stdout missing %q:\n%s", want, stdout)
			}
		}
	})

	errorCases := []struct {
		name    string
		file    string
		args    []string
		wantErr string
	}{
		{
			name:    "missing config file",
			args:    []string{"-config", filepath.Join(t.TempDir(), "does-not-exist.json")},
			wantErr: "tun-cake: config: read",
		},
		{
			name:    "malformed config JSON",
			file:    `{"rate_bits":`,
			wantErr: "parse JSON",
		},
		{
			name:    "invalid config value",
			file:    `{"interval": "0s"}`,
			wantErr: "config: interval must be > 0",
		},
		{
			name:    "invalid log format",
			args:    []string{"-log-format", "yaml"},
			wantErr: `logging: unknown format "yaml"`,
		},
	}
	for _, tc := range errorCases {
		t.Run(tc.name, func(t *testing.T) {
			args := tc.args
			if tc.file != "" {
				path := filepath.Join(t.TempDir(), "config.json")
				if err := os.WriteFile(path, []byte(tc.file), 0o600); err != nil {
					t.Fatal(err)
				}
				args = []string{"-config", path}
			}
			stdout, stderr, code := run(t, daemonBin, args...)
			if code != 1 {
				t.Fatalf("exit = %d, want 1; stderr=%s", code, stderr)
			}
			if stdout != "" {
				t.Errorf("stdout = %q, want empty on error", stdout)
			}
			if !strings.Contains(stderr, tc.wantErr) {
				t.Errorf("stderr missing %q:\n%s", tc.wantErr, stderr)
			}
		})
	}

	t.Run("query failures exit 1 and keep stdout empty", func(t *testing.T) {
		socket := filepath.Join(t.TempDir(), "no-daemon.sock")
		for _, sub := range []string{"status", "flows"} {
			stdout, stderr, code := run(t, daemonBin, sub, "-socket", socket)
			if code != 1 {
				t.Errorf("%s exit = %d, want 1; stderr=%s", sub, code, stderr)
			}
			if stdout != "" {
				t.Errorf("%s stdout = %q, want empty", sub, stdout)
			}
			if !strings.Contains(stderr, "tun-cake "+sub+":") {
				t.Errorf("%s stderr missing command prefix:\n%s", sub, stderr)
			}
		}
	})

	t.Run("help misuse exits 2", func(t *testing.T) {
		for _, args := range [][]string{
			{"help", "frobnicate"},
			{"help", "status", "extra"},
		} {
			stdout, stderr, code := run(t, daemonBin, args...)
			if code != 2 {
				t.Errorf("%v exit = %d, want 2", args, code)
			}
			if stdout != "" {
				t.Errorf("%v stdout = %q, want empty", args, stdout)
			}
			if stderr == "" {
				t.Errorf("%v stderr is empty, want a diagnostic", args)
			}
		}
	})
}

// TestHTTPEndpointContract pins the HTTP surface exposed by
// -metrics-listen: method guards, content types, status transitions before and
// after the first snapshot, and the JSON shape shared with `status -json`.
// httptest.NewServer binds an ephemeral 127.0.0.1 port, so the test needs no
// privileges, fixed port, or external network.
func TestHTTPEndpointContract(t *testing.T) {
	const snapshots = "/tmp/tun-cake-contract.sock"
	pub := control.NewPublisher(config.Default(), snapshots, "9.9.9", 4242)
	srv := httptest.NewServer(control.NewHTTPHandler(pub, "9.9.9"))
	defer srv.Close()

	client := &http.Client{Timeout: 2 * time.Second}
	do := func(method, path string) (int, http.Header, string) {
		t.Helper()
		req, err := http.NewRequest(method, srv.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("%s %s: read body: %v", method, path, err)
		}
		return resp.StatusCode, resp.Header, string(body)
	}
	require := func(name, got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}

	// Before the first publish /healthz and /status report 503, while
	// /metrics stays scrapeable with tun_cake_up 0.
	code, hdr, body := do(http.MethodGet, "/healthz")
	if code != http.StatusServiceUnavailable {
		t.Fatalf("healthz before publish = %d, want 503", code)
	}
	require("healthz content-type", hdr.Get("Content-Type"), "text/plain; charset=utf-8")
	require("healthz cache-control", hdr.Get("Cache-Control"), "no-store")
	require("healthz body", body, "no snapshot published yet\n")

	code, hdr, body = do(http.MethodGet, "/status")
	if code != http.StatusServiceUnavailable {
		t.Fatalf("status before publish = %d, want 503", code)
	}
	require("status content-type", hdr.Get("Content-Type"), "application/json")
	require("status cache-control", hdr.Get("Cache-Control"), "no-store")
	var errEnvelope struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal([]byte(body), &errEnvelope); err != nil {
		t.Fatalf("status error body is not JSON: %v\n%s", err, body)
	}
	if errEnvelope.OK || errEnvelope.Error != "no snapshot published yet" {
		t.Fatalf("status error envelope = %+v", errEnvelope)
	}

	code, hdr, body = do(http.MethodGet, "/metrics")
	if code != http.StatusOK {
		t.Fatalf("metrics before publish = %d, want 200", code)
	}
	require("metrics content-type", hdr.Get("Content-Type"), "text/plain; version=0.0.4; charset=utf-8")
	require("metrics cache-control", hdr.Get("Cache-Control"), "no-store")
	for _, want := range []string{
		`tun_cake_build_info{version="9.9.9"} 1`,
		"tun_cake_up 0",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics before publish missing %q:\n%s", want, body)
		}
	}

	// The handler is read-only and advertises the allowed methods.
	code, hdr, body = do(http.MethodPost, "/status")
	if code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /status = %d, want 405", code)
	}
	require("Allow", hdr.Get("Allow"), "GET, HEAD")
	require("method error body", body, "method not allowed\n")

	code, hdr, body = do(http.MethodGet, "/not-a-route")
	if code != http.StatusNotFound {
		t.Fatalf("unknown path = %d, want 404", code)
	}
	require("404 content-type", hdr.Get("Content-Type"), "text/plain; charset=utf-8")
	require("404 body", body, "404 page not found\n")

	// After publish, /status must be the same JSON document as `status -json`
	// and /healthz must flip to 200.
	snapshot := stats.Snapshot{
		Global: stats.CounterSnapshot{
			Packets:        12,
			Bytes:          3456,
			Drops:          1,
			ClassifyHits:   3,
			ClassifyMisses: 1,
		},
		Connections:       stats.ConnectionSnapshot{New: 2, Closed: 1},
		Tins:              []stats.TinSnapshot{{SentPackets: 12, SentBytes: 3456, QueuedPackets: 1, BacklogBytes: 3456}},
		ActiveQueues:      1,
		QueueDepthPackets: 1,
		QueueDepthBytes:   3456,
		TUN:               stats.TunFrameSnapshot{RxPackets: 12, RxBytes: 3456, TxPackets: 12, TxBytes: 3456},
	}
	pub.Publish(snapshot)

	code, hdr, body = do(http.MethodGet, "/status")
	if code != http.StatusOK {
		t.Fatalf("status after publish = %d, want 200; body=%s", code, body)
	}
	require("status content-type", hdr.Get("Content-Type"), "application/json")
	require("status cache-control", hdr.Get("Cache-Control"), "no-store")

	var st control.Status
	if err := json.Unmarshal([]byte(body), &st); err != nil {
		t.Fatalf("decode /status: %v\n%s", err, body)
	}
	if st.Version != "9.9.9" || st.PID != 4242 || st.Socket != snapshots {
		t.Fatalf("status identity = version=%q pid=%d socket=%q", st.Version, st.PID, st.Socket)
	}
	if st.Config.Tun != config.Default().TunName {
		t.Errorf("status config.tun = %q, want %q", st.Config.Tun, config.Default().TunName)
	}
	if st.Global.Packets != 12 || st.Global.Bytes != 3456 || st.Connections.New != 2 {
		t.Errorf("status counters = %+v / %+v", st.Global, st.Connections)
	}
	if len(st.Tins) != 1 || st.Tins[0].SentPackets != 12 || st.ActiveQueues != 1 {
		t.Errorf("status tins/queues = %+v active=%d", st.Tins, st.ActiveQueues)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal([]byte(body), &top); err != nil {
		t.Fatalf("decode /status keys: %v", err)
	}
	for _, key := range []string{"version", "pid", "started_at", "snapshot_at", "config", "global", "tins", "rtt_histogram", "tun_frames", "flow_count", "active_flows"} {
		if _, ok := top[key]; !ok {
			t.Errorf("/status JSON missing key %q", key)
		}
	}
	if _, ok := top["ok"]; ok {
		t.Errorf("/status success payload must not use the error envelope")
	}

	code, hdr, body = do(http.MethodGet, "/healthz")
	if code != http.StatusOK {
		t.Fatalf("healthz after publish = %d, want 200", code)
	}
	require("healthz content-type", hdr.Get("Content-Type"), "text/plain; charset=utf-8")
	require("healthz body", body, "ok\n")

	code, hdr, body = do(http.MethodHead, "/healthz")
	if code != http.StatusOK {
		t.Fatalf("HEAD /healthz = %d, want 200", code)
	}
	require("HEAD content-type", hdr.Get("Content-Type"), "text/plain; charset=utf-8")
	require("HEAD body", body, "")

	code, _, body = do(http.MethodGet, "/metrics")
	if code != http.StatusOK {
		t.Fatalf("metrics after publish = %d, want 200", code)
	}
	for _, want := range []string{
		"tun_cake_up 1",
		"tun_cake_packets_total 12",
		"tun_cake_bytes_total 3456",
		`tun_cake_tin_sent_bytes_total{tin="0"} 3456`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("metrics after publish missing %q:\n%s", want, body)
		}
	}
}
