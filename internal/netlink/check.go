package netlink

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const maxProbeBody = 4 << 20

// Check probes every hop in registry order and requires one shared trace id to
// appear in each hop's tracekit directory.
//
// Health and metrics are HTTP contracts; trace evidence is file-based because
// tracekit's NDJSON directory is the fleet convention (an HTTP trace endpoint
// is optional). A hop without a URL or without trace_dir is reported as failed
// rather than silently skipped.
func Check(ctx context.Context, reg Registry, client *http.Client) Report {
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	traceID := strings.TrimSpace(reg.TraceID)
	if traceID == "" {
		traceID = strings.TrimSpace(os.Getenv(EnvTraceID))
	}
	started := time.Now()
	report := Report{
		Chain:     reg.Chain,
		TraceID:   traceID,
		StartedAt: started,
		Hops:      make([]Result, 0, len(reg.Hops)),
	}
	for _, hop := range reg.Hops {
		res := probeHop(ctx, client, hop, traceID)
		report.Hops = append(report.Hops, res)
		if !res.OK && hop.Required {
			report.Failed = append(report.Failed, res.Hop)
		}
	}
	for _, name := range reg.MissingRequired() {
		report.Failed = append(report.Failed, name+"(missing)")
	}
	report.OK = len(report.Failed) == 0
	report.DurationMS = time.Since(started).Milliseconds()
	return report
}

func probeHop(ctx context.Context, client *http.Client, hop Hop, traceID string) Result {
	res := Result{
		Hop:      hop.Name,
		Role:     hop.Role,
		URL:      hop.URL,
		Required: hop.Required,
		Double:   hop.Double,
	}
	healthPath := hop.HealthPath
	if healthPath == "" {
		healthPath = "/healthz"
	}
	metricsPath := hop.MetricsPath
	if metricsPath == "" {
		metricsPath = "/metrics"
	}

	// Health and metrics are independent so a partial service still yields a
	// useful report instead of only the first error.
	if hop.URL != "" {
		body, code, err := httpGet(ctx, client, hop.URL+healthPath)
		if err != nil {
			res.Error = joinErr(res.Error, "health: "+err.Error())
		} else if code != http.StatusOK {
			res.Error = joinErr(res.Error, fmt.Sprintf("health: HTTP %d", code))
		} else if health, err := ParseHealth(body); err != nil {
			res.Error = joinErr(res.Error, "health: "+err.Error())
		} else {
			res.HealthOK = health.OK
			res.Status = health.Status
			res.Version = health.Version
			res.Uptime = health.Uptime
			if !health.OK {
				res.Error = joinErr(res.Error, "health: not ready ("+health.Status+")")
			}
		}

		body, code, err = httpGet(ctx, client, hop.URL+metricsPath)
		if err != nil {
			res.Error = joinErr(res.Error, "metrics: "+err.Error())
		} else if code != http.StatusOK {
			res.Error = joinErr(res.Error, fmt.Sprintf("metrics: HTTP %d", code))
		} else {
			metrics := ParseMetrics(body)
			var missing []string
			if v, ok := metrics.RequestsTotal(); ok {
				res.RequestsTotal = v
			} else {
				missing = append(missing, "requests_total")
			}
			if v, ok := metrics.ErrorsTotal(); ok {
				res.ErrorsTotal = v
			} else {
				missing = append(missing, "errors_total")
			}
			if v, ok := metrics.LatencyP99MS(); ok {
				res.LatencyP99MS = v
			} else {
				missing = append(missing, "latency_ms_p99")
			}
			if len(missing) == 0 {
				res.MetricsOK = true
			} else {
				res.Error = joinErr(res.Error, "metrics: missing "+strings.Join(missing, ","))
			}
		}
	} else {
		res.Error = joinErr(res.Error, "health: no url")
	}

	if hop.TraceDir != "" && traceID != "" {
		summary, err := ScanTrace(hop.TraceDir, traceID)
		if err != nil {
			res.Error = joinErr(res.Error, "trace: "+err.Error())
		} else {
			res.TraceEvents = summary.Events
			res.TraceEventNames = summary.Names
			res.TraceOK = summary.Events > 0
			if !res.TraceOK {
				res.Error = joinErr(res.Error, fmt.Sprintf("trace: no events for %s in %s", traceID, hop.TraceDir))
			}
		}
	} else if hop.TraceDir == "" {
		res.Error = joinErr(res.Error, "trace: no trace_dir")
	} else {
		res.Error = joinErr(res.Error, "trace: no trace id")
	}

	res.OK = res.HealthOK && res.MetricsOK && res.TraceOK
	return res
}

func httpGet(ctx context.Context, client *http.Client, url string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxProbeBody))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

func joinErr(old, next string) string {
	if old == "" {
		return next
	}
	return old + "; " + next
}
