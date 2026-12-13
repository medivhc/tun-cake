package contract_test

// P67 CLI and HTTP contract tests. They pin the operator-visible surface that
// docs/contract.md declares stable:
//
//   - CLI: subcommand/flag parsing, exit codes, stdout/stderr shape, and the
//     JSON schemas printed by `status -json` / `flows -json`.
//   - HTTP: /metrics, /healthz, /status methods, status codes, headers and
//     error payloads.
//
// The CLI tests build the real binaries in TestMain (see cli_contract_test.go)
// and talk to a real control.Server over a temporary Unix socket. The HTTP
// tests use httptest handlers. Nothing here opens a TUN device or touches the
// network.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
	"github.com/medivhc/tun-cake/internal/stats"
)

const p67WireVersion = "0.4.0-contract"

// p67WireSnapshot is the fixed fixture shared by the CLI and HTTP assertions.
// Counters are small and distinguishable so a swapped field is caught.
func p67WireSnapshot() stats.Snapshot {
	hist := stats.NewRTTHistogram()
	hist.Observe(3 * time.Millisecond)
	hist.Observe(30 * time.Millisecond)
	return stats.Snapshot{
		Global: stats.CounterSnapshot{
			Packets: 120, Bytes: 184320, Drops: 2,
			ECNMarks: 1, ClassifyHits: 9, ClassifyMisses: 1,
		},
		Connections: stats.ConnectionSnapshot{New: 3, Closed: 1, Abnormal: 0},
		Tins: []stats.TinSnapshot{
			{
				SentPackets: 100, SentBytes: 150000, Dropped: 2, ECNMarked: 1,
				ClassifyHits: 9, ClassifyMisses: 1, BacklogBytes: 4300,
				QueuedPackets: 3, ActiveBulk: 1,
				AvgDelay: 2 * time.Millisecond, Target: 5 * time.Millisecond,
				Interval: 100 * time.Millisecond, RTT: hist.Snapshot(),
			},
			{
				SentPackets: 20, SentBytes: 34320, QueuedPackets: 1,
				ActiveSparse: 1, RTT: hist.Snapshot(),
			},
		},
		Flows: []stats.FlowSnapshot{
			{
				Tin: 0, Hash: 0x89abcdef, State: "bulk", Active: true, QLen: 3,
				Backlog: 4300, Dropped: 1, Packets: 120, Bytes: 184320,
				IdleNS: 1_200_000, Proto: "tcp",
				Src: "10.0.0.1", Dst: "10.0.0.2", SPort: 1234, DPort: 80,
			},
			{
				Tin: 0, Hash: 0x01020304, State: "sparse", Active: true, QLen: 1,
				Backlog: 700, Packets: 4, Bytes: 500, IdleNS: 2_400_000,
				Proto: "udp", Src: "10.0.0.3", Dst: "10.0.0.4", SPort: 5353, DPort: 53,
			},
			{
				Tin: 1, Hash: 0xdeadbeef, State: "idle", Active: false,
				Proto: "icmp", Src: "10.0.0.5", Dst: "10.0.0.6",
			},
		},
		ActiveQueues:      2,
		QueueDepthPackets: 4,
		QueueDepthBytes:   5000,
		RTT:               hist.Snapshot(),
		TUN: stats.TunFrameSnapshot{
			RxPackets: 7, RxBytes: 7000, TxPackets: 3, TxBytes: 3000,
			RxErrors: 1, TxErrors: 2,
		},
	}
}

func p67WirePublisher(socket string) *control.Publisher {
	return control.NewPublisher(config.Default(), socket, p67WireVersion, 4242)
}

func p67WireDecodeJSON(t *testing.T, body string, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(body), v); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, body)
	}
}

func p67WireTopLevelKeys(t *testing.T, body string) map[string]json.RawMessage {
	t.Helper()
	var m map[string]json.RawMessage
	p67WireDecodeJSON(t, body, &m)
	return m
}

