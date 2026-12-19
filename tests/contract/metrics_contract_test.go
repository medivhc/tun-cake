package contract_test

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/stats"
	"github.com/medivhc/tun-cake/internal/testgen"
	"github.com/medivhc/tun-cake/internal/trace"
)

// promSample is one exposition sample. labels is the fully expanded label set;
// histograms are compared by their base family plus the le/_sum/_count suffix.
type promSample struct {
	name   string
	labels map[string]string
	value  float64
}

// promText is a minimal parser for the Prometheus text exposition format. It is
// deliberately strict about the parts tun-cake relies on: every sample must
// have a finite value and a declared TYPE, HELP/TYPE are unique, and series
// must not be duplicated.
type promText struct {
	types   map[string]string
	helps   map[string]string
	samples []promSample
}

func parsePromText(t *testing.T, body string) *promText {
	t.Helper()
	p := &promText{types: map[string]string{}, helps: map[string]string{}}
	for lineno, raw := range strings.Split(body, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			fields := strings.SplitN(line, " ", 4)
			if len(fields) < 3 {
				t.Fatalf("line %d: malformed comment %q", lineno+1, line)
			}
			name := fields[2]
			switch fields[1] {
			case "HELP":
				text := ""
				if len(fields) == 4 {
					text = fields[3]
				}
				if old, ok := p.helps[name]; ok && old != text {
					t.Fatalf("line %d: conflicting HELP for %s", lineno+1, name)
				}
				p.helps[name] = text
			case "TYPE":
				if len(fields) != 4 {
					t.Fatalf("line %d: malformed TYPE %q", lineno+1, line)
				}
				if old, ok := p.types[name]; ok && old != fields[3] {
					t.Fatalf("line %d: conflicting TYPE for %s: %s vs %s", lineno+1, name, old, fields[3])
				}
				p.types[name] = fields[3]
			}
			continue
		}
		sp := strings.LastIndexByte(line, ' ')
		if sp < 0 {
			t.Fatalf("line %d: sample without value %q", lineno+1, line)
		}
		value, err := strconv.ParseFloat(strings.TrimSpace(line[sp+1:]), 64)
		if err != nil {
			t.Fatalf("line %d: bad value in %q: %v", lineno+1, line, err)
		}
		if math.IsInf(value, 0) || math.IsNaN(value) {
			t.Fatalf("line %d: non-finite sample value %q", lineno+1, line)
		}
		name, labels := parseSeries(t, line[:sp])
		if p.baseType(name) == "" {
			t.Fatalf("line %d: sample %s has no # TYPE", lineno+1, name)
		}
		p.samples = append(p.samples, promSample{name: name, labels: labels, value: value})
	}
	return p
}

func parseSeries(t *testing.T, series string) (string, map[string]string) {
	t.Helper()
	labels := map[string]string{}
	name := series
	open := strings.IndexByte(series, '{')
	if open < 0 {
		return name, labels
	}
	if !strings.HasSuffix(series, "}") {
		t.Fatalf("malformed series %q", series)
	}
	name = series[:open]
	for _, kv := range splitLabels(series[open+1 : len(series)-1]) {
		if strings.TrimSpace(kv) == "" {
			continue
		}
		eq := strings.IndexByte(kv, '=')
		if eq < 0 {
			t.Fatalf("malformed label %q in %q", kv, series)
		}
		key := strings.TrimSpace(kv[:eq])
		val, err := strconv.Unquote(strings.TrimSpace(kv[eq+1:]))
		if err != nil {
			t.Fatalf("bad label value %q: %v", kv, err)
		}
		labels[key] = val
	}
	return name, labels
}

func splitLabels(s string) []string {
	var out []string
	start, quoted, escaped := 0, false, false
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case escaped:
			escaped = false
		case quoted && c == '\\':
			escaped = true
		case c == '"':
			quoted = !quoted
		case c == ',' && !quoted:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	if strings.TrimSpace(s[start:]) != "" {
		out = append(out, s[start:])
	}
	return out
}

