package contract_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runP81Evidence(t *testing.T, work string, args ...string) (string, string, int) {
	t.Helper()
	var cmd *exec.Cmd
	if len(args) > 0 && args[0] == "bash-n" {
		cmd = exec.Command("bash", append([]string{"-n"}, args[1:]...)...)
	} else {
		cmd = exec.Command("bash", append([]string{filepath.Join(work, "scripts", "v05-platform-evidence.sh")}, args...)...)
	}
	cmd.Dir = work
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run command %v: %v", args, err)
		}
	}
	return stdout.String(), stderr.String(), code
}

func p81EmitArgs(id, out string, synthetic bool, rawLogs []string) []string {
	sha := strings.Repeat("b", 64)
	args := []string{
		"emit", "--id", id, "--status", "PASS", "--output", out,
		"--artifact-name", "tun-cake-0.5.0",
		"--artifact-version", "0.5.0",
		"--artifact-sha256", sha,
		"--command", "scripts/e2e-" + strings.ToLower(id) + " --evidence-json " + out,
		"--executed-at", "2026-12-19T10:00:00Z",
	}
	switch id {
	case "W7":
		args = append(args,
			"--machine-model", "test-windows-host",
			"--machine-os", "Windows 11",
			"--machine-arch", "amd64",
		)
	case "A10", "A9":
		args = append(args,
			"--machine-model", "Pixel 9",
			"--machine-os", "Android 15 (SDK 35)",
			"--machine-arch", "arm64",
			"--machine-abi", "arm64-v8a",
		)
	}
	if synthetic {
		args = append(args, "--synthetic")
	}
	for _, line := range rawLogs {
		args = append(args, "--raw-log", line)
	}
	return args
}

func p81RawLogs(id string) []string {
	switch id {
	case "W7":
		return []string{
			"e2e-windows: PASS adapter=tun-cake0 packets=200/200 mtu=1500",
			`wintun.dll loaded from C:\tun-cake\wintun.dll`,
			"tun_cake_packets_total 200",
		}
	case "A10":
		return []string{
			"PASS start: started engine around fd=112",
			"PASS tunnel: tunnel ready running=true",
			"PASS traffic: traffic probe complete forwarded=true packets=1998",
			"PASS rebuild: rebuilt engine around fd=119",
			"PASS stop: stopped engine running=false",
		}
	case "A9":
		return []string{
			"taskset -c 0 tun-cake; perfetto trace; Doze idle 15m; p50=1.2ms p99=4.5ms",
		}
	}
	return nil
}

