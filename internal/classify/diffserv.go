package classify

import "github.com/medivhc/tun-cake/internal/config"

// The DSCP tables below are copied verbatim from Linux sch_cake.c
// (design §12.4). Index is the 6-bit DSCP value.
var (
	besteffort = [64]uint8{
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
	}

	precedence = [64]uint8{
		0, 0, 0, 0, 0, 0, 0, 0,
		1, 1, 1, 1, 1, 1, 1, 1,
		2, 2, 2, 2, 2, 2, 2, 2,
		3, 3, 3, 3, 3, 3, 3, 3,
		4, 4, 4, 4, 4, 4, 4, 4,
		5, 5, 5, 5, 5, 5, 5, 5,
		6, 6, 6, 6, 6, 6, 6, 6,
		7, 7, 7, 7, 7, 7, 7, 7,
	}

	diffserv3 = [64]uint8{
		0, 1, 0, 0, 2, 0, 0, 0,
		1, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 0, 0, 0, 0,
		0, 0, 0, 0, 2, 0, 2, 0,
		2, 0, 0, 0, 0, 0, 0, 0,
		2, 0, 0, 0, 0, 0, 0, 0,
	}

	diffserv4 = [64]uint8{
		0, 1, 0, 0, 2, 0, 0, 0,
		1, 0, 0, 0, 0, 0, 0, 0,
		2, 0, 2, 0, 2, 0, 2, 0,
		2, 0, 2, 0, 2, 0, 2, 0,
		3, 0, 2, 0, 2, 0, 2, 0,
		3, 0, 0, 0, 3, 0, 3, 0,
		3, 0, 0, 0, 0, 0, 0, 0,
		3, 0, 0, 0, 0, 0, 0, 0,
	}

	diffserv8 = [64]uint8{
		2, 0, 1, 2, 4, 2, 2, 2,
		1, 2, 1, 2, 1, 2, 1, 2,
		5, 2, 4, 2, 4, 2, 4, 2,
		3, 2, 3, 2, 3, 2, 3, 2,
		6, 2, 3, 2, 3, 2, 3, 2,
		6, 2, 2, 2, 6, 2, 6, 2,
		7, 2, 2, 2, 2, 2, 2, 2,
		7, 2, 2, 2, 2, 2, 2, 2,
	}

	normalOrder = []uint8{0, 1, 2, 3, 4, 5, 6, 7}
	bulkOrder   = []uint8{1, 0, 2, 3}
)

// TinCount returns the number of tins for a layout (design §12.4).
func TinCount(mode config.TinMode) int {
	switch mode {
	case config.TinPrecedence, config.TinDiffserv8:
		return 8
	case config.TinDiffserv4:
		return 4
	case config.TinDiffserv3:
		return 3
	default:
		return 1
	}
}

// TinOrder returns the fwmark/priority to tin mapping (tin_order in §12.4).
// The returned slice is a copy; callers may retain it.
func TinOrder(mode config.TinMode) []uint8 {
	var order []uint8
	switch mode {
	case config.TinPrecedence, config.TinDiffserv8:
		order = normalOrder
	case config.TinDiffserv4:
		order = bulkOrder
	case config.TinDiffserv3:
		order = bulkOrder[:3]
	default:
		order = normalOrder[:1]
	}
	out := make([]uint8, len(order))
	copy(out, order)
	return out
}

// TinIndex maps a DSCP value to a tin, then applies CAKE's mandatory fallback:
// a table entry >= tinCount is redirected to tin 0 (design §4.2).
func TinIndex(mode config.TinMode, dscp uint8) uint8 {
	if dscp > 63 {
		dscp = 63
	}
	return clampTin(tinTable(mode)[dscp], TinCount(mode))
}

func clampTin(tin uint8, count int) uint8 {
	if count <= 0 || int(tin) >= count {
		return 0
	}
	return tin
}

func tinTable(mode config.TinMode) *[64]uint8 {
	switch mode {
	case config.TinPrecedence:
		return &precedence
	case config.TinDiffserv3:
		return &diffserv3
	case config.TinDiffserv4:
		return &diffserv4
	case config.TinDiffserv8:
		return &diffserv8
	default:
		return &besteffort
	}
}
