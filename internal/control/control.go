// Package control implements the local Unix-socket control plane used by
// `tun-cake status` and `tun-cake flows`. The engine publishes immutable
// snapshots from its own goroutine; the server only reads the latest published
// snapshot, so queries never race with the packet path or block it.
package control

import (
	"sync/atomic"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/stats"
)

// DefaultSocketPath is shared by the daemon and the query subcommands.
const DefaultSocketPath = "./out/tun-cake.sock"

// ConfigView is the stable subset of configuration exposed over the control
// API. It intentionally mirrors the user-facing CLI names.
type ConfigView struct {
	Tun             string `json:"tun"`
	MTU             int    `json:"mtu"`
	RateBits        uint64 `json:"rate_bits"`
	FlowMode        string `json:"flow_mode"`
	TinMode         string `json:"tin_mode"`
	IntervalNS      int64  `json:"interval_ns"`
	TargetNS        int64  `json:"target_ns"`
	RTTAuto         bool   `json:"rtt_auto"`
	ECN             bool   `json:"ecn"`
	Wash            bool   `json:"wash"`
	Limit           int    `json:"limit"`
	ConnTimeoutNS   int64  `json:"conn_timeout_ns"`
	StatsIntervalNS int64  `json:"stats_interval_ns"`
}

// Status is the aggregate daemon view returned by `status`. Connection rows
// are deliberately not embedded here: `flows` has filtering/limits and can be
// much larger than a summary. The full snapshot stays behind the publisher for
// the flows query.
type Status struct {
	Version           string                   `json:"version"`
	PID               int                      `json:"pid"`
	StartedAt         time.Time                `json:"started_at"`
	UptimeNS          int64                    `json:"uptime_ns"`
	Socket            string                   `json:"socket,omitempty"`
	SnapshotAt        time.Time                `json:"snapshot_at"`
	Config            ConfigView               `json:"config"`
	Global            stats.CounterSnapshot    `json:"global"`
	Connections       stats.ConnectionSnapshot `json:"connections"`
	Tins              []stats.TinSnapshot      `json:"tins"`
	ActiveQueues      int                      `json:"active_queues"`
	QueueDepthPackets int                      `json:"queue_depth_packets"`
	QueueDepthBytes   int                      `json:"queue_depth_bytes"`
	RTT               stats.HistogramSnapshot  `json:"rtt_histogram"`
	TUN               stats.TunFrameSnapshot   `json:"tun_frames"`
	FlowCount         int                      `json:"flow_count"`
	ActiveFlows       int                      `json:"active_flows"`
	ClassifyHitRate   float64                  `json:"classify_hit_rate"`
	Trace             TraceStatus              `json:"trace"`
	flows             []stats.FlowSnapshot
}

// Request is the single JSON line sent by the CLI.
type Request struct {
	Op     string     `json:"op"`
	Filter FlowFilter `json:"filter,omitempty"`
	Limit  int        `json:"limit,omitempty"`
	Sort   string     `json:"sort,omitempty"`
}

// FlowFilter selects rows from the connection table. Tin < 0 means all tins
// (the CLI always sends -1 when the flag is omitted).
type FlowFilter struct {
	Tin        int     `json:"tin"`
	Hash       *uint32 `json:"hash,omitempty"`
	State      string  `json:"state,omitempty"`
	ActiveOnly bool    `json:"active_only,omitempty"`
	MinQLen    int     `json:"min_qlen,omitempty"`
}

// FlowResult is the reply to a flows query.
type FlowResult struct {
	Total int                  `json:"total"`
	Shown int                  `json:"shown"`
	Flows []stats.FlowSnapshot `json:"flows"`
}

// Response wraps both reply types.
type Response struct {
	OK     bool        `json:"ok"`
	Error  string      `json:"error,omitempty"`
	Status *Status     `json:"status,omitempty"`
	Flows  *FlowResult `json:"flows,omitempty"`
}

// Supported sort keys.
const (
	SortQLen    = "qlen"
	SortBacklog = "backlog"
	SortDrops   = "drops"
	SortBytes   = "bytes"
	SortIdle    = "idle"
	SortHash    = "hash"
	SortTin     = "tin"
)

