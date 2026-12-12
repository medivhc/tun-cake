// Package contract_test pins the user-facing contracts of tun-cake: default
// configuration, validation rules, flag names/rejections and the engine API
// invariants documented in docs/manual. These tests are intentionally about
// observable behaviour, not internal implementation.
package contract_test

import (
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
)

// TestDefaultConfigContract pins docs/manual/parameters.md defaults. Changing a
// default is an operator-visible change and must update this test + the docs.
func TestDefaultConfigContract(t *testing.T) {
	c := config.Default()
	checks := []struct {
		name string
		got  any
		want any
	}{
		{"tun", c.TunName, "tun-cake0"},
		{"mtu", c.MTU, 0},
		{"rate", c.RateBits, uint64(0)},
		{"flow", c.FlowMode, config.FlowTriple},
		{"tin", c.TinMode, config.TinBestEffort},
		{"interval", c.Interval, 100 * time.Millisecond},
		{"target", c.Target, 5 * time.Millisecond},
		{"rtt-auto", c.RTTAuto, false},
		{"ecn", c.ECN, true},
		{"wash", c.Wash, false},
		{"overhead", c.Overhead, int32(0)},
		{"mpu", c.MPU, uint16(0)},
		{"atm", c.ATMMode, config.ATMNone},
		{"ack-filter", c.ACKFilter, config.ACKNone},
		{"memlimit", c.MemoryLimit, uint32(0)},
		{"limit", c.Limit, 10240},
		{"batch", c.BatchSize, 64},
		{"ingress-queue", c.IngressQueue, 1024},
		{"seed", c.Seed, uint64(0)},
		{"stats-interval", c.StatsInterval, time.Second},
	}
	for _, tc := range checks {
		if tc.got != tc.want {
			t.Errorf("default %s = %v, want %v", tc.name, tc.got, tc.want)
		}
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("default config must validate: %v", err)
	}
}

// TestValidationContract covers the accepted/rejected boundaries documented in
// the manual. Validate must reject, never silently repair.
func TestValidationContract(t *testing.T) {
	base := func() config.Config { return config.Default() }
	cases := []struct {
		name    string
		mutate  func(*config.Config)
		wantErr string
	}{
		{"negative-mtu", func(c *config.Config) { c.MTU = -1 }, "MTU must be >= 0"},
		{"mtu-below-ipv4", func(c *config.Config) { c.MTU = 67 }, "below the IPv4 minimum"},
		{"rate-truncates", func(c *config.Config) { c.RateBits = 7 }, "truncates to 0"},
		{"zero-interval", func(c *config.Config) { c.Interval = 0 }, "interval must be > 0"},
		{"negative-target", func(c *config.Config) { c.Target = -time.Millisecond }, "target must be > 0"},
		{"target-over-interval", func(c *config.Config) { c.Target = 200 * time.Millisecond }, "exceeds interval"},
		{"bad-flow", func(c *config.Config) { c.FlowMode = config.FlowMode(99) }, "invalid flow mode"},
		{"bad-tin", func(c *config.Config) { c.TinMode = config.TinMode(99) }, "invalid tin mode"},
		{"bad-atm", func(c *config.Config) { c.ATMMode = config.ATMMode(99) }, "invalid ATM mode"},
		{"bad-ack-filter", func(c *config.Config) { c.ACKFilter = config.ACKFilterMode(99) }, "invalid ack filter"},
		{"zero-limit", func(c *config.Config) { c.Limit = 0 }, "limit must be > 0"},
		{"zero-batch", func(c *config.Config) { c.BatchSize = 0 }, "batch size must be > 0"},
		{"zero-ingress", func(c *config.Config) { c.IngressQueue = 0 }, "ingress queue must be > 0"},
		{"negative-stats", func(c *config.Config) { c.StatsInterval = -time.Second }, "stats interval must be >= 0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := base()
			tc.mutate(&c)
			err := c.Validate()
			if err == nil {
				t.Fatalf("Validate accepted invalid config")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("error = %q, want substring %q", err, tc.wantErr)
			}
		})
	}

	// Accepted edges.
	ok := []struct {
		name   string
		mutate func(*config.Config)
	}{
		{"mtu-68", func(c *config.Config) { c.MTU = 68 }},
		{"rate-8", func(c *config.Config) { c.RateBits = 8 }},
		{"target-equals-interval", func(c *config.Config) { c.Target = c.Interval }},
		{"stats-zero", func(c *config.Config) { c.StatsInterval = 0 }},
		{"unlimited-rate", func(c *config.Config) { c.RateBits = 0 }},
	}
	for _, tc := range ok {
		t.Run("accept-"+tc.name, func(t *testing.T) {
			c := base()
			tc.mutate(&c)
			if err := c.Validate(); err != nil {
				t.Fatalf("Validate rejected valid config: %v", err)
			}
		})
	}
}

