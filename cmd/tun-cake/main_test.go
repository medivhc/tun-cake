package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
	"github.com/medivhc/tun-cake/internal/stats"
)

func startTestDaemon(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "tun-cake.sock")
	pub := control.NewPublisher(config.Default(), path, "test-version", 1234)
	pub.Publish(stats.Snapshot{
		Global: stats.CounterSnapshot{
			Packets: 40, Bytes: 2400, Drops: 3,
			ClassifyHits: 37, ClassifyMisses: 3,
		},
		Tins: []stats.TinSnapshot{{SentPackets: 40, SentBytes: 2400, Dropped: 3}},
		Flows: []stats.FlowSnapshot{
			{
				Tin: 0, Hash: 7, State: "bulk", Active: true, QLen: 2, Backlog: 128,
				Packets: 10, Bytes: 640, Proto: "tcp",
				Src: "192.0.2.1", Dst: "198.51.100.2", SPort: 4000, DPort: 443,
			},
			{
				Tin: 1, Hash: 9, State: "idle", Active: false,
				Packets: 1, Bytes: 64, Proto: "udp",
				Src: "192.0.2.3", Dst: "198.51.100.4", SPort: 53, DPort: 5353,
			},
		},
	})
	srv, err := control.Listen(pub, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx) }()
	t.Cleanup(func() {
		cancel()
		_ = srv.Close()
		if err := <-done; err != nil {
			t.Errorf("serve: %v", err)
		}
	})
	return path
}

func TestStatusCommand(t *testing.T) {
	path := startTestDaemon(t)

	var buf bytes.Buffer
	if code := statusCommandTo([]string{"-socket", path, "-json"}, &buf); code != 0 {
		t.Fatalf("exit=%d", code)
	}
	var st control.Status
	if err := json.Unmarshal(buf.Bytes(), &st); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
	}
	if st.Version != "test-version" || st.PID != 1234 || st.ClassifyHitRate != 92.5 {
		t.Fatalf("status payload: %+v", st)
	}

	buf.Reset()
	if code := statusCommandTo([]string{"-socket", path}, &buf); code != 0 {
		t.Fatalf("exit=%d", code)
	}
	for _, want := range []string{"tun-cake status", "92.50% hit", "hits=37 misses=3"} {
		if !strings.Contains(buf.String(), want) {
			t.Fatalf("table missing %q:\n%s", want, buf.String())
		}
	}

	if code := statusCommandTo([]string{"-socket", path, "-format", "yaml"}, &bytes.Buffer{}); code != 2 {
		t.Fatalf("invalid format exit=%d", code)
	}
	if code := statusCommandTo([]string{"-socket", path, "extra"}, &bytes.Buffer{}); code != 2 {
		t.Fatalf("extra arg exit=%d", code)
	}
}

func TestFlowsCommand(t *testing.T) {
	path := startTestDaemon(t)

	var buf bytes.Buffer
	if code := flowsCommandTo([]string{"-socket", path, "-json"}, &buf); code != 0 {
		t.Fatalf("exit=%d", code)
	}
	var res control.FlowResult
	if err := json.Unmarshal(buf.Bytes(), &res); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
	}
	if res.Total != 2 || res.Shown != 2 {
		t.Fatalf("result: %+v", res)
	}

	buf.Reset()
	if code := flowsCommandTo([]string{"-socket", path, "-tin", "1", "-sort", "hash"}, &buf); code != 0 {
		t.Fatalf("exit=%d", code)
	}
	if !strings.Contains(buf.String(), "192.0.2.3:53 -> 198.51.100.4:5353") {
		t.Fatalf("filtered table missing row:\n%s", buf.String())
	}
	if strings.Contains(buf.String(), "0x00000007") {
		t.Fatalf("tin filter leaked tin 0:\n%s", buf.String())
	}

	buf.Reset()
	if code := flowsCommandTo([]string{"-socket", path, "-active", "-limit", "1", "-min-qlen", "1"}, &buf); code != 0 {
		t.Fatalf("exit=%d", code)
	}
	if !strings.Contains(buf.String(), "showing 1 of 1 flows") {
		t.Fatalf("active filter:\n%s", buf.String())
	}

	if code := flowsCommandTo([]string{"-socket", path, "-sort", "nope"}, &bytes.Buffer{}); code != 2 {
		t.Fatalf("bad sort exit=%d", code)
	}
	if code := flowsCommandTo([]string{"-socket", path, "-hash", "4294967296"}, &bytes.Buffer{}); code != 2 {
		t.Fatalf("bad hash exit=%d", code)
	}
	if code := flowsCommandTo([]string{"-socket", path, "-state", "bogus"}, &bytes.Buffer{}); code != 2 {
		t.Fatalf("bad state exit=%d", code)
	}
	if code := flowsCommandTo([]string{"-socket", path, "-min-qlen", "-1"}, &bytes.Buffer{}); code != 2 {
		t.Fatalf("bad min-qlen exit=%d", code)
	}
	buf.Reset()
	if code := flowsCommandTo([]string{"-socket", path, "-state", "BULK"}, &buf); code != 0 {
		t.Fatalf("case-insensitive state exit=%d", code)
	}
	if !strings.Contains(buf.String(), "0x00000007") {
		t.Fatalf("state filter dropped matching flow:\n%s", buf.String())
	}
	if code := flowsCommandTo([]string{"-socket", filepath.Join(t.TempDir(), "missing.sock")}, &bytes.Buffer{}); code != 1 {
		t.Fatalf("missing socket exit=%d", code)
	}
}

