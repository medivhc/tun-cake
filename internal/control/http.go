package control

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/medivhc/tun-cake/internal/stats"
)

// Health is the JSON shape returned by GET /health and, on request, by
// GET /healthz. It is deliberately small: fleet probes need liveness, the
// readiness phase, uptime and the version; detailed counters stay on /status.
type Health struct {
	OK          bool    `json:"ok"`
	Status      string  `json:"status"`
	Uptime      float64 `json:"uptime"`
	UptimeNS    int64   `json:"uptime_ns"`
	Version     string  `json:"version"`
	Service     string  `json:"service"`
	PID         int     `json:"pid,omitempty"`
	SnapshotAge float64 `json:"snapshot_age_seconds,omitempty"`
	Snapshot    bool    `json:"snapshot,omitempty"`
}

// VersionInfo is returned by GET /version. It is intentionally separate from
// /status so a fleet probe does not need the full engine snapshot.
type VersionInfo struct {
	Service string `json:"service"`
	Version string `json:"version"`
	PID     int    `json:"pid,omitempty"`
}

// NewHTTPServer wraps NewHTTPHandler with explicit timeouts. Without them a
// peer that accepts the TCP connection but never reads (or never sends the
// request) parks one handler goroutine and one file descriptor forever, which
// is a slow connection leak on a long-running daemon.
func NewHTTPServer(pub *Publisher, version string) *http.Server {
	return &http.Server{
		Handler:           NewHTTPHandler(pub, version),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
}

// NewHTTPHandler exposes the latest published snapshot for scraping and
// liveness checks:
//
//	GET /metrics   Prometheus text exposition (aggregates and per-tin counters)
//	GET /healthz   200 after the first snapshot, 503 before; add
//	               ?format=json or Accept: application/json for the JSON shape
//	GET /health    JSON health shape (fleet integration alias of /healthz)
//	GET /version   JSON service/version identity
//	GET /status    the same JSON object as `tun-cake status -json`
//
// The handler is read-only and never touches engine state.
func NewHTTPHandler(pub *Publisher, version string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		if !allowGet(w, r) {
			return
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		writeMetrics(w, pub.Status(), version)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if !allowGet(w, r) {
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		if wantsJSONHealth(r) {
			writeHealthJSON(w, pub, version)
			return
		}
		if pub.Status() == nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, "no snapshot published yet\n")
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, "ok\n")
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if !allowGet(w, r) {
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		writeHealthJSON(w, pub, version)
	})
	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		if !allowGet(w, r) {
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		info := VersionInfo{Service: "tun-cake", Version: version}
		if pub != nil {
			info.PID = pub.pid
		}
		_ = json.NewEncoder(w).Encode(info)
	})
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		if !allowGet(w, r) {
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		st := pub.Status()
		if st == nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = io.WriteString(w, `{"ok":false,"error":"no snapshot published yet"}`+"\n")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = writeJSON(w, st)
	})
	return mux
}

func allowGet(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	w.Header().Set("Allow", "GET, HEAD")
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	return false
}

// wantsJSONHealth keeps the legacy text /healthz body for one-line probes and
// existing contract tests while giving fleet probes an explicit JSON mode.
func wantsJSONHealth(r *http.Request) bool {
	if strings.EqualFold(r.URL.Query().Get("format"), "json") {
		return true
	}
	return strings.Contains(strings.ToLower(r.Header.Get("Accept")), "application/json")
}

func writeHealthJSON(w http.ResponseWriter, pub *Publisher, version string) {
	h := Health{Status: "starting", Version: version, Service: "tun-cake"}
	if pub != nil && !pub.started.IsZero() {
		h.UptimeNS = time.Since(pub.started).Nanoseconds()
		h.Uptime = float64(h.UptimeNS) / float64(time.Second)
		h.PID = pub.pid
	}
	if st := pub.Status(); st != nil {
		h.OK = true
		h.Status = "ready"
		h.Snapshot = true
		h.SnapshotAge = time.Since(st.SnapshotAt).Seconds()
		h.UptimeNS = st.UptimeNS
		h.Uptime = float64(st.UptimeNS) / float64(time.Second)
		h.PID = st.PID
	}
	w.Header().Set("Content-Type", "application/json")
	if !h.OK {
		w.WriteHeader(http.StatusServiceUnavailable)
	}
	_ = json.NewEncoder(w).Encode(h)
}

