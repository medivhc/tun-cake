// Package ackfilter implements CAKE's TCP ACK filter (design §9). W-02 ships
// the interface and the default "none" behaviour; W-14 fills the SACK/Timestamp
// comparisons and the aggressive mode.
package ackfilter

import (
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/pkt"
)

// Mode is the algorithm mode. It mirrors config.ACKFilterMode.
type Mode uint8

const (
	ModeNone Mode = iota
	ModeFilter
	ModeAggressive
)

// Queue is implemented by flowset.Flow. Keeping it as an interface lets the
// filter be unit-tested without importing flowset.
type Queue interface {
	Head() *pkt.Buffer
	Tail() *pkt.Buffer
	RemoveBetween(prev, victim *pkt.Buffer) // prev == nil removes the head
	Len() int
}

// Filter holds no state today; W-14 may add scratch buffers.
type Filter struct {
	Mode Mode
}

// OnEnqueue is called after the triggering packet has been appended to q. In
// Filter/Aggressive mode it may return an older ACK that the caller must
// unlink, recycle and count as an ack drop. W-02 never drops.
func (f *Filter) OnEnqueue(q Queue, cfg config.ACKFilterMode) *pkt.Buffer {
	if cfg == config.ACKNone || q == nil || q.Len() < 2 {
		return nil
	}
	// TODO(W-14): compare pure ACKs, SACK blocks, ECE/CWR and Timestamps.
	return nil
}
