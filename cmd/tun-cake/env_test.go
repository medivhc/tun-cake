package main

import (
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
)

func TestApplyEnvDefaultsAndCLIPrecedence(t *testing.T) {
	t.Setenv("PLTN_TUNCAKE_METRICS_LISTEN", "127.0.0.1:19090")
	t.Setenv("PLTN_TUNCAKE_RATE", "8000")
	t.Setenv("PLTN_TUNCAKE_ECN", "true")
	t.Setenv("PLTN_TUNCAKE_TRACE_DIR", "/tmp/i5-traces")

	cfg := config.Default()
	fs, f := newDaemonFlagSet(&cfg, "")
	if err := applyEnvDefaults(fs); err != nil {
		t.Fatal(err)
	}
	if *f.metricsListen != "127.0.0.1:19090" || cfg.RateBits != 8000 || !cfg.ECN || *f.traceDir != "/tmp/i5-traces" {
		t.Fatalf("env overlay failed: metrics=%q rate=%d ecn=%v trace=%q",
			*f.metricsListen, cfg.RateBits, cfg.ECN, *f.traceDir)
	}
	if err := fs.Parse([]string{"-rate", "16000", "-ecn=false", "-metrics-listen", "127.0.0.1:29090"}); err != nil {
		t.Fatal(err)
	}
	if cfg.RateBits != 16000 || cfg.ECN || *f.metricsListen != "127.0.0.1:29090" {
		t.Fatalf("CLI did not override env: rate=%d ecn=%v metrics=%q", cfg.RateBits, cfg.ECN, *f.metricsListen)
	}
}

func TestApplyEnvDefaultsRejectsInvalidValue(t *testing.T) {
	t.Setenv("PLTN_TUNCAKE_RATE", "not-a-number")
	cfg := config.Default()
	fs, _ := newDaemonFlagSet(&cfg, "")
	if err := applyEnvDefaults(fs); err == nil {
		t.Fatal("invalid env value accepted")
	}
}

func TestParseTraceSelection(t *testing.T) {
	tid, pid, err := parseTraceSelection("0xabc", "2748")
	if err != nil || tid != 0xabc || pid != 2748 {
		t.Fatalf("ids = %x/%x, err=%v", tid, pid, err)
	}
	if _, _, err := parseTraceSelection("", "1"); err == nil {
		t.Fatal("parent span without trace id accepted")
	}
	if _, _, err := parseTraceSelection("nope", ""); err == nil {
		t.Fatal("invalid trace id accepted")
	}
}

func TestApplyEnvDefaultsTraceCacheFlags(t *testing.T) {
	t.Setenv("PLTN_TUNCAKE_TRACE_CAPACITY", "65536")
	t.Setenv("PLTN_TUNCAKE_TRACE_FLUSH", "250ms")

	cfg := config.Default()
	fs, f := newDaemonFlagSet(&cfg, "")
	if err := applyEnvDefaults(fs); err != nil {
		t.Fatal(err)
	}
	if *f.traceCapacity != 65536 || *f.traceFlush != 250*time.Millisecond {
		t.Fatalf("env trace cache flags = capacity %d flush %s, want 65536/250ms", *f.traceCapacity, *f.traceFlush)
	}
	if err := fs.Parse([]string{"-trace-capacity", "1024", "-trace-flush", "5ms"}); err != nil {
		t.Fatal(err)
	}
	if *f.traceCapacity != 1024 || *f.traceFlush != 5*time.Millisecond {
		t.Fatalf("CLI did not override env: capacity %d flush %s", *f.traceCapacity, *f.traceFlush)
	}
}
