// Package engine wires classification, flow tables, DRR++, the shaper and the
// AQM into the state machine described in design §10.
//
// W-02 provides the packet path and the final interfaces. W-12 wires Cobalt
// into dequeue; W-13 fills overflow and the shaper edge cases; W-15 fills
// Runner's deterministic harness.
package engine

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/medivhc/tun-cake/internal/aqm"
	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/drr"
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/shaper"
	"github.com/medivhc/tun-cake/internal/stats"
	"github.com/medivhc/tun-cake/internal/trace"
)

// ErrNotImplemented marks algorithm work owned by a later work item.
var ErrNotImplemented = errors.New("engine: not implemented")

// EnqueueResult reports what happened to one packet.
type EnqueueResult struct {
	Tin         uint8
	FlowHash    uint32
	Queued      bool
	Dropped     bool
	DroppedSelf bool
	Reason      aqm.DropReason
}

// PacketSource produces packets for Runner. ReadPacket fills b; io.EOF or
// ErrClosed terminates the reader.
type PacketSource interface {
	ReadPacket(b *pkt.Buffer) error
}

// PacketSink consumes delivered packets.
type PacketSink interface {
	WritePacket(b *pkt.Buffer) error
}

// Engine is the single-goroutine packet state machine.
type Engine struct {
	cfg        config.Config
	clk        clock.Clock
	classifier classify.Classifier
	table      *flowset.Table
	selector   drr.Selector
	shaper     shaper.Scheduler
	observer   trace.Observer
	stats      *stats.Collector

	qlen        int
	bufferUsed  int
	bufferLimit int

	rand *rand.Rand
}

// New validates cfg and builds an engine. observer may be nil.
func New(cfg config.Config, clk clock.Clock, observer trace.Observer) (*Engine, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if clk == nil {
		clk = clock.SystemClock{}
	}
	if observer == nil {
		observer = trace.Noop{}
	}

	tinCount := classify.TinCount(cfg.TinMode)
	if tinCount < 1 {
		tinCount = 1
	}
	rateBytes := cfg.RateBytes()
	global := shaper.NewRate(rateBytes)
	mtu := cfg.MTU
	if mtu <= 0 {
		mtu = 1500
	}
	params := aqm.Params{}
	params.Configure(rateBytes, mtu, clock.Timestamp(cfg.Target), clock.Timestamp(cfg.Interval))
	params.ECN = cfg.ECN

	flowQuantum := uint16(flowset.DefaultFlowQuantum)
	if rateBytes > 0 {
		q := rateBytes >> 12
		if q < 300 {
			q = 300
		}
		if q > flowset.DefaultFlowQuantum {
			q = flowset.DefaultFlowQuantum
		}
		flowQuantum = uint16(q)
	}

	tinCfgs := make([]flowset.TinConfig, tinCount)
	for i := range tinCfgs {
		tinCfgs[i] = flowset.TinConfig{
			FlowQuantum: flowQuantum,
			TinQuantum:  65535,
			TinRate:     global,
			CParams:     params,
		}
		if cfg.TinMode == config.TinDiffserv4 {
			// CAKE: rate, rate>>4, rate>>1, rate>>2 by tin index.
			div := [...]uint{0, 4, 1, 2}[i&3]
			if i == 0 {
				tinCfgs[i].TinRate = global
			} else if rateBytes > 0 {
				tinCfgs[i].TinRate = shaper.NewRate(rateBytes >> div)
			}
		}
	}

	seed := int64(cfg.Seed)
	if seed == 0 {
		seed = 1
	}
	e := &Engine{
		cfg:         cfg,
		clk:         clk,
		classifier:  classify.New(cfg),
		table:       flowset.New(tinCount, tinCfgs, clk),
		shaper:      shaper.Scheduler{Global: global},
		observer:    observer,
		stats:       stats.NewCollector(),
		bufferLimit: computeBufferLimit(rateBytes, cfg.Interval, cfg.Limit, mtu),
		rand:        rand.New(rand.NewSource(seed)),
	}
	e.publishTinSnapshot()
	return e, nil
}

// Config returns the active configuration.
func (e *Engine) Config() config.Config { return e.cfg }

// BufferLimit returns the current byte limit derived from rate/interval.
func (e *Engine) BufferLimit() int { return e.bufferLimit }

// Table returns the flow table (tests and stats).
func (e *Engine) Table() *flowset.Table { return e.table }

// Stats returns the collector (read-only use from the engine goroutine).
func (e *Engine) Stats() *stats.Collector { return e.stats }

// QueueLen returns the number of packets currently queued (excluding those
// already dropped by the AQM inside Dequeue). Harnesses use it to tell "queue
// empty" apart from "AQM dropped everything this call".
func (e *Engine) QueueLen() int { return e.qlen }

