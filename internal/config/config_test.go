package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
)

func TestDefaultMatchesDesign(t *testing.T) {
	c := config.Default()
	if c.TinMode != config.TinBestEffort || c.FlowMode != config.FlowTriple {
		t.Fatalf("tin/flow = %v/%v", c.TinMode, c.FlowMode)
	}
	if !c.ECN || c.Wash || c.ACKFilter != config.ACKNone {
		t.Fatalf("ecn/wash/ack = %v/%v/%v", c.ECN, c.Wash, c.ACKFilter)
	}
	if c.Interval != 100*time.Millisecond || c.Target != 5*time.Millisecond {
		t.Fatalf("interval/target = %v/%v", c.Interval, c.Target)
	}
	if c.RTTAuto {
		t.Fatal("rtt_auto must default to false")
	}
	if c.Limit != 10240 || c.RateBits != 0 {
		t.Fatalf("limit/rate = %d/%d", c.Limit, c.RateBits)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestRateBytesUsesBitsPerSecond(t *testing.T) {
	c := config.Default()
	c.RateBits = 8_000_000 // 1 MB/s
	if got := c.RateBytes(); got != 1_000_000 {
		t.Fatalf("RateBytes = %d", got)
	}
}

func TestValidateRejectsBadTargetAndRate(t *testing.T) {
	c := config.Default()
	c.Target = 2 * c.Interval
	if err := c.Validate(); err == nil {
		t.Fatal("expected target > interval error")
	}
	c = config.Default()
	c.RateBits = 1
	if err := c.Validate(); err == nil {
		t.Fatal("expected truncating rate error")
	}
	c = config.Default()
	c.ConnTimeout = -time.Second
	if err := c.Validate(); err == nil {
		t.Fatal("expected negative connection timeout error")
	}
}

func TestConnTimeoutDefaults(t *testing.T) {
	c := config.Default()
	if c.ConnTimeout != 30*time.Second {
		t.Fatalf("ConnTimeout = %s", c.ConnTimeout)
	}
	if !strings.Contains(c.String(), "conn_timeout=30s") {
		t.Fatalf("config string misses conn_timeout: %s", c)
	}
}

func TestParsers(t *testing.T) {
	if m, err := config.ParseFlowMode("triple"); err != nil || m != config.FlowTriple {
		t.Fatalf("flow: %v %v", m, err)
	}
	if m, err := config.ParseTinMode("diffserv4"); err != nil || m != config.TinDiffserv4 {
		t.Fatalf("tin: %v %v", m, err)
	}
	if m, err := config.ParseACKFilterMode("aggressive"); err != nil || m != config.ACKAggressive {
		t.Fatalf("ack: %v %v", m, err)
	}
	if _, err := config.ParseFlowMode("bogus"); err == nil {
		t.Fatal("expected error")
	}
}
