// Package stats holds atomic counters and their point-in-time snapshots
// (design §3.3). Hot-path scheduling state never lives here; only counters.
package stats

import (
	"sync/atomic"
	"time"
)

// Counters are updated by the engine goroutine and read by the stats server.
type Counters struct {
	packets      atomic.Uint64
	bytes        atomic.Uint64
	drops        atomic.Uint64
	ecnMarks     atomic.Uint64
	overlimits   atomic.Uint64
	ackDrops     atomic.Uint64
	ackDropBytes atomic.Uint64
	blueDrops    atomic.Uint64
	bufferDrops  atomic.Uint64
	ingressDrops atomic.Uint64
	classifyHits atomic.Uint64
	classifyMiss atomic.Uint64

	connNew      atomic.Uint64
	connClosed   atomic.Uint64
	connAbnormal atomic.Uint64
}

// ConnectionSnapshot is the connection-table lifecycle view. The JSON field
// names match the event label values of tun_cake_connections_total, so the
// status API and the metrics exposition cannot drift apart.
type ConnectionSnapshot struct {
	New      uint64 `json:"new"`
	Closed   uint64 `json:"closed"`
	Abnormal uint64 `json:"abnormal"`
}

// CounterSnapshot is a plain-value copy of Counters. It deliberately avoids
// embedding atomic.Uint64 so snapshots can be returned by value and vetted for
// copylocks.
type CounterSnapshot struct {
	Packets        uint64 `json:"packets"`
	Bytes          uint64 `json:"bytes"`
	Drops          uint64 `json:"drops"`
	ECNMarks       uint64 `json:"ecn_marks"`
	Overlimits     uint64 `json:"overlimits"`
	AckDrops       uint64 `json:"ack_drops"`
	AckDropBytes   uint64 `json:"ack_drop_bytes"`
	BlueDrops      uint64 `json:"blue_drops"`
	BufferDrops    uint64 `json:"buffer_drops"`
	IngressDrops   uint64 `json:"ingress_drops"`
	ClassifyHits   uint64 `json:"classify_hits"`
	ClassifyMisses uint64 `json:"classify_misses"`
}

// Packet records one delivered packet.
func (c *Counters) Packet(nBytes int) {
	c.packets.Add(1)
	if nBytes > 0 {
		c.bytes.Add(uint64(nBytes))
	}
}

// Drop records one dropped packet.
func (c *Counters) Drop() { c.drops.Add(1) }

// ECNMark records one ECN mark.
func (c *Counters) ECNMark() { c.ecnMarks.Add(1) }

// Overlimit records one shaper overlimit event.
func (c *Counters) Overlimit() { c.overlimits.Add(1) }

// AckDrop records one ACK-filter drop. AckDropBytes records the wire bytes
// removed by the filter so the upstream saving can be reported directly.
func (c *Counters) AckDrop() { c.ackDrops.Add(1) }

// AckDropBytes records bytes removed by the ACK filter.
func (c *Counters) AckDropBytes(n int) {
	if n > 0 {
		c.ackDropBytes.Add(uint64(n))
	}
}

// BlueDrop records one BLUE-triggered drop.
func (c *Counters) BlueDrop() { c.blueDrops.Add(1) }

// BufferDrop records one buffer-limit drop.
func (c *Counters) BufferDrop() { c.bufferDrops.Add(1) }

// IngressDrop records one packet dropped because the ingress channel was full.
func (c *Counters) IngressDrop() { c.ingressDrops.Add(1) }

// ClassifyHit records a packet that reused an existing flow-table entry.
func (c *Counters) ClassifyHit() { c.classifyHits.Add(1) }

// ClassifyMiss records a packet that allocated a new flow-table entry.
func (c *Counters) ClassifyMiss() { c.classifyMiss.Add(1) }

// ConnectionNew records a new connection-table generation: a new row, a row
// reused after its predecessor closed, or returning traffic after an idle
// timeout on the same row.
func (c *Counters) ConnectionNew() { c.connNew.Add(1) }

// ConnectionClosed records a connection generation that ended cleanly: it
// aged out of the table or its row was reused while no packets were queued.
func (c *Counters) ConnectionClosed() { c.connClosed.Add(1) }

// ConnectionAbnormal records a connection generation whose row was displaced
// while packets were still queued (set-associative way collision).
func (c *Counters) ConnectionAbnormal() { c.connAbnormal.Add(1) }

// ConnectionSnapshot returns the connection lifecycle counters.
func (c *Counters) ConnectionSnapshot() ConnectionSnapshot {
	return ConnectionSnapshot{
		New:      c.connNew.Load(),
		Closed:   c.connClosed.Load(),
		Abnormal: c.connAbnormal.Load(),
	}
}

// Snapshot returns a consistent-enough copy of all counters.
func (c *Counters) Snapshot() CounterSnapshot {
	return CounterSnapshot{
		Packets:        c.packets.Load(),
		Bytes:          c.bytes.Load(),
		Drops:          c.drops.Load(),
		ECNMarks:       c.ecnMarks.Load(),
		Overlimits:     c.overlimits.Load(),
		AckDrops:       c.ackDrops.Load(),
		AckDropBytes:   c.ackDropBytes.Load(),
		BlueDrops:      c.blueDrops.Load(),
		BufferDrops:    c.bufferDrops.Load(),
		IngressDrops:   c.ingressDrops.Load(),
		ClassifyHits:   c.classifyHits.Load(),
		ClassifyMisses: c.classifyMiss.Load(),
	}
}