func writeMetrics(w io.Writer, st *Status, version string) {
	metricHeader(w, "tun_cake_build_info", "gauge", "Build information.")
	fmt.Fprintf(w, "tun_cake_build_info{version=%s} 1\n", promQuote(version))
	metricHeader(w, "tun_cake_up", "gauge", "Whether at least one engine snapshot has been published.")
	if st == nil {
		fmt.Fprintln(w, "tun_cake_up 0")
		return
	}
	fmt.Fprintln(w, "tun_cake_up 1")
	metricHeader(w, "tun_cake_uptime_seconds", "gauge", "Daemon uptime in seconds.")
	promValueF(w, "tun_cake_uptime_seconds", float64(st.UptimeNS)/float64(time.Second))
	metricHeader(w, "tun_cake_snapshot_age_seconds", "gauge", "Age of the published snapshot in seconds.")
	age := time.Since(st.SnapshotAt).Seconds()
	if age < 0 {
		age = 0
	}
	promValueF(w, "tun_cake_snapshot_age_seconds", age)

	g := st.Global
	metricHeader(w, "tun_cake_packets_total", "counter", "Packets delivered by the engine.")
	promValue(w, "tun_cake_packets_total", g.Packets)
	metricHeader(w, "tun_cake_bytes_total", "counter", "Wire bytes delivered by the engine.")
	promValue(w, "tun_cake_bytes_total", g.Bytes)
	metricHeader(w, "tun_cake_drops_total", "counter", "Packets dropped by the AQM or queue limits.")
	promValue(w, "tun_cake_drops_total", g.Drops)
	metricHeader(w, "tun_cake_ack_dropped_bytes_total", "counter", "Wire bytes removed by the ACK filter.")
	promValue(w, "tun_cake_ack_dropped_bytes_total", g.AckDropBytes)
	metricHeader(w, "tun_cake_ecn_marks_total", "counter", "Packets marked CE instead of dropped.")
	promValue(w, "tun_cake_ecn_marks_total", g.ECNMarks)
	metricHeader(w, "tun_cake_drop_ratio", "gauge", "Cumulative drop ratio including ingress drops: (drops+ingress)/(packets+drops+ingress).")
	promValueF(w, "tun_cake_drop_ratio", divRatio(g.Drops+g.IngressDrops, g.Packets+g.Drops+g.IngressDrops))
	metricHeader(w, "tun_cake_aqm_drop_ratio", "gauge", "Cumulative drop ratio excluding ingress drops: drops/(packets+drops).")
	promValueF(w, "tun_cake_aqm_drop_ratio", divRatio(g.Drops, g.Packets+g.Drops))

	metricHeader(w, "tun_cake_queue_depth_packets", "gauge", "Packets currently queued in the engine.")
	promValue(w, "tun_cake_queue_depth_packets", uint64(st.QueueDepthPackets))
	metricHeader(w, "tun_cake_queue_depth_bytes", "gauge", "Wire bytes currently queued in the engine.")
	promValue(w, "tun_cake_queue_depth_bytes", uint64(st.QueueDepthBytes))

	tun := st.TUN
	metricHeader(w, "tun_cake_tun_rx_packets_total", "counter", "TUN frames read from the device.")
	promValue(w, "tun_cake_tun_rx_packets_total", tun.RxPackets)
	metricHeader(w, "tun_cake_tun_rx_bytes_total", "counter", "Layer-3 bytes read from the TUN device.")
	promValue(w, "tun_cake_tun_rx_bytes_total", tun.RxBytes)
	metricHeader(w, "tun_cake_tun_tx_packets_total", "counter", "TUN frames written to the device.")
	promValue(w, "tun_cake_tun_tx_packets_total", tun.TxPackets)
	metricHeader(w, "tun_cake_tun_tx_bytes_total", "counter", "Layer-3 bytes written to the TUN device.")
	promValue(w, "tun_cake_tun_tx_bytes_total", tun.TxBytes)
	metricHeader(w, "tun_cake_tun_rx_errors_total", "counter", "Failed TUN reads (short buffer, closed device, driver error).")
	promValue(w, "tun_cake_tun_rx_errors_total", tun.RxErrors)
	metricHeader(w, "tun_cake_tun_tx_errors_total", "counter", "Failed TUN writes (short write, full ring, driver error).")
	promValue(w, "tun_cake_tun_tx_errors_total", tun.TxErrors)

	// Fleet integration aliases required by the W-I series (/metrics contract:
	// requests_total, errors_total, latency_ms_p99). They are projections of
	// the existing counters and the RTT-proxy histogram, not new accounting.
	metricHeader(w, "tun_cake_requests_total", "counter", "Fleet integration alias: L3 packets delivered (same value as tun_cake_packets_total).")
	promValue(w, "tun_cake_requests_total", g.Packets)
	metricHeader(w, "tun_cake_errors_total", "counter", "Fleet integration alias: AQM/ingress drops plus TUN read/write errors.")
	promValue(w, "tun_cake_errors_total", g.Drops+g.IngressDrops+tun.RxErrors+tun.TxErrors)
	metricHeader(w, "tun_cake_latency_ms_p99", "gauge", "Fleet integration alias: p99 engine sojourn in milliseconds (tun_cake_rtt_seconds quantile).")
	var p99 float64
	if d, ok := histogramQuantile(st.RTT, 0.99); ok {
		p99 = float64(d) / float64(time.Millisecond)
	}
	promValueF(w, "tun_cake_latency_ms_p99", p99)

	metricHeader(w, "tun_cake_drop_reasons_total", "counter", "Drops attributed to a specific mechanism.")
	for _, x := range []struct {
		reason string
		value  uint64
	}{
		{"blue", g.BlueDrops},
		{"overlimit", g.Overlimits},
		{"ack", g.AckDrops},
		{"buffer", g.BufferDrops},
		{"ingress", g.IngressDrops},
	} {
		fmt.Fprintf(w, "tun_cake_drop_reasons_total{reason=%s} %s\n", promQuote(x.reason), promFloat(float64(x.value)))
	}

	metricHeader(w, "tun_cake_classify_packets_total", "counter", "Flow-table lookups by result.")
	fmt.Fprintf(w, "tun_cake_classify_packets_total{result=%s} %s\n", promQuote("hit"), promFloat(float64(g.ClassifyHits)))
	fmt.Fprintf(w, "tun_cake_classify_packets_total{result=%s} %s\n", promQuote("miss"), promFloat(float64(g.ClassifyMisses)))
	metricHeader(w, "tun_cake_classify_hit_ratio", "gauge", "Share of flow-table lookups that reused an entry (0..1).")
	promValue(w, "tun_cake_classify_hit_ratio", g.ClassifyHits, g.ClassifyMisses)

	metricHeader(w, "tun_cake_active_queues", "gauge", "Flows with queued packets.")
	promValue(w, "tun_cake_active_queues", uint64(st.ActiveQueues))
	metricHeader(w, "tun_cake_flows", "gauge", "Connection-table rows by activity.")
	idle := st.FlowCount - st.ActiveFlows
	if idle < 0 {
		idle = 0
	}
	fmt.Fprintf(w, "tun_cake_flows{state=%s} %s\n", promQuote("active"), promFloat(float64(st.ActiveFlows)))
	fmt.Fprintf(w, "tun_cake_flows{state=%s} %s\n", promQuote("idle"), promFloat(float64(idle)))

	metricHeader(w, "tun_cake_connections_total", "counter", "Connection-table lifecycle events: new rows, clean closes, abnormal replacements.")
	for _, x := range []struct {
		event string
		value uint64
	}{
		{"new", st.Connections.New},
		{"closed", st.Connections.Closed},
		{"abnormal", st.Connections.Abnormal},
	} {
		fmt.Fprintf(w, "tun_cake_connections_total{event=%s} %s\n", promQuote(x.event), promFloat(float64(x.value)))
	}

	for _, x := range []struct {
		name  string
		help  string
		value func(TinSnapshot) float64
	}{
		{"tun_cake_tin_sent_packets_total", "Packets delivered per tin.", func(t TinSnapshot) float64 { return float64(t.SentPackets) }},
		{"tun_cake_tin_sent_bytes_total", "Wire bytes delivered per tin.", func(t TinSnapshot) float64 { return float64(t.SentBytes) }},
		{"tun_cake_tin_dropped_packets_total", "Packets dropped per tin.", func(t TinSnapshot) float64 { return float64(t.Dropped) }},
		{"tun_cake_tin_ecn_marks_total", "Packets CE-marked per tin.", func(t TinSnapshot) float64 { return float64(t.ECNMarked) }},
		{"tun_cake_tin_backlog_bytes", "Queued bytes per tin.", func(t TinSnapshot) float64 { return float64(t.BacklogBytes) }},
		{"tun_cake_tin_queued_packets", "Packets queued per tin.", func(t TinSnapshot) float64 { return float64(t.QueuedPackets) }},
		{"tun_cake_tin_drop_ratio", "Cumulative drop ratio per tin: dropped/(sent+dropped).", func(t TinSnapshot) float64 { return divRatio(t.Dropped, t.SentPackets+t.Dropped) }},
		{"tun_cake_tin_target_seconds", "Cobalt target sojourn per tin in seconds.", func(t TinSnapshot) float64 { return float64(t.Target) / float64(time.Second) }},
		{"tun_cake_tin_interval_seconds", "Cobalt control interval per tin in seconds.", func(t TinSnapshot) float64 { return float64(t.Interval) / float64(time.Second) }},
		{"tun_cake_tin_avg_delay_seconds", "Average sojourn per tin in seconds.", func(t TinSnapshot) float64 { return float64(t.AvgDelay) / float64(time.Second) }},
		{"tun_cake_tin_peak_delay_seconds", "Peak sojourn per tin in seconds.", func(t TinSnapshot) float64 { return float64(t.PeakDelay) / float64(time.Second) }},
		{"tun_cake_tin_base_delay_seconds", "Smoothed RTT proxy (EWMA sojourn) per tin in seconds.", func(t TinSnapshot) float64 { return float64(t.BaseDelay) / float64(time.Second) }},
		{"tun_cake_tin_ack_dropped_bytes_total", "Wire bytes removed by the ACK filter per tin.", func(t TinSnapshot) float64 { return float64(t.AckDropBytes) }},
	} {
		metricHeader(w, x.name, "gauge", x.help)
		for i, t := range st.Tins {
			fmt.Fprintf(w, "%s{tin=%s} %s\n", x.name, promQuote(strconv.Itoa(i)), promFloat(x.value(t)))
		}
	}

	metricHeader(w, "tun_cake_tin_classify_packets_total", "counter", "Flow-table lookups per tin and result.")
	for i, t := range st.Tins {
		fmt.Fprintf(w, "tun_cake_tin_classify_packets_total{tin=%s,result=%s} %s\n",
			promQuote(strconv.Itoa(i)), promQuote("hit"), promFloat(float64(t.ClassifyHits)))
		fmt.Fprintf(w, "tun_cake_tin_classify_packets_total{tin=%s,result=%s} %s\n",
			promQuote(strconv.Itoa(i)), promQuote("miss"), promFloat(float64(t.ClassifyMisses)))
	}

	metricHeader(w, "tun_cake_tin_active_flows", "gauge", "Active flows per tin and scheduler state.")
	for i, t := range st.Tins {
		tin := promQuote(strconv.Itoa(i))
		fmt.Fprintf(w, "tun_cake_tin_active_flows{tin=%s,state=%s} %s\n", tin, promQuote("sparse"), promFloat(float64(t.ActiveSparse)))
		fmt.Fprintf(w, "tun_cake_tin_active_flows{tin=%s,state=%s} %s\n", tin, promQuote("bulk"), promFloat(float64(t.ActiveBulk)))
		fmt.Fprintf(w, "tun_cake_tin_active_flows{tin=%s,state=%s} %s\n", tin, promQuote("decaying"), promFloat(float64(t.ActiveDecaying)))
	}

	writeHistogram(w, "tun_cake_rtt_seconds",
		"RTT proxy histogram: engine enqueue-to-dequeue sojourn in seconds (not end-to-end TCP RTT).",
		"", st.RTT)
	for i, t := range st.Tins {
		writeHistogram(w, "tun_cake_tin_rtt_seconds",
			"Per-tin RTT proxy histogram: engine enqueue-to-dequeue sojourn in seconds.",
			"tin="+promQuote(strconv.Itoa(i)), t.RTT)
	}

	writeTraceMetrics(w, st.Trace)
}

