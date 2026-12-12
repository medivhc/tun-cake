// Package aqm implements CAKE's Cobalt (CoDel + BLUE) AQM.
//
// The state machine mirrors cobalt_should_drop/cobalt_queue_empty/
// cobalt_queue_full in Linux net/sched/sch_cake.c (design §6, §12.2).
package aqm

import (
	"errors"
	"math/bits"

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
	ReasonBuffer
)

// Rand is the random source used by BLUE. Tests inject a fixed sequence.
type Rand interface{ Uint32() uint32 }

// ErrNotImplemented is retained for callers that still probe the W-02 surface.
// W-12 implements every AQM entry point.
var ErrNotImplemented = errors.New("aqm: not implemented")

// invSqrtCache is REC_INV_SQRT_CACHE from sch_cake.c, Q0.32.
var invSqrtCache = [16]uint32{
	0xFFFFFFFF, 0xFFFFFFFF, 3037000500, 2479700525,
	2147483647, 1920767767, 1753413056, 1623345051,
	1518500250, 1431655765, 1358187914, 1294981364,
	1239850263, 1191209601, 1147878294, 1108955788,
}

// ShouldDrop processes a packet already detached from its flow.
//
// The implementation follows cobalt_should_drop line by line. Note the CAKE
// quirks: there is no first_above_time, the first over-target packet is
// delivered, and drop_next doubles as the activity timeout when count is zero.
func (v *Vars) ShouldDrop(p Params, now, enqueueTS clock.Timestamp,
	bulkFlows uint32, ecnCapable bool, rng Rand) (Action, DropReason) {
	sojourn := now - enqueueTS
	schedule := now - v.DropNext
	overTarget := sojourn > p.Target &&
		sojourn > p.MTUTime*clock.Timestamp(bulkFlows)*2 &&
		sojourn > p.MTUTime*4
	count := v.Count
	nextDue := count != 0 && schedule >= 0

	v.ECNMarked = false
	action := ActionDeliver
	reason := ReasonNone

	if overTarget {
		if !v.Dropping {
			v.Dropping = true
			v.DropNext = ControlLaw(now, p.Interval, v.RecInvSqrt)
		}
		if count == 0 {
			count = 1
		}
	} else if v.Dropping {
		v.Dropping = false
	}

	if nextDue && v.Dropping {
		// Use an ECN mark if possible, otherwise drop.
		if p.ECN && ecnCapable {
			v.ECNMarked = true
			action = ActionMark
		} else {
			action = ActionDrop
			reason = ReasonCongested
		}
		count++
		if count == 0 {
			// Saturate at 0xFFFFFFFF rather than wrapping back to zero.
			count--
		}
		v.RecInvSqrt = InvSqrt(count)
		v.DropNext = ControlLaw(v.DropNext, p.Interval, v.RecInvSqrt)
		schedule = now - v.DropNext
	} else {
		// Catch up on drop_next deadlines while not in the drop branch.
		for nextDue {
			count--
			v.RecInvSqrt = InvSqrt(count)
			v.DropNext = ControlLaw(v.DropNext, p.Interval, v.RecInvSqrt)
			schedule = now - v.DropNext
			nextDue = count != 0 && schedule >= 0
		}
	}

	// Simple BLUE implementation. Lack of ECN is deliberate.
	if v.PDrop != 0 && action == ActionDeliver && rng != nil && rng.Uint32() < v.PDrop {
		action = ActionDrop
		reason = ReasonBlue
	}

	v.Count = count
	// Overload drop_next as an activity timeout.
	if count == 0 {
		v.DropNext = now + p.Interval
	} else if schedule > 0 && action == ActionDeliver {
		v.DropNext = now
	}
	return action, reason
}

// QueueEmpty updates BLUE state after an empty service. The return value marks
// an unresponsive -> responsive transition.
func (v *Vars) QueueEmpty(p Params, now clock.Timestamp) bool {
	down := false
	if v.PDrop != 0 && now-v.BlueTimer > p.Target {
		if v.PDrop < p.PDec {
			v.PDrop = 0
		} else {
			v.PDrop -= p.PDec
		}
		v.BlueTimer = now
		down = v.PDrop == 0
	}
	v.Dropping = false

	if v.Count != 0 && now-v.DropNext >= 0 {
		v.Count--
		v.RecInvSqrt = InvSqrt(v.Count)
		v.DropNext = ControlLaw(v.DropNext, p.Interval, v.RecInvSqrt)
	}
	return down
}

// QueueFull updates BLUE state on overflow. It returns true when BLUE became
// active (p_drop was zero before this call).
func (v *Vars) QueueFull(p Params, now clock.Timestamp) bool {
	up := false
	if now-v.BlueTimer > p.Target {
		up = v.PDrop == 0
		v.PDrop += p.PInc
		if v.PDrop < p.PInc {
			v.PDrop = ^uint32(0)
		}
		v.BlueTimer = now
	}
	v.Dropping = true
	v.DropNext = now
	if v.Count == 0 {
		v.Count = 1
	}
	return up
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

// InvSqrt returns Q0.32 1/sqrt(count).
//
// Counts below 16 come straight from the kernel's inv_sqrt_cache. Larger
// counts are computed with eight Newton-Raphson steps in Q0.64 so the final
// Q0.32 value is accurate to within one unit in the last place.
func InvSqrt(count uint32) uint32 {
	if count < uint32(len(invSqrtCache)) {
		return invSqrtCache[count]
	}
	// Start below 1/sqrt(count): n*x^2 is then in (0, 1], which keeps the
	// Newton step's 3-n*x^2 term positive and avoids 64-bit underflow.
	k := uint(bits.Len32(count - 1)) // ceil(log2(count))
	sh := (k + 1) / 2
	x := uint64(1) << (64 - sh)
	for i := 0; i < 8; i++ {
		x = invSqrtStep(x, uint64(count))
	}
	return uint32((x + 1<<31) >> 32)
}

// invSqrtStep performs one Newton step on x ~= 1/sqrt(n) stored as Q0.64:
//
//	x' = x + x*(1 - n*x^2)/2
//
// The correction is accumulated in 128 bits via math/bits so Q0.64 keeps its
// full precision.
func invSqrtStep(x, n uint64) uint64 {
	hi, lo := bits.Mul64(x, x) // x^2 in Q0.128
	// n*x^2 in Q0.64, rounded down. With the initial guess used by InvSqrt,
	// n*x^2 <= 1, so the 64-bit result cannot overflow.
	nHi, nLo := bits.Mul64(n, hi)
	if nHi != 0 {
		return x // n*x^2 >= 1: already at or past the root
	}
	loHi, _ := bits.Mul64(n, lo)
	nX2, carry := bits.Add64(nLo, loHi, 0)
	if carry != 0 || nX2 == ^uint64(0) {
		return x
	}
	d := ^nX2 + 1 // 1 - n*x^2, in Q0.64
	corrHi, _ := bits.Mul64(x, d)
	return x + (corrHi >> 1)
}