// TestP81V0508EvidenceCaptureContract pins the P81 V05-08 deliverable:
//
//   - duplicated P79/P80 sections are removed and numbered canonically:
//     P79 platform §3.41/§1.51, P79 V05-07 §3.42/§1.52, P80 V05-08 §3.43/§1.53,
//     P80 platform §3.44/§1.54, P81 §3.45/§1.55; P80 V05-08 records are restored;
//   - `scripts/v05-platform-evidence.sh emit` builds a schema-v1 bundle from
//     explicit machine/artifact/command/raw-log inputs, and `validate`
//     accepts complete W7/A10/A9 bundles while rejecting missing tokens,
//     synthetic PASS by default and wrong metadata;
//   - scripts/e2e-windows.ps1 -EvidenceJson and scripts/e2e-android.sh
//     --evidence-json wire emit on PASS with SHA-256/version/raw log tokens;
//   - docs/acceptance/p81-v05-08-evidence-capture.md and schema/closure/
//     CHANGELOG/RELEASE/ROADMAP/known-issues/acceptance/contract/design
//     indexes stay aligned; version stays 0.5.0/versionCode=8, Linux GA,
//     Windows/Android preview, W7/A9/A10 BLOCKED/NOT RUN/BLOCKED.
func TestP81V0508EvidenceCaptureContract(t *testing.T) {
	work, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	recordRel := filepath.Join("docs", "acceptance", "p81-v05-08-evidence-capture.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P81", "V05-08", "p81-next", "131ce62", "0.5.0", "versionCode=8",
		"TestP81V0508EvidenceCaptureContract",
		"scripts/v05-platform-evidence.sh", "scripts/v05-platform-evidence.py",
		"emit", "validate", "--allow-synthetic", "raw-log-file",
		"scripts/e2e-windows.ps1", "-EvidenceJson",
		"scripts/e2e-android.sh", "--evidence-json",
		"W7", "A9", "A10", "BLOCKED", "NOT RUN", "READY",
		"v05-platform-evidence-schema.md", "p80-v05-08-platform-evidence.md",
		"p80-par-platform.md", "platform-smoke-matrix.md",
		"platform-coverage-ledger.md", "docs/benchmarks.md",
		"§3.41", "§3.42", "§3.43", "§3.44", "§3.45",
		"§1.51", "§1.52", "§1.53", "§1.54", "§1.55",
		"Linux", "GA", "preview",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	t.Run("scripts syntax and wiring", func(t *testing.T) {
		for _, script := range []string{
			filepath.Join("scripts", "v05-platform-evidence.sh"),
			filepath.Join("scripts", "e2e-android.sh"),
		} {
			_, stderr, code := runP81Evidence(t, work, "bash-n", filepath.Join(work, script))
			if code != 0 {
				t.Errorf("bash -n %s failed (exit=%d): %s", script, code, stderr)
			}
		}
		py := filepath.Join(work, "scripts", "v05-platform-evidence.py")
		cmd := exec.Command("python3", "-c", "import ast,sys; ast.parse(open(sys.argv[1]).read())", py)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("python syntax check failed: %v: %s", err, out)
		}
		win := readContractText(t, filepath.Join("scripts", "e2e-windows.ps1"))
		for _, want := range []string{
			`[string]$EvidenceJson = ""`,
			"v05-platform-evidence.py", "emit --id W7 --status PASS",
			"Get-FileHash -Algorithm SHA256", "$exePath version",
			"--raw-log $passLine", "tun_cake_packets_total",
			"wintun.dll loaded from",
		} {
			if !strings.Contains(win, want) {
				t.Errorf("scripts/e2e-windows.ps1 is missing %q", want)
			}
		}
		android := readContractText(t, filepath.Join("scripts", "e2e-android.sh"))
		for _, want := range []string{
			"--evidence-json", "EVIDENCE_JSON", "sha256_file",
			"ro.product.cpu.abi", "emit --id A10 --status PASS",
			`--raw-log "PASS start: $started"`,
			`--raw-log "PASS tunnel: $tunnel"`,
			`--raw-log "PASS traffic: $traffic"`,
			`--raw-log "PASS rebuild: $rebuilt"`,
			`--raw-log "PASS stop: $stopped"`,
			"v05-platform-evidence.sh",
		} {
			if !strings.Contains(android, want) {
				t.Errorf("scripts/e2e-android.sh is missing %q", want)
			}
		}
	})

	t.Run("emit then validate roundtrip", func(t *testing.T) {
		dir := t.TempDir()
		for _, id := range []string{"W7", "A10", "A9"} {
			out := filepath.Join(dir, id+".json")
			stdout, stderr, code := runP81Evidence(t, work, p81EmitArgs(id, out, false, p81RawLogs(id))...)
			if code != 0 || stderr != "" || !strings.Contains(stdout, "emitted "+id+" PASS") {
				t.Fatalf("%s emit: exit=%d stdout=%q stderr=%q", id, code, stdout, stderr)
			}
			data, err := os.ReadFile(out)
			if err != nil {
				t.Fatal(err)
			}
			var bundle map[string]any
			if err := json.Unmarshal(data, &bundle); err != nil {
				t.Fatalf("%s bundle is not JSON: %v", id, err)
			}
			if bundle["id"] != id || bundle["status"] != "PASS" || bundle["synthetic"] != false {
				t.Errorf("%s bundle headers = %+v", id, bundle)
			}
			if artifact, ok := bundle["artifact"].(map[string]any); !ok || artifact["version"] != "0.5.0" {
				t.Errorf("%s bundle artifact = %+v", id, bundle["artifact"])
			}
			if _, ok := bundle["raw_log"].([]any); !ok {
				t.Errorf("%s bundle raw_log not an array: %T", id, bundle["raw_log"])
			}
			stdout, stderr, code = runP81Evidence(t, work, "validate", "--file", out)
			if code != 0 || stderr != "" || !strings.Contains(stdout, "PASS bundle "+id+" validated") {
				t.Fatalf("%s validate: exit=%d stdout=%q stderr=%q", id, code, stdout, stderr)
			}
			// Synthetic PASS must still be rejected by default.
			synOut := filepath.Join(dir, id+"-synthetic.json")
			_, _, code = runP81Evidence(t, work, p81EmitArgs(id, synOut, true, p81RawLogs(id))...)
			if code != 0 {
				t.Fatalf("%s synthetic emit failed: exit=%d", id, code)
			}
			_, stderr, code = runP81Evidence(t, work, "validate", "--file", synOut)
			if code != 1 || !strings.Contains(stderr, "synthetic evidence cannot be marked PASS") {
				t.Errorf("%s synthetic PASS not rejected: exit=%d stderr=%q", id, code, stderr)
			}
			stdout, stderr, code = runP81Evidence(t, work, "validate", "--file", synOut, "--allow-synthetic")
			if code != 0 || stderr != "" || !strings.Contains(stdout, "PASS bundle "+id+" validated") {
				t.Errorf("%s synthetic PASS with --allow-synthetic: exit=%d stdout=%q stderr=%q", id, code, stdout, stderr)
			}
		}

		// raw-log-file support.
		A9log := filepath.Join(dir, "a9.log")
		if err := os.WriteFile(A9log, []byte(strings.Join(p81RawLogs("A9"), "\n")+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		fileOut := filepath.Join(dir, "A9-file.json")
		args := p81EmitArgs("A9", fileOut, false, nil)
		args = append(args, "--raw-log-file", A9log)
		stdout, stderr, code := runP81Evidence(t, work, args...)
		if code != 0 || stderr != "" {
			t.Fatalf("A9 raw-log-file emit: exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
		stdout, stderr, code = runP81Evidence(t, work, "validate", "--file", fileOut)
		if code != 0 || stderr != "" || !strings.Contains(stdout, "PASS bundle A9 validated") {
			t.Errorf("A9 raw-log-file validate: exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}

		// Incomplete emit is accepted by emit but rejected by validate.
		badOut := filepath.Join(dir, "A10-missing-rebuild.json")
		badLogs := []string{
			"PASS start: started engine around fd=112",
			"PASS tunnel: tunnel ready",
			"PASS traffic: traffic probe complete forwarded=true packets=1998",
			"PASS stop: stopped engine running=false",
		}
		_, _, code = runP81Evidence(t, work, p81EmitArgs("A10", badOut, false, badLogs)...)
		if code != 0 {
			t.Fatalf("incomplete A10 emit failed: exit=%d", code)
		}
		_, stderr, code = runP81Evidence(t, work, "validate", "--file", badOut)
		if code != 1 || !strings.Contains(stderr, "rebuilt engine around fd=") {
			t.Errorf("incomplete A10 PASS not rejected: exit=%d stderr=%q", code, stderr)
		}
	})

	t.Run("docs canonical numbering and restoration", func(t *testing.T) {
		release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
		headings := []string{
			"### 3.41 P79 V05-07 docs, migration, release and tracekit re-pin (2026-12-19)",
			"### 3.42 P79 Windows/Android platform acceptance and contract refresh (2026-12-19)",
			"### 3.43 P80 V05-08 Windows/Android platform closure evidence tooling (2026-12-19)",
			"### 3.44 P80 Windows/Android platform acceptance and contract refresh (2026-12-19)",
			"### 3.45 P81 V05-08 target-machine evidence capture integration (2026-12-19)",
			"### 3.46 P81 Windows/Android platform acceptance and contract refresh (2026-12-19)",
		}
		for _, h := range headings {
			if c := strings.Count(release, h); c != 1 {
				t.Errorf("docs/RELEASE.md heading %q appears %d times, want 1", h, c)
			}
		}
		for _, stale := range []string{
			"### 3.41 P79 Windows/Android platform acceptance and contract refresh",
			"### 3.42 P79 V05-07 docs, migration, release and tracekit re-pin (2026-12-19)\n\n### 3.42",
			"### 3.43 P80 Windows/Android platform acceptance and contract refresh",
			"### 3.45 P81 Windows/Android platform acceptance and contract refresh",
		} {
			if strings.Contains(release, stale) {
				t.Errorf("docs/RELEASE.md still contains stale heading %q", stale)
			}
		}
		for _, want := range []string{
			"P81 V05-08 target-machine evidence capture integration", "emit",
			"-EvidenceJson", "--evidence-json", "TestP81V0508EvidenceCaptureContract",
			"P80 V05-08 Windows/Android platform closure evidence tooling",
			"P79 V05-07 docs, migration, release and tracekit re-pin",
		} {
			if !strings.Contains(release, want) {
				t.Errorf("docs/RELEASE.md is missing %q", want)
			}
		}

		roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
		for _, h := range []string{
			"## 1.51 当前迭代：P79 V05-07 文档、迁移、发布与 tracekit 重新固定",
			"## 1.52 当前迭代：P79 Windows/Android 平台验收与契约刷新",
			"## 1.53 当前迭代：P80 V05-08 Windows/Android 平台闭环证据工具",
			"## 1.54 当前迭代：P80 Windows/Android 平台验收与契约刷新",
			"## 1.55 当前迭代：P81 V05-08 目标机证据采集接入",
			"## 1.56 当前迭代：P81 Windows/Android 平台验收与契约刷新",
		} {
			if c := strings.Count(roadmap, h); c != 1 {
				t.Errorf("docs/ROADMAP.md heading %q appears %d times, want 1", h, c)
			}
		}
		for _, stale := range []string{
			"## 1.51 当前迭代：P79 Windows/Android 平台验收与契约刷新",
			"## 1.52 当前迭代：P79 V05-07 文档、迁移、发布与 tracekit 重新固定",
			"## 1.55 当前迭代：P81 Windows/Android 平台验收与契约刷新",
		} {
			if strings.Contains(roadmap, stale) {
				t.Errorf("docs/ROADMAP.md still contains stale heading %q", stale)
			}
		}
		for _, want := range []string{
			"P80 已补齐 V05-08 目标机证据 preflight/validator 工具",
			"P81 已把证据 bundle 采集接入目标机 e2e 脚本",
			"`scripts/v05-platform-evidence.py` 新增 `emit` 子命令",
			"-EvidenceJson", "--evidence-json",
			"TestP81V0508EvidenceCaptureContract",
		} {
			if !strings.Contains(roadmap, want) {
				t.Errorf("docs/ROADMAP.md is missing %q", want)
			}
		}

		changelog := readContractText(t, "CHANGELOG.md")
		for _, want := range []string{
			"## [0.5.0] - 2026-12-19",
			"P81 V05-08 target-machine evidence capture integration",
			"P80 V05-08 Windows/Android platform closure evidence tooling",
			"P79 V05-07 docs, migration, release and tracekit v0.5.0 re-pin",
			"TestP81V0508EvidenceCaptureContract",
		} {
			if !strings.Contains(changelog, want) {
				t.Errorf("CHANGELOG.md is missing %q", want)
			}
		}

		issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
		for _, want := range []string{
			"P81 复核（基线 `131ce62`）", "p81-v05-08-evidence-capture.md",
			"P80 复核（基线 `0b579d3`）", "p80-v05-08-platform-evidence.md",
			"P79 V05-07 复核（基线 `2f58f0c`）",
		} {
			if !strings.Contains(issues, want) {
				t.Errorf("docs/known-issues.md is missing %q", want)
			}
		}

		acceptance := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
		for _, want := range []string{
			"P81 / `p81-next`", "p81-v05-08-evidence-capture.md",
			"V05-08 目标机证据采集接入（P81）",
			"P80 / `p80-next`", "p80-v05-08-platform-evidence.md",
			"V05-08 平台闭环证据工具（P80）",
			"v05-platform-evidence-schema.md",
		} {
			if !strings.Contains(acceptance, want) {
				t.Errorf("docs/acceptance/README.md is missing %q", want)
			}
		}

		testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
		for _, want := range []string{
			"p81_v05_08_evidence_capture_contract_test.go",
			"p80_v05_08_platform_evidence_contract_test.go",
			"P80 V05-08 平台闭环证据工具",
		} {
			if !strings.Contains(testIndex, want) {
				t.Errorf("tests/contract/README.md is missing %q", want)
			}
		}

		design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
		for _, want := range []string{
			"P81 V05-08 进度注记", "P81 平台矩阵注记",
			"P80 V05-08 进度注记", "P80 平台矩阵注记",
			"migration-0.5.0.md", "p79-v05-07-docs-migration-release.md",
			"p80-v05-08-platform-evidence.md", "p81-v05-08-evidence-capture.md",
			"v05-platform-evidence-schema.md", "scripts/v05-platform-evidence.py emit",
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
			"scripts/e2e-windows.ps1 -EvidenceJson PATH",
			"scripts/e2e-android.sh --evidence-json PATH",
			"preflight 不算解除",
		} {
			if !strings.Contains(closure, want) {
				t.Errorf("docs/platform-closure.md is missing %q", want)
			}
		}

		schemaDoc := readContractText(t, filepath.Join("docs", "acceptance", "v05-platform-evidence-schema.md"))
		for _, want := range []string{
			"scripts/v05-platform-evidence.sh emit",
			"scripts/e2e-windows.ps1 -EvidenceJson PATH",
			"scripts/e2e-android.sh --evidence-json PATH",
			"--raw-log-file",
		} {
			if !strings.Contains(schemaDoc, want) {
				t.Errorf("v05-platform-evidence-schema.md is missing %q", want)
			}
		}

		p80Record := readContractText(t, filepath.Join("docs", "acceptance", "p80-v05-08-platform-evidence.md"))
		for _, want := range []string{
			"`RELEASE` §3.42", "`ROADMAP` §1.52",
			"P79 V05-07 保持\n  `RELEASE` §3.41", "P81 去重后 P80 平台为 §3.44",
		} {
			if !strings.Contains(p80Record, want) {
				t.Errorf("p80-v05-08-platform-evidence.md is missing %q", want)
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
		combined := readContractText(t, "docs/RELEASE.md") + readContractText(t, "docs/ROADMAP.md") + readContractText(t, filepath.Join("docs", "known-issues.md")) + readContractText(t, filepath.Join("docs", "acceptance", "p81-v05-08-evidence-capture.md"))
		for _, want := range []string{"W7", "A9", "A10", "BLOCKED", "NOT RUN"} {
			if !strings.Contains(combined, want) {
				t.Errorf("P81 docs are missing platform token %q", want)
			}
		}

		dir := t.TempDir()
		jsonPath := filepath.Join(dir, "preflight.json")
		cmd := exec.Command("bash", filepath.Join(work, "scripts", "v05-platform-evidence.sh"), "preflight", "--json", jsonPath)
		cmd.Dir = work
		cmd.Env = append(os.Environ(), "ADB=/nonexistent/adb", "PATH=/usr/bin:/bin")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("preflight failed: %v: %s", err, out)
		}
		if !strings.Contains(string(out), "repository status W7=BLOCKED A9=NOT RUN A10=BLOCKED (no upgrade)") {
			t.Errorf("preflight stdout missing no-upgrade line: %q", out)
		}
		data, err := os.ReadFile(jsonPath)
		if err != nil {
			t.Fatal(err)
		}
		var report struct {
			UpgradesStatus bool              `json:"upgrades_status"`
			PlatformStatus map[string]string `json:"platform_status"`
		}
		if err := json.Unmarshal(data, &report); err != nil {
			t.Fatal(err)
		}
		if report.UpgradesStatus || report.PlatformStatus["W7"] != "BLOCKED" || report.PlatformStatus["A9"] != "NOT RUN" || report.PlatformStatus["A10"] != "BLOCKED" {
			t.Errorf("preflight report = %+v", report)
		}
	})
}
