package contract_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
	"github.com/medivhc/tun-cake/internal/stats"
)

// contractP67Snapshot is a small published snapshot used by the CLI and HTTP
// contract tests. The values are distinguishable so a field swap (for
// example packets vs. bytes) fails instead of silently passing.
func contractP67Snapshot() stats.Snapshot {
	return stats.Snapshot{
		Global: stats.CounterSnapshot{
			Packets:        10,
			Bytes:          1280,
			Drops:          2,
			ECNMarks:       1,
			ClassifyHits:   8,
			ClassifyMisses: 2,
		},
		Connections:       stats.ConnectionSnapshot{New: 3, Closed: 1},
		ActiveQueues:      1,
		QueueDepthPackets: 5,
		QueueDepthBytes:   640,
		Tins: []stats.TinSnapshot{
			{SentPackets: 7, SentBytes: 900, Dropped: 2, ECNMarked: 1, BacklogBytes: 640, QueuedPackets: 5, ClassifyHits: 6, ClassifyMisses: 1},
			{SentPackets: 3, SentBytes: 380, ClassifyHits: 2, ClassifyMisses: 1},
		},
		Flows: []stats.FlowSnapshot{
			{
				Tin: 0, Hash: 0x11111111, State: "bulk", Active: true,
				QLen: 5, Backlog: 640, Packets: 7, Bytes: 900,
				Proto: "tcp", Src: "10.0.0.1", Dst: "10.0.0.2", SPort: 1234, DPort: 80,
				FirstSeen: int64(time.Second), LastSeen: int64(2 * time.Second),
				AgeNS: int64(time.Second), IdleNS: int64(500 * time.Millisecond),
			},
			{
				Tin: 1, Hash: 0x22222222, State: "idle", Active: false,
				Packets: 3, Bytes: 380, Proto: "udp", Src: "10.0.0.3", Dst: "10.0.0.4",
				FirstSeen: int64(time.Second), LastSeen: int64(3 * time.Second),
				AgeNS: int64(2 * time.Second), IdleNS: int64(time.Second),
			},
		},
	}
}

// startP67ControlServer publishes contractP67Snapshot over a real Unix socket
// so the CLI subcommands are exercised end to end (process exit, stdout JSON)
// rather than through the client API directly.
func startP67ControlServer(t *testing.T) (sock string, cfg config.Config) {
	t.Helper()
	cfg = config.Default()
	cfg.RateBits = 100_000_000
	cfg.Limit = 2048

	sock = filepath.Join(t.TempDir(), "control.sock")
	pub := control.NewPublisher(cfg, sock, "9.9.9-p67", 4242)
	pub.PublishAt(contractP67Snapshot(), time.Now())

	srv, err := control.Listen(pub, sock)
	if err != nil {
		t.Fatalf("listen %s: %v", sock, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := srv.Close(); err != nil {
			t.Errorf("close control server: %v", err)
		}
		if err := <-done; err != nil {
			t.Errorf("serve control server: %v", err)
		}
	})
	return sock, cfg
}

// TestCLIContractQueries pins the stdout/stderr/exit-code contract of the
// status/flows query subcommands against a live daemon socket. It is the
// process-level counterpart of internal/control's unit tests.
func TestCLIContractQueries(t *testing.T) {
	sock, cfg := startP67ControlServer(t)

	t.Run("status JSON", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "status", "-socket", sock, "-json")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		if stderr != "" {
			t.Errorf("stderr = %q, want empty", stderr)
		}
		var st control.Status
		if err := json.Unmarshal([]byte(stdout), &st); err != nil {
			t.Fatalf("status stdout is not one JSON object: %v\n%s", err, stdout)
		}
		if st.Version != "9.9.9-p67" || st.PID != 4242 {
			t.Errorf("version/pid = %q/%d", st.Version, st.PID)
		}
		if st.Socket != sock {
			t.Errorf("socket = %q, want %q", st.Socket, sock)
		}
		if st.Config.FlowMode != cfg.FlowMode.String() || st.Config.RateBits != cfg.RateBits || st.Config.Limit != cfg.Limit {
			t.Errorf("config view = %+v, want flow=%s rate=%d limit=%d",
				st.Config, cfg.FlowMode.String(), cfg.RateBits, cfg.Limit)
		}
		if st.Global.Packets != 10 || st.Global.Bytes != 1280 || st.Global.Drops != 2 {
			t.Errorf("global counters = %+v", st.Global)
		}
		if len(st.Tins) != 2 || st.Tins[0].SentPackets != 7 || st.Tins[1].SentPackets != 3 {
			t.Errorf("tins = %+v", st.Tins)
		}
		if st.ActiveQueues != 1 || st.QueueDepthPackets != 5 || st.QueueDepthBytes != 640 {
			t.Errorf("queue view = active=%d packets=%d bytes=%d",
				st.ActiveQueues, st.QueueDepthPackets, st.QueueDepthBytes)
		}
		if st.FlowCount != 2 || st.ActiveFlows != 1 {
			t.Errorf("flow counts = total=%d active=%d", st.FlowCount, st.ActiveFlows)
		}
		if !strings.HasSuffix(stdout, "\n") {
			t.Errorf("JSON output must end with a newline: %q", stdout)
		}
	})

	t.Run("status table", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "status", "-socket", sock, "-format", "table")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		for _, want := range []string{"tun-cake status", "version", "flow mode", "packets", "10", "drops"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("table stdout missing %q:\n%s", want, stdout)
			}
		}
	})

	t.Run("flows JSON with limit", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "flows", "-socket", sock, "-json", "-limit", "1", "-sort", "qlen")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		var res control.FlowResult
		if err := json.Unmarshal([]byte(stdout), &res); err != nil {
			t.Fatalf("flows stdout is not JSON: %v\n%s", err, stdout)
		}
		if res.Total != 2 || res.Shown != 1 || len(res.Flows) != 1 {
			t.Fatalf("result = total=%d shown=%d rows=%d", res.Total, res.Shown, len(res.Flows))
		}
		if res.Flows[0].Hash != 0x11111111 || !res.Flows[0].Active {
			t.Errorf("qlen sort picked %+v, want the active hash 0x11111111", res.Flows[0])
		}
	})

	t.Run("flows filters", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			args []string
			want int
		}{
			{"active only", []string{"-active"}, 1},
			{"tin 1", []string{"-tin", "1"}, 1},
			{"state bulk", []string{"-state", "bulk"}, 1},
			{"min qlen", []string{"-min-qlen", "5"}, 1},
		} {
			t.Run(tc.name, func(t *testing.T) {
				args := append([]string{"flows", "-socket", sock, "-json"}, tc.args...)
				stdout, stderr, code := run(t, daemonBin, args...)
				if code != 0 {
					t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
				}
				var res control.FlowResult
				if err := json.Unmarshal([]byte(stdout), &res); err != nil {
					t.Fatalf("invalid JSON: %v\n%s", err, stdout)
				}
				if res.Total != tc.want || res.Shown != tc.want {
					t.Errorf("total/shown = %d/%d, want %d", res.Total, res.Shown, tc.want)
				}
			})
		}
	})

	t.Run("flows aliases", func(t *testing.T) {
		for _, alias := range []string{"connections", "conntrack"} {
			stdout, stderr, code := run(t, daemonBin, alias, "-socket", sock, "-json")
			if code != 0 {
				t.Fatalf("%s exit = %d, want 0; stderr=%s", alias, code, stderr)
			}
			var res control.FlowResult
			if err := json.Unmarshal([]byte(stdout), &res); err != nil {
				t.Fatalf("%s: invalid JSON: %v", alias, err)
			}
			if res.Total != 2 {
				t.Errorf("%s total = %d, want 2", alias, res.Total)
			}
		}
	})
}

