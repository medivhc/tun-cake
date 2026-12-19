package engine

import (
	"github.com/medivhc/tun-cake/internal/aqm"
	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/trace"
)

// accountQueued records one packet entering the queue and its wire length.
func (e *Engine) accountQueued(n int) {
	e.qlen++
	e.bufferUsed += n
}

// accountDequeued removes one packet from the queue. The byte counter is
// clamped defensively: an ACK removed from the flow FIFO is refunded by the
// filter before its length is billed back, so the counter must never go
// negative even if a future caller refunds twice.
func (e *Engine) accountDequeued(n int) {
	e.qlen--
	e.bufferUsed -= n
	if e.bufferUsed < 0 {
		e.bufferUsed = 0
	}
}

// recordAckDrop applies the accounting for an ACK the filter removed from the
// flow FIFO. flowset already updated the flow's QLen/Backlog; the tin and
// engine totals still need the same refund.
func (e *Engine) recordAckDrop(tin *flowset.Tin, f *flowset.Flow, victim *pkt.Buffer, tinIdx uint8, now clock.Timestamp) {
	tin.RefundBacklog(f, victim.Len)
	e.accountDequeued(victim.Len)
	e.stats.Global.Drop()
	e.stats.Global.AckDrop()
	e.stats.Global.AckDropBytes(victim.Len)
	f.AckDropped++
	f.AckDropBytes += uint64(victim.Len)
	tin.AckDrops++
	tin.AckDropBytes += uint64(victim.Len)
	ev := trace.Event{
		Kind: trace.EvAckDrop, At: now, Len: victim.Len,
		FlowHash: f.Hash, Tin: tinIdx, Reason: aqm.ReasonAckFilter,
		Sojourn: now - victim.EnqueueTS,
	}
	if e.wantsConn() {
		e.emitWithConn(ev, f, "ack_filter")
	} else {
		e.observer.OnEvent(ev)
	}
	victim.Recycle()
}
