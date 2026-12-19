package contract_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestP79V0507DocsMigrationReleaseContract pins the P79 V05-07 docs,
// migration, release and vendored tracekit re-pin from docs/design/v05-m0.md
// §5:
//
//   - README, docs/manual/observability.md, docs/manual/troubleshooting.md,
//     docs/manual/cli.md, docs/manual/README.md, docs/PLATFORMS.md and
//     docs/platform-install-smoke.md share one trace vocabulary
//     (-trace-capacity/-trace-flush, status.trace/tun_cake_trace_*,
//     trace export --runtime, capacity/memory bounds) and the 0.5.0 version;
//   - docs/release-notes/0.5.0.md and docs/migration-0.5.0.md exist, are
//     linked from the indexes, README, RELEASE and manual, and cover upgrade,
//     rollback, artifact names and known limitations;
//   - third_party/tracekit matches upstream tag v0.5.0 (library-only) while
//     the V05-04/V05-05 golden manifests stay pinned to tracekit 0.5.0;
//   - CHANGELOG / RELEASE / ROADMAP / known-issues / acceptance and contract
//     indexes plus docs/design/v05-m0.md record P79 with the restored P78
//     numbering (P78 platform §32/§3.39/§1.49, P78 V05-06 §33/§3.40/§1.50,
//     P79 §3.42/§1.52);
//   - the version is 0.5.0 with Android versionCode 8, Linux stays GA, and
//     W7/A9/A10 stay BLOCKED/NOT RUN/BLOCKED.
func TestP79V0507DocsMigrationReleaseContract(t *testing.T) {
	recordRel := filepath.Join("docs", "acceptance", "p79-v05-07-docs-migration-release.md")
	if info, err := os.Stat(filepath.Join("..", "..", recordRel)); err != nil {
		t.Fatalf("%s is missing: %v", recordRel, err)
	} else if info.Size() == 0 {
		t.Fatalf("%s is empty", recordRel)
	}
	record := readContractText(t, recordRel)
	for _, want := range []string{
		"P79", "V05-07", "p79-v05-07-docs-migration-release", "p79-next", "2f58f0c", "0.5.0",
		"TestP79V0507DocsMigrationReleaseContract",
		"docs/release-notes/0.5.0.md", "docs/migration-0.5.0.md",
		"third_party/tracekit", "v0.5.0", "2b84863672e6506101ecdc40b175b30f8fccb9f3",
		"library-only", "V05-04", "V05-05", "golden",
		"-trace-capacity", "-trace-flush", "trace export", "--runtime",
		"Linux", "GA", "preview", "W7/A9/A10", "BLOCKED", "NOT RUN",
		"versionCode=8", "0.4.0 → 0.5.0",
	} {
		if !strings.Contains(record, want) {
			t.Errorf("%s is missing %q", recordRel, want)
		}
	}
	if strings.Contains(record, "/home/") {
		t.Errorf("%s leaks a host-specific absolute path", recordRel)
	}

	t.Run("docs share one trace vocabulary", func(t *testing.T) {
		docs := map[string][]string{
			"README.md": {
				"0.5.0", "-trace-capacity", "-trace-flush", "status", "tun_cake_trace_",
				"trace export", "--runtime", "release-notes/0.5.0.md",
				"migration-0.5.0.md", "v0.5.0", "GA（0.5.0）",
			},
			filepath.Join("docs", "manual", "observability.md"): {
				"-trace-capacity", "-trace-flush", "status", "tun_cake_trace_",
				"trace export", "--runtime", "360 B", "11.25 MiB", "22.5 MiB",
				"360 MiB", "tracekit **v0.5.0**", "check-vendored-tracekit.sh",
				"docs/benchmarks.md` §33",
			},
			filepath.Join("docs", "manual", "troubleshooting.md"): {
				"0.5.0", "-trace-capacity", "-trace-flush", "tun_cake_trace_",
				"trace export", "--runtime", "sequence_gap", "sequence_missing",
				"v0.5.0", "check-vendored-tracekit.sh",
			},
			filepath.Join("docs", "manual", "cli.md"): {
				"-trace-capacity", "-trace-flush", "status", "tun_cake_trace_",
				"trace export", "--runtime", "0.5.0",
			},
			filepath.Join("docs", "manual", "README.md"): {
				"0.5.0", "release-notes/0.5.0.md", "migration-0.5.0.md",
				"v0.5.0",
			},
			filepath.Join("docs", "PLATFORMS.md"): {
				"GA（0.5.0）", "versionCode=8", "-trace-capacity", "-trace-flush",
				"trace export", "v0.5.0", "preview",
			},
			filepath.Join("docs", "platform-install-smoke.md"): {
				"## 0. 0.5.0 版本对齐（P79）", "versionCode=8", "0.5.0",
				"migration-0.5.0.md", "release-notes/0.5.0.md",
			},
		}
		for rel, wants := range docs {
			text := readContractText(t, rel)
			for _, want := range wants {
				// README/PLATFORMS use either ASCII or full-width parentheses;
				// test the canonical form each file actually carries.
				if !strings.Contains(text, want) {
					t.Errorf("%s is missing %q", rel, want)
				}
			}
		}
	})

	t.Run("release notes and migration", func(t *testing.T) {
		notesRel := filepath.Join("docs", "release-notes", "0.5.0.md")
		if info, err := os.Stat(filepath.Join("..", "..", notesRel)); err != nil || info.Size() == 0 {
			t.Fatalf("%s is missing or empty: %v", notesRel, err)
		}
		notes := readContractText(t, notesRel)
		for _, want := range []string{
			"tun-cake 0.5.0 release notes",
			"2026-12-19",
			"0.4.0 → 0.5.0",
			"2f58f0c",
			"Upgrade from 0.4.0",
			"tun-cake-0.5.0-linux-amd64.tar.gz",
			"SHA256SUMS",
			"release-manifest.txt",
			"Known limitations",
			"versionCode=8",
			"-trace-capacity", "-trace-flush", "trace export", "--runtime",
			"v0.5.0", "2b84863672e6506101ecdc40b175b30f8fccb9f3", "library-only",
			"W7", "A9", "A10", "BLOCKED", "NOT RUN",
		} {
			if !strings.Contains(notes, want) {
				t.Errorf("%s is missing %q", notesRel, want)
			}
		}

		migRel := filepath.Join("docs", "migration-0.5.0.md")
		if info, err := os.Stat(filepath.Join("..", "..", migRel)); err != nil || info.Size() == 0 {
			t.Fatalf("%s is missing or empty: %v", migRel, err)
		}
		mig := readContractText(t, migRel)
		for _, want := range []string{
			"From**: 0.4.0", "To**: 0.5.0",
			"release-notes/0.5.0.md", "platform-install-smoke.md",
			"Breaking changes**: none",
			"-trace-capacity", "-trace-flush", "trace export", "--runtime",
			"versionCode", "Rollback", "adb install -d",
			"0.x", "migration-0.3.0.md",
			"tracekit re-pin", "v0.5.0", "2b84863672e6506101ecdc40b175b30f8fccb9f3",
			"library-only", "W7", "A9", "A10", "BLOCKED", "NOT RUN",
		} {
			if !strings.Contains(mig, want) {
				t.Errorf("%s is missing %q", migRel, want)
			}
		}

		index := readContractText(t, filepath.Join("docs", "release-notes", "README.md"))
		for _, want := range []string{
			"(0.5.0.md)", "当前代码版本仍是 **0.5.0**", "RELEASE.md §3.42",
			"0.4.0", // historical notes row stays
		} {
			if !strings.Contains(index, want) {
				t.Errorf("docs/release-notes/README.md is missing %q", want)
			}
		}
	})

	t.Run("vendored tracekit re-pin and golden invariants", func(t *testing.T) {
		version := strings.TrimSpace(readContractText(t, filepath.Join("third_party", "tracekit", "VERSION")))
		if version != "0.5.0" {
			t.Errorf("third_party/tracekit/VERSION = %q, want 0.5.0", version)
		}
		upstream := strings.TrimSpace(readContractText(t, filepath.Join("third_party", "tracekit", "UPSTREAM")))
		if upstream != "2b84863672e6506101ecdc40b175b30f8fccb9f3" {
			t.Errorf("third_party/tracekit/UPSTREAM = %q, want v0.5.0 commit", upstream)
		}
		if _, err := os.Stat(filepath.Join("..", "..", "third_party", "tracekit", "cmd")); !os.IsNotExist(err) {
			t.Errorf("third_party/tracekit must stay library-only (found cmd/)")
		}
		for _, rel := range []string{"export.go", "index.go", "internal/agg", "internal/tktext"} {
			if _, err := os.Stat(filepath.Join("..", "..", "third_party", "tracekit", rel)); err != nil {
				t.Errorf("third_party/tracekit is missing v0.5.0 file %s: %v", rel, err)
			}
		}
		golden := readContractText(t, filepath.Join("tests", "contract", "testdata", "v05", "golden", "manifest.json"))
		if !strings.Contains(golden, `"tracekit_version": "0.5.0"`) {
			t.Error("V05-04 golden manifest is not pinned to tracekit 0.5.0")
		}
		readme := readContractText(t, filepath.Join("tests", "contract", "testdata", "v05", "golden", "README.md"))
		if !strings.Contains(readme, "0.5.0") {
			t.Error("V05-04 golden README does not record tracekit 0.5.0")
		}
		runtimeManifest := readContractText(t, filepath.Join("tests", "contract", "testdata", "v05", "golden-runtime", "manifest.json"))
		if !strings.Contains(runtimeManifest, `"schema": "tun-cake.runtime/v1"`) {
			t.Error("V05-05 golden-runtime manifest is missing tun-cake.runtime/v1")
		}
	})

	t.Run("version, platform and indexes stay aligned", func(t *testing.T) {
		work, err := filepath.Abs(filepath.Join("..", ".."))
		if err != nil {
			t.Fatal(err)
		}
		stdout, stderr, code := runP75(t, work, "version")
		if code != 0 || stderr != "" || stdout != "0.5.0\n" {
			t.Fatalf("version exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		}

		main := readContractText(t, filepath.Join("cmd", "tun-cake", "main.go"))
		if !strings.Contains(main, `var version = "0.5.0"`) {
			t.Error("cmd/tun-cake/main.go is missing var version = \"0.5.0\"")
		}
		mobile := readContractText(t, filepath.Join("mobile", "tuncake", "tuncake.go"))
		if !strings.Contains(mobile, `const Version = "0.5.0"`) {
			t.Error("mobile/tuncake/tuncake.go is missing Version 0.5.0")
		}
		gradle := readContractText(t, filepath.Join("android", "app", "build.gradle.kts"))
		if !strings.Contains(gradle, "versionCode = 8") || !strings.Contains(gradle, `versionName = "0.5.0"`) {
			t.Error("android/app/build.gradle.kts does not keep versionCode=8/versionName=0.5.0")
		}

		changelog := readContractText(t, "CHANGELOG.md")
		for _, want := range []string{
			"## [0.5.0] - 2026-12-19",
			"P79 V05-07 docs, migration, release and tracekit v0.5.0 re-pin",
			"TestP79V0507DocsMigrationReleaseContract",
			"2b84863672e6506101ecdc40b175b30f8fccb9f3",
			"P78 Windows/Android platform acceptance and contract refresh",
			"P78 V05-06 performance and capacity guard",
		} {
			if !strings.Contains(changelog, want) {
				t.Errorf("CHANGELOG.md is missing %q", want)
			}
		}

		release := readContractText(t, filepath.Join("docs", "RELEASE.md"))
		for _, want := range []string{
			"Current release: **0.5.0**",
			"### 3.42 P79 V05-07 docs, migration, release and tracekit re-pin (2026-12-19)",
			"### 3.40 P78 V05-06 performance and capacity guard (2026-12-19)",
			"### 3.39 P78 Windows/Android platform acceptance and contract refresh (2026-12-19)",
			"release-notes/0.5.0.md",
			"migration-0.5.0.md",
			"2b84863672e6506101ecdc40b175b30f8fccb9f3",
			"TestP79V0507DocsMigrationReleaseContract",
			"Known limitations in 0.5.0",
		} {
			if !strings.Contains(release, want) {
				t.Errorf("docs/RELEASE.md is missing %q", want)
			}
		}

		roadmap := readContractText(t, filepath.Join("docs", "ROADMAP.md"))
		for _, want := range []string{
			"## 1.52 当前迭代：P79 V05-07 文档、迁移、发布与 tracekit 重新固定",
			"## 1.50 当前迭代：P78 V05-06 性能与容量守卫",
			"## 1.49 当前迭代：P78 Windows/Android 平台验收与契约刷新",
			"V05-07 已由 P79 实现",
			"p79-v05-07-docs-migration-release.md",
			"migration-0.5.0.md",
			"v0.5.0",
			"TestP79V0507DocsMigrationReleaseContract",
			"W7/A9/A10", "BLOCKED", "NOT RUN",
		} {
			if !strings.Contains(roadmap, want) {
				t.Errorf("docs/ROADMAP.md is missing %q", want)
			}
		}

		issues := readContractText(t, filepath.Join("docs", "known-issues.md"))
		for _, want := range []string{
			"P79 V05-07 复核", "0.5.0", "2f58f0c",
			"p79-v05-07-docs-migration-release.md",
			"migration-0.5.0.md", "release-notes/0.5.0.md",
			"P78 复核（基线 `57fbf0e` + 恢复提交 `a10c467`）",
			"W7/A9/A10", "BLOCKED", "NOT RUN",
		} {
			if !strings.Contains(issues, want) {
				t.Errorf("docs/known-issues.md is missing %q", want)
			}
		}

		acceptance := readContractText(t, filepath.Join("docs", "acceptance", "README.md"))
		for _, want := range []string{
			"P79", "p79-v05-07-docs-migration-release.md",
			"P78 / `p78-par-platform`",
			"4,721,813",
			"§33",
		} {
			if !strings.Contains(acceptance, want) {
				t.Errorf("docs/acceptance/README.md is missing %q", want)
			}
		}

		testIndex := readContractText(t, filepath.Join("tests", "contract", "README.md"))
		if !strings.Contains(testIndex, "p79_v05_07_docs_migration_release_contract_test.go") {
			t.Error("tests/contract/README.md is missing the P79 row")
		}

		design := readContractText(t, filepath.Join("docs", "design", "v05-m0.md"))
		for _, want := range []string{
			"P79 V05-07 进度注记", "2f58f0c", "migration-0.5.0.md",
			"p79-v05-07-docs-migration-release.md", "§33",
		} {
			if !strings.Contains(design, want) {
				t.Errorf("docs/design/v05-m0.md is missing %q", want)
			}
		}

		// W7/A9/A10 and the Linux GA / preview split stay visible.
		combined := release + roadmap + issues
		for _, want := range []string{"W7", "A9", "A10", "BLOCKED", "NOT RUN"} {
			if !strings.Contains(combined, want) {
				t.Errorf("P79 docs are missing platform status token %q", want)
			}
		}
		if regexp.MustCompile(`Windows[^\n]*\bGA\b`).MatchString(combined) {
			t.Error("P79 docs must not claim Windows GA")
		}
	})
}