// Enqueue classifies and queues one packet.
func (e *Engine) Enqueue(b *pkt.Buffer, now clock.Timestamp) (EnqueueResult, error) {
	if b == nil {
		return EnqueueResult{}, fmt.Errorf("engine: nil buffer")
	}
	res, err := e.classifier.Classify(b)
	if err != nil {
		e.stats.Global.Drop()
		return EnqueueResult{Dropped: true, Reason: aqm.ReasonNone}, err
	}
	tin := e.table.Tin(res.Tin)
	if tin == nil {
		e.stats.Global.Drop()
		return EnqueueResult{Tin: res.Tin, FlowHash: res.FlowHash, Dropped: true}, fmt.Errorf("engine: tin %d out of range", res.Tin)
	}

	// Freshness rules from cake_enqueue (design §10.2).
	if tin.TinBacklog == 0 && tin.TimeNextPacket < now {
		tin.TimeNextPacket = now
	}
	if e.qlen == 0 {
		if e.shaper.TimeNextPacket < now {
			e.shaper.TimeNextPacket = now
			e.shaper.FailsafeNextPacket = now
		} else if e.shaper.TimeNextPacket > now && e.shaper.FailsafeNextPacket > now {
			e.stats.Global.Overlimit()
		}
	}

	b.EnqueueTS = now
	b.AdjustedLen = e.adjustedLen(b.Len)
	f, created := e.table.LookupOrCreate(res.Tin, res)
	if f == nil {
		e.stats.Global.Drop()
		return EnqueueResult{Tin: res.Tin, FlowHash: res.FlowHash, Dropped: true}, fmt.Errorf("engine: no flow")
	}
	if created {
		e.stats.Global.ClassifyMiss()
		tin.ClassifyMisses++
	} else {
		e.stats.Global.ClassifyHit()
		tin.ClassifyHits++
	}
	tin.Enqueue(f, b, now)
	e.qlen++
	e.bufferUsed += b.Len

	e.observer.OnEvent(trace.Event{
		Kind: trace.EvEnqueue, At: now, Len: b.Len,
		FlowHash: res.FlowHash, Tin: res.Tin, Deficit: f.Deficit,
	})
	return EnqueueResult{Tin: res.Tin, FlowHash: res.FlowHash, Queued: true}, nil
}

// Dequeue returns the next due packet, or (nil, nil) when the shaper is not due
// or the queue is empty.
func (e *Engine) Dequeue(now clock.Timestamp) (*pkt.Buffer, error) {
	if e.qlen == 0 {
		return nil, nil
	}
	if e.shaper.Global.BytesPerSec != 0 &&
		e.shaper.TimeNextPacket > now && e.shaper.FailsafeNextPacket > now {
		return nil, nil
	}

	tin, tinIdx, ok := e.selector.SelectTin(e.table.Tins, e.shaper.Global.BytesPerSec != 0)
	if !ok {
		return nil, nil
	}
	f, ok := e.selector.SelectFlow(tin, true)
	if !ok {
		return nil, nil
	}
	b := tin.DequeueHead(f)
	if b == nil {
		e.queueEmpty(tin, f, now)
		return nil, nil
	}

	// Retrieve packets via the AQM. Drops happen here, never on enqueue
	// (design §14.1). The last packet of a flow is delivered even when
	// ShouldDrop says drop; it may still be ECN-marked.
	const maxAQMDropsPerDequeue = 256
	for drops := 0; ; drops++ {
		action, reason := f.Cvars.ShouldDrop(tin.CParams, now, b.EnqueueTS, 0, b.CanMarkECN(), e.rand)
		if action == aqm.ActionMark {
			if b.SetCE() {
				e.stats.Global.ECNMark()
				f.ECNMarked++
				tin.ECNMarked++
				e.observer.OnEvent(trace.Event{
					Kind: trace.EvMark, At: now, Len: b.Len,
					FlowHash: f.Hash, Tin: uint8(tinIdx), Sojourn: now - b.EnqueueTS,
				})
				break
			}
			// CanMarkECN said yes, so this is defensive only.
			action = aqm.ActionDrop
			reason = aqm.ReasonCongested
		}
		if action != aqm.ActionDrop || f.Head() == nil || drops >= maxAQMDropsPerDequeue {
			break
		}

		e.stats.Global.Drop()
		if reason == aqm.ReasonBlue {
			e.stats.Global.BlueDrop()
		}
		f.Dropped++
		tin.Dropped++
		e.qlen--
		e.bufferUsed -= b.Len
		if e.bufferUsed < 0 {
			e.bufferUsed = 0
		}
		e.observer.OnEvent(trace.Event{
			Kind: trace.EvDrop, At: now, Len: b.Len,
			FlowHash: f.Hash, Tin: uint8(tinIdx), Reason: reason,
			Sojourn: now - b.EnqueueTS,
		})

		b = tin.DequeueHead(f)
		if b == nil {
			e.queueEmpty(tin, f, now)
			return nil, nil
		}
	}

	e.shaper.Advance(tin, b.AdjustedLen, now, false)
	e.selector.Charge(tin, f, b.AdjustedLen)
	e.qlen--
	e.bufferUsed -= b.Len
	if e.bufferUsed < 0 {
		e.bufferUsed = 0
	}
	e.stats.Global.Packet(b.Len)
	tin.SentPackets++
	tin.SentBytes += uint64(b.Len)
	e.observer.OnEvent(trace.Event{
		Kind: trace.EvDeliver, At: now, Len: b.Len,
		FlowHash: f.Hash, Tin: uint8(tinIdx), Sojourn: now - b.EnqueueTS, Deficit: f.Deficit,
	})
	if f.QLen == 0 {
		e.queueEmpty(tin, f, now)
	}
	return b, nil
}

