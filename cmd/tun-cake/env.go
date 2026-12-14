package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/medivhc/tun-cake/internal/trace"
)

// envPrefix is the fleet-wide configuration namespace from platoon's
// INTEGRATION.md. Every daemon flag can be supplied as
// PLTN_TUNCAKE_<UPPER_SNAKE_FLAG>, e.g. PLTN_TUNCAKE_METRICS_LISTEN=127.0.0.1:9090.
//
// Precedence remains: built-in defaults < JSON file < PLTN_TUNCAKE_* env <
// explicit CLI flag. -config is intentionally not read from the environment
// because it is resolved before the flag set exists.
const envPrefix = "PLTN_TUNCAKE_"

// applyEnvDefaults overlays PLTN_TUNCAKE_* variables onto flag defaults.
//
// fs.Set is used instead of writing flag.Value internals so duration, bool and
// enum flags all keep their normal parsing and error messages. Explicit CLI
// flags are parsed afterwards and still win.
func applyEnvDefaults(fs *flag.FlagSet) error {
	var firstErr error
	fs.VisitAll(func(fl *flag.Flag) {
		if fl.Name == "config" {
			return
		}
		key := envPrefix + strings.ToUpper(strings.ReplaceAll(fl.Name, "-", "_"))
		value, ok := os.LookupEnv(key)
		if !ok {
			return
		}
		if err := fs.Set(fl.Name, value); err != nil && firstErr == nil {
			firstErr = fmt.Errorf("env %s: %w", key, err)
		}
	})
	return firstErr
}

// envOr returns the first non-empty environment value, or fallback.
func envOr(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func defaultNodeName() string {
	if host, err := os.Hostname(); err == nil && host != "" {
		return host
	}
	return "localhost"
}

// parseTraceSelection validates -trace-id/-parent-span before the daemon opens
// a TUN device, so a typo cannot silently create a disconnected trace.
func parseTraceSelection(traceID, parentSpan string) (uint64, uint64, error) {
	var tid, pid uint64
	var err error
	if strings.TrimSpace(traceID) != "" {
		tid, err = trace.ParseID(traceID)
		if err != nil {
			return 0, 0, fmt.Errorf("-trace-id: %w", err)
		}
	}
	if strings.TrimSpace(parentSpan) != "" {
		if tid == 0 {
			return 0, 0, fmt.Errorf("-parent-span requires -trace-id or PLTN_TRACE_ID")
		}
		pid, err = trace.ParseID(parentSpan)
		if err != nil {
			return 0, 0, fmt.Errorf("-parent-span: %w", err)
		}
	}
	return tid, pid, nil
}