// baseType resolves a histogram sample (name_bucket/_sum/_count) back to the
// TYPE declaration carried by its base family.
func (p *promText) baseType(name string) string {
	if typ, ok := p.types[name]; ok {
		return typ
	}
	for _, suffix := range []string{"_bucket", "_sum", "_count"} {
		if strings.HasSuffix(name, suffix) {
			if typ, ok := p.types[strings.TrimSuffix(name, suffix)]; ok {
				return typ
			}
		}
	}
	return ""
}

func labelKey(name string, labels map[string]string) string {
	keys := make([]string, 0, len(labels))
	for k := range labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(name)
	for _, k := range keys {
		b.WriteString(",")
		b.WriteString(k)
		b.WriteString("=")
		b.WriteString(labels[k])
	}
	return b.String()
}

func (p *promText) series(name string, match map[string]string) (float64, bool) {
	for _, s := range p.samples {
		if s.name != name {
			continue
		}
		ok := true
		for k, v := range match {
			if s.labels[k] != v {
				ok = false
				break
			}
		}
		if ok {
			return s.value, true
		}
	}
	return 0, false
}

func (p *promText) mustSeries(t *testing.T, name string, match map[string]string) float64 {
	t.Helper()
	v, ok := p.series(name, match)
	if !ok {
		t.Fatalf("missing series %s%v; body has %d samples", name, match, len(p.samples))
	}
	return v
}

func scrapeMetrics(t *testing.T, h http.Handler) string {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/metrics status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("/metrics content-type = %q", ct)
	}
	return rec.Body.String()
}

func publishSample(t *testing.T) (*control.Publisher, *promText) {
	t.Helper()
	hist := stats.NewRTTHistogram()
	hist.Observe(5 * time.Millisecond)
	hist.Observe(50 * time.Millisecond)
	snap := stats.Snapshot{
		Global: stats.CounterSnapshot{
			Packets: 100, Bytes: 6400, Drops: 4, IngressDrops: 1,
			ECNMarks: 2, ClassifyHits: 90, ClassifyMisses: 10,
		},
		Connections: stats.ConnectionSnapshot{New: 5, Closed: 3, Abnormal: 1},
		Tins: []stats.TinSnapshot{{
			SentPackets: 100, SentBytes: 6400, Dropped: 4, ECNMarked: 2,
			ClassifyHits: 90, ClassifyMisses: 10, BacklogBytes: 640,
			QueuedPackets: 3, ActiveBulk: 1,
			AvgDelay: 27 * time.Millisecond, PeakDelay: 50 * time.Millisecond,
			Target: 5 * time.Millisecond, Interval: 100 * time.Millisecond,
			RTT: hist.Snapshot(),
		}},
		ActiveQueues:      1,
		QueueDepthPackets: 3,
		QueueDepthBytes:   640,
		RTT:               hist.Snapshot(),
		TUN: stats.TunFrameSnapshot{
			RxPackets: 7, RxBytes: 7000,
			TxPackets: 3, TxBytes: 3000,
			RxErrors: 1, TxErrors: 2,
		},
	}
	p := control.NewPublisher(config.Default(), "/tmp/x.sock", "9.9.9", 7)
	p.PublishAt(snap, time.Now())
	return p, parsePromText(t, scrapeMetrics(t, control.NewHTTPHandler(p, "9.9.9")))
}

