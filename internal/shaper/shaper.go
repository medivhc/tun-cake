// Package shaper implements CAKE's time-debt shaper: a rate is stored as a
// fixed-point time per byte, and each packet advances a virtual finish time.
package shaper

import (
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
)

// Rate is a byte rate. BytesPerSec is the user-visible/internal unit; the
// kernel's rate_bps field has the same byte-based meaning.
type Rate struct {
	BytesPerSec uint64 // 0 = unlimited
	PerByteNS   uint64 // rate_ns
	Shift       uint8  // rate_shft
}

const rateShftBase uint8 = 34

// MinRateBytes is the kernel MIN_RATE: 64 B/s, i.e. 512 bit/s.
const MinRateBytes uint64 = 64

// NewRate converts bytes per second to CAKE's fixed-point time-per-byte.
func NewRate(bytesPerSec uint64) Rate {
	if bytesPerSec == 0 {
		return Rate{}
	}
	sh := rateShftBase
	ns := (uint64(time.Second) << sh) / max(bytesPerSec, MinRateBytes)
	for ns>>rateShftBase != 0 {
		ns >>= 1
		sh--
	}
	return Rate{BytesPerSec: bytesPerSec, PerByteNS: ns, Shift: sh}
}

// Duration returns the serialization time of nBytes at this rate. An unlimited
// rate has zero delay.
func (r Rate) Duration(nBytes int) clock.Timestamp {
	if r.BytesPerSec == 0 || nBytes <= 0 {
		return 0
	}
	return clock.Timestamp((uint64(nBytes) * r.PerByteNS) >> r.Shift)
}

// Tin is the part of flowset.Tin that the shaper needs. It lets shaper avoid
// importing flowset (flowset already imports shaper for Rate), keeping the
// dependency graph acyclic.
type Tin interface {
	Rate() Rate
	TimeNext() clock.Timestamp
	SetTimeNext(clock.Timestamp)
}

// Scheduler is a global + per-tin deficit schedule.
type Scheduler struct {
	Global             Rate
	TimeNextPacket     clock.Timestamp
	FailsafeNextPacket clock.Timestamp
}

// Advance charges one packet to the tin and the global shaper. drop is true
// only in ingress mode, where dropped packets still consume the schedule.
// It returns the new global send time.
func (s *Scheduler) Advance(tin Tin, adjustedLen int, now clock.Timestamp, drop bool) clock.Timestamp {
	globalDur := s.Global.Duration(adjustedLen)
	failsafeDur := globalDur + globalDur/2

	if tin != nil && s.Global.BytesPerSec != 0 {
		tinDur := tin.Rate().Duration(adjustedLen)
		switch {
		case tin.TimeNext() < now:
			tin.SetTimeNext(tin.TimeNext() + tinDur)
		case tin.TimeNext() < now+tinDur:
			tin.SetTimeNext(now + tinDur)
		}
	}

	s.TimeNextPacket += globalDur
	if !drop {
		s.FailsafeNextPacket += failsafeDur
	}
	return s.TimeNextPacket
}

// NextDeadline returns the next interesting time when qlen > 0 and the global
// shaper is not yet due. The engine arms one watchdog at this deadline.
func (s *Scheduler) NextDeadline(now clock.Timestamp, qlen int) (clock.Timestamp, bool) {
	if qlen <= 0 || s.Global.BytesPerSec == 0 {
		return now, false
	}
	next := s.TimeNextPacket
	ok := next > now
	if s.FailsafeNextPacket > now && (!ok || s.FailsafeNextPacket < next) {
		next = s.FailsafeNextPacket
		ok = true
	}
	return next, ok
}
