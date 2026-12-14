package netlink

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// Health is the fleet /healthz JSON shape. Some existing services still return
// a plain "ok\n" body; ParseHealth accepts both so the checker can be rolled
// out before every project finishes its JSON migration.
type Health struct {
	OK      bool    `json:"ok"`
	Status  string  `json:"status"`
	Uptime  float64 `json:"uptime"`
	Version string  `json:"version"`
	Service string  `json:"service"`
}

// ParseHealth decodes JSON health or the legacy text body.
func ParseHealth(body []byte) (Health, error) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return Health{}, fmt.Errorf("netlink: empty health body")
	}
	if trimmed[0] == '{' {
		var raw struct {
			OK            *bool   `json:"ok"`
			Status        string  `json:"status"`
			Uptime        float64 `json:"uptime"`
			UptimeSeconds float64 `json:"uptime_seconds"`
			Version       string  `json:"version"`
			Service       string  `json:"service"`
		}
		if err := json.Unmarshal(trimmed, &raw); err != nil {
			return Health{}, fmt.Errorf("netlink: decode health JSON: %w", err)
		}
		h := Health{
			Status:  raw.Status,
			Uptime:  raw.Uptime,
			Version: raw.Version,
			Service: raw.Service,
		}
		if h.Uptime == 0 {
			h.Uptime = raw.UptimeSeconds
		}
		if raw.OK != nil {
			h.OK = *raw.OK
		} else {
			h.OK = strings.EqualFold(h.Status, "ready") || strings.EqualFold(h.Status, "ok")
		}
		if h.Status == "" {
			if h.OK {
				h.Status = "ready"
			} else {
				h.Status = "starting"
			}
		}
		return h, nil
	}
	line := strings.ToLower(strings.TrimSpace(string(trimmed)))
	if line == "ok" || line == "healthy" || line == "ready" {
		return Health{OK: true, Status: "ready"}, nil
	}
	return Health{}, fmt.Errorf("netlink: unrecognized health body %q", firstLine(trimmed))
}

func firstLine(b []byte) string {
	if i := bytes.IndexByte(b, '\n'); i >= 0 {
		b = b[:i]
	}
	s := string(bytes.TrimSpace(b))
	if len(s) > 120 {
		s = s[:120] + "..."
	}
	return s
}

// MetricSet is a flattened Prometheus text view. Histogram suffixes are kept
// as separate keys; the integration aliases are unlabelled and therefore
// unambiguous.
type MetricSet struct {
	Samples map[string]float64
}

// ParseMetrics parses the Prometheus text exposition format. It intentionally
// ignores HELP/TYPE and label sets: the checker only needs the three fleet
// values, and tolerating extra labels keeps it compatible with real services.
func ParseMetrics(body []byte) MetricSet {
	out := MetricSet{Samples: map[string]float64{}}
	sc := bufio.NewScanner(bytes.NewReader(body))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		sp := strings.LastIndexByte(line, ' ')
		if sp < 0 {
			continue
		}
		series := strings.TrimSpace(line[:sp])
		name := series
		if i := strings.IndexByte(series, '{'); i >= 0 {
			name = series[:i]
		}
		value, err := strconv.ParseFloat(strings.TrimSpace(line[sp+1:]), 64)
		if err != nil {
			continue
		}
		out.Samples[name] += value
	}
	return out
}

// Lookup returns the first exact match or the first family whose name ends in
// _<suffix>. Keys are sorted for deterministic reports.
func (m MetricSet) Lookup(names ...string) (float64, string, bool) {
	for _, name := range names {
		if v, ok := m.Samples[name]; ok {
			return v, name, true
		}
	}
	keys := make([]string, 0, len(m.Samples))
	for k := range m.Samples {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, name := range names {
		suffix := "_" + name
		for _, k := range keys {
			if strings.HasSuffix(k, suffix) {
				return m.Samples[k], k, true
			}
		}
	}
	return 0, "", false
}

// RequestsTotal, ErrorsTotal and LatencyP99MS implement the three metrics from
// platoon docs/INTEGRATION.md. tun-cake exposes tun_cake_* aliases; other
// services may use their own prefix, which Lookup accepts.
func (m MetricSet) RequestsTotal() (float64, bool) {
	v, _, ok := m.Lookup("requests_total")
	return v, ok
}

func (m MetricSet) ErrorsTotal() (float64, bool) {
	v, _, ok := m.Lookup("errors_total")
	return v, ok
}

func (m MetricSet) LatencyP99MS() (float64, bool) {
	v, _, ok := m.Lookup("latency_ms_p99")
	return v, ok
}