// TestMetricsExpositionContract pins the complete /metrics surface documented in
// docs/manual/observability.md. Renaming a family, changing its TYPE or dropping
// a required label is a breaking change for dashboards and alerts.
func TestMetricsExpositionContract(t *testing.T) {
	_, p := publishSample(t)

	required := map[string]string{
		"tun_cake_build_info":                  "gauge",
		"tun_cake_up":                          "gauge",
		"tun_cake_uptime_seconds":              "gauge",
		"tun_cake_snapshot_age_seconds":        "gauge",
		"tun_cake_packets_total":               "counter",
		"tun_cake_bytes_total":                 "counter",
		"tun_cake_drops_total":                 "counter",
		"tun_cake_ack_dropped_bytes_total":     "counter",
		"tun_cake_ecn_marks_total":             "counter",
		"tun_cake_drop_ratio":                  "gauge",
		"tun_cake_aqm_drop_ratio":              "gauge",
		"tun_cake_queue_depth_packets":         "gauge",
		"tun_cake_queue_depth_bytes":           "gauge",
		"tun_cake_tun_rx_packets_total":        "counter",
		"tun_cake_tun_rx_bytes_total":          "counter",
		"tun_cake_tun_tx_packets_total":        "counter",
		"tun_cake_tun_tx_bytes_total":          "counter",
		"tun_cake_tun_rx_errors_total":         "counter",
		"tun_cake_tun_tx_errors_total":         "counter",
		"tun_cake_requests_total":              "counter",
		"tun_cake_errors_total":                "counter",
		"tun_cake_latency_ms_p99":              "gauge",
		"tun_cake_drop_reasons_total":          "counter",
		"tun_cake_classify_packets_total":      "counter",
		"tun_cake_classify_hit_ratio":          "gauge",
		"tun_cake_active_queues":               "gauge",
		"tun_cake_flows":                       "gauge",
		"tun_cake_connections_total":           "counter",
		"tun_cake_tin_sent_packets_total":      "gauge",
		"tun_cake_tin_sent_bytes_total":        "gauge",
		"tun_cake_tin_dropped_packets_total":   "gauge",
		"tun_cake_tin_ecn_marks_total":         "gauge",
		"tun_cake_tin_backlog_bytes":           "gauge",
		"tun_cake_tin_queued_packets":          "gauge",
		"tun_cake_tin_drop_ratio":              "gauge",
		"tun_cake_tin_target_seconds":          "gauge",
		"tun_cake_tin_interval_seconds":        "gauge",
		"tun_cake_tin_avg_delay_seconds":       "gauge",
		"tun_cake_tin_peak_delay_seconds":      "gauge",
		"tun_cake_tin_base_delay_seconds":      "gauge",
		"tun_cake_tin_ack_dropped_bytes_total": "gauge",
		"tun_cake_tin_classify_packets_total":  "counter",
		"tun_cake_tin_active_flows":            "gauge",
		"tun_cake_rtt_seconds":                 "histogram",
		"tun_cake_tin_rtt_seconds":             "histogram",
		"tun_cake_trace_capacity":              "gauge",
		"tun_cake_trace_ring_len":              "gauge",
		"tun_cake_trace_emitted_total":         "counter",
		"tun_cake_trace_dropped_total":         "counter",
		"tun_cake_trace_truncated_total":       "counter",
		"tun_cake_trace_written_total":         "counter",
		"tun_cake_trace_write_errors_total":    "counter",
		"tun_cake_trace_rejected_total":        "counter",
		"tun_cake_trace_segments_total":        "counter",
		"tun_cake_trace_persist":               "gauge",
		"tun_cake_trace_closed":                "gauge",
		"tun_cake_trace_segment_files":         "gauge",
		"tun_cake_trace_segment_bytes":         "gauge",
	}
	for name, typ := range required {
		if got := p.types[name]; got != typ {
			t.Errorf("%s TYPE = %q, want %q", name, got, typ)
		}
		if _, ok := p.helps[name]; !ok {
			t.Errorf("%s has no # HELP", name)
		}
	}

	// The operator docs must list every family the contract guarantees. Both
	// the reference table and the troubleshooting interpretation table are
	// checked so the duplicated view cannot drift.
	for _, doc := range []string{
		filepath.Join("..", "..", "docs", "manual", "observability.md"),
		filepath.Join("..", "..", "docs", "manual", "troubleshooting.md"),
	} {
		raw, err := os.ReadFile(doc)
		if err != nil {
			t.Fatalf("read %s: %v", doc, err)
		}
		for name := range required {
			if !strings.Contains(string(raw), name) {
				t.Errorf("%s is missing from %s", name, filepath.Base(doc))
			}
		}
	}

	// Histogram families must expose the conventional bucket/sum/count series.
	for _, base := range []string{"tun_cake_rtt_seconds", "tun_cake_tin_rtt_seconds"} {
		if p.types[base] != "histogram" {
			t.Fatalf("%s is not a histogram", base)
		}
		inf, ok := p.series(base+"_bucket", map[string]string{"le": "+Inf"})
		if !ok {
			t.Errorf("%s has no +Inf bucket", base)
			continue
		}
		count, ok := p.series(base+"_count", nil)
		if !ok {
			t.Errorf("%s has no _count", base)
			continue
		}
		if inf != count {
			t.Errorf("%s: +Inf bucket (%v) != _count (%v)", base, inf, count)
		}
		if _, ok := p.series(base+"_sum", nil); !ok {
			t.Errorf("%s has no _sum", base)
		}
	}

	// Enum labels are part of the contract: dashboards select on these values.
	for _, reason := range []string{"blue", "overlimit", "ack", "buffer", "ingress"} {
		p.mustSeries(t, "tun_cake_drop_reasons_total", map[string]string{"reason": reason})
	}
	for _, state := range []string{"active", "idle"} {
		p.mustSeries(t, "tun_cake_flows", map[string]string{"state": state})
	}
	for _, event := range []string{"new", "closed", "abnormal"} {
		p.mustSeries(t, "tun_cake_connections_total", map[string]string{"event": event})
	}
	if got := p.mustSeries(t, "tun_cake_connections_total", map[string]string{"event": "new"}); got != 5 {
		t.Errorf("connections new = %v, want 5", got)
	}
	if got := p.mustSeries(t, "tun_cake_connections_total", map[string]string{"event": "closed"}); got != 3 {
		t.Errorf("connections closed = %v, want 3", got)
	}
	if got := p.mustSeries(t, "tun_cake_connections_total", map[string]string{"event": "abnormal"}); got != 1 {
		t.Errorf("connections abnormal = %v, want 1", got)
	}
	for _, state := range []string{"sparse", "bulk", "decaying"} {
		p.mustSeries(t, "tun_cake_tin_active_flows", map[string]string{"tin": "0", "state": state})
	}

	// W-10 TUN frame counters must echo the published snapshot, including the
	// error directions, so operators can see device-level loss.
	for name, want := range map[string]float64{
		"tun_cake_tun_rx_packets_total": 7,
		"tun_cake_tun_rx_bytes_total":   7000,
		"tun_cake_tun_tx_packets_total": 3,
		"tun_cake_tun_tx_bytes_total":   3000,
		"tun_cake_tun_rx_errors_total":  1,
		"tun_cake_tun_tx_errors_total":  2,
	} {
		if got := p.mustSeries(t, name, nil); got != want {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}

	// No duplicate series: duplicated label sets break Prometheus ingestion.
	seen := map[string]bool{}
	for _, s := range p.samples {
		key := labelKey(s.name, s.labels)
		if seen[key] {
			t.Errorf("duplicate series %s", key)
		}
		seen[key] = true
	}
}

// TestMetricsQueueDepthAndRTTContract drives a real engine so the queue depth
// and sojourn histogram are validated against packet-path behaviour, not just
// echoed from a hand-built snapshot.
func TestMetricsQueueDepthAndRTTContract(t *testing.T) {
	cfg := config.Default()
	cfg.Seed = 1
	clk := clock.NewVirtualClock(0)
	e, err := engine.New(cfg, clk, trace.Noop{})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		b := &pkt.Buffer{}
		b.SetData(testgen.BuildIPv4(testgen.FlowSpec{SPort: 1024, DPort: 443, Proto: 6, ECT: true}, 1200, i))
		if _, err := e.Enqueue(b, 0); err != nil {
			t.Fatal(err)
		}
	}
	if snap := e.SnapshotAt(0); snap.QueueDepthPackets != 3 {
		t.Fatalf("queued before dequeue = %d, want 3", snap.QueueDepthPackets)
	}
	out, err := e.Dequeue(clock.Timestamp(5 * time.Millisecond))
	if err != nil || out == nil {
		t.Fatalf("dequeue = (%v, %v)", out, err)
	}
	snap := e.SnapshotAt(clock.Timestamp(5 * time.Millisecond))
	if snap.QueueDepthPackets != 2 {
		t.Fatalf("queued after one dequeue = %d, want 2", snap.QueueDepthPackets)
	}

	pub := control.NewPublisher(cfg, "/tmp/x.sock", "9.9.9", 1)
	pub.PublishAt(snap, time.Now())
	p := parsePromText(t, scrapeMetrics(t, control.NewHTTPHandler(pub, "9.9.9")))

	if got := p.mustSeries(t, "tun_cake_queue_depth_packets", nil); got != 2 {
		t.Errorf("queue_depth_packets = %v, want 2", got)
	}
	if got := p.mustSeries(t, "tun_cake_queue_depth_bytes", nil); got != float64(snap.QueueDepthBytes) || got <= 0 {
		t.Errorf("queue_depth_bytes = %v, want %d", got, snap.QueueDepthBytes)
	}
	if got := p.mustSeries(t, "tun_cake_tin_queued_packets", map[string]string{"tin": "0"}); got != 2 {
		t.Errorf("tin_queued_packets = %v, want 2", got)
	}

	if got := p.mustSeries(t, "tun_cake_rtt_seconds_count", nil); got != 1 {
		t.Errorf("rtt count = %v, want 1", got)
	}
	if got := p.mustSeries(t, "tun_cake_rtt_seconds_sum", nil); math.Abs(got-0.005) > 1e-9 {
		t.Errorf("rtt sum = %v, want 0.005", got)
	}
	if got := p.mustSeries(t, "tun_cake_rtt_seconds_bucket", map[string]string{"le": "0.002"}); got != 0 {
		t.Errorf("rtt <=2ms = %v, want 0", got)
	}
	if got := p.mustSeries(t, "tun_cake_rtt_seconds_bucket", map[string]string{"le": "0.01"}); got != 1 {
		t.Errorf("rtt <=10ms = %v, want 1", got)
	}
	if got := p.mustSeries(t, "tun_cake_tin_rtt_seconds_count", map[string]string{"tin": "0"}); got != 1 {
		t.Errorf("tin rtt count = %v, want 1", got)
	}
	if got := p.mustSeries(t, "tun_cake_tin_avg_delay_seconds", map[string]string{"tin": "0"}); math.Abs(got-0.005) > 1e-9 {
		t.Errorf("tin avg delay = %v, want 0.005", got)
	}
	if got := p.mustSeries(t, "tun_cake_tin_peak_delay_seconds", map[string]string{"tin": "0"}); math.Abs(got-0.005) > 1e-9 {
		t.Errorf("tin peak delay = %v, want 0.005", got)
	}

	buckets := []string{"0.0001", "0.00025", "0.0005", "0.001", "0.002", "0.005", "0.01", "0.02", "0.05", "0.1", "0.2", "0.5", "1", "2", "5"}
	var prev float64
	for _, le := range buckets {
		got := p.mustSeries(t, "tun_cake_rtt_seconds_bucket", map[string]string{"le": le})
		if got < prev {
			t.Fatalf("histogram buckets are not cumulative at le=%s: %v after %v", le, got, prev)
		}
		prev = got
	}
}

