package contract_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
	"github.com/medivhc/tun-cake/internal/stats"
)

// runP67CLI executes the daemon binary built by TestMain. It exists as a
// separate helper from cli_contract_test.go's run() so this file can be read
// as one self-contained contract: every assertion below names the flag, exit
// code and stream it pins.
func runP67CLI(t *testing.T, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errb strings.Builder
	cmd := exec.Command(daemonBin, args...)
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run %s %v: %v", daemonBin, args, err)
		}
		code = ee.ExitCode()
	}
	return out.String(), errb.String(), code
}

// p67Snapshot is a deterministic engine snapshot used by both the CLI socket
// test and the HTTP handler test. Values are chosen so every JSON field in the
// operator-visible contract is non-zero and easy to recognize.
func p67Snapshot() stats.Snapshot {
	hist := stats.NewRTTHistogram()
	hist.Observe(5 * time.Millisecond)
	hist.Observe(50 * time.Millisecond)
	return stats.Snapshot{
		Global: stats.CounterSnapshot{
			Packets: 100, Bytes: 128000, Drops: 4, ECNMarks: 2,
			Overlimits: 2, BlueDrops: 1, BufferDrops: 1, IngressDrops: 1,
			ClassifyHits: 90, ClassifyMisses: 10,
		},
		Connections: stats.ConnectionSnapshot{New: 5, Closed: 3, Abnormal: 1},
		Tins: []stats.TinSnapshot{{
			SentPackets: 100, SentBytes: 128000, Dropped: 4, ECNMarked: 2,
			ClassifyHits: 90, ClassifyMisses: 10, BacklogBytes: 2560,
			QueuedPackets: 2, ActiveBulk: 1,
			AvgDelay: 5 * time.Millisecond, PeakDelay: 50 * time.Millisecond,
			Target: 5 * time.Millisecond, Interval: 100 * time.Millisecond,
			RTT: hist.Snapshot(),
		}},
		Flows: []stats.FlowSnapshot{
			{Tin: 0, Hash: 0x00000001, State: "bulk", Active: true, QLen: 2,
				Backlog: 2560, Packets: 80, Bytes: 102400, Proto: "tcp",
				Src: "10.0.0.1", Dst: "10.0.0.2", SPort: 12345, DPort: 443},
			{Tin: 0, Hash: 0x00000002, State: "idle", Active: false,
				Packets: 20, Bytes: 25600, Proto: "udp",
				Src: "10.0.0.3", Dst: "10.0.0.4", SPort: 5353, DPort: 53},
		},
		ActiveQueues:      1,
		QueueDepthPackets: 2,
		QueueDepthBytes:   2560,
		RTT:               hist.Snapshot(),
		TUN: stats.TunFrameSnapshot{
			RxPackets: 7, RxBytes: 7000, TxPackets: 3, TxBytes: 3000,
			RxErrors: 1, TxErrors: 2,
		},
	}
}

