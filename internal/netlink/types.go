// Package netlink checks the W-I5 "network family bucket" chain contract.
//
// The chain is:
//
//	quicktunnel -> tun-cake -> certwarden/certmesh -> logboat -> gopaste
//
// tun-cake owns the shaper hop. This package does not reimplement the other
// services; it consumes their fleet surface (/healthz, /metrics, /version and a
// tracekit NDJSON directory) and verifies that one shared trace id appears at
// every hop. When a service is still design-only, the demo harness substitutes
// a contract double and the report says so explicitly.
package netlink

import "time"

// Chain and service identifiers are shared by the registry, CLI and docs.
const (
	ChainI5        = "i5-netlink"
	ServiceTunCake = "tun-cake"

	// Environment variables from platoon docs/INTEGRATION.md.
	EnvTraceID    = "PLTN_TRACE_ID"
	EnvParentSpan = "PLTN_PARENT_SPAN_ID"
	EnvChainID    = "PLTN_CHAIN_ID"
	EnvNode       = "PLTN_NODE"
	EnvRegistry   = "PLTN_NETLINK_REGISTRY"
)

// RequiredHops is the ordered chain required by the W-I5 acceptance record.
var RequiredHops = []string{
	"quicktunnel",
	"tun-cake",
	"certwarden",
	"certmesh",
	"logboat",
	"gopaste",
}

// Hop is one service in the chain. URLs are base URLs; HealthPath and
// MetricsPath default to the fleet contract. TraceDir is the tracekit NDJSON
// directory that must contain at least one event for the shared trace id.
type Hop struct {
	Name        string `json:"name"`
	Role        string `json:"role,omitempty"`
	URL         string `json:"url,omitempty"`
	HealthPath  string `json:"health_path,omitempty"`
	MetricsPath string `json:"metrics_path,omitempty"`
	TraceDir    string `json:"trace_dir,omitempty"`
	Required    bool   `json:"required"`

	// Double is true only for the demo harness contract doubles. A real
	// deployment must leave it false; the report surfaces the distinction.
	Double bool `json:"-"`
}

// Registry is the ordered chain description loaded from JSON or
// PLTN_NETLINK_REGISTRY.
type Registry struct {
	Chain        string `json:"chain"`
	TraceID      string `json:"trace_id,omitempty"`
	AllowPartial bool   `json:"allow_partial,omitempty"`
	Hops         []Hop  `json:"hops"`
}

// Result is one hop's observed state.
type Result struct {
	Hop             string   `json:"hop"`
	Role            string   `json:"role,omitempty"`
	URL             string   `json:"url,omitempty"`
	Required        bool     `json:"required"`
	OK              bool     `json:"ok"`
	HealthOK        bool     `json:"health_ok"`
	MetricsOK       bool     `json:"metrics_ok"`
	TraceOK         bool     `json:"trace_ok"`
	Double          bool     `json:"double,omitempty"`
	Status          string   `json:"status,omitempty"`
	Version         string   `json:"version,omitempty"`
	Uptime          float64  `json:"uptime"`
	RequestsTotal   float64  `json:"requests_total"`
	ErrorsTotal     float64  `json:"errors_total"`
	LatencyP99MS    float64  `json:"latency_ms_p99"`
	TraceEvents     int      `json:"trace_events"`
	TraceEventNames []string `json:"trace_event_names,omitempty"`
	Error           string   `json:"error,omitempty"`
}

// Report is the chain check result.
type Report struct {
	Chain      string    `json:"chain"`
	TraceID    string    `json:"trace_id"`
	Registry   string    `json:"registry,omitempty"`
	StartedAt  time.Time `json:"started_at"`
	DurationMS int64     `json:"duration_ms"`
	OK         bool      `json:"ok"`
	Hops       []Result  `json:"hops"`
	Failed     []string  `json:"failed,omitempty"`
}

// DemoReport describes the self-contained contract rehearsal. It is not a
// substitute for a real cross-service run; every double is listed in Notes.
type DemoReport struct {
	Chain         string   `json:"chain"`
	TraceID       string   `json:"trace_id"`
	Dir           string   `json:"dir"`
	RealTunCake   bool     `json:"real_tun_cake"`
	Initial       Report   `json:"initial"`
	FaultHop      string   `json:"fault_hop"`
	Fault         Report   `json:"fault"`
	FaultDetected bool     `json:"fault_detected"`
	Redispatch    bool     `json:"redispatch"`
	Notes         []string `json:"notes,omitempty"`
}