// TestMetricsDropRatioContract pins the two documented ratio formulas.
func TestMetricsDropRatioContract(t *testing.T) {
	_, p := publishSample(t)

	if got, want := p.mustSeries(t, "tun_cake_drop_ratio", nil), 5.0/105.0; math.Abs(got-want) > 1e-9 {
		t.Errorf("drop_ratio = %v, want %v", got, want)
	}
	if got, want := p.mustSeries(t, "tun_cake_aqm_drop_ratio", nil), 4.0/104.0; math.Abs(got-want) > 1e-9 {
		t.Errorf("aqm_drop_ratio = %v, want %v", got, want)
	}
	if got, want := p.mustSeries(t, "tun_cake_tin_drop_ratio", map[string]string{"tin": "0"}), 4.0/104.0; math.Abs(got-want) > 1e-9 {
		t.Errorf("tin_drop_ratio = %v, want %v", got, want)
	}
	if got, want := p.mustSeries(t, "tun_cake_classify_hit_ratio", nil), 0.9; math.Abs(got-want) > 1e-9 {
		t.Errorf("classify_hit_ratio = %v, want %v", got, want)
	}
}

// TestMetricsNoSnapshotContract pins the pre-first-publish surface: the scrape
// still succeeds and only advertises build_info + up=0.
func TestMetricsNoSnapshotContract(t *testing.T) {
	pub := control.NewPublisher(config.Default(), "/tmp/x.sock", "9.9.9", 1)
	h := control.NewHTTPHandler(pub, "9.9.9")

	p := parsePromText(t, scrapeMetrics(t, h))
	if got := p.mustSeries(t, "tun_cake_up", nil); got != 0 {
		t.Errorf("up before publish = %v, want 0", got)
	}
	if _, ok := p.types["tun_cake_packets_total"]; ok {
		t.Error("packets_total must not be advertised before the first snapshot")
	}
	if _, ok := p.types["tun_cake_trace_capacity"]; ok {
		t.Error("trace metrics must not be advertised before the first snapshot")
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("/healthz before publish = %d, want 503", rec.Code)
	}
}

