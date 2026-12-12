package engine

import (
	"time"

	"github.com/medivhc/tun-cake/internal/aqm"
	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/shaper"
)

// effectiveMTU returns the MTU used for Cobalt serialization accounting. The
// zero value means "read it from the device"; until then CAKE assumes 1500.
func effectiveMTU(mtu int) int {
	if mtu <= 0 {
		return 1500
	}
	return mtu
}

// deriveTinConfigs mirrors cake_configure_rates()/cake_set_rate(): every tin
// gets its own rate, flow quantum and Cobalt parameters. In Diffserv modes the
// per-tin rate makes target/interval derive from that class's effective RTT
// (design §6.2), instead of sharing one set of parameters for the whole link.
func deriveTinConfigs(cfg config.Config, tinCount int, global shaper.Rate, mtu int) []flowset.TinConfig {
	out := make([]flowset.TinConfig, tinCount)
	rateBytes := global.BytesPerSec
	for i := range out {
		rate := tinRate(cfg.TinMode, i, rateBytes)
		p := aqm.Params{}
		p.Configure(rate.BytesPerSec, mtu, clock.Timestamp(cfg.Target), clock.Timestamp(cfg.Interval))
		p.ECN = cfg.ECN
		out[i] = flowset.TinConfig{
			FlowQuantum: flowQuantumFor(rate.BytesPerSec),
			TinQuantum:  tinQuantum(cfg.TinMode, i),
			TinRate:     rate,
			CParams:     p,
			FlowMode:    cfg.FlowMode,
		}
	}
	return out
}

// diffservShift returns the right-shift applied to the global rate and tin
// quantum for the 3- and 4-tin layouts. Both tables are copied from
// cake_configure_rates() and cake_config_diffserv*().
func diffservShift(mode config.TinMode, i int) (uint, bool) {
	switch mode {
	case config.TinDiffserv4:
		return [...]uint{0, 4, 1, 2}[i&3], true
	case config.TinDiffserv3:
		return [...]uint{0, 4, 2}[i%3], true
	default:
		return 0, false
	}
}

// tinRate returns the per-tin rate from cake_configure_rates().
func tinRate(mode config.TinMode, i int, rateBytes uint64) shaper.Rate {
	if rateBytes == 0 {
		return shaper.NewRate(0)
	}
	if shift, ok := diffservShift(mode, i); ok {
		return shaper.NewRate(rateBytes >> shift)
	}
	switch mode {
	case config.TinDiffserv8, config.TinPrecedence:
		r := rateBytes
		for j := 0; j < i; j++ {
			r = r * 7 / 8
		}
		return shaper.NewRate(r)
	default:
		return shaper.NewRate(rateBytes)
	}
}

// flowQuantumFor mirrors cake_set_rate's flow_quantum clamp.
func flowQuantumFor(rateBytes uint64) uint16 {
	if rateBytes == 0 {
		return flowset.DefaultFlowQuantum
	}
	q := rateBytes >> 12
	if q < 300 {
		q = 300
	}
	if q > flowset.DefaultFlowQuantum {
		q = flowset.DefaultFlowQuantum
	}
	return uint16(q)
}

// tinQuantum returns the DRR++ tin quantum from cake_config_diffserv*().
func tinQuantum(mode config.TinMode, i int) uint16 {
	if shift, ok := diffservShift(mode, i); ok {
		return uint16(1024 >> shift)
	}
	switch mode {
	case config.TinDiffserv8, config.TinPrecedence:
		q := uint32(256)
		for j := 0; j < i; j++ {
			q = q * 7 / 8
			if q == 0 {
				q = 1
			}
		}
		return uint16(q)
	default:
		return 65535
	}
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
