package netlink

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var defaultRoles = map[string]string{
	"quicktunnel": "tunnel",
	"tun-cake":    "shaper",
	"certwarden":  "public-ca",
	"certmesh":    "private-identity",
	"logboat":     "audit",
	"gopaste":     "share",
}

// LoadRegistry reads a registry JSON file. An empty path falls back to
// PLTN_NETLINK_REGISTRY. Relative trace_dir values are resolved against the
// registry file so a checked-in example can live beside its evidence.
func LoadRegistry(path string) (Registry, error) {
	if strings.TrimSpace(path) == "" {
		path = os.Getenv(EnvRegistry)
	}
	if strings.TrimSpace(path) == "" {
		return Registry{}, fmt.Errorf("netlink: no registry path (pass -registry or set %s)", EnvRegistry)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Registry{}, fmt.Errorf("netlink: read registry %s: %w", path, err)
	}
	var reg Registry
	if err := json.Unmarshal(raw, &reg); err != nil {
		return Registry{}, fmt.Errorf("netlink: parse registry %s: %w", path, err)
	}
	base, _ := filepath.Abs(filepath.Dir(path))
	NormalizeRegistry(&reg, base)
	if err := reg.Validate(); err != nil {
		return Registry{}, err
	}
	return reg, nil
}

// NormalizeRegistry fills fleet defaults and resolves relative evidence paths.
func NormalizeRegistry(reg *Registry, baseDir string) {
	if reg.Chain == "" {
		reg.Chain = ChainI5
	}
	if reg.TraceID == "" {
		reg.TraceID = os.Getenv(EnvTraceID)
	}
	for i := range reg.Hops {
		h := &reg.Hops[i]
		h.Name = strings.TrimSpace(h.Name)
		if h.Role == "" {
			h.Role = defaultRoles[h.Name]
		}
		h.URL = strings.TrimRight(strings.TrimSpace(h.URL), "/")
		if h.HealthPath == "" {
			h.HealthPath = "/healthz"
		}
		if h.MetricsPath == "" {
			h.MetricsPath = "/metrics"
		}
		if h.TraceDir != "" && baseDir != "" && !filepath.IsAbs(h.TraceDir) {
			h.TraceDir = filepath.Join(baseDir, h.TraceDir)
		}
	}
}

// Validate checks the registry shape. It deliberately does not require every
// required hop to be present: a pre-integration rehearsal can use AllowPartial
// and let Check report the missing services instead of refusing to start.
func (r Registry) Validate() error {
	if len(r.Hops) == 0 {
		return fmt.Errorf("netlink: registry has no hops")
	}
	seen := make(map[string]bool, len(r.Hops))
	for i, h := range r.Hops {
		name := strings.TrimSpace(h.Name)
		if name == "" {
			return fmt.Errorf("netlink: hop %d has no name", i)
		}
		if seen[name] {
			return fmt.Errorf("netlink: duplicate hop %q", name)
		}
		seen[name] = true
		if h.URL == "" && h.TraceDir == "" {
			return fmt.Errorf("netlink: hop %q needs url or trace_dir", name)
		}
	}
	if !r.AllowPartial {
		var missing []string
		for _, name := range RequiredHops {
			if !seen[name] {
				missing = append(missing, name)
			}
		}
		if len(missing) > 0 {
			return fmt.Errorf("netlink: registry missing required hops %s (set allow_partial for a rehearsal)", strings.Join(missing, ","))
		}
	}
	return nil
}

// MissingRequired returns required hop names absent from the registry.
func (r Registry) MissingRequired() []string {
	seen := make(map[string]bool, len(r.Hops))
	for _, h := range r.Hops {
		seen[h.Name] = true
	}
	var missing []string
	for _, name := range RequiredHops {
		if !seen[name] {
			missing = append(missing, name)
		}
	}
	return missing
}
