// Package config holds the user-facing tun-cake configuration.
//
// RateBits is expressed in bits per second. The engine converts it to bytes per
// second once, at the boundary: the kernel sch_cake rate_bps field (and this
// project's shaper) is byte-based. See docs/DESIGN.md §2.3.
package config

import (
	"fmt"
	"strings"
	"time"
)

// FlowMode selects flow isolation. Values match the kernel CAKE_FLOW_* enum.
type FlowMode uint8

const (
	FlowNone FlowMode = iota
	FlowSrcIP
	FlowDstIP
	FlowHosts
	FlowFlows
	FlowDualSrc
	FlowDualDst
	FlowTriple
)

func (m FlowMode) String() string {
	switch m {
	case FlowNone:
		return "none"
	case FlowSrcIP:
		return "src"
	case FlowDstIP:
		return "dst"
	case FlowHosts:
		return "hosts"
	case FlowFlows:
		return "flows"
	case FlowDualSrc:
		return "dual-src"
	case FlowDualDst:
		return "dual-dst"
	case FlowTriple:
		return "triple"
	default:
		return fmt.Sprintf("flow(%d)", uint8(m))
	}
}

// TinMode selects the Diffserv tin layout. Values match CAKE_DIFFSERV_*.
type TinMode uint8

const (
	TinDiffserv3 TinMode = iota
	TinDiffserv4
	TinDiffserv8
	TinBestEffort
	TinPrecedence
)

func (m TinMode) String() string {
	switch m {
	case TinDiffserv3:
		return "diffserv3"
	case TinDiffserv4:
		return "diffserv4"
	case TinDiffserv8:
		return "diffserv8"
	case TinBestEffort:
		return "besteffort"
	case TinPrecedence:
		return "precedence"
	default:
		return fmt.Sprintf("tin(%d)", uint8(m))
	}
}

// ATMMode selects the overhead compensation model.
type ATMMode uint8

const (
	ATMNone ATMMode = iota
	ATMATM
	ATMPTM
)

func (m ATMMode) String() string {
	switch m {
	case ATMNone:
		return "none"
	case ATMATM:
		return "atm"
	case ATMPTM:
		return "ptm"
	default:
		return fmt.Sprintf("atm(%d)", uint8(m))
	}
}

// ACKFilterMode selects the ackfilter behaviour.
type ACKFilterMode uint8

const (
	ACKNone ACKFilterMode = iota
	ACKFilter
	ACKAggressive
)

func (m ACKFilterMode) String() string {
	switch m {
	case ACKNone:
		return "none"
	case ACKFilter:
		return "filter"
	case ACKAggressive:
		return "aggressive"
	default:
		return fmt.Sprintf("ackfilter(%d)", uint8(m))
	}
}

// Config is the user-facing configuration. The engine converts durations and
// rates to internal clock.Timestamp/B/s values when it is constructed.
type Config struct {
	TunName  string // empty means "tun-cake0"
	MTU      int    // 0 = read from device; affects mtu_time
	RateBits uint64 // bit/s; 0 = unlimited; internal rateBytes = RateBits/8

	FlowMode FlowMode
	TinMode  TinMode

	Interval time.Duration // CAKE interval; CLI alias "rtt"
	Target   time.Duration
	RTTAuto  bool // adapt target/interval from the smoothed RTT proxy

	ECN      bool
	Wash     bool   // clear packet DSCP on enqueue, preserving ECN
	FwMark   uint32 // simulated skb->mark (already masked); 0 = no override
	Priority uint32 // simulated skb->priority; 0 = no override

	Overhead int32  // signed; TUN often uses -14 or a positive value
	MPU      uint16 // minimum packet size for accounting

	ATMMode   ATMMode
	ACKFilter ACKFilterMode

	MemoryLimit   uint32 // bytes; 0 = derive from rate/interval
	Limit         int    // hard packet limit; default 10240
	BatchSize     int    // dequeue batch; default 64
	IngressQueue  int    // ingress channel capacity; default 1024
	Seed          uint64 // 0 = random; fixed in tests
	StatsInterval time.Duration
	ConnTimeout   time.Duration // idle flow retention for status/flows; default 30s
}

// Default returns the MVP defaults from docs/DESIGN.md §3.2/§15.5.
func Default() Config {
	return Config{
		TunName:       "tun-cake0",
		MTU:           0,
		RateBits:      0,
		FlowMode:      FlowTriple,
		TinMode:       TinBestEffort,
		Interval:      100 * time.Millisecond,
		Target:        5 * time.Millisecond,
		RTTAuto:       false,
		ECN:           true,
		Wash:          false,
		Overhead:      0,
		MPU:           0,
		ATMMode:       ATMNone,
		ACKFilter:     ACKNone,
		MemoryLimit:   0,
		Limit:         10240,
		BatchSize:     64,
		IngressQueue:  1024,
		Seed:          0,
		StatsInterval: time.Second,
		ConnTimeout:   30 * time.Second,
	}
}

// RateBytes converts the user-facing bit rate to the internal byte rate. It
// truncates, matching iproute2's get_rate64() before it passes the value to the
// kernel.
func (c Config) RateBytes() uint64 { return c.RateBits / 8 }