func writeTraceMetrics(w io.Writer, tr TraceStatus) {
	metricHeader(w, "tun_cake_trace_capacity", "gauge", "Configured tracekit ring capacity in slots.")
	promValue(w, "tun_cake_trace_capacity", uint64(tr.Capacity))
	metricHeader(w, "tun_cake_trace_ring_len", "gauge", "Trace events currently retained in the ring.")
	promValue(w, "tun_cake_trace_ring_len", uint64(tr.RingLen))
	metricHeader(w, "tun_cake_trace_emitted_total", "counter", "Trace events accepted into the tracekit ring (write position).")
	promValue(w, "tun_cake_trace_emitted_total", tr.Emitted)
	metricHeader(w, "tun_cake_trace_dropped_total", "counter", "Trace events dropped by ring overwrite or slot contention.")
	promValue(w, "tun_cake_trace_dropped_total", tr.Dropped)
	metricHeader(w, "tun_cake_trace_truncated_total", "counter", "Trace events whose name or key/value payload was truncated.")
	promValue(w, "tun_cake_trace_truncated_total", tr.Truncated)
	metricHeader(w, "tun_cake_trace_written_total", "counter", "Trace events successfully written to the NDJSON sink.")
	promValue(w, "tun_cake_trace_written_total", tr.Written)
	metricHeader(w, "tun_cake_trace_write_errors_total", "counter", "Trace sink write and flush errors (WriteLine and Flush).")
	promValue(w, "tun_cake_trace_write_errors_total", tr.WriteErrors)
	metricHeader(w, "tun_cake_trace_rejected_total", "counter", "Trace events rejected after the tracer was closed.")
	promValue(w, "tun_cake_trace_rejected_total", tr.Rejected)
	metricHeader(w, "tun_cake_trace_segments_total", "counter", "Trace NDJSON segments created by the tracekit sink.")
	promValue(w, "tun_cake_trace_segments_total", tr.Segments)
	metricHeader(w, "tun_cake_trace_persist", "gauge", "Whether tracekit persistence is enabled (1=NDJSON sink, 0=memory only).")
	if tr.Persist {
		promValueF(w, "tun_cake_trace_persist", 1)
	} else {
		promValueF(w, "tun_cake_trace_persist", 0)
	}
	metricHeader(w, "tun_cake_trace_closed", "gauge", "Whether the tracekit tracer has been closed (1=closed).")
	if tr.Closed {
		promValueF(w, "tun_cake_trace_closed", 1)
	} else {
		promValueF(w, "tun_cake_trace_closed", 0)
	}
	metricHeader(w, "tun_cake_trace_segment_files", "gauge", "Tracekit NDJSON segment files currently present in the trace directory (0 in memory-only mode).")
	promValue(w, "tun_cake_trace_segment_files", uint64(tr.SegmentFiles))
	metricHeader(w, "tun_cake_trace_segment_bytes", "gauge", "Total bytes of tracekit NDJSON segment files currently present in the trace directory.")
	if tr.SegmentBytes < 0 {
		promValueF(w, "tun_cake_trace_segment_bytes", 0)
	} else {
		promValue(w, "tun_cake_trace_segment_bytes", uint64(tr.SegmentBytes))
	}
}

