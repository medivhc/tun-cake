package classify

import "github.com/medivhc/tun-cake/internal/config"

// TinCount returns the number of tins for a layout (design §12.4).
func TinCount(mode config.TinMode) int {
	switch mode {
	case config.TinDiffserv3, config.TinPrecedence:
		return 3
	case config.TinDiffserv4:
		return 4
	case config.TinDiffserv8:
		return 8
	default:
		return 1
	}
}

// TinOrder returns the tin indexes in service order. CAKE's default order is
// identity; diffserv4's priority semantics live in tin_quantum/tin_rate rather
// than a permuted order.
func TinOrder(mode config.TinMode) []uint8 {
	n := TinCount(mode)
	out := make([]uint8, n)
	for i := range out {
		out[i] = uint8(i)
	}
	return out
}

// TinIndex maps a DSCP value to a tin. W-02 only implements best effort; the
// 64-entry precedence/diffserv3/4/8 tables from design §12.4 are W-11.
func TinIndex(mode config.TinMode, dscp uint8) uint8 {
	if dscp > 63 {
		dscp = 63
	}
	switch mode {
	case config.TinBestEffort:
		return 0
	default:
		// TODO(W-11): copy the five cake_tin_*[64] tables verbatim.
		return 0
	}
}