// TestStatusJSONContract pins the fields the dashboard/CLI read from /status.
func TestStatusJSONContract(t *testing.T) {
	pub, _ := publishSample(t)
	rec := httptest.NewRecorder()
	control.NewHTTPHandler(pub, "9.9.9").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/status = %d", rec.Code)
	}
	var st struct {
		QueueDepthPackets int `json:"queue_depth_packets"`
		QueueDepthBytes   int `json:"queue_depth_bytes"`
		Connections       struct {
			New      uint64 `json:"new"`
			Closed   uint64 `json:"closed"`
			Abnormal uint64 `json:"abnormal"`
		} `json:"connections"`
		RTT struct {
			Count  uint64  `json:"count"`
			SumNS  uint64  `json:"sum_ns"`
			Bounds []int64 `json:"bounds_ns"`
		} `json:"rtt_histogram"`
		Tins []struct {
			QueuedPackets int `json:"queued_packets"`
		} `json:"tins"`
		TUN struct {
			RxPackets uint64 `json:"rx_packets"`
			RxBytes   uint64 `json:"rx_bytes"`
			TxPackets uint64 `json:"tx_packets"`
			TxBytes   uint64 `json:"tx_bytes"`
			RxErrors  uint64 `json:"rx_errors"`
			TxErrors  uint64 `json:"tx_errors"`
		} `json:"tun_frames"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode /status: %v", err)
	}
	if st.QueueDepthPackets != 3 || st.QueueDepthBytes != 640 {
		t.Errorf("queue depth = %d/%d, want 3/640", st.QueueDepthPackets, st.QueueDepthBytes)
	}
	if st.Connections.New != 5 || st.Connections.Closed != 3 || st.Connections.Abnormal != 1 {
		t.Errorf("/status connections = %+v, want 5/3/1", st.Connections)
	}
	if st.RTT.Count != 2 || st.RTT.SumNS != uint64(55*time.Millisecond) {
		t.Errorf("rtt = count %d sum %d", st.RTT.Count, st.RTT.SumNS)
	}
	if len(st.RTT.Bounds) == 0 || len(st.Tins) != 1 || st.Tins[0].QueuedPackets != 3 {
		t.Errorf("rtt bounds/tins = %d/%v", len(st.RTT.Bounds), st.Tins)
	}
	if st.TUN.RxPackets != 7 || st.TUN.RxBytes != 7000 ||
		st.TUN.TxPackets != 3 || st.TUN.TxBytes != 3000 ||
		st.TUN.RxErrors != 1 || st.TUN.TxErrors != 2 {
		t.Errorf("/status tun_frames = %+v", st.TUN)
	}
}