func divRatio(n, d uint64) float64 {
	if d == 0 {
		return 0
	}
	return float64(n) / float64(d)
}

// histogramQuantile returns the first bucket upper bound whose cumulative
// count covers q (0..1). It mirrors Prometheus histogram_quantile for the
// coarse integration alias: it does not interpolate inside a bucket.
func histogramQuantile(h stats.HistogramSnapshot, q float64) (time.Duration, bool) {
	if h.Count == 0 || len(h.Bounds) == 0 || len(h.Buckets) == 0 {
		return 0, false
	}
	if q <= 0 {
		return h.Bounds[0], true
	}
	if q > 1 {
		q = 1
	}
	target := uint64(math.Ceil(q * float64(h.Count)))
	for i, bound := range h.Bounds {
		if i >= len(h.Buckets) {
			break
		}
		if h.Buckets[i] >= target {
			return bound, true
		}
	}
	return h.Bounds[len(h.Bounds)-1], true
}

func writeHistogram(w io.Writer, name, help, extra string, h stats.HistogramSnapshot) {
	metricHeader(w, name, "histogram", help)
	for i, bound := range h.Bounds {
		if i >= len(h.Buckets) {
			break
		}
		labels := "le=" + promQuote(promFloat(bound.Seconds()))
		if extra != "" {
			labels = extra + "," + labels
		}
		fmt.Fprintf(w, "%s_bucket{%s} %s\n", name, labels, promFloat(float64(h.Buckets[i])))
	}
	infLabels := `le="+Inf"`
	if extra != "" {
		infLabels = extra + "," + infLabels
	}
	fmt.Fprintf(w, "%s_bucket{%s} %s\n", name, infLabels, promFloat(float64(h.Count)))
	metricSeries(w, name+"_sum", extra, promFloat(float64(h.SumNS)/float64(time.Second)))
	metricSeries(w, name+"_count", extra, promFloat(float64(h.Count)))
}

