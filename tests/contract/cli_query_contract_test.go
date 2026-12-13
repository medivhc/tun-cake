package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestCLIConfigPrecedenceContract pins the precedence documented in
// docs/manual/cli.md: built-in defaults < JSON file < explicit flags. The
// existing cli_contract_test.go covers the dry-run summary and flag validation;
// this test covers the precedence and the switches that silence side channels.
func TestCLIConfigPrecedenceContract(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "rate.json")
	if err := os.WriteFile(cfgPath, []byte(`{"rate_bits": 8000}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Run("config file becomes the flag default", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "-config", cfgPath)
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		if !strings.Contains(stdout, "rate=8000bit/s") {
			t.Errorf("stdout missing rate=8000bit/s:\n%s", stdout)
		}
		if !strings.Contains(stdout, "internal rate: 1000 B/s") {
			t.Errorf("stdout missing internal rate 1000 B/s:\n%s", stdout)
		}
	})

	t.Run("explicit flag overrides the file", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "-config", cfgPath, "-rate", "16000")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		if !strings.Contains(stdout, "rate=16000bit/s") || strings.Contains(stdout, "rate=8000bit/s") {
			t.Errorf("flag did not override file:\n%s", stdout)
		}
		if !strings.Contains(stdout, "internal rate: 2000 B/s") {
			t.Errorf("stdout missing internal rate 2000 B/s:\n%s", stdout)
		}
	})

	t.Run("explicit false boolean", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "-ecn=false")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		if !strings.Contains(stdout, "ecn=false") {
			t.Errorf("stdout missing ecn=false:\n%s", stdout)
		}
	})

	t.Run("empty socket disables control plane", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "-socket", "")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		if line := lineWithPrefix(stdout, "control socket:"); strings.TrimSpace(strings.TrimPrefix(line, "control socket:")) != "" {
			t.Errorf("control socket not disabled: %q", line)
		}
	})

	t.Run("metrics listen is echoed", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "-metrics-listen", "127.0.0.1:0")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		if !strings.Contains(stdout, "metrics listen: 127.0.0.1:0") {
			t.Errorf("stdout missing metrics listener:\n%s", stdout)
		}
	})

	t.Run("missing config file is a config error", func(t *testing.T) {
		_, stderr, code := run(t, daemonBin, "-config", filepath.Join(dir, "missing.json"))
		if code != 1 {
			t.Fatalf("exit = %d, want 1", code)
		}
		if !strings.HasPrefix(stderr, "tun-cake: config: read ") {
			t.Errorf("stderr = %q, want tun-cake: config: read prefix", stderr)
		}
	})
}

// TestCLISubcommandSurfaceContract pins subcommand aliases, help/version
// equivalence and positional-argument rejection. These are user-visible names
// that scripts and docs depend on.
func TestCLISubcommandSurfaceContract(t *testing.T) {
	t.Run("version flag equals version subcommand", func(t *testing.T) {
		flagOut, flagErr, flagCode := run(t, daemonBin, "-version")
		subOut, subErr, subCode := run(t, daemonBin, "version")
		if flagCode != 0 || subCode != 0 {
			t.Fatalf("exit codes = %d/%d, want 0/0; stderr=%s%s", flagCode, subCode, flagErr, subErr)
		}
		if flagOut != subOut {
			t.Errorf("-version = %q, version = %q", flagOut, subOut)
		}
		if !regexp.MustCompile(`^\d+\.\d+\.\d+\n$`).MatchString(flagOut) {
			t.Errorf("version output %q is not MAJOR.MINOR.PATCH", flagOut)
		}
	})

	for _, alias := range []string{"connections", "conntrack"} {
		alias := alias
		t.Run(alias+" aliases flows", func(t *testing.T) {
			stdout, stderr, code := run(t, daemonBin, alias, "-h")
			if code != 0 {
				t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
			}
			usage := stdout + stderr
			if !strings.Contains(usage, "Usage: tun-cake flows [flags]") || !strings.Contains(usage, "-min-qlen") {
				t.Errorf("%s -h did not print the flows usage:\n%s", alias, usage)
			}
		})
	}

	t.Run("scoped help for status and version", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "help", "status")
		if code != 0 {
			t.Fatalf("help status exit = %d, want 0; stderr=%s", code, stderr)
		}
		for _, want := range []string{"Usage: tun-cake status [flags]", "-socket", "-format", "-json"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("help status missing %q:\n%s", want, stdout)
			}
		}

		stdout, stderr, code = run(t, daemonBin, "help", "version")
		if code != 0 {
			t.Fatalf("help version exit = %d, want 0; stderr=%s", code, stderr)
		}
		if !strings.Contains(stdout, "Usage: tun-cake version") || !strings.Contains(stdout, "tun-cake -version") {
			t.Errorf("help version output:\n%s", stdout)
		}
	})

	t.Run("unknown help topic", func(t *testing.T) {
		_, stderr, code := run(t, daemonBin, "help", "frobnicate")
		if code != 2 {
			t.Fatalf("exit = %d, want 2", code)
		}
		if !strings.Contains(stderr, `unknown command "frobnicate"`) {
			t.Errorf("stderr = %q", stderr)
		}
	})

	t.Run("query subcommands reject positional arguments", func(t *testing.T) {
		_, stderr, code := run(t, daemonBin, "status", "extra")
		if code != 2 {
			t.Fatalf("exit = %d, want 2", code)
		}
		if !strings.Contains(stderr, `tun-cake status: unexpected argument "extra"`) {
			t.Errorf("stderr = %q", stderr)
		}
	})
}

// TestCLIQueryErrorContract pins the query-side failure surface: unreachable
// socket wording (exit 1), invalid output format (exit 2) and every documented
// flows filter rejection (exit 2). Successful rendering is covered elsewhere.
func TestCLIQueryErrorContract(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "no-daemon.sock")

	for _, cmd := range []string{"status", "flows"} {
		cmd := cmd
		t.Run(cmd+" reports a missing daemon", func(t *testing.T) {
			_, stderr, code := run(t, daemonBin, cmd, "-socket", missing)
			if code != 1 {
				t.Fatalf("exit = %d, want 1", code)
			}
			if !strings.HasPrefix(stderr, "tun-cake "+cmd+": control: connect ") {
				t.Errorf("stderr = %q", stderr)
			}
			if !strings.Contains(stderr, "is `tun-cake -run` active?") {
				t.Errorf("stderr missing operator hint:\n%s", stderr)
			}
		})
	}

	for _, cmd := range []string{"status", "flows"} {
		cmd := cmd
		t.Run(cmd+" rejects unknown format", func(t *testing.T) {
			_, stderr, code := run(t, daemonBin, cmd, "-format", "yaml")
			if code != 2 {
				t.Fatalf("exit = %d, want 2", code)
			}
			if !strings.Contains(stderr, `unknown output format "yaml"`) || !strings.Contains(stderr, "want table|json") {
				t.Errorf("stderr = %q", stderr)
			}
		})
	}

	invalid := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"sort key", []string{"-sort", "bogus"}, "-sort must be one of"},
		{"negative limit", []string{"-limit", "-1"}, "-limit must be >= 0"},
		{"tin below all", []string{"-tin", "-2"}, "-tin must be >= -1"},
		{"hash above uint32", []string{"-hash", "4294967296"}, "-hash must be -1 or a uint32"},
	}
	for _, tc := range invalid {
		t.Run("flows rejects "+tc.name, func(t *testing.T) {
			_, stderr, code := run(t, daemonBin, append([]string{"flows"}, tc.args...)...)
			if code != 2 {
				t.Fatalf("exit = %d, want 2", code)
			}
			if !strings.Contains(stderr, tc.wantErr) {
				t.Errorf("stderr missing %q:\n%s", tc.wantErr, stderr)
			}
		})
	}
}

// lineWithPrefix returns the first stdout line starting with prefix, or "".
func lineWithPrefix(stdout, prefix string) string {
	for _, line := range strings.Split(stdout, "\n") {
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
	return ""
}
