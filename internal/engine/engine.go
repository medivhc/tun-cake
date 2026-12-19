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

	"github.com/medivhc/tun-cake/internal/ackfilter"
	"github.com/medivhc/tun-cake/internal/aqm"
	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/drr"
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/overflow"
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
	cfg         config.Config
	clk         clock.Clock
	classifier  classify.Classifier
	table       *flowset.Table
	selector    drr.Selector
	shaper      shaper.Scheduler
	observer    trace.Observer
	connScratch trace.ConnInfo // reused ConnInfo for caller-synchronous events
	stats       *stats.Collector
	ackFilter   ackfilter.Filter
	overflow    overflow.Heap

	qlen        int
	bufferUsed  int
	bufferLimit int

	rttHist []stats.Histogram
	rttMax  []time.Duration
	rttEst  []aqm.RTTEstimator
	baseAQM []aqm.Params

	rand *rand.Rand
}

// rttAdaptEvery is the number of delivered packets between adaptive target
// updates. It is small enough to react inside a burst and large enough that
// the EWMA has seen several samples.
const rttAdaptEvery = 32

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
	mtu := effectiveMTU(cfg.MTU)
	tinCfgs := deriveTinConfigs(cfg, tinCount, global, mtu)

	seed := int64(cfg.Seed)
	if seed == 0 {
		seed = 1
	}
	rttHist := make([]stats.Histogram, tinCount)
	for i := range rttHist {
		rttHist[i] = stats.NewRTTHistogram()
	}
	rttEst := make([]aqm.RTTEstimator, tinCount)
	baseAQM := make([]aqm.Params, tinCount)
	for i := range baseAQM {
		if i < len(tinCfgs) {
			baseAQM[i] = tinCfgs[i].CParams
		}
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
		rttHist:     rttHist,
		rttMax:      make([]time.Duration, tinCount),
		rttEst:      rttEst,
		baseAQM:     baseAQM,
		rand:        rand.New(rand.NewSource(seed)),
	}
	e.overflow.Start(e.table.Tins)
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
	f, lookup := e.table.LookupOrCreateWithOutcome(res.Tin, res)
	if f == nil {
		e.stats.Global.Drop()
		return EnqueueResult{Tin: res.Tin, FlowHash: res.FlowHash, Dropped: true}, fmt.Errorf("engine: no flow")
	}
	if lookup.Created {
		e.stats.Global.ClassifyMiss()
		tin.ClassifyMisses++
	} else {
		e.stats.Global.ClassifyHit()
		tin.ClassifyHits++
	}
	e.accountConnectionLookup(f, lookup, now)
	tin.Enqueue(f, b, now)
	e.accountQueued(b.Len)
	e.overflow.Update(res.Tin, f.Index)

	// ACK filter runs after the trigger packet is queued (design §9.2) and
	// before any overflow/limit decision. The victim's backlog was already
	// accounted, so it must be refunded here.
	if e.cfg.ACKFilter != config.ACKNone {
		if victim := e.ackFilter.OnEnqueue(f, e.cfg.ACKFilter); victim != nil {
			e.recordAckDrop(tin, f, victim, res.Tin, now)
			e.overflow.Update(res.Tin, f.Index)
		}
	}

	// Enforce the byte/queue limits from the enqueue path (design §10.2).
	// Without this, sustained overload grows the flow FIFOs without bound and
	// the process RSS follows the backlog. Drops go through the longest-queue
	// heap, matching CAKE's buffer-limit behaviour.
	droppedSelf := e.trimBuffer(now, b)

	if lookup.Created && e.wantsConn() {
		e.emitWithConn(trace.Event{
			Kind: trace.EvFlowNew, At: now, FlowHash: res.FlowHash,
			Tin: res.Tin,
		}, f, "sparse")
	}
	e.observer.OnEvent(trace.Event{
		Kind: trace.EvEnqueue, At: now, Len: b.Len,
		FlowHash: res.FlowHash, Tin: res.Tin, Deficit: f.Deficit,
	})
	out := EnqueueResult{Tin: res.Tin, FlowHash: res.FlowHash, Queued: !droppedSelf}
	if droppedSelf {
		out.Dropped = true
		out.DroppedSelf = true
		out.Reason = aqm.ReasonBuffer
	}
	return out, nil
}

