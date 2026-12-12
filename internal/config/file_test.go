package config_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
)

func TestLoadBytesFull(t *testing.T) {
	c, err := config.LoadBytes([]byte(`{
	  "tun": "cake9",
	  "mtu": 1500,
	  "rate_bits": 100000000,
	  "flow_mode": "dual-dst",
	  "tin_mode": "diffserv4",
	  "interval": "120ms",
	  "target": "6ms",
	  "rtt_auto": true,
	  "ecn": false,
	  "wash": true,
	  "fwmark": 16,
	  "priority": 7,
	  "overhead": -14,
	  "mpu": 128,
	  "atm_mode": "ptm",
	  "ack_filter": "filter",
	  "memory_limit": 4096,
	  "limit": 2048,
	  "batch_size": 32,
	  "ingress_queue": 256,
	  "seed": 99,
	  "stats_interval": 500000000,
	  "conn_timeout": "1m"
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if c.TunName != "cake9" || c.MTU != 1500 || c.RateBits != 100000000 {
		t.Fatalf("basic fields: %+v", c)
	}
	if c.FlowMode != config.FlowDualDst || c.TinMode != config.TinDiffserv4 {
		t.Fatalf("enums: flow=%v tin=%v", c.FlowMode, c.TinMode)
	}
	if c.Interval != 120*time.Millisecond || c.Target != 6*time.Millisecond {
		t.Fatalf("durations: %s %s", c.Interval, c.Target)
	}
	if !c.RTTAuto {
		t.Fatal("rtt_auto was not parsed")
	}
	if c.ECN || !c.Wash || c.FwMark != 16 || c.Priority != 7 {
		t.Fatalf("switches: %+v", c)
	}
	if c.Overhead != -14 || c.MPU != 128 || c.ATMMode != config.ATMPTM || c.ACKFilter != config.ACKFilter {
		t.Fatalf("accounting: %+v", c)
	}
	if c.MemoryLimit != 4096 || c.Limit != 2048 || c.BatchSize != 32 ||
		c.IngressQueue != 256 || c.Seed != 99 {
		t.Fatalf("limits: %+v", c)
	}
	if c.StatsInterval != 500*time.Millisecond || c.ConnTimeout != time.Minute {
		t.Fatalf("intervals: %s %s", c.StatsInterval, c.ConnTimeout)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestLoadBytesPartialAndEmpty(t *testing.T) {
	def := config.Default()
	c, err := config.LoadBytes([]byte(`{"rate_bits": 8000000}`))
	if err != nil {
		t.Fatal(err)
	}
	if c.RateBits != 8000000 || c.TunName != def.TunName || c.ConnTimeout != def.ConnTimeout {
		t.Fatalf("partial file did not keep defaults: %+v", c)
	}
	c, err = config.LoadBytes([]byte("  \n"))
	if err != nil || c.TunName != def.TunName || c.Limit != def.Limit {
		t.Fatalf("empty file: %+v err=%v", c, err)
	}
}

func TestLoadBytesRTTAlias(t *testing.T) {
	c, err := config.LoadBytes([]byte(`{"rtt": "200ms"}`))
	if err != nil {
		t.Fatal(err)
	}
	if c.Interval != 200*time.Millisecond {
		t.Fatalf("rtt alias interval = %v, want 200ms", c.Interval)
	}
}

func TestLoadBytesRejectsBadInput(t *testing.T) {
	cases := []struct {
		name string
		doc  string
		want string
	}{
		{"unknown key", `{"raet_bits": 1}`, "unknown key"},
		{"bad type", `{"mtu": "1500"}`, "bad value"},
		{"bad duration", `{"interval": "fast"}`, "bad duration"},
		{"bad enum", `{"flow_mode": "magic"}`, "unknown flow mode"},
		{"bad json", `{"mtu":`, "parse JSON"},
		{"negative uint", `{"rate_bits": -1}`, "bad value"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := config.LoadBytes([]byte(tc.doc))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err=%v want %q", err, tc.want)
			}
		})
	}
}

func TestLoadExampleConfig(t *testing.T) {
	// Keep the shipped example honest: every key must parse and validate.
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	path := filepath.Join(filepath.Dir(thisFile), "..", "..", "configs", "tun-cake.example.json")
	c, err := config.LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("example config invalid: %v", err)
	}
	if c.RateBits != 100000000 || c.Overhead != -14 || c.MPU != 64 {
		t.Fatalf("example values drifted: %+v", c)
	}
}

func TestLoadFileAndArgs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "tun-cake.json")
	if err := os.WriteFile(path, []byte(`{"tun":"from-file","rate_bits":12345678}`), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := config.LoadFile(path)
	if err != nil || c.TunName != "from-file" || c.RateBits != 12345678 {
		t.Fatalf("LoadFile: %+v err=%v", c, err)
	}

	for _, args := range [][]string{
		{"-config", path},
		{"--config", path},
		{"-config=" + path},
		{"--config=" + path},
	} {
		c, got, err := config.LoadArgs(args)
		if err != nil || got != path || c.TunName != "from-file" {
			t.Fatalf("LoadArgs(%v): %+v path=%q err=%v", args, c, got, err)
		}
	}

	c, got, err := config.LoadArgs([]string{"-run"})
	if err != nil || got != "" || c.TunName != config.Default().TunName {
		t.Fatalf("no config: %+v path=%q err=%v", c, got, err)
	}

	if _, _, err := config.LoadArgs([]string{"-config", filepath.Join(dir, "missing.json")}); err == nil {
		t.Fatal("missing config accepted")
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.json"), []byte(`{"bogus":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := config.LoadArgs([]string{"-config=" + filepath.Join(dir, "bad.json")}); err == nil {
		t.Fatal("bad config accepted")
	}
}
