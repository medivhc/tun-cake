package config_test

import (
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
)

func TestValidateTable(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*config.Config)
		ok     bool
	}{
		{"default", func(*config.Config) {}, true},
		{"zero mtu", func(c *config.Config) { c.MTU = 0 }, true},
		{"negative mtu", func(c *config.Config) { c.MTU = -1 }, false},
		{"mtu below v4 minimum", func(c *config.Config) { c.MTU = 67 }, false},
		{"mtu at v4 minimum", func(c *config.Config) { c.MTU = 68 }, true},
		{"truncating rate", func(c *config.Config) { c.RateBits = 7 }, false},
		{"smallest usable rate", func(c *config.Config) { c.RateBits = 8 }, true},
		{"unlimited rate", func(c *config.Config) { c.RateBits = 0 }, true},
		{"zero interval", func(c *config.Config) { c.Interval = 0 }, false},
		{"negative interval", func(c *config.Config) { c.Interval = -time.Second }, false},
		{"zero target", func(c *config.Config) { c.Target = 0 }, false},
		{"target above interval", func(c *config.Config) { c.Target = c.Interval + 1 }, false},
		{"flow mode out of range", func(c *config.Config) { c.FlowMode = config.FlowTriple + 1 }, false},
		{"tin mode out of range", func(c *config.Config) { c.TinMode = config.TinPrecedence + 1 }, false},
		{"atm mode out of range", func(c *config.Config) { c.ATMMode = config.ATMPTM + 1 }, false},
		{"ack filter out of range", func(c *config.Config) { c.ACKFilter = config.ACKAggressive + 1 }, false},
		{"zero limit", func(c *config.Config) { c.Limit = 0 }, false},
		{"negative limit", func(c *config.Config) { c.Limit = -1 }, false},
		{"zero batch", func(c *config.Config) { c.BatchSize = 0 }, false},
		{"zero ingress queue", func(c *config.Config) { c.IngressQueue = 0 }, false},
		{"negative stats interval", func(c *config.Config) { c.StatsInterval = -1 }, false},
		{"zero stats interval", func(c *config.Config) { c.StatsInterval = 0 }, true},
		{"negative conn timeout", func(c *config.Config) { c.ConnTimeout = -1 }, false},
		{"zero conn timeout", func(c *config.Config) { c.ConnTimeout = 0 }, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := config.Default()
			tc.mutate(&c)
			err := c.Validate()
			if tc.ok && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("invalid config accepted")
			}
		})
	}
}

func TestModeStrings(t *testing.T) {
	flow := map[config.FlowMode]string{
		config.FlowNone: "none", config.FlowSrcIP: "src", config.FlowDstIP: "dst",
		config.FlowHosts: "hosts", config.FlowFlows: "flows",
		config.FlowDualSrc: "dual-src", config.FlowDualDst: "dual-dst",
		config.FlowTriple: "triple",
	}
	for mode, want := range flow {
		if got := mode.String(); got != want {
			t.Errorf("FlowMode(%d) = %q, want %q", mode, got, want)
		}
	}
	if got := config.FlowMode(99).String(); got != "flow(99)" {
		t.Errorf("unknown flow mode = %q", got)
	}

	tin := map[config.TinMode]string{
		config.TinDiffserv3: "diffserv3", config.TinDiffserv4: "diffserv4",
		config.TinDiffserv8: "diffserv8", config.TinBestEffort: "besteffort",
		config.TinPrecedence: "precedence",
	}
	for mode, want := range tin {
		if got := mode.String(); got != want {
			t.Errorf("TinMode(%d) = %q, want %q", mode, got, want)
		}
	}
	if got := config.TinMode(99).String(); got != "tin(99)" {
		t.Errorf("unknown tin mode = %q", got)
	}

	atm := map[config.ATMMode]string{
		config.ATMNone: "none", config.ATMATM: "atm", config.ATMPTM: "ptm",
	}
	for mode, want := range atm {
		if got := mode.String(); got != want {
			t.Errorf("ATMMode(%d) = %q, want %q", mode, got, want)
		}
	}
	if got := config.ATMMode(99).String(); got != "atm(99)" {
		t.Errorf("unknown atm mode = %q", got)
	}

	ack := map[config.ACKFilterMode]string{
		config.ACKNone: "none", config.ACKFilter: "filter", config.ACKAggressive: "aggressive",
	}
	for mode, want := range ack {
		if got := mode.String(); got != want {
			t.Errorf("ACKFilterMode(%d) = %q, want %q", mode, got, want)
		}
	}
	if got := config.ACKFilterMode(99).String(); got != "ackfilter(99)" {
		t.Errorf("unknown ack mode = %q", got)
	}
}

