package contract_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runP80Evidence(t *testing.T, work string, env []string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command("bash", append([]string{filepath.Join(work, "scripts", "v05-platform-evidence.sh")}, args...)...)
	cmd.Dir = work
	cmd.Env = append(os.Environ(), env...)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run v05-platform-evidence.sh: %v", err)
		}
	}
	return stdout.String(), stderr.String(), code
}

func writeP80Bundle(t *testing.T, dir, name string, bundle map[string]any) string {
	t.Helper()
	data, err := json.MarshalIndent(bundle, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func validP80Bundle(id string) map[string]any {
	sha := strings.Repeat("a", 64)
	bundle := map[string]any{
		"id":          id,
		"status":      "PASS",
		"synthetic":   true,
		"machine":     map[string]any{"model": "test-device", "os": "Windows 11", "arch": "amd64"},
		"artifact":    map[string]any{"name": "tun-cake-0.5.0", "version": "0.5.0", "sha256": sha},
		"command":     "scripts/e2e-windows.ps1",
		"executed_at": "2026-12-19T10:00:00Z",
		"raw_log":     "",
	}
	switch id {
	case "W7":
		bundle["raw_log"] = []string{
			"e2e-windows: PASS adapter=tun-cake0 packets=200/200 mtu=1500",
			"wintun.dll loaded; tun_cake_packets_total 200",
		}
	case "A10":
		bundle["machine"] = map[string]any{"model": "Pixel", "os": "Android 15", "arch": "arm64", "abi": "arm64-v8a"}
		bundle["command"] = "scripts/e2e-android.sh --serial arm64-device"
		bundle["raw_log"] = []string{
			"PASS start: started engine around fd=112",
			"PASS tunnel: tunnel ready",
			"PASS traffic: traffic probe complete forwarded=true packets=1998",
			"rebuilt engine around fd=121",
			"stopped engine running=false",
		}
	case "A9":
		bundle["machine"] = map[string]any{"model": "Pixel", "os": "Android 15", "arch": "arm64", "abi": "arm64-v8a"}
		bundle["command"] = "taskset + perfetto + doze profile"
		bundle["raw_log"] = []string{
			"taskset -c 0 tun-cake; perfetto trace; Doze idle 15m; p50=1.2ms p99=4.5ms",
		}
	}
	return bundle
}

// TestP80V0508PlatformEvidenceContract pins the P80 V05-08 deliverable:
//
//   - P79 platform keeps RELEASE §3.41 / ROADMAP §1.51; P79 V05-07 records
//     restored by P80 remain pinned at RELEASE §3.42 / ROADMAP §1.52 /
//     CHANGELOG [0.5.0]; docs/benchmarks.md §34 stays unchanged;
//   - scripts/v05-platform-evidence.sh preflight reports only READY/BLOCKED/
//     NOT RUN, keeps platform_status W7=BLOCKED/A9=NOT RUN/A10=BLOCKED and
//     upgrades_status=false, and never prints PASS;
//   - validate accepts a complete PASS bundle only with machine + 0.5.0 +
//     SHA-256 + command + timestamp + raw log tokens, rejects synthetic PASS
//     by default and rejects missing tokens/wrong version/wrong ABI;
//   - docs/acceptance/p80-v05-08-platform-evidence.md and
//     v05-platform-evidence-schema.md plus CHANGELOG/RELEASE/ROADMAP/
//     known-issues/acceptance/contract indexes and platform-closure §5 stay
//     aligned; version stays 0.5.0/versionCode=8, Linux GA, Windows/Android
//     preview, W7/A9/A10 BLOCKED/NOT RUN/BLOCKED.
func TestP80V0508PlatformEvidenceContract(t *testing.T) {
	work, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	recordRel := filepath.Join("docs", "acceptance", "p80-v05-08-platform-evidence.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P80", "V05-08", "p80-next", "0b579d3", "0.5.0", "versionCode=8",
		"TestP80V0508PlatformEvidenceContract",
		"scripts/v05-platform-evidence.sh", "scripts/v05-platform-evidence.py",
		"preflight", "validate", "--allow-synthetic",
		"W7", "A9", "A10", "BLOCKED", "NOT RUN", "READY",
		"platform-smoke-matrix.md", "platform-coverage-ledger.md",
		"v05-platform-evidence-schema.md",
		"2b84863672e6506101ecdc40b175b30f8fccb9f3",
		"migration-0.5.0.md", "release-notes/0.5.0.md",
		"Linux", "GA", "preview",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	schemaRel := filepath.Join("docs", "acceptance", "v05-platform-evidence-schema.md")
	schemaDoc := readContractText(t, schemaRel)
	for _, want := range []string{
		"V05-08", "scripts/v05-platform-evidence.sh", "validate --file",
		"machine", "artifact", "version", "sha256", "raw_log",
		"e2e-windows: PASS", "adapter=", "packets=", "mtu=", "tun_cake_packets_total",
		"PASS start", "PASS tunnel", "PASS traffic", "forwarded=true",
		"rebuilt engine around fd=", "stopped engine running=false",
		"taskset", "perfetto", "doze", "p50", "p99",
		"synthetic", "BLOCKED", "NOT RUN", "READY",
	} {
		if !strings.Contains(schemaDoc, want) {
			t.Errorf("%s is missing %q", schemaRel, want)
		}
	}

	t.Run("preflight never marks PASS", func(t *testing.T) {
		dir := t.TempDir()
		jsonPath := filepath.Join(dir, "preflight.json")
		env := []string{"ADB=/nonexistent/adb", "PATH=/usr/bin:/bin"}
		stdout, stderr, code := runP80Evidence(t, work, env, "preflight", "--json", jsonPath)
		if code != 0 || stderr != "" {
			t.Fatalf("preflight exit=%d stderr=%q", code, stderr)
		}
		if !strings.Contains(stdout, "repository status W7=BLOCKED A9=NOT RUN A10=BLOCKED (no upgrade)") {
			t.Errorf("preflight stdout missing no-upgrade line: %q", stdout)
		}
		for _, line := range strings.Split(stdout, "\n") {
			if strings.HasPrefix(line, "v05-evidence: report=") {
				continue
			}
			if strings.Contains(strings.ToUpper(line), "PASS") || strings.Contains(strings.ToUpper(line), "READY") {
				t.Errorf("preflight must only report BLOCKED/NOT RUN here, got %q", line)
			}
		}
		data, err := os.ReadFile(jsonPath)
		if err != nil {
			t.Fatal(err)
		}
		var report struct {
			Schema         string                    `json:"schema"`
			PlatformStatus map[string]string         `json:"platform_status"`
			UpgradesStatus bool                      `json:"upgrades_status"`
			Preflight      map[string]map[string]any `json:"preflight"`
		}
		if err := json.Unmarshal(data, &report); err != nil {
			t.Fatal(err)
		}
		if report.Schema != "tun-cake.v05-platform-evidence/v1" {
			t.Errorf("schema = %q", report.Schema)
		}
		wantStatus := map[string]string{"W7": "BLOCKED", "A9": "NOT RUN", "A10": "BLOCKED"}
		for id, want := range wantStatus {
			if report.PlatformStatus[id] != want {
				t.Errorf("platform_status[%s] = %q, want %q", id, report.PlatformStatus[id], want)
			}
			status, _ := report.Preflight[id]["status"].(string)
			if status == "PASS" || status == "" {
				t.Errorf("preflight[%s].status = %q, must be READY/BLOCKED/NOT RUN", id, status)
			}
		}
		if report.UpgradesStatus {
			t.Error("preflight report must keep upgrades_status=false")
		}
	})

	t.Run("validate evidence bundles", func(t *testing.T) {
		dir := t.TempDir()
		for _, id := range []string{"W7", "A10", "A9"} {
			path := writeP80Bundle(t, dir, id+"-valid.json", validP80Bundle(id))
			stdout, stderr, code := runP80Evidence(t, work, nil, "validate", "--file", path)
			if code != 1 || stderr == "" {
				t.Fatalf("%s synthetic PASS without --allow-synthetic: exit=%d stdout=%q stderr=%q", id, code, stdout, stderr)
			}
			if !strings.Contains(stderr, "synthetic evidence cannot be marked PASS") {
				t.Errorf("%s missing synthetic rejection: %q", id, stderr)
			}
			stdout, stderr, code = runP80Evidence(t, work, nil, "validate", "--file", path, "--allow-synthetic")
			if code != 0 || stderr != "" || !strings.Contains(stdout, "PASS bundle "+id+" validated") {
				t.Fatalf("%s synthetic PASS with --allow-synthetic: exit=%d stdout=%q stderr=%q", id, code, stdout, stderr)
			}
		}

		t.Run("rejects missing tokens and metadata", func(t *testing.T) {
			cases := []struct {
				name   string
				id     string
				mutate func(map[string]any)
				want   string
			}{
				{"w7-missing-wintun", "W7", func(b map[string]any) { b["raw_log"] = "e2e-windows: PASS adapter=tun-cake0 packets=200/200 mtu=1500" }, "Wintun evidence"},
				{"w7-wrong-version", "W7", func(b map[string]any) {
					b["artifact"].(map[string]any)["version"] = "0.4.0"
				}, "artifact.version must be 0.5.0"},
				{"w7-bad-sha", "W7", func(b map[string]any) {
					b["artifact"].(map[string]any)["sha256"] = "deadbeef"
				}, "artifact.sha256"},
				{"a10-missing-rebuild", "A10", func(b map[string]any) {
					b["raw_log"] = "PASS start PASS tunnel PASS traffic forwarded=true stopped engine running=false"
				}, "rebuilt engine around fd="},
				{"a10-wrong-abi", "A10", func(b map[string]any) {
					b["machine"].(map[string]any)["abi"] = "x86_64"
					b["machine"].(map[string]any)["arch"] = "x86_64"
				}, "A10 machine.abi/arch must be arm64"},
				{"a9-missing-doze", "A9", func(b map[string]any) {
					b["raw_log"] = "taskset perfetto p50=1ms p99=2ms"
				}, "missing 'doze'"},
				{"missing-command", "W7", func(b map[string]any) { b["command"] = "" }, "command is required"},
			}
			for _, tc := range cases {
				bundle := validP80Bundle(tc.id)
				bundle["synthetic"] = false
				tc.mutate(bundle)
				path := writeP80Bundle(t, dir, tc.name+".json", bundle)
				_, stderr, code := runP80Evidence(t, work, nil, "validate", "--file", path)
				if code != 1 {
					t.Errorf("%s: exit=%d want 1 (stderr=%q)", tc.name, code, stderr)
				}
				if !strings.Contains(stderr, tc.want) {
					t.Errorf("%s: stderr missing %q: %q", tc.name, tc.want, stderr)
				}
			}
		})

		t.Run("non-PASS bundle is informational", func(t *testing.T) {
			bundle := map[string]any{"id": "A10", "status": "BLOCKED"}
			path := writeP80Bundle(t, dir, "a10-blocked.json", bundle)
			stdout, stderr, code := runP80Evidence(t, work, nil, "validate", "--file", path)
			if code != 0 || stderr != "" || !strings.Contains(stdout, "does not upgrade platform status") {
				t.Errorf("BLOCKED bundle exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			}
		})
	})

	t.Run("restored P79 records and docs stay aligned", func(t *testing.T) {
		changelog := readContractText(t, "CHANGELOG.md")
		for _, want := range []string{
			"## [0.5.0] - 2026-12-19",
			"P79 V05-07 docs, migration, release and tracekit v0.5.0 re-pin",
			"P79 Windows/Android platform acceptance and contract refresh",
			"P80 V05-08 Windows/Android platform closure evidence tooling",
			"TestP80V0508PlatformEvidenceContract",
			"2b84863672e6506101ecdc40b175b30f8fccb9f3",
		} {
			if !strings.Contains(changelog, want) {
				t.Errorf("CHANGELOG.md is missing %q", want)
			}
		}
		release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
		for _, want := range []string{
			"### 3.41 P79 Windows/Android platform acceptance and contract refresh (2026-12-19)",
			"### 3.42 P79 V05-07 docs, migration, release and tracekit re-pin (2026-12-19)",
			"### 3.43 P80 V05-08 Windows/Android platform closure evidence tooling (2026-12-19)",
			"### 3.44 P80 Windows/Android platform acceptance and contract refresh (2026-12-19)",
			"scripts/v05-platform-evidence.sh",
			"TestP80V0508PlatformEvidenceContract",
		} {
			if !strings.Contains(release, want) {
				t.Errorf("docs/RELEASE.md is missing %q", want)
			}
		}
		roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
		for _, want := range []string{
			"## 1.51 当前迭代：P79 Windows/Android 平台验收与契约刷新",
			"## 1.52 当前迭代：P79 V05-07 文档、迁移、发布与 tracekit 重新固定",
			"## 1.53 当前迭代：P80 V05-08 Windows/Android 平台闭环证据工具",
			"## 1.54 当前迭代：P80 Windows/Android 平台验收与契约刷新",
			"V05-07 已由 P79 实现",
			"P80 已补齐 V05-08 目标机证据 preflight/validator 工具",
			"scripts/v05-platform-evidence.sh",
			"TestP80V0508PlatformEvidenceContract",
		} {
			if !strings.Contains(roadmap, want) {
				t.Errorf("docs/ROADMAP.md is missing %q", want)
			}
		}
		issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
		for _, want := range []string{
			"P80 复核（基线 `0b579d3`）", "p80-v05-08-platform-evidence.md",
			"P79 V05-07 复核（基线 `2f58f0c`）", "p79-par-platform.md",
			"v05-platform-evidence.sh", "W7/A9/A10", "BLOCKED", "NOT RUN",
		} {
			if !strings.Contains(issues, want) {
				t.Errorf("docs/known-issues.md is missing %q", want)
			}
		}
		acceptance := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
		for _, want := range []string{
			"P80 / `p80-next`", "p80-v05-08-platform-evidence.md",
			"v05-platform-evidence-schema.md", "P79 V05-07 在 `2f58f0c`",
			"P79 / `p79-next`",
		} {
			if !strings.Contains(acceptance, want) {
				t.Errorf("docs/acceptance/README.md is missing %q", want)
			}
		}
		testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
		if !strings.Contains(testIndex, "p80_v05_08_platform_evidence_contract_test.go") {
			t.Error("tests/contract/README.md is missing the P80 row")
		}
		design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
		for _, want := range []string{
			"P80 V05-08 进度注记", "P80 平台矩阵注记",
			"migration-0.5.0.md", "p79-v05-07-docs-migration-release.md",
			"p80-v05-08-platform-evidence.md", "v05-platform-evidence-schema.md",
		} {
			if !strings.Contains(design, want) {
				t.Errorf("docs/design/v05-m0.md is missing %q", want)
			}
		}
		closure := readContractText(t, filepath.Join("docs", "platform-closure.md"))
		for _, want := range []string{
			"scripts/v05-platform-evidence.sh preflight",
			"validate --file BUNDLE.json",
			"v05-platform-evidence-schema.md",
			"preflight 不算解除",
		} {
			if !strings.Contains(closure, want) {
				t.Errorf("docs/platform-closure.md is missing %q", want)
			}
		}
	})

	t.Run("version and platform state stay unchanged", func(t *testing.T) {
		stdout, stderr, code := runP75(t, work, "version")
		if code != 0 || stderr != "" || stdout != "0.5.0\n" {
			t.Fatalf("version exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		gradle := readContractText(t, filepath.Join("android", "app", "build.gradle.kts"))
		if !strings.Contains(gradle, "versionCode = 8") || !strings.Contains(gradle, `versionName = "0.5.0"`) {
			t.Error("android/app/build.gradle.kts does not keep versionCode=8/versionName=0.5.0")
		}
		combined := readContractText(t, "docs/RELEASE.md") + readContractText(t, "docs/ROADMAP.md") + readContractText(t, filepath.Join("docs", "known-issues.md")) + record
		for _, want := range []string{"W7", "A9", "A10", "BLOCKED", "NOT RUN"} {
			if !strings.Contains(combined, want) {
				t.Errorf("P80 docs are missing platform token %q", want)
			}
		}
	})
}
