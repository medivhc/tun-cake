package logging_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"github.com/medivhc/tun-cake/internal/logging"
)

func TestParseLevel(t *testing.T) {
	cases := map[string]slog.Level{
		"":        slog.LevelInfo,
		"info":    slog.LevelInfo,
		"DEBUG":   slog.LevelDebug,
		"warn":    slog.LevelWarn,
		"warning": slog.LevelWarn,
		"error":   slog.LevelError,
	}
	for in, want := range cases {
		got, err := logging.ParseLevel(in)
		if err != nil || got != want {
			t.Fatalf("ParseLevel(%q)=%v,%v want %v", in, got, err, want)
		}
	}
	if _, err := logging.ParseLevel("verbose"); err == nil {
		t.Fatal("bad level accepted")
	}
}

func TestNewTextAndLevel(t *testing.T) {
	var buf bytes.Buffer
	log, err := logging.New(&buf, logging.Options{Level: "warn", Format: "text"})
	if err != nil {
		t.Fatal(err)
	}
	log.Info("hidden")
	log.Warn("visible", "tun", "cake0")
	out := buf.String()
	if strings.Contains(out, "hidden") {
		t.Fatalf("info below level leaked: %s", out)
	}
	if !strings.Contains(out, "level=WARN") || !strings.Contains(out, "msg=visible") ||
		!strings.Contains(out, "tun=cake0") {
		t.Fatalf("text output: %s", out)
	}
}

func TestNewJSON(t *testing.T) {
	var buf bytes.Buffer
	log, err := logging.New(&buf, logging.Options{Level: "debug", Format: "json"})
	if err != nil {
		t.Fatal(err)
	}
	log.Debug("hello", "n", 3)
	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("invalid JSON log: %v\n%s", err, buf.String())
	}
	if entry["msg"] != "hello" || entry["level"] != "DEBUG" || entry["n"].(float64) != 3 {
		t.Fatalf("entry: %+v", entry)
	}
}

func TestNewRejectsBadOptions(t *testing.T) {
	if _, err := logging.New(&bytes.Buffer{}, logging.Options{Level: "loud"}); err == nil {
		t.Fatal("bad level accepted")
	}
	if _, err := logging.New(&bytes.Buffer{}, logging.Options{Format: "xml"}); err == nil {
		t.Fatal("bad format accepted")
	}
}