// Publisher owns the latest immutable snapshot. Publish is called from the
// engine goroutine; Status is called from control-server goroutines.
type Publisher struct {
	cfg     config.Config
	version string
	pid     int
	started time.Time
	socket  string
	current atomic.Pointer[Status]
	trace   atomic.Pointer[traceProvider]
}

type traceProvider struct {
	fn func() TraceStatus
}

// SetTraceProvider installs fn as the source of trace cache counters sampled
// when a snapshot is published. Passing nil clears the provider and publishes a
// zero TraceStatus. Call it before the first publish; it is safe to call
// concurrently with publishes.
func (p *Publisher) SetTraceProvider(fn func() TraceStatus) {
	if p == nil {
		return
	}
	if fn == nil {
		p.trace.Store(nil)
		return
	}
	p.trace.Store(&traceProvider{fn: fn})
}

// NewPublisher returns a publisher for one daemon process.
func NewPublisher(cfg config.Config, socket, version string, pid int) *Publisher {
	return &Publisher{
		cfg:     cfg,
		version: version,
		pid:     pid,
		started: time.Now(),
		socket:  socket,
	}
}

// Publish stores a snapshot using the current wall clock.
func (p *Publisher) Publish(s stats.Snapshot) { p.PublishAt(s, time.Now()) }

// PublishAt is Publish with an explicit wall-clock timestamp for deterministic
// tests. The engine keeps its own monotonic clock; this timestamp is only used
// for uptime/snapshot display.
func (p *Publisher) PublishAt(s stats.Snapshot, now time.Time) {
	if p == nil {
		return
	}
	if s.Tins != nil {
		s.Tins = append([]stats.TinSnapshot(nil), s.Tins...)
	}
	if s.Flows != nil {
		s.Flows = append([]stats.FlowSnapshot(nil), s.Flows...)
	}
	active := 0
	for i := range s.Flows {
		if s.Flows[i].Active {
			active++
		}
	}
	var trace TraceStatus
	if provider := p.trace.Load(); provider != nil && provider.fn != nil {
		trace = provider.fn()
	}
	st := &Status{
		Version:           p.version,
		PID:               p.pid,
		StartedAt:         p.started,
		UptimeNS:          now.Sub(p.started).Nanoseconds(),
		Socket:            p.socket,
		SnapshotAt:        now,
		Config:            configView(p.cfg),
		Global:            s.Global,
		Connections:       s.Connections,
		Tins:              s.Tins,
		ActiveQueues:      s.ActiveQueues,
		QueueDepthPackets: s.QueueDepthPackets,
		QueueDepthBytes:   s.QueueDepthBytes,
		RTT:               s.RTT,
		TUN:               s.TUN,
		FlowCount:         len(s.Flows),
		ActiveFlows:       active,
		ClassifyHitRate:   hitRate(s.Global),
		Trace:             trace,
		flows:             s.Flows,
	}
	p.current.Store(st)
}

// Status returns the most recently published snapshot, or nil before the
// first publish.
func (p *Publisher) Status() *Status {
	if p == nil {
		return nil
	}
	return p.current.Load()
}

func configView(cfg config.Config) ConfigView {
	return ConfigView{
		Tun:             cfg.TunName,
		MTU:             cfg.MTU,
		RateBits:        cfg.RateBits,
		FlowMode:        cfg.FlowMode.String(),
		TinMode:         cfg.TinMode.String(),
		IntervalNS:      cfg.Interval.Nanoseconds(),
		TargetNS:        cfg.Target.Nanoseconds(),
		RTTAuto:         cfg.RTTAuto,
		ECN:             cfg.ECN,
		Wash:            cfg.Wash,
		Limit:           cfg.Limit,
		ConnTimeoutNS:   cfg.ConnTimeout.Nanoseconds(),
		StatsIntervalNS: cfg.StatsInterval.Nanoseconds(),
	}
}

func hitRate(c stats.CounterSnapshot) float64 {
	total := c.ClassifyHits + c.ClassifyMisses
	if total == 0 {
		return 0
	}
	return float64(c.ClassifyHits) * 100 / float64(total)
}
