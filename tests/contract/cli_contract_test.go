package contract_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/medivhc/tun-cake/bench"
)

var (
	daemonBin string
	benchBin  string
)

// TestMain builds the two commands once so the CLI contract tests exercise the
// real binaries (flags, exit codes, stderr wording) instead of flag internals.
func TestMain(m *testing.M) {
	root, err := filepath.Abs("../..")
	if err != nil {
		panic(err)
	}
	dir, err := os.MkdirTemp("", "tun-cake-cli-*")
	if err != nil {
		panic(err)
	}
	daemonBin = filepath.Join(dir, "tun-cake"+exeSuffix())
	benchBin = filepath.Join(dir, "tun-cake-bench"+exeSuffix())
	for _, b := range []struct{ out, pkg string }{
		{daemonBin, "./cmd/tun-cake"},
		{benchBin, "./bench/cmd/tun-cake-bench"},
	} {
		cmd := exec.Command(goTool(), "build", "-o", b.out, b.pkg)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			os.RemoveAll(dir)
			panic("build " + b.pkg + ": " + err.Error() + "\n" + string(out))
		}
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func goTool() string {
	if v := os.Getenv("GO"); v != "" {
		return v
	}
	return "go"
}

// exeSuffix keeps the CLI contract binaries executable on Windows, where
// CreateProcess requires the .exe extension and `go build -o name` does not
// append it automatically.
func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

func run(t *testing.T, bin string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errb bytes.Buffer
	cmd := exec.Command(bin, args...)
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run %s: %v", filepath.Base(bin), err)
		}
	}
	return out.String(), errb.String(), code
}

// TestDaemonCLIContract pins the operator-visible daemon CLI: dry-run output,
// exit codes and the errors documented in docs/manual/cli.md.
func TestDaemonCLIContract(t *testing.T) {
	t.Run("dry-run exits 0", func(t *testing.T) {
		stdout, _, code := run(t, daemonBin)
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stdout=%s", code, stdout)
		}
		for _, want := range []string{"tun-cake configuration:", "flow=triple", "tin=besteffort", "internal rate: 0 B/s"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("stdout missing %q:\n%s", want, stdout)
			}
		}
	})

	t.Run("help exits 0 and lists flags", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "-h")
		if code != 0 {
			t.Fatalf("exit = %d, want 0", code)
		}
		usage := stdout + stderr
		for _, flag := range []string{"-tun", "-mtu", "-rate", "-flow", "-tin", "-ack-filter", "-interval", "-rtt", "-trace-dir", "-export-json", "-export-interval", "-run"} {
			if !strings.Contains(usage, flag) {
				t.Errorf("usage missing %q:\n%s", flag, usage)
			}
		}
		for _, sub := range []string{"tun-cake status", "tun-cake flows", "tun-cake version"} {
			if !strings.Contains(usage, sub) {
				t.Errorf("usage missing subcommand hint %q:\n%s", sub, usage)
			}
		}
	})

	t.Run("help subcommand", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "help")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		if !strings.Contains(stdout, "tun-cake help") || !strings.Contains(stdout, "tun-cake version") {
			t.Fatalf("help output:\n%s", stdout)
		}
	})

	t.Run("scoped help", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "help", "flows")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		if !strings.Contains(stdout, "Usage: tun-cake flows") || !strings.Contains(stdout, "-min-qlen") {
			t.Fatalf("flows help:\n%s", stdout)
		}
	})

	t.Run("version subcommand", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "version")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		if strings.TrimSpace(stdout) == "" {
			t.Fatal("empty version output")
		}
	})

	t.Run("unexpected positional argument", func(t *testing.T) {
		_, stderr, code := run(t, daemonBin, "frobnicate")
		if code != 2 {
			t.Fatalf("exit = %d, want 2", code)
		}
		if !strings.Contains(stderr, "unexpected argument") || !strings.Contains(stderr, "tun-cake help") {
			t.Fatalf("stderr = %q", stderr)
		}
	})

	t.Run("rtt aliases interval", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "-rtt", "200ms")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		if !strings.Contains(stdout, "interval=200ms") {
			t.Fatalf("stdout missing interval=200ms:\n%s", stdout)
		}
	})

	failures := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"rate truncates", []string{"-rate", "4"}, "truncates to 0"},
		{"zero interval", []string{"-interval", "0s"}, "interval must be > 0"},
		{"mtu below IPv4", []string{"-mtu", "10"}, "below the IPv4 minimum"},
		{"target over interval", []string{"-target", "200ms", "-interval", "100ms"}, "exceeds interval"},
		{"unknown flow", []string{"-flow", "100mbit"}, "unknown flow mode"},
		{"unknown tin", []string{"-tin", "nope"}, "unknown tin mode"},
		{"unknown ack filter", []string{"-ack-filter", "nope"}, "unknown ack-filter mode"},
		{"negative export interval", []string{"-export-interval", "-1s"}, "export-interval must be >= 0"},
	}
	for _, tc := range failures {
		t.Run(tc.name, func(t *testing.T) {
			_, stderr, code := run(t, daemonBin, tc.args...)
			if code == 0 {
				t.Fatalf("exit = 0, want nonzero")
			}
			if !strings.Contains(stderr, tc.wantErr) {
				t.Errorf("stderr missing %q:\n%s", tc.wantErr, stderr)
			}
		})
	}

	if _, stderr, code := run(t, daemonBin, "-not-a-flag"); code != 2 {
		t.Errorf("unknown flag exit = %d, want 2; stderr=%s", code, stderr)
	}

	queryFailures := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"flows bad state", []string{"flows", "-state", "bogus"}, "-state must be one of"},
		{"flows negative min-qlen", []string{"flows", "-min-qlen", "-1"}, "-min-qlen must be >= 0"},
	}
	for _, tc := range queryFailures {
		t.Run(tc.name, func(t *testing.T) {
			_, stderr, code := run(t, daemonBin, tc.args...)
			if code != 2 {
				t.Fatalf("exit = %d, want 2", code)
			}
			if !strings.Contains(stderr, tc.wantErr) {
				t.Errorf("stderr missing %q:\n%s", tc.wantErr, stderr)
			}
		})
	}
}