// accountConnectionLookup updates the connection lifecycle counters without
// adding a second hot-path map. A row reuse ends the previous generation
// (cleanly or abnormally), and returning traffic after an idle timeout opens a
// new generation on the same row.
func (e *Engine) accountConnectionLookup(f *flowset.Flow, lookup flowset.LookupOutcome, now clock.Timestamp) {
	if lookup.Displaced {
		switch {
		case lookup.Closed:
			// The previous generation was already counted when it aged out.
		case lookup.Active:
			e.stats.Global.ConnectionAbnormal()
		default:
			e.stats.Global.ConnectionClosed()
		}
	}
	if lookup.Created {
		e.stats.Global.ConnectionNew()
		return
	}
	if f.Packets == 0 {
		return
	}
	if !f.ConnClosed && !e.connectionIdleExpired(f, now) {
		return
	}
	if !f.ConnClosed {
		e.stats.Global.ConnectionClosed()
	}
	f.ConnClosed = false
	e.stats.Global.ConnectionNew()
}

// connectionIdleExpired reports whether an idle row has outlived ConnTimeout.
// Active rows and rows still in a scheduler list are never expired here.
func (e *Engine) connectionIdleExpired(f *flowset.Flow, now clock.Timestamp) bool {
	if f == nil || f.Packets == 0 || f.QLen > 0 || f.Set != flowset.SetNone {
		return false
	}
	idle := now - f.LastSeen
	if idle < 0 {
		idle = 0
	}
	if e.cfg.ConnTimeout <= 0 {
		return idle > 0
	}
	return idle > clock.Timestamp(e.cfg.ConnTimeout)
}