func TestParseAliasesAndErrors(t *testing.T) {
	flow := map[string]config.FlowMode{
		"none": config.FlowNone, "srcip": config.FlowSrcIP, "SRC-HOST": config.FlowSrcIP,
		"dstip": config.FlowDstIP, "dst-host": config.FlowDstIP, "hosts": config.FlowHosts,
		"flows": config.FlowFlows, "dualsrc": config.FlowDualSrc,
		"dual-dst": config.FlowDualDst, "dualdst": config.FlowDualDst,
		"triple": config.FlowTriple,
	}
	for in, want := range flow {
		if got, err := config.ParseFlowMode(in); err != nil || got != want {
			t.Errorf("ParseFlowMode(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := config.ParseFlowMode("nope"); err == nil {
		t.Error("unknown flow mode accepted")
	}

	tin := map[string]config.TinMode{
		"diffserv3": config.TinDiffserv3, "diffserv4": config.TinDiffserv4,
		"diffserv8": config.TinDiffserv8, "besteffort": config.TinBestEffort,
		"BE": config.TinBestEffort, "precedence": config.TinPrecedence,
	}
	for in, want := range tin {
		if got, err := config.ParseTinMode(in); err != nil || got != want {
			t.Errorf("ParseTinMode(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := config.ParseTinMode("nope"); err == nil {
		t.Error("unknown tin mode accepted")
	}

	atm := map[string]config.ATMMode{
		"none": config.ATMNone, "noatm": config.ATMNone,
		"atm": config.ATMATM, "PTM": config.ATMPTM,
	}
	for in, want := range atm {
		if got, err := config.ParseATMMode(in); err != nil || got != want {
			t.Errorf("ParseATMMode(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := config.ParseATMMode("nope"); err == nil {
		t.Error("unknown ATM mode accepted")
	}

	ack := map[string]config.ACKFilterMode{
		"none": config.ACKNone, "no-ack-filter": config.ACKNone,
		"filter": config.ACKFilter, "ack-filter": config.ACKFilter,
		"aggressive": config.ACKAggressive, "ACK-FILTER-AGGRESSIVE": config.ACKAggressive,
	}
	for in, want := range ack {
		if got, err := config.ParseACKFilterMode(in); err != nil || got != want {
			t.Errorf("ParseACKFilterMode(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := config.ParseACKFilterMode("nope"); err == nil {
		t.Error("unknown ACK filter mode accepted")
	}
}

func TestConfigStringIncludesAllFields(t *testing.T) {
	c := config.Default()
	c.FlowMode = config.FlowDualSrc
	c.TinMode = config.TinDiffserv4
	c.ATMMode = config.ATMPTM
	c.ACKFilter = config.ACKFilter
	s := c.String()
	for _, want := range []string{
		"tun=tun-cake0", "mtu=0", "flow=dual-src", "tin=diffserv4",
		"atm=ptm", "ackfilter=filter", "limit=10240", "batch=64",
		"ingress_queue=1024", "conn_timeout=30s",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("config string missing %q: %s", want, s)
		}
	}
}

func TestRateBytesTruncates(t *testing.T) {
	c := config.Default()
	c.RateBits = 7
	if got := c.RateBytes(); got != 0 {
		t.Fatalf("RateBytes(7) = %d", got)
	}
	c.RateBits = 15
	if got := c.RateBytes(); got != 1 {
		t.Fatalf("RateBytes(15) = %d", got)
	}
}

func TestLoadBytesEnumAliasesAndErrors(t *testing.T) {
	c, err := config.LoadBytes([]byte(`{"flow_mode":"dualsrc","tin_mode":"BE","atm_mode":"noatm","ack_filter":"ack-filter"}`))
	if err != nil {
		t.Fatal(err)
	}
	if c.FlowMode != config.FlowDualSrc || c.TinMode != config.TinBestEffort ||
		c.ATMMode != config.ATMNone || c.ACKFilter != config.ACKFilter {
		t.Fatalf("aliases not applied: %+v", c)
	}

	if _, err := config.LoadBytes([]byte(`{"flow_mode":"nope"}`)); err == nil {
		t.Fatal("unknown flow mode accepted from file")
	}
	if _, err := config.LoadBytes([]byte(`{"tin_mode":42}`)); err == nil {
		t.Fatal("non-string tin mode accepted")
	}
}
