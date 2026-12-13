package contract_test

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestCLISurfaceContract pins the command/flag surface that scripts and
// operators call directly: version aliases, subcommand aliases, help routing,
// query flag validation and the two documented failure exits (2 = usage,
// 1 = runtime/connection). The daemon binary is built once by TestMain in
// cli_contract_test.go, so this test exercises the real process, not flags.
func TestCLISurfaceContract(t *testing.T) {
	t.Run("version subcommand and -version agree", func(t *testing.T) {
		subStdout, subStderr, subCode := run(t, daemonBin, "version")
		flagStdout, flagStderr, flagCode := run(t, daemonBin, "-version")
		if subCode != 0 || flagCode != 0 {
			t.Fatalf("version exits = %d/%d, want 0/0; stderr=%q/%q", subCode, flagCode, subStderr, flagStderr)
		}
		if strings.TrimSpace(subStdout) == "" {
			t.Fatal("tun-cake version printed nothing")
		}
		if subStdout != flagStdout {
			t.Fatalf("version output differs: subcommand=%q flag=%q", subStdout, flagStdout)
		}
		if strings.Count(strings.TrimSpace(subStdout), "\n") != 0 {
			t.Fatalf("version must be one line, got %q", subStdout)
		}
	})

	t.Run("flows aliases", func(t *testing.T) {
		socket := filepath.Join(t.TempDir(), "absent.sock")
		for _, alias := range []string{"flows", "connections", "conntrack"} {
			alias := alias
			t.Run(alias, func(t *testing.T) {
				stdout, stderr, code := run(t, daemonBin, alias, "-socket", socket)
				if code != 1 {
					t.Fatalf("exit = %d, want 1; stderr=%s", code, stderr)
				}
				if stdout != "" {
					t.Errorf("stdout = %q, want empty on connection failure", stdout)
				}
				if !strings.Contains(stderr, "tun-cake flows: control: connect ") ||
					!strings.Contains(stderr, "is `tun-cake -run` active?") {
					t.Errorf("stderr = %q, want the documented flows connect error", stderr)
				}
			})
		}
	})

	t.Run("query help channels", func(t *testing.T) {
		// `status -h` / `flows -h` use Go's flag package, which writes usage to
		// the FlagSet output (stderr here); `help <cmd>` writes to stdout.
		stdout, stderr, code := run(t, daemonBin, "status", "-h")
		if code != 0 {
			t.Fatalf("status -h exit = %d, want 0", code)
		}
		if stdout != "" {
			t.Errorf("status -h stdout = %q, want empty (usage goes to stderr)", stdout)
		}
		for _, want := range []string{"Usage: tun-cake status [flags]", "-socket", "-format", "-json"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("status -h stderr missing %q:\n%s", want, stderr)
			}
		}

		stdout, stderr, code = run(t, daemonBin, "flows", "-h")
		if code != 0 || stdout != "" {
			t.Fatalf("flows -h exit=%d stdout=%q, want exit 0 and empty stdout", code, stdout)
		}
		for _, want := range []string{"Usage: tun-cake flows [flags]", "-min-qlen", "-state", "-sort", "-limit"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("flows -h stderr missing %q:\n%s", want, stderr)
			}
		}

		stdout, stderr, code = run(t, daemonBin, "help", "version")
		if code != 0 {
			t.Fatalf("help version exit = %d, want 0; stderr=%s", code, stderr)
		}
		if !strings.Contains(stdout, "Usage: tun-cake version") || !strings.Contains(stdout, "tun-cake -version") {
			t.Fatalf("help version stdout:\n%s", stdout)
		}
	})

	t.Run("status format validation", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "status", "-format", "yaml")
		if code != 2 {
			t.Fatalf("exit = %d, want 2; stderr=%s", code, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if !strings.Contains(stderr, `tun-cake status: unknown output format "yaml" (want table|json)`) {
			t.Errorf("stderr = %q, want the documented format error", stderr)
		}
	})

	t.Run("status json overrides invalid format", func(t *testing.T) {
		// -json is documented as shorthand for -format=json, so it must win
		// over an otherwise invalid -format and fall through to the socket
		// connect error (exit 1) instead of a usage error (exit 2).
		socket := filepath.Join(t.TempDir(), "absent.sock")
		_, stderr, code := run(t, daemonBin, "status", "-json", "-format", "yaml", "-socket", socket)
		if code != 1 {
			t.Fatalf("exit = %d, want 1 (json must override -format); stderr=%s", code, stderr)
		}
		if !strings.Contains(stderr, "tun-cake status: control: connect ") {
			t.Errorf("stderr = %q, want a connect error", stderr)
		}
	})

	t.Run("flows filter validation", func(t *testing.T) {
		cases := []struct {
			name  string
			args  []string
			token string
		}{
			{"hash above uint32", []string{"-hash", "4294967296"}, "-hash must be -1 or a uint32"},
			{"tin below all", []string{"-tin", "-2"}, "-tin must be >= -1"},
			{"negative limit", []string{"-limit", "-1"}, "-limit must be >= 0"},
			{"negative min-qlen", []string{"-min-qlen", "-1"}, "-min-qlen must be >= 0"},
			{"unknown state", []string{"-state", "bogus"}, "-state must be one of"},
			{"unknown sort", []string{"-sort", "bogus"}, "-sort must be one of"},
		}
		for _, tc := range cases {
			tc := tc
			t.Run(tc.name, func(t *testing.T) {
				stdout, stderr, code := run(t, daemonBin, append([]string{"flows"}, tc.args...)...)
				if code != 2 {
					t.Fatalf("exit = %d, want 2; stderr=%s", code, stderr)
				}
				if stdout != "" {
					t.Errorf("stdout = %q, want empty", stdout)
				}
				if !strings.HasPrefix(stderr, "tun-cake flows: ") || !strings.Contains(stderr, tc.token) {
					t.Errorf("stderr = %q, want prefix %q and token %q", stderr, "tun-cake flows: ", tc.token)
				}
			})
		}
	})

	t.Run("flows state is case-insensitive", func(t *testing.T) {
		// Validation happens before the socket dial, so uppercase BULK passes
		// the filter check and fails later with the connect error (exit 1).
		socket := filepath.Join(t.TempDir(), "absent.sock")
		_, stderr, code := run(t, daemonBin, "flows", "-state", "BULK", "-socket", socket)
		if code != 1 {
			t.Fatalf("exit = %d, want 1 (BULK must be accepted); stderr=%s", code, stderr)
		}
		if !strings.Contains(stderr, "control: connect") {
			t.Errorf("stderr = %q, want a connect error", stderr)
		}
	})

	t.Run("query socket failures", func(t *testing.T) {
		socket := filepath.Join(t.TempDir(), "absent.sock")
		for _, sub := range []string{"status", "flows"} {
			sub := sub
			t.Run(sub, func(t *testing.T) {
				_, stderr, code := run(t, daemonBin, sub, "-socket", socket)
				if code != 1 {
					t.Fatalf("exit = %d, want 1; stderr=%s", code, stderr)
				}
				if !strings.Contains(stderr, "tun-cake "+sub+": control: connect ") ||
					!strings.Contains(stderr, "is `tun-cake -run` active?") {
					t.Errorf("stderr = %q, want the documented connect hint", stderr)
				}
			})
		}
	})

	t.Run("dry run socket flag", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "-socket", "/run/tun-cake-contract.sock")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		for _, want := range []string{
			"control socket: /run/tun-cake-contract.sock",
			"metrics listen:",
			"runtime export:",
		} {
			if !strings.Contains(stdout, want) {
				t.Errorf("stdout missing %q:\n%s", want, stdout)
			}
		}
	})

	t.Run("help command validation", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "help", "bogus")
		if code != 2 {
			t.Fatalf("exit = %d, want 2", code)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if !strings.Contains(stderr, `tun-cake help: unknown command "bogus" (want status|flows|version)`) {
			t.Errorf("stderr = %q", stderr)
		}

		_, stderr, code = run(t, daemonBin, "help", "status", "extra")
		if code != 2 || !strings.Contains(stderr, `tun-cake help: unexpected argument "extra"`) {
			t.Fatalf("help status extra: exit=%d stderr=%q, want exit 2 and unexpected argument", code, stderr)
		}
	})

	t.Run("missing config file", func(t *testing.T) {
		missing := filepath.Join(t.TempDir(), "missing.json")
		stdout, stderr, code := run(t, daemonBin, "-config", missing)
		if code != 1 {
			t.Fatalf("exit = %d, want 1; stderr=%s", code, stderr)
		}
		if stdout != "" {
			t.Errorf("stdout = %q, want empty", stdout)
		}
		if !strings.HasPrefix(stderr, "tun-cake: config: read ") || !strings.Contains(stderr, "missing.json") {
			t.Errorf("stderr = %q, want the documented config: read error", stderr)
		}
	})
}