// TestP67CLIContract pins the operator-visible command line: flags, exit
// codes, stdout/stderr routing and the two live query subcommands.
func TestP67CLIContract(t *testing.T) {
	t.Run("dry-run config is printed and exits 0", func(t *testing.T) {
		stdout, stderr, code := runP67CLI(t)
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		for _, want := range []string{
			"tun-cake configuration:",
			"flow=triple",
			"tin=besteffort",
			"interval=100ms",
			"target=5ms",
			"internal rate: 0 B/s",
			"control socket:",
			"metrics listen:",
			"runtime export:",
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("stdout missing %q:\n%s", want, stdout)
			}
		}
		if stderr != "" {
			t.Errorf("dry-run wrote to stderr: %q", stderr)
		}
	})

	t.Run("version flag and subcommand agree", func(t *testing.T) {
		flagOut, flagErr, flagCode := runP67CLI(t, "-version")
		subOut, subErr, subCode := runP67CLI(t, "version")
		if flagCode != 0 || subCode != 0 {
			t.Fatalf("exit codes = %d/%d, want 0/0; stderr=%q/%q", flagCode, subCode, flagErr, subErr)
		}
		if strings.TrimSpace(flagOut) == "" {
			t.Fatal("-version printed nothing")
		}
		if flagOut != subOut {
			t.Errorf("-version = %q, version = %q; want identical output", flagOut, subOut)
		}
		if strings.Contains(flagOut, "tun-cake configuration:") {
			t.Errorf("-version leaked the dry-run output: %q", flagOut)
		}
	})

	t.Run("help exit codes and scoped usage", func(t *testing.T) {
		cases := []struct {
			cmd  string
			want string
		}{
			{"status", "Usage: tun-cake status"},
			{"flows", "Usage: tun-cake flows"},
			{"version", "Usage: tun-cake version"},
		}
		for _, tc := range cases {
			stdout, stderr, code := runP67CLI(t, "help", tc.cmd)
			if code != 0 {
				t.Fatalf("help %s exit = %d, want 0; stderr=%s", tc.cmd, code, stderr)
			}
			if !strings.Contains(stdout, tc.want) {
				t.Errorf("help %s stdout missing %q:\n%s", tc.cmd, tc.want, stdout)
			}
		}

		_, stderr, code := runP67CLI(t, "help", "bogus")
		if code != 2 {
			t.Fatalf("help bogus exit = %d, want 2", code)
		}
		if !strings.Contains(stderr, `unknown command "bogus"`) {
			t.Errorf("stderr = %q", stderr)
		}

		_, stderr, code = runP67CLI(t, "help", "status", "extra")
		if code != 2 {
			t.Fatalf("help status extra exit = %d, want 2", code)
		}
		if !strings.Contains(stderr, `unexpected argument "extra"`) {
			t.Errorf("stderr = %q", stderr)
		}
	})

	t.Run("unknown flag and stray argument exit 2", func(t *testing.T) {
		_, stderr, code := runP67CLI(t, "-not-a-real-flag")
		if code != 2 {
			t.Fatalf("unknown flag exit = %d, want 2", code)
		}
		if !strings.Contains(stderr, "flag provided but not defined") ||
			!strings.Contains(stderr, "Usage:") {
			t.Errorf("stderr = %q", stderr)
		}

		_, stderr, code = runP67CLI(t, "frobnicate")
		if code != 2 {
			t.Fatalf("stray argument exit = %d, want 2", code)
		}
		if !strings.Contains(stderr, `unexpected argument "frobnicate"`) ||
			!strings.Contains(stderr, "tun-cake help") {
			t.Errorf("stderr = %q", stderr)
		}
	})

	t.Run("config file loads then flags override", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "tun-cake.json")
		if err := os.WriteFile(path, []byte(
			`{"mtu":1400,"rate_bits":1000000,"flow_mode":"dual-src","tin_mode":"diffserv4"}`,
		), 0o600); err != nil {
			t.Fatal(err)
		}

		stdout, stderr, code := runP67CLI(t, "-config", path)
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		for _, want := range []string{
			"mtu=1400",
			"rate=1000000bit/s",
			"flow=dual-src",
			"tin=diffserv4",
			"internal rate: 125000 B/s",
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("config-file stdout missing %q:\n%s", want, stdout)
			}
		}

		stdout, stderr, code = runP67CLI(t, "-config", path, "-rate", "2000000")
		if code != 0 {
			t.Fatalf("override exit = %d, want 0; stderr=%s", code, stderr)
		}
		if !strings.Contains(stdout, "rate=2000000bit/s") ||
			!strings.Contains(stdout, "internal rate: 250000 B/s") {
			t.Errorf("explicit -rate did not override the file:\n%s", stdout)
		}
	})

	t.Run("config errors exit 1 with the tun-cake prefix", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "absent.json")
		_, stderr, code := runP67CLI(t, "-config", missing)
		if code != 1 {
			t.Fatalf("missing config exit = %d, want 1", code)
		}
		if !strings.HasPrefix(stderr, "tun-cake: config: read ") {
			t.Errorf("stderr = %q", stderr)
		}

		_, stderr, code = runP67CLI(t, "-mtu", "10")
		if code != 1 {
			t.Fatalf("invalid mtu exit = %d, want 1", code)
		}
		if !strings.HasPrefix(stderr, "tun-cake: config: ") ||
			!strings.Contains(stderr, "below the IPv4 minimum") {
			t.Errorf("stderr = %q", stderr)
		}
	})

	t.Run("status and flows reject bad query flags with exit 2", func(t *testing.T) {
		cases := []struct {
			name string
			args []string
			want string
		}{
			{"status format", []string{"status", "-format", "yaml"}, `unknown output format "yaml"`},
			{"status argument", []string{"status", "extra"}, `unexpected argument "extra"`},
			{"flows state", []string{"flows", "-state", "bogus"}, "-state must be one of"},
			{"flows sort", []string{"flows", "-sort", "bogus"}, "-sort must be one of"},
			{"flows min-qlen", []string{"flows", "-min-qlen", "-1"}, "-min-qlen must be >= 0"},
			{"flows limit", []string{"flows", "-limit", "-1"}, "-limit must be >= 0"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				_, stderr, code := runP67CLI(t, tc.args...)
				if code != 2 {
					t.Fatalf("exit = %d, want 2; stderr=%s", code, stderr)
				}
				if !strings.Contains(stderr, tc.want) {
					t.Errorf("stderr missing %q: %q", tc.want, stderr)
				}
			})
		}
	})

	t.Run("status without a daemon exits 1", func(t *testing.T) {
		socket := filepath.Join(t.TempDir(), "absent.sock")
		stdout, stderr, code := runP67CLI(t, "status", "-socket", socket)
		if code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty on error", stdout)
		}
		if !strings.HasPrefix(stderr, "tun-cake status: ") ||
			!strings.Contains(stderr, "control: connect ") {
			t.Errorf("stderr = %q", stderr)
		}
	})

	t.Run("status and flows query a live control socket", func(t *testing.T) {
		dir := t.TempDir()
		socket := filepath.Join(dir, "p67.sock")
		pub := control.NewPublisher(config.Default(), socket, "9.9.9", 4242)
		pub.PublishAt(p67Snapshot(), time.Now())

		srv, err := control.Listen(pub, socket)
		if err != nil {
			t.Skipf("unix control socket unavailable: %v", err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		defer srv.Close()
		go func() { _ = srv.Serve(ctx) }()

		stdout, stderr, code := runP67CLI(t, "status", "-socket", socket, "-json")
		if code != 0 {
			t.Fatalf("status -json exit = %d, want 0; stderr=%s", code, stderr)
		}
		var st struct {
			Version           string `json:"version"`
			PID               int    `json:"pid"`
			Socket            string `json:"socket"`
			QueueDepthPackets int    `json:"queue_depth_packets"`
			FlowCount         int    `json:"flow_count"`
			ActiveFlows       int    `json:"active_flows"`
			Global            struct {
				Packets uint64 `json:"packets"`
			} `json:"global"`
			Config struct {
				FlowMode string `json:"flow_mode"`
				TinMode  string `json:"tin_mode"`
			} `json:"config"`
		}
		if err := json.Unmarshal([]byte(stdout), &st); err != nil {
			t.Fatalf("status JSON: %v\n%s", err, stdout)
		}
		if st.Version != "9.9.9" || st.PID != 4242 || st.Socket != socket {
			t.Errorf("status identity = version=%q pid=%d socket=%q", st.Version, st.PID, st.Socket)
		}
		if st.QueueDepthPackets != 2 || st.Global.Packets != 100 {
			t.Errorf("status counters = qdepth=%d packets=%d", st.QueueDepthPackets, st.Global.Packets)
		}
		if st.FlowCount != 2 || st.ActiveFlows != 1 {
			t.Errorf("status flows = total=%d active=%d", st.FlowCount, st.ActiveFlows)
		}
		if st.Config.FlowMode != "triple" || st.Config.TinMode != "besteffort" {
			t.Errorf("status config = %+v", st.Config)
		}

		stdout, stderr, code = runP67CLI(t, "status", "-socket", socket)
		if code != 0 {
			t.Fatalf("status table exit = %d, want 0; stderr=%s", code, stderr)
		}
		for _, want := range []string{"tun-cake status", "version", "packets", "tins"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("status table missing %q:\n%s", want, stdout)
			}
		}

		stdout, stderr, code = runP67CLI(t, "flows", "-socket", socket, "-json", "-sort", "hash")
		if code != 0 {
			t.Fatalf("flows -json exit = %d, want 0; stderr=%s", code, stderr)
		}
		var fl struct {
			Total int               `json:"total"`
			Shown int               `json:"shown"`
			Flows []json.RawMessage `json:"flows"`
		}
		if err := json.Unmarshal([]byte(stdout), &fl); err != nil {
			t.Fatalf("flows JSON: %v\n%s", err, stdout)
		}
		if fl.Total != 2 || fl.Shown != 2 || len(fl.Flows) != 2 {
			t.Errorf("flows result = total=%d shown=%d rows=%d", fl.Total, fl.Shown, len(fl.Flows))
		}

		stdout, stderr, code = runP67CLI(t, "flows", "-socket", socket)
		if code != 0 {
			t.Fatalf("flows table exit = %d, want 0; stderr=%s", code, stderr)
		}
		if !strings.Contains(stdout, "TIN") || !strings.Contains(stdout, "HASH") ||
			!strings.Contains(stdout, "STATE") {
			t.Errorf("flows table header missing:\n%s", stdout)
		}
	})
}

