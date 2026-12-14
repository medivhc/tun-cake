package netlink

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/testgen"
	tunTrace "github.com/medivhc/tun-cake/internal/trace"
	tk "medivhc/tracekit"
)

// DemoOptions controls the self-contained chain rehearsal.
type DemoOptions struct {
	Dir      string
	TraceID  string
	FaultHop string
}

// RunDemo starts contract doubles for the design-stage services, drives the
// real tun-cake engine and HTTP surface, verifies the chain, injects one fault,
// verifies detection and records a redispatch event.
//
// The demo is intentionally honest: only tun-cake is real. The other five hops
// are doubles because they are still design-only in their own repositories.
func RunDemo(ctx context.Context, opt DemoOptions) (DemoReport, error) {
	if opt.FaultHop == "" {
		opt.FaultHop = "quicktunnel"
	}
	if !knownHop(opt.FaultHop) {
		return DemoReport{}, fmt.Errorf("netlink: unknown fault hop %q", opt.FaultHop)
	}
	dir := opt.Dir
	if dir == "" {
		var err error
		dir, err = os.MkdirTemp("", "tun-cake-netlink-*")
		if err != nil {
			return DemoReport{}, fmt.Errorf("netlink: temp dir: %w", err)
		}
	} else if err := os.MkdirAll(dir, 0o755); err != nil {
		return DemoReport{}, fmt.Errorf("netlink: create dir %s: %w", dir, err)
	}
	traceID := strings.TrimSpace(opt.TraceID)
	if traceID == "" {
		traceID = randomTraceID()
	}
	id, err := parseTraceID(traceID)
	if err != nil {
		return DemoReport{}, err
	}
	if id == 0 {
		return DemoReport{}, fmt.Errorf("netlink: trace id must be non-zero")
	}

	doubles := map[string]*double{
		"quicktunnel": {name: "quicktunnel", version: "0.1.0-design", requests: 11, errors: 0, p99: 18.5},
		"certwarden":  {name: "certwarden", version: "0.4.0", requests: 7, errors: 0, p99: 42.0},
		"certmesh":    {name: "certmesh", version: "0.1.0-design", requests: 5, errors: 0, p99: 33.0},
		"logboat":     {name: "logboat", version: "0.1.0-design", requests: 9, errors: 0, p99: 12.0},
		"gopaste":     {name: "gopaste", version: "0.1.0-design", requests: 3, errors: 0, p99: 21.0},
	}
	for _, d := range doubles {
		d.healthy.Store(true)
	}

	var servers []*httptest.Server
	defer func() {
		for _, s := range servers {
			s.Close()
		}
	}()
	for _, name := range []string{"quicktunnel", "certwarden", "certmesh", "logboat", "gopaste"} {
		d := doubles[name]
		srv := httptest.NewServer(d.handler())
		servers = append(servers, srv)
		d.url = srv.URL
	}

	// tun-cake is the real hop: a real engine emits queue events and the real
	// control HTTP handler serves /healthz, /metrics, /version and /status.
	tunDir := traceDir(dir, "tun-cake")
	cfg := config.Default()
	cfg.Seed = 1
	cfg.MTU = 1500
	cfg.RateBits = 0 // unlimited: every synthetic packet is delivered
	cfg.Limit = 1024
	clk := clock.NewVirtualClock(0)
	tr, err := tk.Init(tk.Config{Capacity: 1024, Dir: tunDir, FlushInterval: 10 * time.Millisecond})
	if err != nil {
		return DemoReport{}, fmt.Errorf("netlink: init tun-cake trace: %w", err)
	}
	span := tunTrace.JoinSpan(tr, mustID(traceID), 0)
	tr.EmitSpan(span, tk.LevelInfo, "netlink.hop.start",
		tk.Str("chain_id", ChainI5), tk.Str("hop", ServiceTunCake), tk.Str("service", ServiceTunCake))
	eng, err := engine.New(cfg, clk, tunTrace.NewKitObserver(tr, span))
	if err != nil {
		_ = tr.Close()
		return DemoReport{}, fmt.Errorf("netlink: engine: %w", err)
	}
	flow := testgen.FlowSpec{
		Src: netip.MustParseAddr("10.77.0.1"), Dst: netip.MustParseAddr("10.77.0.2"),
		SPort: 40123, DPort: 443, Proto: 6,
	}
	for i := 0; i < 8; i++ {
		data := testgen.BuildIPv4(flow, 1200, i+1)
		b := &pkt.Buffer{Data: data, Len: len(data)}
		if _, err := eng.Enqueue(b, clk.Now()); err != nil {
			_ = tr.Close()
			return DemoReport{}, fmt.Errorf("netlink: enqueue demo packet: %w", err)
		}
		clk.Advance(2 * time.Millisecond)
	}
	for i := 0; i < 8; i++ {
		b, err := eng.Dequeue(clk.Now())
		if err != nil {
			_ = tr.Close()
			return DemoReport{}, fmt.Errorf("netlink: dequeue demo packet: %w", err)
		}
		if b != nil {
			b.Recycle()
		}
		clk.Advance(2 * time.Millisecond)
	}
	snap := eng.Snapshot()
	tr.EmitSpan(span, tk.LevelInfo, "netlink.hop.end",
		tk.Str("chain_id", ChainI5), tk.Str("hop", ServiceTunCake),
		tk.Uint("packets", snap.Global.Packets), tk.Uint("drops", snap.Global.Drops))
	tr.End(span)
	if err := tr.Close(); err != nil {
		return DemoReport{}, fmt.Errorf("netlink: flush tun-cake trace: %w", err)
	}

	pub := control.NewPublisher(cfg, "", "0.4.0", os.Getpid())
	pub.Publish(snap)
	tunSrv := httptest.NewServer(control.NewHTTPHandler(pub, "0.4.0"))
	servers = append(servers, tunSrv)

	// Emit one chain event per hop so the shared trace id is present in every
	// tracekit directory, then build the same registry a real deployment uses.
	for _, name := range []string{"quicktunnel", "certwarden", "certmesh", "gopaste"} {
		if err := appendTrace(traceDir(dir, name), traceID, "netlink.hop.end",
			tk.Str("chain_id", ChainI5), tk.Str("hop", name), tk.Str("double", "true")); err != nil {
			return DemoReport{}, err
		}
	}
	if err := appendTrace(traceDir(dir, "logboat"), traceID, "audit.chain",
		tk.Str("chain_id", ChainI5), tk.Str("hop", "logboat"), tk.Str("result", "observed")); err != nil {
		return DemoReport{}, err
	}

	reg := Registry{
		Chain:   ChainI5,
		TraceID: traceID,
		Hops: []Hop{
			{Name: "quicktunnel", Role: "tunnel", URL: doubles["quicktunnel"].url, TraceDir: traceDir(dir, "quicktunnel"), Required: true, Double: true},
			{Name: "tun-cake", Role: "shaper", URL: tunSrv.URL, TraceDir: tunDir, Required: true},
			{Name: "certwarden", Role: "public-ca", URL: doubles["certwarden"].url, TraceDir: traceDir(dir, "certwarden"), Required: true, Double: true},
			{Name: "certmesh", Role: "private-identity", URL: doubles["certmesh"].url, TraceDir: traceDir(dir, "certmesh"), Required: true, Double: true},
			{Name: "logboat", Role: "audit", URL: doubles["logboat"].url, TraceDir: traceDir(dir, "logboat"), Required: true, Double: true},
			{Name: "gopaste", Role: "share", URL: doubles["gopaste"].url, TraceDir: traceDir(dir, "gopaste"), Required: true, Double: true},
		},
	}
	NormalizeRegistry(&reg, dir)
	initial := Check(ctx, reg, &http.Client{Timeout: 3 * time.Second})

	// Inject one fault in the tunnel hop, record it in the audit hop, then
	// re-check. This is the platoon G-INT shape: detect -> locate -> redispatch.
	hop := opt.FaultHop
	if hop == "tun-cake" {
		// A real tun-cake fault is usually a config/startup error. For the demo
		// keep the real hop untouched and point the check at the tunnel
		// instead; document the substitution rather than breaking the engine.
		hop = "quicktunnel"
	}
	doubles[hop].healthy.Store(false)
	if err := appendTrace(traceDir(dir, "logboat"), traceID, "audit.fault",
		tk.Str("chain_id", ChainI5), tk.Str("hop", "logboat"), tk.Str("fault_hop", hop),
		tk.Str("fault", "healthz_503")); err != nil {
		return DemoReport{}, err
	}
	fault := Check(ctx, reg, &http.Client{Timeout: 3 * time.Second})
	detected := false
	for _, h := range fault.Hops {
		if h.Hop == hop && !h.OK {
			detected = true
			break
		}
	}
	redispatch := false
	if detected {
		if err := appendTrace(traceDir(dir, "logboat"), traceID, "netlink.redispatch",
			tk.Str("chain_id", ChainI5), tk.Str("hop", "logboat"), tk.Str("fault_hop", hop),
			tk.Str("action", "platoon.redispatch"), tk.Str("result", "queued"),
			tk.Str("mode", "simulated")); err != nil {
			return DemoReport{}, err
		}
		redispatch = true
	}

	return DemoReport{
		Chain:         ChainI5,
		TraceID:       traceID,
		Dir:           dir,
		RealTunCake:   true,
		Initial:       initial,
		FaultHop:      hop,
		Fault:         fault,
		FaultDetected: detected,
		Redispatch:    redispatch,
		Notes: []string{
			"tun-cake hop is real: engine queue events and control HTTP handler are exercised",
			"quicktunnel/certwarden/certmesh/logboat/gopaste are contract doubles because those repositories are design-only",
			"platoon G-INT re-dispatch is a simulated trace event; real watchtower-go injection remains BLOCKED",
		},
	}, nil
}