// TestEnumNamesContract pins the CLI spellings and their canonical rendering.
func TestEnumNamesContract(t *testing.T) {
	flows := map[string]config.FlowMode{
		"none": config.FlowNone, "src": config.FlowSrcIP, "dst": config.FlowDstIP,
		"hosts": config.FlowHosts, "flows": config.FlowFlows,
		"dual-src": config.FlowDualSrc, "dual-dst": config.FlowDualDst,
		"triple": config.FlowTriple,
	}
	for name, want := range flows {
		got, err := config.ParseFlowMode(name)
		if err != nil || got != want {
			t.Errorf("ParseFlowMode(%q) = %v, %v; want %v", name, got, err, want)
		}
		if s := want.String(); s != name {
			t.Errorf("FlowMode(%d).String() = %q, want %q", want, s, name)
		}
	}

	tins := map[string]config.TinMode{
		"diffserv3": config.TinDiffserv3, "diffserv4": config.TinDiffserv4,
		"diffserv8": config.TinDiffserv8, "besteffort": config.TinBestEffort,
		"precedence": config.TinPrecedence,
	}
	for name, want := range tins {
		got, err := config.ParseTinMode(name)
		if err != nil || got != want {
			t.Errorf("ParseTinMode(%q) = %v, %v; want %v", name, got, err, want)
		}
		if s := want.String(); s != name {
			t.Errorf("TinMode(%d).String() = %q, want %q", want, s, name)
		}
	}

	atms := map[string]config.ATMMode{"none": config.ATMNone, "atm": config.ATMATM, "ptm": config.ATMPTM}
	for name, want := range atms {
		got, err := config.ParseATMMode(name)
		if err != nil || got != want {
			t.Errorf("ParseATMMode(%q) = %v, %v; want %v", name, got, err, want)
		}
	}

	acks := map[string]config.ACKFilterMode{
		"none": config.ACKNone, "filter": config.ACKFilter, "aggressive": config.ACKAggressive,
	}
	for name, want := range acks {
		got, err := config.ParseACKFilterMode(name)
		if err != nil || got != want {
			t.Errorf("ParseACKFilterMode(%q) = %v, %v; want %v", name, got, err, want)
		}
	}

	for _, bad := range []string{"", "bogus", "100mbit"} {
		if _, err := config.ParseFlowMode(bad); err == nil {
			t.Errorf("ParseFlowMode(%q) accepted", bad)
		}
		if _, err := config.ParseTinMode(bad); err == nil {
			t.Errorf("ParseTinMode(%q) accepted", bad)
		}
		if _, err := config.ParseATMMode(bad); err == nil {
			t.Errorf("ParseATMMode(%q) accepted", bad)
		}
		if _, err := config.ParseACKFilterMode(bad); err == nil {
			t.Errorf("ParseACKFilterMode(%q) accepted", bad)
		}
	}
}

// TestRateAndStringContract pins the bit/s -> B/s conversion and the key=value
// tokens the CLI prints and the manual documents.
func TestRateAndStringContract(t *testing.T) {
	cases := map[uint64]uint64{0: 0, 8: 1, 1000: 125, 8_000_000: 1_000_000, 1_000_000_000: 125_000_000}
	for bits, want := range cases {
		c := config.Default()
		c.RateBits = bits
		if got := c.RateBytes(); got != want {
			t.Errorf("RateBits=%d RateBytes() = %d, want %d", bits, got, want)
		}
	}

	c := config.Default()
	s := c.String()
	for _, token := range []string{
		"tun=tun-cake0", "mtu=0", "rate=0bit/s", "flow=triple", "tin=besteffort",
		"interval=100ms", "target=5ms", "ecn=true", "atm=none", "ackfilter=none",
		"limit=10240", "batch=64", "ingress_queue=1024", "stats_interval=1s",
	} {
		if !strings.Contains(s, token) {
			t.Errorf("Config.String() missing %q:\n%s", token, s)
		}
	}
}