// queueEmpty updates Cobalt's BLUE state when a flow has no packets left and
// retires the flow from the DRR rotation. Decaying-flow rotation is W-13; the
// Cvars state itself is already preserved for a returning flow.
func (e *Engine) queueEmpty(tin *flowset.Tin, f *flowset.Flow, now clock.Timestamp) {
	blueQuiet := f.Cvars.QueueEmpty(tin.CParams, now)
	if blueQuiet && tin.UnresponsiveCount > 0 {
		tin.UnresponsiveCount--
	}
	cvarsActive := f.Cvars.PDrop != 0 || f.Cvars.Count != 0 || now < f.Cvars.DropNext
	tin.OnFlowEmpty(f, !cvarsActive)
	e.observer.OnEvent(trace.Event{
		Kind: trace.EvQueueEmpty, At: now, FlowHash: f.Hash,
	})
}

// NextDeadline returns when Runner should call Dequeue again.
func (e *Engine) NextDeadline(now clock.Timestamp) (clock.Timestamp, bool) {
	if e.qlen == 0 {
		return now, false
	}
	return e.shaper.NextDeadline(now, e.qlen)
}

// Snapshot returns counters plus per-tin and per-flow views. It is safe to call
// from the engine goroutine; the control plane publishes the result.
func (e *Engine) Snapshot() stats.Snapshot { return e.SnapshotAt(e.clk.Now()) }

// SnapshotAt is Snapshot with an explicit timestamp, so the Runner can reuse
// the loop's clock reading (deterministic tests use the virtual clock).
func (e *Engine) SnapshotAt(now clock.Timestamp) stats.Snapshot {
	s := e.stats.Snapshot()
	if len(s.Tins) != len(e.table.Tins) {
		s.Tins = make([]stats.TinSnapshot, len(e.table.Tins))
	}
	for i, t := range e.table.Tins {
		if t == nil {
			continue
		}
		s.Tins[i].BacklogBytes = t.TinBacklog
		s.Tins[i].SentPackets = t.SentPackets
		s.Tins[i].SentBytes = t.SentBytes
		s.Tins[i].Dropped = t.Dropped
		s.Tins[i].ECNMarked = t.ECNMarked
		s.Tins[i].ClassifyHits = t.ClassifyHits
		s.Tins[i].ClassifyMisses = t.ClassifyMisses
		s.Tins[i].ActiveSparse = t.SparseCount
		s.Tins[i].ActiveBulk = t.BulkCount
		s.Tins[i].ActiveDecaying = t.DecayingCount
		s.Tins[i].FlowQuantum = t.FlowQuantum
		s.Tins[i].TinQuantum = t.TinQuantum
		s.Tins[i].TinDeficit = t.TinDeficit
		s.Tins[i].Target = time.Duration(t.CParams.Target)
		s.Tins[i].Interval = time.Duration(t.CParams.Interval)
	}
	s.Flows = e.flowSnapshots(now)
	active := 0
	for i := range s.Flows {
		if s.Flows[i].Active {
			active++
		}
	}
	s.ActiveQueues = active
	return s
}

// flowSnapshots walks the set-associative table and returns active flows plus
// recently idle ones. Idle entries are retained until their slot is reused or
// ConnTimeout expires, which turns the queue table into a lightweight
// connection table without a second hot-path map.
func (e *Engine) flowSnapshots(now clock.Timestamp) []stats.FlowSnapshot {
	retention := clock.Timestamp(e.cfg.ConnTimeout)
	out := make([]stats.FlowSnapshot, 0, 64)
	for ti, tin := range e.table.Tins {
		if tin == nil {
			continue
		}
		for i := range tin.Flows {
			f := &tin.Flows[i]
			if f.Packets == 0 {
				continue
			}
			active := f.QLen > 0 || f.Set != flowset.SetNone
			idle := now - f.LastSeen
			if idle < 0 {
				idle = 0
			}
			if !active && (retention <= 0 || idle > retention) {
				continue
			}
			out = append(out, flowSnapshot(uint8(ti), f, now, idle, active))
		}
	}
	return out
}

