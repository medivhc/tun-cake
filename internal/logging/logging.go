// Package logging builds the process logger from CLI-friendly options. The
// daemon uses log/slog so operators can switch between human-readable text and
// JSON without pulling in a logging framework.
package logging

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
)

// Format selects the slog handler.
const (
	FormatText = "text"
	FormatJSON = "json"
)

// Options controls the handler.
type Options struct {
	Level  string // debug|info|warn|error; empty means info
	Format string // text|json; empty means text
}

// New returns a logger writing to w. Level and format are validated so a typo
// fails at startup instead of silently selecting a default.
func New(w io.Writer, o Options) (*slog.Logger, error) {
	if w == nil {
		w = io.Discard
	}
	level, err := ParseLevel(o.Level)
	if err != nil {
		return nil, err
	}
	format := strings.ToLower(strings.TrimSpace(o.Format))
	if format == "" {
		format = FormatText
	}
	opts := &slog.HandlerOptions{Level: level}
	switch format {
	case FormatText:
		return slog.New(slog.NewTextHandler(w, opts)), nil
	case FormatJSON:
		return slog.New(slog.NewJSONHandler(w, opts)), nil
	default:
		return nil, fmt.Errorf("logging: unknown format %q (want text|json)", o.Format)
	}
}

// ParseLevel maps the CLI spelling to slog.Level.
func ParseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("logging: unknown level %q (want debug|info|warn|error)", s)
	}
}
