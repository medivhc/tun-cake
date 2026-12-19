package contract_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var updateP76Golden = flag.Bool("update-v05-golden", false, "rewrite tests/contract/testdata/v05/golden/*.golden")

type p76Manifest struct {
	TracekitVersion string            `json:"tracekit_version"`
	Inputs          map[string]string `json:"inputs"`
	Cases           []struct {
		Name   string `json:"name"`
		Format string `json:"format"`
		Golden string `json:"golden"`
		Cmd    string `json:"cmd"`
	} `json:"cases"`
}

func buildP76Binary(t *testing.T, work string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "tun-cake")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/tun-cake")
	cmd.Dir = work
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build tun-cake: %v\n%s", err, out)
	}
	return bin
}

func normalizeP76Golden(b []byte) []byte {
	// Explicit allow-list: CRLF/CR -> LF and at most one trailing LF.
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	b = bytes.ReplaceAll(b, []byte("\r"), []byte("\n"))
	return []byte(strings.TrimSuffix(string(b), "\n"))
}

func TestP76LocalV0504GoldenCorpus(t *testing.T) {
	work, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	goldenDir := filepath.Join(work, "tests", "contract", "testdata", "v05", "golden")
	raw, err := os.ReadFile(filepath.Join(goldenDir, "manifest.json"))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var m p76Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	version, err := os.ReadFile(filepath.Join(work, "third_party", "tracekit", "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(version)); got != m.TracekitVersion {
		t.Fatalf("vendored tracekit version = %q, manifest = %q", got, m.TracekitVersion)
	}
	for rel, want := range m.Inputs {
		data, err := os.ReadFile(filepath.Join(work, rel))
		if err != nil {
			t.Fatalf("read input %s: %v", rel, err)
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Fatalf("input %s sha256 = %s, want %s", rel, got, want)
		}
	}

	bin := buildP76Binary(t, work)
	update := *updateP76Golden || os.Getenv("V05_GOLDEN_UPDATE") == "1"
	for _, tc := range m.Cases {
		t.Run(tc.Name+"."+tc.Format, func(t *testing.T) {
			cmdText, err := os.ReadFile(filepath.Join(goldenDir, tc.Cmd))
			if err != nil {
				t.Fatalf("read cmd: %v", err)
			}
			fields := strings.Fields(string(cmdText))
			if len(fields) < 2 || fields[0] != "trace" || fields[1] != "export" {
				t.Fatalf("bad cmd file: %q", cmdText)
			}
			cmd := exec.Command(bin, fields...)
			cmd.Dir = work
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("run %v: %v\nstderr=%s", fields, err, stderr.String())
			}
			if stderr.Len() != 0 {
				t.Fatalf("unexpected stderr: %s", stderr.String())
			}
			goldenPath := filepath.Join(goldenDir, tc.Golden)
			if update {
				if err := os.WriteFile(goldenPath, stdout.Bytes(), 0o644); err != nil {
					t.Fatalf("update golden: %v", err)
				}
				return
			}
			want, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("read golden: %v", err)
			}
			if !bytes.Equal(normalizeP76Golden(stdout.Bytes()), normalizeP76Golden(want)) {
				t.Fatalf("golden mismatch for %s\n--- got ---\n%s\n--- want ---\n%s", tc.Golden, stdout.Bytes(), want)
			}
		})
	}
}

func TestP76LocalV0504AggregationValidation(t *testing.T) {
	work, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	bin := buildP76Binary(t, work)
	dir := filepath.Join("tests", "contract", "testdata", "v05", "input")
	cases := []struct {
		name string
		args []string
		code int
		want string
	}{
		{"agg-field without agg", []string{"trace", "export", "--dir", dir, "--agg-field", "dur"}, 2, "--agg-field requires --agg"},
		{"group-by without agg", []string{"trace", "export", "--dir", dir, "--group-by", "event"}, 2, "--group-by requires --agg"},
		{"top without agg", []string{"trace", "export", "--dir", dir, "--top", "2"}, 2, "--top requires --agg"},
		{"top without group", []string{"trace", "export", "--dir", dir, "--agg", "count", "--top", "2"}, 2, "--top requires --group-by"},
		{"unknown agg", []string{"trace", "export", "--dir", dir, "--agg", "median"}, 2, "--agg: unknown"},
		{"unknown group", []string{"trace", "export", "--dir", dir, "--agg", "count", "--group-by", "kv:"}, 2, "--group-by"},
		{"empty agg field", []string{"trace", "export", "--dir", dir, "--agg", "sum", "--agg-field", ""}, 2, "--agg-field"},
		{"count ignores field", []string{"trace", "export", "--dir", dir, "--agg", "count", "--agg-field", ""}, 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(bin, tc.args...)
			cmd.Dir = work
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			err := cmd.Run()
			code := 0
			if ee, ok := err.(*exec.ExitError); ok {
				code = ee.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if code != tc.code {
				t.Fatalf("exit=%d want %d stdout=%q stderr=%q", code, tc.code, stdout.String(), stderr.String())
			}
			if tc.want != "" && !strings.Contains(stderr.String(), tc.want) {
				t.Fatalf("stderr=%q missing %q", stderr.String(), tc.want)
			}
		})
	}
}