func flowSnapshot(tin uint8, f *flowset.Flow, now, idle clock.Timestamp, active bool) stats.FlowSnapshot {
	s := stats.FlowSnapshot{
		Tin:        tin,
		Hash:       f.Hash,
		Set:        uint8(f.Set),
		State:      flowSetName(f.Set),
		Active:     active,
		QLen:       f.QLen,
		Backlog:    f.Backlog,
		Deficit:    f.Deficit,
		Dropped:    f.Dropped,
		ECNMarked:  f.ECNMarked,
		Packets:    f.Packets,
		Bytes:      f.Bytes,
		FirstSeen:  int64(f.FirstSeen),
		LastSeen:   int64(f.LastSeen),
		IdleNS:     int64(idle),
		Count:      f.Cvars.Count,
		RecInvSqrt: f.Cvars.RecInvSqrt,
		Dropping:   f.Cvars.Dropping,
		DropNext:   int64(f.Cvars.DropNext),
		PDrop:      f.Cvars.PDrop,
		IPVersion:  f.IPVersion,
		Proto:      protoName(f.Proto),
	}
	if f.FirstSeen != 0 && now > f.FirstSeen {
		s.AgeNS = int64(now - f.FirstSeen)
	}
	if f.Src.IsValid() {
		s.Src = f.Src.String()
	}
	if f.Dst.IsValid() {
		s.Dst = f.Dst.String()
	}
	if f.HasPorts {
		s.SPort = f.SPort
		s.DPort = f.DPort
	}
	return s
}

func flowSetName(s flowset.SetState) string {
	switch s {
	case flowset.SetSparse:
		return "sparse"
	case flowset.SetSparseWait:
		return "sparse_wait"
	case flowset.SetBulk:
		return "bulk"
	case flowset.SetDecaying:
		return "decaying"
	default:
		return "idle"
	}
}

func protoName(p uint8) string {
	switch p {
	case 0:
		return ""
	case 1:
		return "icmp"
	case 6:
		return "tcp"
	case 17:
		return "udp"
	case 58:
		return "icmpv6"
	default:
		return fmt.Sprintf("%d", p)
	}
}

// Reconfigure applies rate/target/interval changes without dropping packets.
// W-13 may need to re-clamp shaper timestamps; W-02 rebuilds derived values.
func (e *Engine) Reconfigure(cfg config.Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	e.cfg = cfg
	rateBytes := cfg.RateBytes()
	e.shaper.Global = shaper.NewRate(rateBytes)
	mtu := cfg.MTU
	if mtu <= 0 {
		mtu = 1500
	}
	params := aqm.Params{}
	params.Configure(rateBytes, mtu, clock.Timestamp(cfg.Target), clock.Timestamp(cfg.Interval))
	params.ECN = cfg.ECN
	for _, t := range e.table.Tins {
		t.CParams = params
	}
	e.bufferLimit = computeBufferLimit(rateBytes, cfg.Interval, cfg.Limit, mtu)
	return nil
}

// Drain removes all queued packets, ignoring the shaper. It is used on shutdown
// and by tests.
func (e *Engine) Drain() []*pkt.Buffer {
	out := make([]*pkt.Buffer, 0, e.qlen)
	now := e.clk.Now()
	for e.qlen > 0 {
		b, err := e.Dequeue(now)
		if err != nil || b == nil {
			break
		}
		out = append(out, b)
	}
	return out
}

func (e *Engine) adjustedLen(n int) int {
	a := n + int(e.cfg.Overhead)
	if a < int(e.cfg.MPU) {
		a = int(e.cfg.MPU)
	}
	if a < 0 {
		a = 0
	}
	switch e.cfg.ATMMode {
	case config.ATMATM:
		a = ((a + 47) / 48) * 53
	case config.ATMPTM:
		a += (a + 63) / 64
	}
	return a
}

func (e *Engine) publishTinSnapshot() {
	tins := make([]stats.TinSnapshot, len(e.table.Tins))
	e.stats.SetTins(tins)
}

func computeBufferLimit(rateBytes uint64, interval time.Duration, limit, mtu int) int {
	// Kernel: t = rate_Bps * interval_us; do_div(t, 250000); max(t, 4MiB).
	intervalUS := uint64(interval / time.Microsecond)
	t := rateBytes * intervalUS / 250000
	const fourMiB = 4 << 20
	if t < fourMiB {
		t = fourMiB
	}
	if maxByLimit := uint64(limit) * uint64(mtu); maxByLimit > 0 && t > maxByLimit {
		t = maxByLimit
	}
	if t > uint64(^uint(0)>>1) {
		return int(^uint(0) >> 1)
	}
	return int(t)
}