// FlowSnapshot is a per-flow (connection) view. Set is a numeric
// flowset.SetState to keep stats free of a flowset dependency; State is the
// stable string form used by the control API.
type FlowSnapshot struct {
	Tin          uint8  `json:"tin"`
	Hash         uint32 `json:"hash"`
	Set          uint8  `json:"set"`
	State        string `json:"state"`
	Active       bool   `json:"active"`
	QLen         int    `json:"qlen"`
	Backlog      int    `json:"backlog_bytes"`
	Deficit      int32  `json:"deficit"`
	Dropped      uint64 `json:"dropped"`
	ECNMarked    uint64 `json:"ecn_marked"`
	AckDropped   uint64 `json:"ack_drops"`
	AckDropBytes uint64 `json:"ack_drop_bytes"`
	Packets      uint64 `json:"packets"`
	Bytes        uint64 `json:"bytes"`
	FirstSeen    int64  `json:"first_seen_ns"`
	LastSeen     int64  `json:"last_seen_ns"`
	AgeNS        int64  `json:"age_ns"`
	IdleNS       int64  `json:"idle_ns"`
	Count        uint32 `json:"cobalt_count"`
	RecInvSqrt   uint32 `json:"rec_inv_sqrt"`
	Dropping     bool   `json:"dropping"`
	DropNext     int64  `json:"drop_next_ns"`
	PDrop        uint32 `json:"p_drop"`
	IPVersion    uint8  `json:"ip_version"`
	Proto        string `json:"proto"`
	Src          string `json:"src"`
	Dst          string `json:"dst"`
	SPort        uint16 `json:"sport,omitempty"`
	DPort        uint16 `json:"dport,omitempty"`
}

// TinSnapshot is a per-tin view.
type TinSnapshot struct {
	SentPackets    uint64            `json:"sent_packets"`
	SentBytes      uint64            `json:"sent_bytes"`
	Dropped        uint64            `json:"dropped"`
	ECNMarked      uint64            `json:"ecn_marked"`
	AckDrops       uint64            `json:"ack_drops"`
	AckDropBytes   uint64            `json:"ack_drop_bytes"`
	ClassifyHits   uint64            `json:"classify_hits"`
	ClassifyMisses uint64            `json:"classify_misses"`
	BacklogBytes   int               `json:"backlog_bytes"`
	QueuedPackets  int               `json:"queued_packets"`
	ActiveSparse   int               `json:"active_sparse"`
	ActiveBulk     int               `json:"active_bulk"`
	ActiveDecaying int               `json:"active_decaying"`
	AvgDelay       time.Duration     `json:"avg_delay_ns"`
	PeakDelay      time.Duration     `json:"peak_delay_ns"`
	BaseDelay      time.Duration     `json:"base_delay_ns"`
	RTT            HistogramSnapshot `json:"rtt_histogram"`
	FlowQuantum    uint16            `json:"flow_quantum"`
	TinQuantum     uint16            `json:"tin_quantum"`
	TinDeficit     int32             `json:"tin_deficit"`
	Target         time.Duration     `json:"target_ns"`
	Interval       time.Duration     `json:"interval_ns"`
}

// TunFrameSnapshot mirrors the TUN backend frame counters (W-10). It is a
// plain value type so stats does not need to import internal/tunio; the engine
// copies the device counters in before publishing.
type TunFrameSnapshot struct {
	RxPackets uint64 `json:"rx_packets"`
	RxBytes   uint64 `json:"rx_bytes"`
	TxPackets uint64 `json:"tx_packets"`
	TxBytes   uint64 `json:"tx_bytes"`
	RxErrors  uint64 `json:"rx_errors"`
	TxErrors  uint64 `json:"tx_errors"`
}

// Snapshot is the full engine view.
type Snapshot struct {
	Global            CounterSnapshot    `json:"global"`
	Connections       ConnectionSnapshot `json:"connections"`
	Tins              []TinSnapshot      `json:"tins"`
	Flows             []FlowSnapshot     `json:"flows,omitempty"`
	ActiveQueues      int                `json:"active_queues"`
	QueueDepthPackets int                `json:"queue_depth_packets"`
	QueueDepthBytes   int                `json:"queue_depth_bytes"`
	RTT               HistogramSnapshot  `json:"rtt_histogram"`
	TUN               TunFrameSnapshot   `json:"tun_frames"`
}

// Collector owns the global counters plus a mutable tin snapshot slice.
type Collector struct {
	Global Counters
	tins   []TinSnapshot
	active atomic.Int64
}

// NewCollector returns an empty collector.
func NewCollector() *Collector { return &Collector{} }

// SetTins replaces the tin snapshot slice (called after configuration).
func (c *Collector) SetTins(tins []TinSnapshot) { c.tins = tins }

// SetActiveQueues publishes the number of non-empty flows.
func (c *Collector) SetActiveQueues(n int) { c.active.Store(int64(n)) }

// Snapshot returns a copy safe to serialize.
func (c *Collector) Snapshot() Snapshot {
	tins := make([]TinSnapshot, len(c.tins))
	copy(tins, c.tins)
	return Snapshot{
		Global:       c.Global.Snapshot(),
		Connections:  c.Global.ConnectionSnapshot(),
		Tins:         tins,
		ActiveQueues: int(c.active.Load()),
	}
}