// TestP67HTTPContract pins the read-only HTTP surface exposed by
// control.NewHTTPHandler: routes, methods, status codes, content types and the
// JSON shape dashboards consume.
func TestP67HTTPContract(t *testing.T) {
	pub := control.NewPublisher(config.Default(), "/tmp/p67.sock", "9.9.9", 4242)
	h := control.NewHTTPHandler(pub, "9.9.9")

	request := func(method, target string) *httptest.ResponseRecorder {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
		return rec
	}

	t.Run("before the first snapshot", func(t *testing.T) {
		rec := request(http.MethodGet, "/healthz")
		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("/healthz status = %d, want 503", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
			t.Errorf("/healthz content-type = %q", ct)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("/healthz cache-control = %q", got)
		}
		if body := rec.Body.String(); body != "no snapshot published yet\n" {
			t.Errorf("/healthz body = %q", body)
		}

		rec = request(http.MethodGet, "/status")
		if rec.Code != http.StatusServiceUnavailable {
			t.Errorf("/status status = %d, want 503", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Errorf("/status content-type = %q", ct)
		}
		var payload struct {
			OK    bool   `json:"ok"`
			Error string `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatalf("/status 503 JSON: %v\n%s", err, rec.Body.String())
		}
		if payload.OK || payload.Error != "no snapshot published yet" {
			t.Errorf("/status 503 payload = %+v", payload)
		}

		rec = request(http.MethodGet, "/metrics")
		if rec.Code != http.StatusOK {
			t.Errorf("/metrics status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "text/plain; version=0.0.4; charset=utf-8" {
			t.Errorf("/metrics content-type = %q", ct)
		}
		body := rec.Body.String()
		if !strings.Contains(body, `tun_cake_build_info{version="9.9.9"} 1`) {
			t.Errorf("/metrics build_info missing:\n%s", body)
		}
		if !strings.Contains(body, "tun_cake_up 0") {
			t.Errorf("/metrics up != 0:\n%s", body)
		}
		if strings.Contains(body, "tun_cake_packets_total") {
			t.Errorf("/metrics advertised counters before the first snapshot:\n%s", body)
		}
	})

	pub.PublishAt(p67Snapshot(), time.Now())

	t.Run("healthz after publish", func(t *testing.T) {
		rec := request(http.MethodGet, "/healthz")
		if rec.Code != http.StatusOK {
			t.Errorf("/healthz status = %d, want 200", rec.Code)
		}
		if body := rec.Body.String(); body != "ok\n" {
			t.Errorf("/healthz body = %q, want %q", body, "ok\n")
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
			t.Errorf("/healthz content-type = %q", ct)
		}
	})

	t.Run("status JSON shape", func(t *testing.T) {
		rec := request(http.MethodGet, "/status")
		if rec.Code != http.StatusOK {
			t.Fatalf("/status status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Errorf("/status content-type = %q", ct)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("/status cache-control = %q", got)
		}

		var st struct {
			Version    string    `json:"version"`
			PID        int       `json:"pid"`
			Socket     string    `json:"socket"`
			StartedAt  time.Time `json:"started_at"`
			SnapshotAt time.Time `json:"snapshot_at"`
			UptimeNS   int64     `json:"uptime_ns"`
			Config     struct {
				MTU        int    `json:"mtu"`
				RateBits   uint64 `json:"rate_bits"`
				FlowMode   string `json:"flow_mode"`
				TinMode    string `json:"tin_mode"`
				IntervalNS int64  `json:"interval_ns"`
				TargetNS   int64  `json:"target_ns"`
			} `json:"config"`
			Global struct {
				Packets        uint64 `json:"packets"`
				Bytes          uint64 `json:"bytes"`
				Drops          uint64 `json:"drops"`
				ClassifyHits   uint64 `json:"classify_hits"`
				ClassifyMisses uint64 `json:"classify_misses"`
			} `json:"global"`
			Connections struct {
				New      uint64 `json:"new"`
				Closed   uint64 `json:"closed"`
				Abnormal uint64 `json:"abnormal"`
			} `json:"connections"`
			Tins []struct {
				SentPackets   uint64 `json:"sent_packets"`
				QueuedPackets int    `json:"queued_packets"`
			} `json:"tins"`
			QueueDepthPackets int `json:"queue_depth_packets"`
			QueueDepthBytes   int `json:"queue_depth_bytes"`
			RTT               struct {
				Count  uint64  `json:"count"`
				SumNS  uint64  `json:"sum_ns"`
				Bounds []int64 `json:"bounds_ns"`
			} `json:"rtt_histogram"`
			TUN struct {
				RxPackets uint64 `json:"rx_packets"`
				RxBytes   uint64 `json:"rx_bytes"`
				TxPackets uint64 `json:"tx_packets"`
				TxBytes   uint64 `json:"tx_bytes"`
				RxErrors  uint64 `json:"rx_errors"`
				TxErrors  uint64 `json:"tx_errors"`
			} `json:"tun_frames"`
			FlowCount       int     `json:"flow_count"`
			ActiveFlows     int     `json:"active_flows"`
			ClassifyHitRate float64 `json:"classify_hit_rate"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
			t.Fatalf("/status JSON: %v\n%s", err, rec.Body.String())
		}

		if st.Version != "9.9.9" || st.PID != 4242 || st.Socket != "/tmp/p67.sock" {
			t.Errorf("identity = version=%q pid=%d socket=%q", st.Version, st.PID, st.Socket)
		}
		if st.StartedAt.IsZero() || st.SnapshotAt.IsZero() || st.UptimeNS < 0 {
			t.Errorf("timestamps = started=%v snapshot=%v uptime=%d", st.StartedAt, st.SnapshotAt, st.UptimeNS)
		}
		if st.Config.MTU != 0 || st.Config.RateBits != 0 ||
			st.Config.FlowMode != "triple" || st.Config.TinMode != "besteffort" {
			t.Errorf("config = %+v", st.Config)
		}
		if st.Config.IntervalNS != int64(100*time.Millisecond) ||
			st.Config.TargetNS != int64(5*time.Millisecond) {
			t.Errorf("cobalt = interval %d target %d", st.Config.IntervalNS, st.Config.TargetNS)
		}
		if st.Global.Packets != 100 || st.Global.Bytes != 128000 || st.Global.Drops != 4 {
			t.Errorf("global = %+v", st.Global)
		}
		if st.Global.ClassifyHits != 90 || st.Global.ClassifyMisses != 10 {
			t.Errorf("classify counters = %d/%d", st.Global.ClassifyHits, st.Global.ClassifyMisses)
		}
		if st.Connections.New != 5 || st.Connections.Closed != 3 || st.Connections.Abnormal != 1 {
			t.Errorf("connections = %+v", st.Connections)
		}
		if len(st.Tins) != 1 || st.Tins[0].SentPackets != 100 || st.Tins[0].QueuedPackets != 2 {
			t.Errorf("tins = %+v", st.Tins)
		}
		if st.QueueDepthPackets != 2 || st.QueueDepthBytes != 2560 {
			t.Errorf("queue depth = %d/%d", st.QueueDepthPackets, st.QueueDepthBytes)
		}
		if st.RTT.Count != 2 || st.RTT.SumNS != uint64(55*time.Millisecond) || len(st.RTT.Bounds) == 0 {
			t.Errorf("rtt = count %d sum %d bounds %d", st.RTT.Count, st.RTT.SumNS, len(st.RTT.Bounds))
		}
		if st.TUN.RxPackets != 7 || st.TUN.RxBytes != 7000 ||
			st.TUN.TxPackets != 3 || st.TUN.TxBytes != 3000 ||
			st.TUN.RxErrors != 1 || st.TUN.TxErrors != 2 {
			t.Errorf("tun_frames = %+v", st.TUN)
		}
		if st.FlowCount != 2 || st.ActiveFlows != 1 || st.ClassifyHitRate != 90 {
			t.Errorf("flows = total %d active %d hit-rate %v", st.FlowCount, st.ActiveFlows, st.ClassifyHitRate)
		}
	})

	t.Run("metrics after publish", func(t *testing.T) {
		rec := request(http.MethodGet, "/metrics")
		if rec.Code != http.StatusOK {
			t.Fatalf("/metrics status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("/metrics cache-control = %q", got)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`tun_cake_build_info{version="9.9.9"} 1`,
			"tun_cake_up 1",
			"tun_cake_packets_total 100",
			"tun_cake_bytes_total 128000",
			"tun_cake_queue_depth_packets 2",
			`tun_cake_connections_total{event="new"} 5`,
			`tun_cake_tin_sent_packets_total{tin="0"} 100`,
			"tun_cake_tun_rx_packets_total 7",
			"tun_cake_tun_tx_errors_total 2",
			"tun_cake_rtt_seconds_count 2",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("/metrics missing %q", want)
			}
		}
	})

	t.Run("method and route errors", func(t *testing.T) {
		rec := request(http.MethodPost, "/metrics")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST /metrics status = %d, want 405", rec.Code)
		}
		if allow := rec.Header().Get("Allow"); allow != "GET, HEAD" {
			t.Errorf("POST /metrics Allow = %q, want %q", allow, "GET, HEAD")
		}
		if !strings.Contains(rec.Body.String(), "method not allowed") {
			t.Errorf("POST /metrics body = %q", rec.Body.String())
		}

		rec = request(http.MethodPost, "/status")
		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST /status status = %d, want 405", rec.Code)
		}

		rec = request(http.MethodGet, "/nope")
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET /nope status = %d, want 404", rec.Code)
		}

		rec = request(http.MethodHead, "/status")
		if rec.Code != http.StatusOK {
			t.Errorf("HEAD /status status = %d, want 200", rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Errorf("HEAD /status content-type = %q", ct)
		}
	})
}

// TestP67ContractDocumented keeps docs/contract.md aligned with the behavior
// pinned above. The document is operator-facing, so missing a route or an exit
// code is a documentation regression rather than an implementation change.
func TestP67ContractDocumented(t *testing.T) {
	body := readContractText(t, filepath.Join("docs", "contract.md"))
	for _, want := range []string{
		"tun-cake status",
		"tun-cake flows",
		"GET /metrics",
		"GET /healthz",
		"GET /status",
		"405",
		"no snapshot published yet",
		"tun-cake: config:",
		"go test ./tests/contract",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("docs/contract.md is missing %q", want)
		}
	}
}