func TestHelpCommand(t *testing.T) {
	var out, errOut bytes.Buffer

	if code := helpCommandTo(nil, &out, &errOut); code != 0 {
		t.Fatalf("help exit=%d", code)
	}
	for _, want := range []string{
		"tun-cake status", "tun-cake flows", "tun-cake help", "tun-cake version", "-limit",
	} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("top-level help missing %q:\n%s", want, out.String())
		}
	}

	out.Reset()
	if code := helpCommandTo([]string{"status"}, &out, &errOut); code != 0 {
		t.Fatalf("help status exit=%d", code)
	}
	if !strings.Contains(out.String(), "Usage: tun-cake status") || !strings.Contains(out.String(), "-socket") {
		t.Fatalf("status help:\n%s", out.String())
	}

	out.Reset()
	if code := helpCommandTo([]string{"flows"}, &out, &errOut); code != 0 {
		t.Fatalf("help flows exit=%d", code)
	}
	if !strings.Contains(out.String(), "Usage: tun-cake flows") || !strings.Contains(out.String(), "-min-qlen") {
		t.Fatalf("flows help:\n%s", out.String())
	}

	out.Reset()
	if code := helpCommandTo([]string{"version"}, &out, &errOut); code != 0 {
		t.Fatalf("help version exit=%d", code)
	}
	if !strings.Contains(out.String(), "Usage: tun-cake version") || !strings.Contains(out.String(), version) {
		t.Fatalf("version help:\n%s", out.String())
	}

	out.Reset()
	errOut.Reset()
	if code := helpCommandTo([]string{"nope"}, &out, &errOut); code != 2 {
		t.Fatalf("unknown help command exit=%d", code)
	}
	if !strings.Contains(errOut.String(), "unknown command") {
		t.Fatalf("stderr:\n%s", errOut.String())
	}

	if code := helpCommandTo([]string{"status", "extra"}, &out, &errOut); code != 2 {
		t.Fatalf("extra help argument exit=%d", code)
	}
}

func TestVersionFlag(t *testing.T) {
	if version == "" {
		t.Fatal("empty version")
	}
	// The release script injects an explicit semver via -ldflags; the default
	// must stay in the same shape so `-version` output is machine-parseable.
	parts := strings.Split(version, ".")
	if len(parts) < 3 {
		t.Fatalf("version %q is not semver-like", version)
	}
	for _, p := range parts[:3] {
		if p == "" || strings.Trim(p, "0123456789") != "" {
			t.Fatalf("version %q has a non-numeric component %q", version, p)
		}
	}
}

// TestVersionHasChangelogEntry keeps the binary version, CHANGELOG and release
// script (which extracts `var version`) from drifting apart.
func TestVersionHasChangelogEntry(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	want := "## [" + version + "]"
	if !strings.Contains(string(data), want) {
		t.Fatalf("CHANGELOG.md has no %q section", want)
	}
}