// TestP67CLIVersionContract pins the two documented version spellings and the
// scoped help pages. Both must agree exactly and never include extra noise,
// because release scripts parse the output.
func TestP67CLIVersionContract(t *testing.T) {
	t.Run("version and -version agree", func(t *testing.T) {
		sub, stderr, code := run(t, daemonBin, "version")
		if code != 0 {
			t.Fatalf("version exit = %d, want 0; stderr=%s", code, stderr)
		}
		flag, stderr, code := run(t, daemonBin, "-version")
		if code != 0 {
			t.Fatalf("-version exit = %d, want 0; stderr=%s", code, stderr)
		}
		if sub != flag {
			t.Fatalf("version output drift: subcommand %q, flag %q", sub, flag)
		}
		got := strings.TrimSpace(sub)
		if !regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.-]+)?$`).MatchString(got) {
			t.Fatalf("version = %q, want bare semantic version", got)
		}
		if strings.Count(sub, "\n") != 1 {
			t.Fatalf("version stdout = %q, want exactly one line", sub)
		}
	})

	t.Run("scoped help pages", func(t *testing.T) {
		cases := []struct {
			args   []string
			want   []string
			stderr bool // `cmd -h` is rendered by flag on stderr; `help cmd` on stdout
		}{
			{[]string{"help", "version"}, []string{"Usage: tun-cake version", "-version"}, false},
			{[]string{"help", "status"}, []string{"Usage: tun-cake status", "-socket", "-format", "-json"}, false},
			{[]string{"help", "flows"}, []string{"Usage: tun-cake flows", "-sort", "-limit", "-min-qlen"}, false},
			{[]string{"status", "-h"}, []string{"Usage: tun-cake status", "-socket"}, true},
			{[]string{"flows", "-h"}, []string{"Usage: tun-cake flows", "-sort"}, true},
		}
		for _, tc := range cases {
			name := strings.Join(tc.args, " ")
			t.Run(name, func(t *testing.T) {
				stdout, stderr, code := run(t, daemonBin, tc.args...)
				if code != 0 {
					t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
				}
				out := stdout
				if tc.stderr {
					if stdout != "" {
						t.Errorf("stdout = %q, want empty (flag usage goes to stderr)", stdout)
					}
					out = stderr
				}
				for _, want := range tc.want {
					if !strings.Contains(out, want) {
						t.Errorf("output missing %q:\n%s", want, out)
					}
				}
			})
		}
	})
}

// TestP67CLIErrorContract pins exit codes and stderr prefixes. The docs promise
// 2 for usage/flag errors and 1 for runtime (socket/config/TUN) errors, with
// the subcommand repeated on stderr so operators can grep logs.
func TestP67CLIErrorContract(t *testing.T) {
	missingSocket := filepath.Join(t.TempDir(), "missing.sock")
	cases := []struct {
		name        string
		args        []string
		code        int
		stderr      []string
		emptyStdout bool
		unixOnly    bool
	}{
		{
			name: "help unknown command", args: []string{"help", "frobnicate"},
			code: 2, stderr: []string{`tun-cake help: unknown command "frobnicate"`, "want status|flows|version"},
			emptyStdout: true,
		},
		{
			name: "status bad format", args: []string{"status", "-format", "yaml"},
			code: 2, stderr: []string{`tun-cake status: unknown output format "yaml" (want table|json)`},
			emptyStdout: true,
		},
		{
			name: "flows bad sort", args: []string{"flows", "-sort", "bogus"},
			code: 2, stderr: []string{`tun-cake flows: -sort must be one of tin|qlen|backlog|drops|bytes|idle|hash`},
			emptyStdout: true,
		},
		{
			name: "flows negative limit", args: []string{"flows", "-limit", "-1"},
			code: 2, stderr: []string{"tun-cake flows: -limit must be >= 0"},
			emptyStdout: true,
		},
		{
			name: "status positional argument", args: []string{"status", "extra"},
			code: 2, stderr: []string{`tun-cake status: unexpected argument "extra"`},
			emptyStdout: true,
		},
		{
			name: "status unknown flag", args: []string{"status", "-not-a-flag"},
			code: 2, stderr: []string{"flag provided but not defined: -not-a-flag"},
			emptyStdout: true,
		},
		{
			name: "status unreachable socket", args: []string{"status", "-socket", missingSocket},
			code: 1, stderr: []string{
				"tun-cake status: control: connect " + missingSocket,
				"is `tun-cake -run` active?",
			},
			emptyStdout: true, unixOnly: true,
		},
		{
			name: "flows unreachable socket", args: []string{"flows", "-socket", missingSocket},
			code: 1, stderr: []string{
				"tun-cake flows: control: connect " + missingSocket,
				"is `tun-cake -run` active?",
			},
			emptyStdout: true, unixOnly: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.unixOnly && runtime.GOOS == "windows" {
				t.Skip("Unix control sockets are unavailable on Windows")
			}
			stdout, stderr, code := run(t, daemonBin, tc.args...)
			if code != tc.code {
				t.Fatalf("exit = %d, want %d; stdout=%q stderr=%q", code, tc.code, stdout, stderr)
			}
			for _, want := range tc.stderr {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr missing %q:\n%s", want, stderr)
				}
			}
			if tc.emptyStdout && stdout != "" {
				t.Errorf("stdout = %q, want empty", stdout)
			}
		})
	}
}

// TestP67CLIQueryContract exercises the query subcommands against a real
// control socket: table rendering, JSON schema, filter semantics and the
// `-json` shorthand's precedence over `-format`.
func TestP67CLIQueryContract(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("tun-cake's control plane uses Unix-domain sockets")
	}
	dir, err := os.MkdirTemp("", "tc-p67-query-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	querySocket := filepath.Join(dir, "control.sock")
	queryPub := p67WirePublisher(querySocket)
	queryPub.PublishAt(p67WireSnapshot(), time.Now())
	srv, err := control.Listen(queryPub, querySocket)
	if err != nil {
		t.Fatalf("control.Listen(%s): %v", querySocket, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := srv.Close(); err != nil {
			t.Errorf("control server close: %v", err)
		}
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("control server did not stop after cancel")
		}
	})

	t.Run("status table", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "status", "-socket", querySocket)
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		for _, want := range []string{
			"tun-cake status", "version", p67WireVersion, "pid", "4242",
			"socket", querySocket, "packets", "120", "connections",
			"new=3 closed=1 abnormal=0", "tins", "TIN",
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("status table missing %q:\n%s", want, stdout)
			}
		}
	})

	t.Run("status json", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "status", "-json", "-socket", querySocket)
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		var st control.Status
		p67WireDecodeJSON(t, stdout, &st)
		if st.Version != p67WireVersion || st.PID != 4242 || st.Socket != querySocket {
			t.Errorf("identity = version %q pid %d socket %q", st.Version, st.PID, st.Socket)
		}
		if st.Global.Packets != 120 || st.Global.Bytes != 184320 || st.Global.Drops != 2 {
			t.Errorf("global = %+v", st.Global)
		}
		if st.Connections != (stats.ConnectionSnapshot{New: 3, Closed: 1}) {
			t.Errorf("connections = %+v", st.Connections)
		}
		if len(st.Tins) != 2 || st.Tins[0].SentPackets != 100 || st.Tins[0].QueuedPackets != 3 {
			t.Errorf("tins = %+v", st.Tins)
		}
		if st.TUN.RxPackets != 7 || st.TUN.TxBytes != 3000 || st.TUN.TxErrors != 2 {
			t.Errorf("tun_frames = %+v", st.TUN)
		}
		if st.FlowCount != 3 || st.ActiveFlows != 2 {
			t.Errorf("flow counts = total %d active %d, want 3/2", st.FlowCount, st.ActiveFlows)
		}
		if st.SnapshotAt.IsZero() || st.StartedAt.IsZero() {
			t.Errorf("timestamps = snapshot %v started %v", st.SnapshotAt, st.StartedAt)
		}

		keys := p67WireTopLevelKeys(t, stdout)
		for _, want := range []string{
			"version", "pid", "started_at", "uptime_ns", "socket", "snapshot_at",
			"config", "global", "connections", "tins", "active_queues",
			"queue_depth_packets", "queue_depth_bytes", "rtt_histogram",
			"tun_frames", "flow_count", "active_flows", "classify_hit_rate",
		} {
			if _, ok := keys[want]; !ok {
				t.Errorf("status JSON missing top-level %q", want)
			}
		}
		for _, unwanted := range []string{"ok", "error", "flows", "status"} {
			if _, ok := keys[unwanted]; ok {
				t.Errorf("status JSON must not wrap payload in %q", unwanted)
			}
		}
		var cfg map[string]json.RawMessage
		p67WireDecodeJSON(t, string(keys["config"]), &cfg)
		for _, want := range []string{
			"tun", "mtu", "rate_bits", "flow_mode", "tin_mode", "interval_ns",
			"target_ns", "rtt_auto", "ecn", "wash", "limit", "conn_timeout_ns",
			"stats_interval_ns",
		} {
			if _, ok := cfg[want]; !ok {
				t.Errorf("config JSON missing %q", want)
			}
		}
	})

	t.Run("json shorthand equals format json", func(t *testing.T) {
		shorthand, stderr, code := run(t, daemonBin, "status", "-json", "-socket", querySocket)
		if code != 0 {
			t.Fatalf("-json exit = %d; stderr=%s", code, stderr)
		}
		explicit, stderr, code := run(t, daemonBin, "status", "-format", "json", "-socket", querySocket)
		if code != 0 {
			t.Fatalf("-format json exit = %d; stderr=%s", code, stderr)
		}
		if shorthand != explicit {
			t.Fatalf("-json and -format json differ:\n%s\n---\n%s", shorthand, explicit)
		}
		// -json wins even when the (otherwise invalid) -format value is present.
		override, stderr, code := run(t, daemonBin, "status", "-json", "-format", "yaml", "-socket", querySocket)
		if code != 0 {
			t.Fatalf("-json -format yaml exit = %d; stderr=%s", code, stderr)
		}
		if override != shorthand {
			t.Fatalf("-json precedence changed:\n%s\n---\n%s", override, shorthand)
		}
	})

	flowCases := []struct {
		name  string
		args  []string
		total int
		shown int
		first uint32
	}{
		{"all", nil, 3, 3, 0x89abcdef},
		{"limit keeps total", []string{"-limit", "1"}, 3, 1, 0x89abcdef},
		{"tin filter", []string{"-tin", "1"}, 1, 1, 0xdeadbeef},
		{"active only", []string{"-active"}, 2, 2, 0x89abcdef},
		{"state filter", []string{"-state", "bulk"}, 1, 1, 0x89abcdef},
		{"hash filter", []string{"-hash", "0x01020304"}, 1, 1, 0x01020304},
		{"min qlen", []string{"-min-qlen", "2"}, 1, 1, 0x89abcdef},
		{"sort hash ascending", []string{"-sort", "hash"}, 3, 3, 0x01020304},
	}
	for _, tc := range flowCases {
		t.Run("flows json "+tc.name, func(t *testing.T) {
			args := append([]string{"flows", "-json", "-socket", querySocket}, tc.args...)
			stdout, stderr, code := run(t, daemonBin, args...)
			if code != 0 {
				t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
			}
			var res control.FlowResult
			p67WireDecodeJSON(t, stdout, &res)
			if res.Total != tc.total || res.Shown != tc.shown || len(res.Flows) != tc.shown {
				t.Fatalf("total/shown/rows = %d/%d/%d, want %d/%d/%d\n%s",
					res.Total, res.Shown, len(res.Flows), tc.total, tc.shown, tc.shown, stdout)
			}
			if len(res.Flows) == 0 || res.Flows[0].Hash != tc.first {
				t.Fatalf("first flow = %+v, want hash 0x%08x", res.Flows, tc.first)
			}
		})
	}

	t.Run("flows json schema", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "flows", "-json", "-socket", querySocket)
		if code != 0 {
			t.Fatalf("exit = %d; stderr=%s", code, stderr)
		}
		keys := p67WireTopLevelKeys(t, stdout)
		for _, want := range []string{"total", "shown", "flows"} {
			if _, ok := keys[want]; !ok {
				t.Errorf("flows JSON missing %q", want)
			}
		}
		var rows []map[string]json.RawMessage
		p67WireDecodeJSON(t, string(keys["flows"]), &rows)
		if len(rows) != 3 {
			t.Fatalf("flow rows = %d, want 3", len(rows))
		}
		// The first row is the bulk TCP flow from p67WireSnapshot.
		for _, want := range []string{
			"tin", "hash", "state", "active", "qlen", "backlog_bytes",
			"dropped", "ack_drops", "packets", "bytes", "idle_ns",
			"proto", "src", "dst", "sport", "dport",
		} {
			if _, ok := rows[0][want]; !ok {
				t.Errorf("flow row missing %q", want)
			}
		}
	})

	t.Run("flows table trailer", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "flows", "-limit", "2", "-socket", querySocket)
		if code != 0 {
			t.Fatalf("exit = %d; stderr=%s", code, stderr)
		}
		for _, want := range []string{"TIN", "HASH", "STATE", "showing 2 of 3 flows"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("flows table missing %q:\n%s", want, stdout)
			}
		}
	})

	t.Run("connections and conntrack aliases", func(t *testing.T) {
		want, stderr, code := run(t, daemonBin, "flows", "-json", "-socket", querySocket)
		if code != 0 {
			t.Fatalf("flows exit = %d; stderr=%s", code, stderr)
		}
		for _, alias := range []string{"connections", "conntrack"} {
			got, stderr, code := run(t, daemonBin, alias, "-json", "-socket", querySocket)
			if code != 0 {
				t.Fatalf("%s exit = %d; stderr=%s", alias, code, stderr)
			}
			if got != want {
				t.Errorf("%s output differs from flows:\n%s\n---\n%s", alias, got, want)
			}
		}
	})

	t.Run("status json matches http status", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "status", "-json", "-socket", querySocket)
		if code != 0 {
			t.Fatalf("exit = %d; stderr=%s", code, stderr)
		}
		rec := httptest.NewRecorder()
		control.NewHTTPHandler(queryPub, p67WireVersion).ServeHTTP(
			rec, httptest.NewRequest(http.MethodGet, "/status", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("/status = %d", rec.Code)
		}
		if rec.Body.String() != stdout {
			t.Fatalf("/status differs from `tun-cake status -json`:\n%s\n---\n%s",
				rec.Body.String(), stdout)
		}
	})
}

// TestP67HTTPRouteContract pins the method and routing guard shared by the
// three read-only endpoints. Anything except GET/HEAD is 405 with an Allow
// header; unknown and trailing-slash paths are 404.
func TestP67HTTPRouteContract(t *testing.T) {
	pub := p67WirePublisher("/tmp/p67.sock")
	pub.PublishAt(p67WireSnapshot(), time.Now())
	h := control.NewHTTPHandler(pub, p67WireVersion)

	for _, route := range []string{"/metrics", "/healthz", "/status"} {
		t.Run("GET "+route, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, route, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s = %d, want 200", route, rec.Code)
			}
		})
		t.Run("HEAD "+route, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodHead, route, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("HEAD %s = %d, want 200", route, rec.Code)
			}
		})
		for _, method := range []string{
			http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete,
			http.MethodOptions,
		} {
			t.Run(method+" "+route, func(t *testing.T) {
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, httptest.NewRequest(method, route, nil))
				if rec.Code != http.StatusMethodNotAllowed {
					t.Fatalf("%s %s = %d, want 405", method, route, rec.Code)
				}
				if got := rec.Header().Get("Allow"); got != "GET, HEAD" {
					t.Errorf("Allow = %q, want %q", got, "GET, HEAD")
				}
				if got := rec.Body.String(); got != "method not allowed\n" {
					t.Errorf("body = %q, want method-not-allowed text", got)
				}
			})
		}
	}

	t.Run("unknown paths are 404", func(t *testing.T) {
		for _, path := range []string{"/", "/metrics/", "/healthz/", "/status/", "/nope"} {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
			if rec.Code != http.StatusNotFound {
				t.Errorf("GET %s = %d, want 404", path, rec.Code)
			}
		}
	})
}

// TestP67HTTPReadinessContract pins the pre-first-publish behavior: /healthz
// and /status report 503 with documented bodies, while /metrics stays scannable
// and advertises up=0 only.
func TestP67HTTPReadinessContract(t *testing.T) {
	pub := p67WirePublisher("/tmp/p67.sock")
	h := control.NewHTTPHandler(pub, p67WireVersion)

	t.Run("healthz 503 before publish", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("/healthz = %d, want 503", rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
			t.Errorf("Content-Type = %q", got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("Cache-Control = %q", got)
		}
		if got := rec.Body.String(); got != "no snapshot published yet\n" {
			t.Errorf("body = %q", got)
		}
	})

	t.Run("status 503 before publish", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status", nil))
		if rec.Code != http.StatusServiceUnavailable {
			t.Fatalf("/status = %d, want 503", rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
			t.Errorf("Content-Type = %q", got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("Cache-Control = %q", got)
		}
		var payload map[string]any
		p67WireDecodeJSON(t, rec.Body.String(), &payload)
		if payload["ok"] != false {
			t.Errorf("ok = %v, want false", payload["ok"])
		}
		if payload["error"] != "no snapshot published yet" {
			t.Errorf("error = %v", payload["error"])
		}
		if _, ok := payload["status"]; ok {
			t.Error("/status error payload must not include status")
		}
		if _, ok := payload["flows"]; ok {
			t.Error("/status error payload must not include flows")
		}
	})

	t.Run("metrics stays scannable", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("/metrics = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain; version=0.0.4") {
			t.Errorf("Content-Type = %q", got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("Cache-Control = %q", got)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`tun_cake_build_info{version="` + p67WireVersion + `"} 1`,
			"# TYPE tun_cake_up gauge",
			"tun_cake_up 0",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("/metrics missing %q:\n%s", want, body)
			}
		}
		if strings.Contains(body, "tun_cake_packets_total") {
			t.Errorf("/metrics advertises counters before the first snapshot:\n%s", body)
		}
	})
}

// TestP67HTTPPayloadContract pins the published /status and /metrics payloads
// that dashboards and the `status -json` contract depend on.
func TestP67HTTPPayloadContract(t *testing.T) {
	pub := p67WirePublisher("/tmp/p67.sock")
	pub.PublishAt(p67WireSnapshot(), time.Now())
	h := control.NewHTTPHandler(pub, p67WireVersion)

	t.Run("status schema", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("/status = %d, want 200", rec.Code)
		}
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
			t.Errorf("Content-Type = %q", got)
		}
		if got := rec.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("Cache-Control = %q", got)
		}
		var st control.Status
		p67WireDecodeJSON(t, rec.Body.String(), &st)
		if st.Version != p67WireVersion || st.PID != 4242 {
			t.Errorf("identity = %q/%d", st.Version, st.PID)
		}
		if st.Global.Packets != 120 || st.Global.ClassifyHits != 9 || st.Global.ClassifyMisses != 1 {
			t.Errorf("global = %+v", st.Global)
		}
		if st.FlowCount != 3 || st.ActiveFlows != 2 {
			t.Errorf("flow counts = %d/%d, want 3/2", st.FlowCount, st.ActiveFlows)
		}
		if st.TUN.RxPackets != 7 || st.TUN.TxPackets != 3 {
			t.Errorf("tun_frames = %+v", st.TUN)
		}
		keys := p67WireTopLevelKeys(t, rec.Body.String())
		if _, ok := keys["flows"]; ok {
			t.Error("/status must not embed the connection table; use the flows query")
		}
	})

	t.Run("metrics payload", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("/metrics = %d, want 200", rec.Code)
		}
		body := rec.Body.String()
		for _, want := range []string{
			`tun_cake_build_info{version="` + p67WireVersion + `"} 1`,
			"tun_cake_up 1",
			"tun_cake_packets_total 120",
			"tun_cake_bytes_total 184320",
			"tun_cake_drops_total 2",
			"tun_cake_tun_rx_packets_total 7",
			"tun_cake_tun_tx_errors_total 2",
			`tun_cake_flows{state="active"} 2`,
			`tun_cake_flows{state="idle"} 1`,
			`tun_cake_connections_total{event="new"} 3`,
			`tun_cake_connections_total{event="closed"} 1`,
			`tun_cake_tin_sent_packets_total{tin="0"} 100`,
			"# TYPE tun_cake_rtt_seconds histogram",
			"tun_cake_rtt_seconds_count 2",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("/metrics missing %q:\n%s", want, body)
			}
		}
		if strings.Contains(body, " NaN") {
			t.Errorf("/metrics contains a NaN sample:\n%s", body)
		}
	})

	t.Run("build version label is escaped", func(t *testing.T) {
		// A quote or newline in a build string must not break the exposition
		// format or inject a second label.
		h := control.NewHTTPHandler(pub, `0.4.0"edge`)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		want := `tun_cake_build_info{version="0.4.0\"edge"} 1`
		if !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("/metrics missing escaped label %q:\n%s", want, rec.Body.String())
		}
	})
}

// TestP67HTTPNoExternalDependency is a guardrail: the handler must be servable
// without a listener or external network, which is what makes these tests
// deterministic on CI.
func TestP67HTTPNoExternalDependency(t *testing.T) {
	pub := p67WirePublisher("/tmp/p67.sock")
	pub.PublishAt(p67WireSnapshot(), time.Now())
	h := control.NewHTTPHandler(pub, p67WireVersion)
	for _, route := range []string{"/metrics", "/healthz", "/status"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, fmt.Sprintf("http://127.0.0.1%s", route), nil))
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s via absolute URL = %d, want 200", route, rec.Code)
		}
	}
}
