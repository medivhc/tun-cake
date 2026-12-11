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
	blueDrops    atomic.Uint64
	bufferDrops  atomic.Uint64
	ingressDrops atomic.Uint64
}

// CounterSnapshot is a plain-value copy of Counters. It deliberately avoids
// embedding atomic.Uint64 so snapshots can be returned by value and vetted for
// copylocks.
type CounterSnapshot struct {
	Packets      uint64
	Bytes        uint64
	Drops        uint64
	ECNMarks     uint64
	Overlimits   uint64
	AckDrops     uint64
	BlueDrops    uint64
	BufferDrops  uint64
	IngressDrops uint64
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

// AckDrop records one ACK-filter drop.
func (c *Counters) AckDrop() { c.ackDrops.Add(1) }

// BlueDrop records one BLUE-triggered drop.
func (c *Counters) BlueDrop() { c.blueDrops.Add(1) }

// BufferDrop records one buffer-limit drop.
func (c *Counters) BufferDrop() { c.bufferDrops.Add(1) }

// IngressDrop records one packet dropped because the ingress channel was full.
func (c *Counters) IngressDrop() { c.ingressDrops.Add(1) }

// Snapshot returns a consistent-enough copy of all counters.
func (c *Counters) Snapshot() CounterSnapshot {
	return CounterSnapshot{
		Packets:      c.packets.Load(),
		Bytes:        c.bytes.Load(),
		Drops:        c.drops.Load(),
		ECNMarks:     c.ecnMarks.Load(),
		Overlimits:   c.overlimits.Load(),
		AckDrops:     c.ackDrops.Load(),
		BlueDrops:    c.blueDrops.Load(),
		BufferDrops:  c.bufferDrops.Load(),
		IngressDrops: c.ingressDrops.Load(),
	}
}

// FlowSnapshot is a per-flow view. Set is a numeric flowset.SetState to keep
// stats free of a flowset dependency.
type FlowSnapshot struct {
	Hash       uint32
	Set        uint8
	Deficit    int32
	Backlog    int
	QLen       int
	Dropped    uint64
	ECNMarked  uint64
	Count      uint32
	RecInvSqrt uint32
	Dropping   bool
	DropNext   int64 // clock.Timestamp in ns
	PDrop      uint32
}

// TinSnapshot is a per-tin view.
type TinSnapshot struct {
	SentPackets    uint64
	SentBytes      uint64
	Dropped        uint64
	ECNMarked      uint64
	AckDrops       uint64
	BacklogBytes   int
	ActiveSparse   int
	ActiveBulk     int
	ActiveDecaying int
	AvgDelay       time.Duration
	PeakDelay      time.Duration
	BaseDelay      time.Duration
	FlowQuantum    uint16
	TinQuantum     uint16
	TinDeficit     int32
	Target         time.Duration
	Interval       time.Duration
}

// Snapshot is the full engine view.
type Snapshot struct {
	Global       CounterSnapshot
	Tins         []TinSnapshot
	ActiveQueues int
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
		Tins:         tins,
		ActiveQueues: int(c.active.Load()),
	}
}