// trimBuffer drops from the longest flow until both the byte buffer limit and
// the packet limit are satisfied. It returns true when the packet that was
// just enqueued is the one that got dropped, so the caller can keep ownership
// of that buffer instead of the queue.
func (e *Engine) trimBuffer(now clock.Timestamp, current *pkt.Buffer) bool {
	droppedSelf := false
	for e.bufferUsed > e.bufferLimit || e.qlen > e.cfg.Limit {
		tinIdx, flowIdx, ok := e.overflow.Longest()
		if !ok {
			break
		}
		tin := e.table.Tin(tinIdx)
		if tin == nil {
			e.overflow.Remove(tinIdx, flowIdx)
			continue
		}
		f := &tin.Flows[flowIdx]
		victim := tin.DequeueHead(f)
		if victim == nil {
			e.overflow.Update(tinIdx, flowIdx)
			continue
		}
		tin.Dropped++
		f.Dropped++
		f.Cvars.QueueFull(tin.CParams, now)
		e.stats.Global.Drop()
		e.stats.Global.BufferDrop()
		e.accountDequeued(victim.Len)
		e.observer.OnEvent(trace.Event{
			Kind: trace.EvDrop, At: now, Len: victim.Len,
			FlowHash: f.Hash, Tin: tinIdx, Reason: aqm.ReasonBuffer,
			Sojourn: now - victim.EnqueueTS,
		})
		if f.QLen == 0 {
			e.queueEmpty(tin, f, now)
		}
		e.overflow.Update(tinIdx, flowIdx)
		if victim == current {
			// The caller still owns this buffer; do not recycle it twice.
			droppedSelf = true
		} else {
			victim.Recycle()
		}
	}
	return droppedSelf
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
	e.overflow.Update(uint8(tinIdx), f.Index)
	if b == nil {
		e.queueEmpty(tin, f, now)
		return nil, nil
	}

	// Retrieve packets via the AQM. Drops happen here, never on enqueue
	// (design §14.1). The last packet of a flow is delivered even when
	// ShouldDrop says drop; it may still be ECN-marked.
	const maxAQMDropsPerDequeue = 256
	for drops := 0; ; drops++ {
		action, reason := f.Cvars.ShouldDrop(tin.CParams, now, b.EnqueueTS, uint32(tin.BulkCount), b.CanMarkECN(), e.rand)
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
		e.accountDequeued(b.Len)
		e.observer.OnEvent(trace.Event{
			Kind: trace.EvDrop, At: now, Len: b.Len,
			FlowHash: f.Hash, Tin: uint8(tinIdx), Reason: reason,
			Sojourn: now - b.EnqueueTS,
		})
		b.Recycle()

		b = tin.DequeueHead(f)
		e.overflow.Update(uint8(tinIdx), f.Index)
		if b == nil {
			e.queueEmpty(tin, f, now)
			return nil, nil
		}
	}

	e.shaper.Advance(tin, b.AdjustedLen, now, false)
	e.selector.Charge(tin, f, b.AdjustedLen)
	e.accountDequeued(b.Len)
	e.overflow.Update(uint8(tinIdx), f.Index)
	e.stats.Global.Packet(b.Len)
	tin.SentPackets++
	tin.SentBytes += uint64(b.Len)
	sojourn := time.Duration(now - b.EnqueueTS)
	if sojourn < 0 {
		sojourn = 0
	}
	if tinIdx < len(e.rttHist) {
		e.rttHist[tinIdx].Observe(sojourn)
		if sojourn > e.rttMax[tinIdx] {
			e.rttMax[tinIdx] = sojourn
		}
		e.observeRTT(uint8(tinIdx), sojourn)
	}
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
	wasActive := f != nil && f.Set != flowset.SetNone
	blueQuiet := f.Cvars.QueueEmpty(tin.CParams, now)
	if blueQuiet && tin.UnresponsiveCount > 0 {
		tin.UnresponsiveCount--
	}
	cvarsActive := f.Cvars.PDrop != 0 || f.Cvars.Count != 0 || now < f.Cvars.DropNext
	tin.OnFlowEmpty(f, !cvarsActive)
	if wasActive && e.wantsConn() {
		e.emitWithConn(trace.Event{
			Kind: trace.EvFlowClose, At: now, FlowHash: f.Hash,
		}, f, "idle")
	}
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

// Reconfigure applies rate/target/interval changes without dropping packets.
// W-13 may need to re-clamp shaper timestamps; W-02 rebuilds derived values.
func (e *Engine) Reconfigure(cfg config.Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	e.cfg = cfg
	rateBytes := cfg.RateBytes()
	global := shaper.NewRate(rateBytes)
	e.shaper.Global = global
	mtu := effectiveMTU(cfg.MTU)
	tinCfgs := deriveTinConfigs(cfg, len(e.table.Tins), global, mtu)
	for i, t := range e.table.Tins {
		if t == nil || i >= len(tinCfgs) {
			continue
		}
		t.CParams = tinCfgs[i].CParams
		t.TinRate = tinCfgs[i].TinRate
		t.FlowQuantum = tinCfgs[i].FlowQuantum
		t.TinQuantum = tinCfgs[i].TinQuantum
		t.FlowMode = tinCfgs[i].FlowMode
	}
	e.bufferLimit = computeBufferLimit(rateBytes, cfg.Interval, cfg.Limit, mtu)
	// A reconfigure starts a new adaptation baseline: the static per-tin pair
	// is authoritative until the estimator has seen rttAdaptEvery samples.
	for i := range e.rttEst {
		e.rttEst[i].Reset()
		if i < len(tinCfgs) {
			e.baseAQM[i] = tinCfgs[i].CParams
		}
	}
	return nil
}

// observeRTT feeds one delivered sojourn into the per-tin EWMA and, when
// RTTAuto is enabled, periodically re-derives that tin's Cobalt target and
// interval. A zero sojourn is common when the queue is idle; including it
// would bias the estimate down and disable adaptation during bursts, so idle
// samples are skipped.
func (e *Engine) observeRTT(tinIdx uint8, sojourn time.Duration) {
	if int(tinIdx) >= len(e.rttEst) {
		return
	}
	if sojourn <= 0 {
		return
	}
	est := &e.rttEst[tinIdx]
	est.Observe(clock.Timestamp(sojourn))
	if !e.cfg.RTTAuto || est.Samples < rttAdaptEvery || est.Samples%rttAdaptEvery != 0 {
		return
	}
	tin := e.table.Tin(tinIdx)
	if tin == nil || int(tinIdx) >= len(e.baseAQM) {
		return
	}
	target, interval := aqm.AdaptiveTarget(e.baseAQM[tinIdx], est.Estimate())
	tin.CParams.Target = target
	tin.CParams.Interval = interval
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
