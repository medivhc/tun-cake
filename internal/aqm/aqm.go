// Package aqm implements CAKE's Cobalt (CoDel + BLUE) AQM.
//
// W-02 ships the type/interface surface plus the pure parameter and control-law
// helpers. The state machine in ShouldDrop/QueueEmpty/QueueFull is W-12.
package aqm

import (
	"errors"
	"math"

	"github.com/medivhc/tun-cake/internal/clock"
)

// Params mirrors cobalt_params.
type Params struct {
	Interval clock.Timestamp // control-law interval (ns)
	Target   clock.Timestamp // minimum persistent sojourn target (ns)
	MTUTime  clock.Timestamp // serialization time of one MTU (ns)
	PInc     uint32          // Q0.32, CAKE = 1/256
	PDec     uint32          // Q0.32, CAKE = 1/4096
	ECN      bool
}

// Vars mirrors cobalt_vars.
type Vars struct {
	Count      uint32
	RecInvSqrt uint32 // Q0.32
	DropNext   clock.Timestamp
	BlueTimer  clock.Timestamp
	PDrop      uint32 // Q0.32
	Dropping   bool
	ECNMarked  bool
}

// Action is the AQM verdict.
type Action uint8

const (
	ActionDeliver Action = iota
	ActionDrop
	ActionMark // only for ECN-capable packets; caller sets CE then delivers
)

// DropReason is used by stats/trace.
type DropReason uint8

const (
	ReasonNone DropReason = iota
	ReasonCongested
	ReasonBlue
	ReasonOverlimit
	ReasonAckFilter
)

// Rand is the random source used by BLUE. Tests inject a fixed sequence.
type Rand interface{ Uint32() uint32 }

// ErrNotImplemented marks algorithm work scheduled for a later work item.
var ErrNotImplemented = errors.New("aqm: not implemented (W-12)")

// ShouldDrop processes a packet already detached from its flow.
func (v *Vars) ShouldDrop(p Params, now, enqueueTS clock.Timestamp,
	bulkFlows uint32, ecnCapable bool, rng Rand) (Action, DropReason) {
	panic(ErrNotImplemented)
}

// QueueEmpty updates BLUE state after an empty service. The return value marks
// an unresponsive -> responsive transition.
func (v *Vars) QueueEmpty(p Params, now clock.Timestamp) bool {
	panic(ErrNotImplemented)
}

// QueueFull updates BLUE state on overflow.
func (v *Vars) QueueFull(p Params, now clock.Timestamp) bool {
	panic(ErrNotImplemented)
}

// Configure applies cake_set_rate's target/interval auto-tuning. rateBytes is
// B/s (Config.RateBits/8).
func (p *Params) Configure(rateBytes uint64, mtu int, cfgTarget, cfgInterval clock.Timestamp) {
	p.Interval = cfgInterval
	p.Target = cfgTarget
	p.MTUTime = 0
	p.PInc = 1 << 24 // 1/256
	p.PDec = 1 << 20 // 1/4096
	if rateBytes == 0 || mtu <= 0 {
		return
	}

	sh := uint8(34)
	ns := (uint64(1e9) << sh) / max(rateBytes, 64)
	for ns>>34 != 0 {
		ns >>= 1
		sh--
	}
	byteTargetNS := (uint64(mtu) * ns) >> sh
	p.MTUTime = clock.Timestamp(byteTargetNS)

	if t := byteTargetNS * 3 / 2; t > uint64(cfgTarget) {
		p.Target = clock.Timestamp(t)
	}
	iv := uint64(p.Target)
	if u := uint64(cfgInterval) + uint64(p.Target) - uint64(cfgTarget); u > iv {
		iv = u
	}
	if iv < uint64(p.Target)*2 {
		iv = uint64(p.Target) * 2
	}
	p.Interval = clock.Timestamp(iv)
}

// ControlLaw is CoDel's t + interval/sqrt(count).
func ControlLaw(t, interval clock.Timestamp, recInvSqrt uint32) clock.Timestamp {
	return t + clock.Timestamp((uint64(interval)*uint64(recInvSqrt))>>32)
}

// InvSqrt returns Q0.32 1/sqrt(count). W-12 replaces this floating-point
// placeholder with the kernel's cached Newton iteration.
func InvSqrt(count uint32) uint32 {
	switch count {
	case 0, 1:
		return math.MaxUint32
	default:
		v := uint64(float64(uint64(1)<<32) / math.Sqrt(float64(count)))
		if v > math.MaxUint32 {
			return math.MaxUint32
		}
		return uint32(v)
	}
}
