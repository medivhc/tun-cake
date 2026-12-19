package contract_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func runDaemonWithEnv(t *testing.T, env []string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errb bytes.Buffer
	cmd := exec.Command(daemonBin, args...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run tun-cake: %v", err)
		}
	}
	return out.String(), errb.String(), code
}

// TestP73V0501TraceCacheConfigContract pins the V05-01 trace cache
// configuration surface from docs/design/v05-m0.md §2:
//
//   - -trace-capacity defaults to 32768 and -trace-flush to 100ms; 0 selects
//     those process defaults, capacity is capped at 1048576 (tracekit rounds
//     positive values to a power of two), flush is capped at 10s and non-zero
//     sub-millisecond values clamp to 1ms with a warning;
//   - invalid values fail with exit code 1 before opening the TUN device in
//     both dry-run and -run; environment overrides honor CLI precedence;
//   - readings/docs/acceptance indexes and the version/platform invariants
//     stay aligned (0.4.0, versionCode=7, W7 BLOCKED, A9 NOT RUN, A10 BLOCKED).
func TestP73V0501TraceCacheConfigContract(t *testing.T) {
	t.Run("help lists trace cache flags and defaults", func(t *testing.T) {
		stdout, stderr, code := run(t, daemonBin, "-h")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		usage := stdout + stderr
		for _, want := range []string{"-trace-capacity", "-trace-flush", "32768", "100ms"} {
			if !strings.Contains(usage, want) {
				t.Errorf("usage missing %q:\n%s", want, usage)
			}
		}
	})

	t.Run("invalid values fail before TUN in dry-run and run", func(t *testing.T) {
		cases := []struct {
			name    string
			args    []string
			wantErr string
		}{
			{"negative capacity", []string{"-trace-capacity", "-1"}, "trace-capacity must be >= 0"},
			{"capacity over cap", []string{"-trace-capacity", "1048577"}, "trace-capacity must be <= 1048576"},
			{"negative flush", []string{"-trace-flush", "-1ms"}, "trace-flush must be >= 0"},
			{"flush over max", []string{"-trace-flush", "11s"}, "trace-flush must be <= 10s"},
			{"invalid level", []string{"-trace-level", "nonsense"}, `tracekit: invalid level "nonsense"`},
		}
		for _, tc := range cases {
			for _, mode := range [][]string{nil, {"-run"}} {
				label := tc.name
				args := append(append([]string{}, mode...), tc.args...)
				if len(mode) > 0 {
					label += " (run)"
				}
				t.Run(label, func(t *testing.T) {
					_, stderr, code := run(t, daemonBin, args...)
					if code != 1 {
						t.Fatalf("exit = %d, want 1; stderr=%s", code, stderr)
					}
					if !strings.Contains(stderr, "tun-cake: "+tc.wantErr) {
						t.Errorf("stderr = %q, want %q", stderr, "tun-cake: "+tc.wantErr)
					}
					if strings.Contains(stderr, "open TUN") {
						t.Errorf("trace validation ran after TUN open: %s", stderr)
					}
				})
			}
		}
	})

	t.Run("valid boundary values work in dry-run", func(t *testing.T) {
		cases := [][]string{
			{"-trace-capacity", "0", "-trace-flush", "0"},
			{"-trace-capacity", "1000", "-trace-flush", "1ms"},
			{"-trace-capacity", "65536", "-trace-flush", "10s"},
			{"-trace-capacity", "1048576", "-trace-flush", "500us"},
		}
		for _, args := range cases {
			stdout, stderr, code := run(t, daemonBin, args...)
			if code != 0 {
				t.Fatalf("args %v exit = %d, want 0; stderr=%s", args, code, stderr)
			}
			if !strings.Contains(stdout, "tun-cake configuration:") {
				t.Errorf("args %v missing dry-run summary:\n%s", args, stdout)
			}
		}
	})

	t.Run("sub-millisecond flush clamps with warning", func(t *testing.T) {
		_, stderr, code := run(t, daemonBin, "-trace-flush", "500us")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		for _, want := range []string{`msg="trace flush interval clamped"`, "requested=500µs", "effective=1ms", "min=1ms"} {
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr missing %q:\n%s", want, stderr)
			}
		}
		_, stderr, code = run(t, daemonBin, "-trace-flush", "1ms")
		if code != 0 {
			t.Fatalf("1ms exit = %d, want 0; stderr=%s", code, stderr)
		}
		if strings.Contains(stderr, "trace flush interval clamped") {
			t.Errorf("1ms flush should not warn: %s", stderr)
		}
	})

	t.Run("dry-run validates without creating trace dir", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "trace-out")
		_, stderr, code := run(t, daemonBin, "-trace-dir", dir, "-trace-capacity", "1000", "-trace-flush", "1ms")
		if code != 0 {
			t.Fatalf("exit = %d, want 0; stderr=%s", code, stderr)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatalf("dry-run touched trace dir %s: err=%v", dir, err)
		}
	})

	t.Run("environment overrides and CLI precedence", func(t *testing.T) {
		env := []string{
			"PLTN_TUNCAKE_TRACE_CAPACITY=65536",
			"PLTN_TUNCAKE_TRACE_FLUSH=250ms",
		}
		_, stderr, code := runDaemonWithEnv(t, env)
		if code != 0 {
			t.Fatalf("valid env exit = %d, want 0; stderr=%s", code, stderr)
		}

		_, stderr, code = runDaemonWithEnv(t, []string{"PLTN_TUNCAKE_TRACE_CAPACITY=-1"})
		if code != 1 || !strings.Contains(stderr, "trace-capacity must be >= 0") {
			t.Fatalf("invalid env: exit=%d stderr=%q, want 1/capacity error", code, stderr)
		}

		_, stderr, code = runDaemonWithEnv(t, []string{"PLTN_TUNCAKE_TRACE_CAPACITY=nope"})
		if code != 1 || !strings.Contains(stderr, "env PLTN_TUNCAKE_TRACE_CAPACITY") {
			t.Fatalf("unparseable env: exit=%d stderr=%q", code, stderr)
		}

		env = []string{
			"PLTN_TUNCAKE_TRACE_CAPACITY=-1",
			"PLTN_TUNCAKE_TRACE_FLUSH=11s",
		}
		_, stderr, code = runDaemonWithEnv(t, env, "-trace-capacity", "1024", "-trace-flush", "100ms")
		if code != 0 {
			t.Fatalf("CLI did not override env: exit=%d stderr=%s", code, stderr)
		}
	})

	recordRel := filepath.Join("docs", "acceptance", "p73-v05-01-trace-cache-config.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P73",
		"p73-v05-01-trace-cache-config",
		"e144388",
		"0.4.0",
		"-trace-capacity",
		"-trace-flush",
		"32768",
		"100ms",
		"1048576",
		"10s",
		"8 MiB",
		"40,000",
		"Segments=2",
		"TestP73V0501TraceCacheConfigContract",
		"W7",
		"BLOCKED",
		"NOT RUN",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
	for _, want := range []string{"e144388", "P73 复核", "p73-v05-01-trace-cache-config.md", "KI-09"} {
		if !strings.Contains(issues, want) {
			t.Errorf("docs/known-issues.md is missing %q", want)
		}
	}

	index := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
	for _, want := range []string{"P73", "p73-v05-01-trace-cache-config.md", "-trace-capacity", "-trace-flush"} {
		if !strings.Contains(index, want) {
			t.Errorf("docs/acceptance/README.md is missing %q", want)
		}
	}

	changelog := readContractText(t, "CHANGELOG.md")
	for _, want := range []string{
		"P73 V05-01 trace cache configuration",
		"e144388",
		"p73-v05-01-trace-cache-config.md",
		"TestP73V0501TraceCacheConfigContract",
	} {
		if !strings.Contains(changelog, want) {
			t.Errorf("CHANGELOG.md is missing %q", want)
		}
	}

	release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
	for _, want := range []string{
		"### 3.30 P73 V05-01 trace cache configuration",
		"e144388",
		"p73-v05-01-trace-cache-config.md",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("docs/RELEASE.md is missing %q", want)
		}
	}

	roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
	for _, want := range []string{
		"## 1.40 当前迭代：P73 V05-01 trace 缓存配置面",
		"e144388",
		"p73-v05-01-trace-cache-config.md",
		"-trace-capacity",
		"-trace-flush",
	} {
		if !strings.Contains(roadmap, want) {
			t.Errorf("docs/ROADMAP.md is missing %q", want)
		}
	}

	testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
	for _, want := range []string{"p73_v05_01_trace_cache_config_contract_test.go", "P73 V05-01"} {
		if !strings.Contains(testIndex, want) {
			t.Errorf("tests/contract/README.md is missing %q", want)
		}
	}

	for _, rel := range []string{
		filepath.Join("docs", "manual", "cli.md"),
		filepath.Join("docs", "manual", "observability.md"),
		filepath.Join("docs", "manual", "troubleshooting.md"),
		filepath.Join("docs", "RUNBOOK.md"),
		"README.md",
	} {
		doc := readContractText(t, rel)
		for _, want := range []string{"-trace-capacity", "-trace-flush"} {
			if !strings.Contains(doc, want) {
				t.Errorf("%s is missing %q", rel, want)
			}
		}
	}

	main := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
	if m := regexp.MustCompile(`(?m)^var version = "([^"]+)"`).FindStringSubmatch(main); m == nil || m[1] != "0.5.0" {
		t.Errorf("cmd/tun-cake/main.go version = %v, want 0.5.0", m)
	}
	for _, want := range []string{
		"defaultTraceCapacity = 32768",
		"maxTraceCapacity     = 1 << 20",
		"defaultTraceFlush = 100 * time.Millisecond",
		"maxTraceFlush     = 10 * time.Second",
	} {
		if !strings.Contains(main, want) {
			t.Errorf("cmd/tun-cake/main.go is missing %q", want)
		}
	}
	gradle := readContractText(t, filepath.Join("android", "app", "build.gradle.kts"))
	if !strings.Contains(gradle, "versionCode = 8") || !strings.Contains(gradle, `versionName = "0.5.0"`) {
		t.Errorf("android/app/build.gradle.kts does not keep versionCode=8/versionName=0.5.0")
	}
}