// Validate checks user input without silently fixing it. A rate below 512
// bit/s is accepted but later clamped to shaper.MIN_RATE (64 B/s), mirroring
// the kernel; the CLI help documents that.
func (c Config) Validate() error {
	if c.MTU < 0 {
		return fmt.Errorf("config: MTU must be >= 0")
	}
	if c.MTU > 0 && c.MTU < 68 {
		return fmt.Errorf("config: MTU %d is below the IPv4 minimum 68", c.MTU)
	}
	if c.RateBits != 0 && c.RateBits < 8 {
		return fmt.Errorf("config: rate %d bit/s truncates to 0 B/s; use 0 or >= 8", c.RateBits)
	}
	if c.Interval <= 0 {
		return fmt.Errorf("config: interval must be > 0")
	}
	if c.Target <= 0 {
		return fmt.Errorf("config: target must be > 0")
	}
	if c.Target > c.Interval {
		return fmt.Errorf("config: target %s exceeds interval %s", c.Target, c.Interval)
	}
	if c.FlowMode > FlowTriple {
		return fmt.Errorf("config: invalid flow mode %d", c.FlowMode)
	}
	if c.TinMode > TinPrecedence {
		return fmt.Errorf("config: invalid tin mode %d", c.TinMode)
	}
	if c.ATMMode > ATMPTM {
		return fmt.Errorf("config: invalid ATM mode %d", c.ATMMode)
	}
	if c.ACKFilter > ACKAggressive {
		return fmt.Errorf("config: invalid ack filter mode %d", c.ACKFilter)
	}
	if c.Limit <= 0 {
		return fmt.Errorf("config: limit must be > 0")
	}
	if c.BatchSize <= 0 {
		return fmt.Errorf("config: batch size must be > 0")
	}
	if c.IngressQueue <= 0 {
		return fmt.Errorf("config: ingress queue must be > 0")
	}
	if c.StatsInterval < 0 {
		return fmt.Errorf("config: stats interval must be >= 0")
	}
	if c.ConnTimeout < 0 {
		return fmt.Errorf("config: connection timeout must be >= 0")
	}
	return nil
}

// String renders the configuration for the CLI. Durations and rates use
// human-friendly units; internal code must use the typed fields instead.
func (c Config) String() string {
	return fmt.Sprintf(
		"tun=%s mtu=%d rate=%dbit/s flow=%s tin=%s interval=%s target=%s rtt_auto=%t "+
			"ecn=%t wash=%t fwmark=0x%x priority=%d overhead=%d mpu=%d atm=%s "+
			"ackfilter=%s memlimit=%d limit=%d batch=%d ingress_queue=%d seed=%d stats_interval=%s conn_timeout=%s",
		c.TunName, c.MTU, c.RateBits, c.FlowMode, c.TinMode, c.Interval, c.Target, c.RTTAuto,
		c.ECN, c.Wash, c.FwMark, c.Priority, c.Overhead, c.MPU, c.ATMMode,
		c.ACKFilter, c.MemoryLimit, c.Limit, c.BatchSize, c.IngressQueue, c.Seed,
		c.StatsInterval, c.ConnTimeout)
}

// ParseFlowMode parses a CLI flow-mode name.
func ParseFlowMode(s string) (FlowMode, error) {
	switch strings.ToLower(s) {
	case "none":
		return FlowNone, nil
	case "src", "srcip", "src-host":
		return FlowSrcIP, nil
	case "dst", "dstip", "dst-host":
		return FlowDstIP, nil
	case "hosts":
		return FlowHosts, nil
	case "flows":
		return FlowFlows, nil
	case "dual-src", "dualsrc":
		return FlowDualSrc, nil
	case "dual-dst", "dualdst":
		return FlowDualDst, nil
	case "triple":
		return FlowTriple, nil
	default:
		return 0, fmt.Errorf("config: unknown flow mode %q", s)
	}
}

// ParseTinMode parses a CLI tin-mode name.
func ParseTinMode(s string) (TinMode, error) {
	switch strings.ToLower(s) {
	case "diffserv3":
		return TinDiffserv3, nil
	case "diffserv4":
		return TinDiffserv4, nil
	case "diffserv8":
		return TinDiffserv8, nil
	case "besteffort", "be":
		return TinBestEffort, nil
	case "precedence":
		return TinPrecedence, nil
	default:
		return 0, fmt.Errorf("config: unknown tin mode %q", s)
	}
}

// ParseATMMode parses a CLI ATM mode name.
func ParseATMMode(s string) (ATMMode, error) {
	switch strings.ToLower(s) {
	case "none", "noatm":
		return ATMNone, nil
	case "atm":
		return ATMATM, nil
	case "ptm":
		return ATMPTM, nil
	default:
		return 0, fmt.Errorf("config: unknown ATM mode %q", s)
	}
}

// ParseACKFilterMode parses a CLI ack-filter mode name.
func ParseACKFilterMode(s string) (ACKFilterMode, error) {
	switch strings.ToLower(s) {
	case "none", "no-ack-filter":
		return ACKNone, nil
	case "filter", "ack-filter":
		return ACKFilter, nil
	case "aggressive", "ack-filter-aggressive":
		return ACKAggressive, nil
	default:
		return 0, fmt.Errorf("config: unknown ack-filter mode %q", s)
	}
}