// TestCLIContractErrors pins the documented failure surface: usage errors exit
// 2, runtime/connection errors exit 1, and every message carries the
// subcommand prefix.
func TestCLIContractErrors(t *testing.T) {
	t.Run("version and -version agree", func(t *testing.T) {
		sub, stderr, code := run(t, daemonBin, "version")
		if code != 0 {
			t.Fatalf("version exit = %d; stderr=%s", code, stderr)
		}
		flagOut, stderr, code := run(t, daemonBin, "-version")
		if code != 0 {
			t.Fatalf("-version exit = %d; stderr=%s", code, stderr)
		}
		if strings.TrimSpace(sub) == "" || strings.TrimSpace(sub) != strings.TrimSpace(flagOut) {
			t.Errorf("version %q != -version %q", sub, flagOut)
		}
	})

	t.Run("missing config exits 1", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "absent.json")
		_, stderr, code := run(t, daemonBin, "-config", missing)
		if code != 1 {
			t.Fatalf("exit = %d, want 1; stderr=%s", code, stderr)
		}
		if !strings.HasPrefix(stderr, "tun-cake: config: read ") || !strings.Contains(stderr, missing) {
			t.Errorf("stderr = %q", stderr)
		}
	})

	t.Run("dead socket exits 1", func(t *testing.T) {
		dead := filepath.Join(t.TempDir(), "missing.sock")
		stdout, stderr, code := run(t, daemonBin, "status", "-socket", dead)
		if code != 1 {
			t.Fatalf("exit = %d, want 1; stderr=%s", code, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if !strings.HasPrefix(stderr, "tun-cake status: control: connect ") ||
			!strings.Contains(stderr, "is `tun-cake -run` active?") {
			t.Errorf("stderr = %q", stderr)
		}
	})

	t.Run("unknown format exits 2", func(t *testing.T) {
		_, stderr, code := run(t, daemonBin, "status", "-format", "yaml")
		if code != 2 {
			t.Fatalf("exit = %d, want 2", code)
		}
		if !strings.Contains(stderr, `tun-cake status: unknown output format "yaml"`) {
			t.Errorf("stderr = %q", stderr)
		}
	})

	t.Run("bad flows sort exits 2", func(t *testing.T) {
		_, stderr, code := run(t, daemonBin, "flows", "-sort", "bogus")
		if code != 2 {
			t.Fatalf("exit = %d, want 2", code)
		}
		if !strings.Contains(stderr, "tun-cake flows: -sort must be one of") {
			t.Errorf("stderr = %q", stderr)
		}
	})

	t.Run("extra positional exits 2", func(t *testing.T) {
		_, stderr, code := run(t, daemonBin, "status", "extra")
		if code != 2 {
			t.Fatalf("exit = %d, want 2", code)
		}
		if !strings.Contains(stderr, `tun-cake status: unexpected argument "extra"`) {
			t.Errorf("stderr = %q", stderr)
		}
	})

	t.Run("help unknown command exits 2", func(t *testing.T) {
		_, stderr, code := run(t, daemonBin, "help", "bogus")
		if code != 2 {
			t.Fatalf("exit = %d, want 2", code)
		}
		if !strings.Contains(stderr, `tun-cake help: unknown command "bogus"`) ||
			!strings.Contains(stderr, "want status|flows|version") {
			t.Errorf("stderr = %q", stderr)
		}
	})
}
