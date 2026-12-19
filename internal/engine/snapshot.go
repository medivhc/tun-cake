package engine

import (
	"fmt"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/stats"
	"github.com/medivhc/tun-cake/internal/trace"
)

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
	s.QueueDepthPackets = e.qlen
	s.QueueDepthBytes = e.bufferUsed
	hists := make([]stats.HistogramSnapshot, 0, len(e.table.Tins))
	for i, t := range e.table.Tins {
		if t == nil {
			continue
		}
		queued := 0
		for j := range t.Flows {
			queued += t.Flows[j].QLen
		}
		s.Tins[i].BacklogBytes = t.TinBacklog
		s.Tins[i].QueuedPackets = queued
		s.Tins[i].SentPackets = t.SentPackets
		s.Tins[i].SentBytes = t.SentBytes
		s.Tins[i].Dropped = t.Dropped
		s.Tins[i].ECNMarked = t.ECNMarked
		s.Tins[i].AckDrops = t.AckDrops
		s.Tins[i].AckDropBytes = t.AckDropBytes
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
		if i < len(e.rttEst) {
			s.Tins[i].BaseDelay = time.Duration(e.rttEst[i].Estimate())
		}
		if i < len(e.rttHist) {
			h := e.rttHist[i].Snapshot()
			s.Tins[i].RTT = h
			s.Tins[i].AvgDelay = h.Average()
			s.Tins[i].PeakDelay = e.rttMax[i]
			hists = append(hists, h)
		}
	}
	s.RTT = stats.MergeHistogramSnapshots(hists)
	s.Flows = e.flowSnapshots(now)
	// flowSnapshots may retire idle rows and increment the connection
	// counters, so refresh the lifecycle view after it runs.
	s.Connections = e.stats.Global.ConnectionSnapshot()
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
				e.closeIdleConnection(f)
				continue
			}
			out = append(out, flowSnapshot(uint8(ti), f, now, idle, active))
		}
	}
	return out
}

// closeIdleConnection records a clean close exactly once per connection
// generation. SnapshotAt is the observation point: the row has already been
// idle longer than ConnTimeout, so it no longer appears in the connection
// table returned to operators.
func (e *Engine) closeIdleConnection(f *flowset.Flow) {
	if f == nil || f.Packets == 0 || f.ConnClosed {
		return
	}
	f.ConnClosed = true
	e.stats.Global.ConnectionClosed()
}

func flowSnapshot(tin uint8, f *flowset.Flow, now, idle clock.Timestamp, active bool) stats.FlowSnapshot {
	s := stats.FlowSnapshot{
		Tin:          tin,
		Hash:         f.Hash,
		Set:          uint8(f.Set),
		State:        flowSetName(f.Set),
		Active:       active,
		QLen:         f.QLen,
		Backlog:      f.Backlog,
		Deficit:      f.Deficit,
		Dropped:      f.Dropped,
		ECNMarked:    f.ECNMarked,
		AckDropped:   f.AckDropped,
		AckDropBytes: f.AckDropBytes,
		Packets:      f.Packets,
		Bytes:        f.Bytes,
		FirstSeen:    int64(f.FirstSeen),
		LastSeen:     int64(f.LastSeen),
		IdleNS:       int64(idle),
		Count:        f.Cvars.Count,
		RecInvSqrt:   f.Cvars.RecInvSqrt,
		Dropping:     f.Cvars.Dropping,
		DropNext:     int64(f.Cvars.DropNext),
		PDrop:        f.Cvars.PDrop,
		IPVersion:    f.IPVersion,
		Proto:        protoName(f.Proto),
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

// wantsConn reports whether the observer consumes connection-level events.
// The no-op observer does not, so the engine can skip building ConnInfo.
func (e *Engine) wantsConn() bool {
	if w, ok := e.observer.(trace.ConnObserver); ok {
		return w.WantsConn()
	}
	return true
}

// connInfo snapshots a flow for connection-level trace events. It is kept
// for tests and callers that need an independent snapshot; the engine hot path
// uses emitWithConn's reused scratch snapshot instead.
func connInfo(f *flowset.Flow, state string) *trace.ConnInfo {
	if f == nil {
		return nil
	}
	c := new(trace.ConnInfo)
	fillConnInfo(c, f, state)
	return c
}

func fillConnInfo(c *trace.ConnInfo, f *flowset.Flow, state string) {
	*c = trace.ConnInfo{
		IPVersion: f.IPVersion,
		Proto:     f.Proto,
		Src:       f.Src,
		Dst:       f.Dst,
		SPort:     f.SPort,
		DPort:     f.DPort,
		Packets:   f.Packets,
		Bytes:     f.Bytes,
		FirstSeen: f.FirstSeen,
		LastSeen:  f.LastSeen,
		State:     state,
	}
}

// emitWithConn delivers one connection-level event using the engine's reusable
// ConnInfo scratch. Observers are synchronous (called from the engine goroutine
// only) and must copy any snapshot they retain; KitObserver writes fields into
// tracekit's fixed ring during OnEvent and Recorder clones the snapshot.
func (e *Engine) emitWithConn(ev trace.Event, f *flowset.Flow, state string) {
	if f == nil {
		e.observer.OnEvent(ev)
		return
	}
	c := &e.connScratch
	fillConnInfo(c, f, state)
	ev.Conn = c
	e.observer.OnEvent(ev)
	*c = trace.ConnInfo{}
}