// TestBenchCLIContract pins the benchmark command's JSON schema and exit codes
// that docs/benchmarks.md tells operators to use.
func TestBenchCLIContract(t *testing.T) {
	t.Run("unknown mode", func(t *testing.T) {
		_, stderr, code := run(t, benchBin, "-mode", "bogus")
		if code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		if !strings.Contains(stderr, "unknown -mode") {
			t.Errorf("stderr = %q", stderr)
		}
	})

	t.Run("noop JSON", func(t *testing.T) {
		stdout, stderr, code := run(t, benchBin, "-mode", "noop", "-n", "4096", "-size", "512", "-json")
		if code != 0 {
			t.Fatalf("exit = %d, stderr=%s", code, stderr)
		}
		var r bench.Result
		if err := json.Unmarshal([]byte(stdout), &r); err != nil {
			t.Fatalf("invalid JSON: %v\n%s", err, stdout)
		}
		if r.Mode != "noop" || r.Packets != 4096 || r.Delivered != 4096 {
			t.Fatalf("result = mode=%q packets=%d delivered=%d", r.Mode, r.Packets, r.Delivered)
		}
		if r.Bytes != 4096*512 {
			t.Fatalf("bytes = %d, want %d", r.Bytes, 4096*512)
		}
	})

	t.Run("engine JSON carries latency and counters", func(t *testing.T) {
		stdout, stderr, code := run(t, benchBin,
			"-mode", "engine", "-n", "500", "-flows", "8",
			"-sizes", "1500", "-rate", "8000000", "-json")
		if code != 0 {
			t.Fatalf("exit = %d, stderr=%s", code, stderr)
		}
		var r bench.Result
		if err := json.Unmarshal([]byte(stdout), &r); err != nil {
			t.Fatalf("invalid JSON: %v\n%s", err, stdout)
		}
		if r.Mode != "engine" || r.Delivered == 0 {
			t.Fatalf("result = %+v", r)
		}
		if r.Latency.Samples != int(r.Delivered) {
			t.Fatalf("latency samples = %d, want %d", r.Latency.Samples, r.Delivered)
		}
		if r.Latency.P50 <= 0 || r.Latency.P99 < r.Latency.P50 || r.Latency.Max < r.Latency.P99 {
			t.Fatalf("latency = %+v", r.Latency)
		}
		if r.Latency.JitterP99 < 0 {
			t.Fatalf("jitter = %+v", r.Latency)
		}
		if r.Snapshot.Global.Packets != r.Delivered {
			t.Fatalf("engine packets = %d, delivered = %d", r.Snapshot.Global.Packets, r.Delivered)
		}
	})

	t.Run("repeat returns an array", func(t *testing.T) {
		stdout, stderr, code := run(t, benchBin, "-mode", "noop", "-n", "100", "-size", "64", "-repeat", "2", "-json")
		if code != 0 {
			t.Fatalf("exit = %d, stderr=%s", code, stderr)
		}
		var rs []bench.Result
		if err := json.Unmarshal([]byte(stdout), &rs); err != nil {
			t.Fatalf("invalid JSON array: %v\n%s", err, stdout)
		}
		if len(rs) != 2 {
			t.Fatalf("len = %d, want 2", len(rs))
		}
	})

	t.Run("multiclient JSON reports per-client fairness", func(t *testing.T) {
		stdout, stderr, code := run(t, benchBin,
			"-mode", "multiclient", "-n", "300", "-clients", "1,2",
			"-sizes", "512", "-interval", "10us", "-json")
		if code != 0 {
			t.Fatalf("exit = %d, stderr=%s", code, stderr)
		}
		var r bench.MultiClientResult
		if err := json.Unmarshal([]byte(stdout), &r); err != nil {
			t.Fatalf("invalid JSON: %v\n%s", err, stdout)
		}
		if r.Mode != "multiclient" || len(r.Clients) != 2 || r.Delivered == 0 {
			t.Fatalf("result = mode=%q clients=%d delivered=%d", r.Mode, len(r.Clients), r.Delivered)
		}
		if r.Fairness <= 0 || r.Fairness > 1 {
			t.Fatalf("fairness = %f", r.Fairness)
		}
		for _, c := range r.Clients {
			if c.OfferedPackets == 0 || c.DeliveredPackets == 0 {
				t.Fatalf("client %+v", c)
			}
		}
	})

	t.Run("soak requires duration and reports memory", func(t *testing.T) {
		_, stderr, code := run(t, benchBin, "-mode", "soak")
		if code != 1 {
			t.Fatalf("exit = %d, want 1; stderr=%s", code, stderr)
		}
		if !strings.Contains(stderr, "needs -duration") {
			t.Fatalf("stderr = %q", stderr)
		}

		stdout, stderr, code := run(t, benchBin,
			"-mode", "soak", "-duration", "40ms", "-flows", "8",
			"-sizes", "512", "-interval", "10us", "-soak-sample", "8", "-json")
		if code != 0 {
			t.Fatalf("exit = %d, stderr=%s", code, stderr)
		}
		var r bench.SoakResult
		if err := json.Unmarshal([]byte(stdout), &r); err != nil {
			t.Fatalf("invalid JSON: %v\n%s", err, stdout)
		}
		if r.Mode != "soak" || r.Processed == 0 || r.Delivered == 0 {
			t.Fatalf("result = mode=%q processed=%d delivered=%d", r.Mode, r.Processed, r.Delivered)
		}
		if r.Duration < 40_000_000 {
			t.Fatalf("duration = %s", r.Duration)
		}
		if r.Memory.TotalAllocDelta == 0 {
			t.Fatalf("memory stats missing: %+v", r.Memory)
		}
	})
}