func mustID(s string) uint64 {
	id, _ := parseTraceID(s)
	return id
}

func knownHop(name string) bool {
	for _, h := range RequiredHops {
		if h == name {
			return true
		}
	}
	return false
}

func traceDir(root, hop string) string {
	return filepath.Join(root, "traces", hop)
}

func randomTraceID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("0x%x", uint64(time.Now().UnixNano()))
	}
	id := binary.BigEndian.Uint64(b[:])
	if id == 0 {
		id = uint64(time.Now().UnixNano())
	}
	return fmt.Sprintf("0x%x", id)
}

func appendTrace(dir, traceID, event string, fields ...tk.Field) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("netlink: create trace dir %s: %w", dir, err)
	}
	tr, err := tk.Init(tk.Config{Capacity: 64, Dir: dir, FlushInterval: 10 * time.Millisecond})
	if err != nil {
		return fmt.Errorf("netlink: init trace %s: %w", dir, err)
	}
	span := tunTrace.JoinSpan(tr, mustID(traceID), 0)
	tr.EmitSpan(span, tk.LevelInfo, event, fields...)
	tr.End(span)
	if err := tr.Close(); err != nil {
		return fmt.Errorf("netlink: flush trace %s: %w", dir, err)
	}
	return nil
}

// double is a minimal fleet service used only by RunDemo. It implements the
// four frozen routes from INTEGRATION.md and can be switched unhealthy to
// exercise fault detection.
type double struct {
	name      string
	version   string
	requests  float64
	errors    float64
	p99       float64
	url       string
	healthy   atomic.Bool
	startOnce sync.Once
	started   time.Time
}

func (d *double) handler() http.Handler {
	d.startOnce.Do(func() { d.started = time.Now() })
	mux := http.NewServeMux()
	health := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		body := map[string]any{
			"ok":      d.healthy.Load(),
			"status":  "ready",
			"uptime":  time.Since(d.started).Seconds(),
			"version": d.version,
			"service": d.name,
		}
		if !d.healthy.Load() {
			body["status"] = "fault-injected"
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		_ = json.NewEncoder(w).Encode(body)
	}
	mux.HandleFunc("/healthz", health)
	mux.HandleFunc("/health", health)
	mux.HandleFunc("/version", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"service": d.name, "version": d.version})
	})
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		fmt.Fprintf(w, "# HELP requests_total Requests handled by the hop.\n# TYPE requests_total counter\nrequests_total %g\n", d.requests)
		fmt.Fprintf(w, "# HELP errors_total Errors observed by the hop.\n# TYPE errors_total counter\nerrors_total %g\n", d.errors)
		fmt.Fprintf(w, "# HELP latency_ms_p99 p99 latency in milliseconds.\n# TYPE latency_ms_p99 gauge\nlatency_ms_p99 %g\n", d.p99)
	})
	return mux
}
