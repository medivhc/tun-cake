package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// LoadFile reads a JSON configuration file over the built-in defaults. It does
// not call Validate: callers apply CLI overrides first and then validate once.
//
// Durations accept either a Go duration string ("100ms") or an integer number
// of nanoseconds. Enumerations use the same names as the CLI flags. Unknown
// keys are rejected so a typo cannot silently leave a default in place.
func LoadFile(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("config: read %s: %w", path, err)
	}
	c, err := LoadBytes(data)
	if err != nil {
		return Config{}, fmt.Errorf("config: %s: %w", path, err)
	}
	return c, nil
}

// LoadBytes is LoadFile for an in-memory document.
func LoadBytes(data []byte) (Config, error) {
	c := Default()
	if len(bytes.TrimSpace(data)) == 0 {
		return c, nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return Config{}, fmt.Errorf("parse JSON: %w", err)
	}
	for key, raw := range fields {
		if err := applyFileField(&c, key, raw); err != nil {
			return Config{}, fmt.Errorf("%s: %w", key, err)
		}
	}
	return c, nil
}

// LoadArgs preloads -config/--config from a raw argument list. The daemon and
// replay command register their flags with the returned values as defaults, so
// precedence is: built-in defaults < config file < explicit CLI flags.
func LoadArgs(args []string) (Config, string, error) {
	path, ok := configPath(args)
	if !ok {
		return Default(), "", nil
	}
	c, err := LoadFile(path)
	if err != nil {
		return Config{}, path, err
	}
	return c, path, nil
}

func configPath(args []string) (string, bool) {
	path := ""
	found := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-config" || a == "--config":
			if i+1 < len(args) {
				path, found = args[i+1], true
				i++
			}
		case len(a) > 8 && (a[:8] == "-config=" || (len(a) > 9 && a[:9] == "--config=")):
			if a[1] == '-' {
				path, found = a[9:], true
			} else {
				path, found = a[8:], true
			}
		}
	}
	return path, found
}

func applyFileField(c *Config, key string, raw json.RawMessage) error {
	switch key {
	case "tun":
		return unmarshal(raw, &c.TunName)
	case "mtu":
		return unmarshal(raw, &c.MTU)
	case "rate_bits":
		return unmarshal(raw, &c.RateBits)
	case "flow_mode":
		return unmarshalEnum(raw, &c.FlowMode, ParseFlowMode)
	case "tin_mode":
		return unmarshalEnum(raw, &c.TinMode, ParseTinMode)
	case "interval":
		return unmarshalDuration(raw, &c.Interval)
	case "rtt":
		// CLI/manual name for CAKE's interval (RTT parameter).
		return unmarshalDuration(raw, &c.Interval)
	case "target":
		return unmarshalDuration(raw, &c.Target)
	case "rtt_auto":
		return unmarshal(raw, &c.RTTAuto)
	case "ecn":
		return unmarshal(raw, &c.ECN)
	case "wash":
		return unmarshal(raw, &c.Wash)
	case "fwmark":
		return unmarshal(raw, &c.FwMark)
	case "priority":
		return unmarshal(raw, &c.Priority)
	case "overhead":
		return unmarshal(raw, &c.Overhead)
	case "mpu":
		return unmarshal(raw, &c.MPU)
	case "atm_mode":
		return unmarshalEnum(raw, &c.ATMMode, ParseATMMode)
	case "ack_filter":
		return unmarshalEnum(raw, &c.ACKFilter, ParseACKFilterMode)
	case "memory_limit":
		return unmarshal(raw, &c.MemoryLimit)
	case "limit":
		return unmarshal(raw, &c.Limit)
	case "batch_size":
		return unmarshal(raw, &c.BatchSize)
	case "ingress_queue":
		return unmarshal(raw, &c.IngressQueue)
	case "seed":
		return unmarshal(raw, &c.Seed)
	case "stats_interval":
		return unmarshalDuration(raw, &c.StatsInterval)
	case "conn_timeout":
		return unmarshalDuration(raw, &c.ConnTimeout)
	default:
		return fmt.Errorf("unknown key (see configs/tun-cake.example.json)")
	}
}

func unmarshal(raw json.RawMessage, dst any) error {
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("bad value: %w", err)
	}
	return nil
}

// unmarshalEnum decodes a JSON string and feeds it through the same parser the
// CLI flags use. Keeping one path for file and flag values means aliases and
// error messages cannot drift apart.
func unmarshalEnum[T any](raw json.RawMessage, dst *T, parse func(string) (T, error)) error {
	var s string
	if err := unmarshal(raw, &s); err != nil {
		return err
	}
	v, err := parse(s)
	if err != nil {
		return err
	}
	*dst = v
	return nil
}

func unmarshalDuration(raw json.RawMessage, dst *time.Duration) error {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		d, err := time.ParseDuration(s)
		if err != nil {
			return fmt.Errorf("bad duration %q: %w", s, err)
		}
		*dst = d
		return nil
	}
	var ns int64
	if err := json.Unmarshal(raw, &ns); err == nil {
		*dst = time.Duration(ns)
		return nil
	}
	return fmt.Errorf("want a duration string or integer nanoseconds")
}