func metricSeries(w io.Writer, name, labels, value string) {
	if labels == "" {
		fmt.Fprintf(w, "%s %s\n", name, value)
		return
	}
	fmt.Fprintf(w, "%s{%s} %s\n", name, labels, value)
}

func metricHeader(w io.Writer, name, typ, help string) {
	fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s %s\n", name, help, name, typ)
}

func promValueF(w io.Writer, name string, v float64) {
	fmt.Fprintf(w, "%s %s\n", name, promFloat(v))
}

func promValue(w io.Writer, name string, values ...uint64) {
	var v float64
	switch len(values) {
	case 1:
		v = float64(values[0])
	case 2:
		total := values[0] + values[1]
		if total != 0 {
			v = float64(values[0]) / float64(total)
		}
	}
	fmt.Fprintf(w, "%s %s\n", name, promFloat(v))
}

func promFloat(v float64) string {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		return "0"
	}
	return strconv.FormatFloat(v, 'g', -1, 64)
}

func promQuote(s string) string {
	// Prometheus label values use Go-style escapes for backslash, quote and
	// newline. strconv.Quote also escapes non-ASCII, which remains valid.
	return strconv.Quote(s)
}

// TinSnapshot is re-exported so the metric table can name the row type without
// importing stats at every call site.
type TinSnapshot = stats.TinSnapshot
