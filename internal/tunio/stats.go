package tunio

import "sync/atomic"

// FrameStats is a point-in-time copy of a Device's frame counters. Rx/Tx count
// complete layer-3 frames as the IP stack sees them (the platform packet-info
// prefix is not included); Errors count failed Read/Write calls, including
// short buffers and short writes. Counters are cumulative for the lifetime of
// one Device; a session rebuild (Android VpnService, link reset) starts a new
// device and therefore a new counter set.
type FrameStats struct {
	RxPackets uint64 `json:"rx_packets"`
	RxBytes   uint64 `json:"rx_bytes"`
	TxPackets uint64 `json:"tx_packets"`
	TxBytes   uint64 `json:"tx_bytes"`
	RxErrors  uint64 `json:"rx_errors"`
	TxErrors  uint64 `json:"tx_errors"`
}

// StatsDevice is implemented by Device backends that can report frame
// counters. It is optional so tests and third-party adapters keep working with
// the small Device interface.
type StatsDevice interface {
	Device
	FrameStats() FrameStats
}

// frameCounters is the shared atomic implementation embedded by the platform
// backends. Read/Write run on the packet path, so the counters are lock-free
// and the control plane only performs loads.
type frameCounters struct {
	rxPackets atomic.Uint64
	rxBytes   atomic.Uint64
	txPackets atomic.Uint64
	txBytes   atomic.Uint64
	rxErrors  atomic.Uint64
	txErrors  atomic.Uint64
}

func (c *frameCounters) recordRx(n int) {
	c.rxPackets.Add(1)
	if n > 0 {
		c.rxBytes.Add(uint64(n))
	}
}

func (c *frameCounters) recordTx(n int) {
	c.txPackets.Add(1)
	if n > 0 {
		c.txBytes.Add(uint64(n))
	}
}

func (c *frameCounters) recordRxError() { c.rxErrors.Add(1) }
func (c *frameCounters) recordTxError() { c.txErrors.Add(1) }

func (c *frameCounters) snapshot() FrameStats {
	return FrameStats{
		RxPackets: c.rxPackets.Load(),
		RxBytes:   c.rxBytes.Load(),
		TxPackets: c.txPackets.Load(),
		TxBytes:   c.txBytes.Load(),
		RxErrors:  c.rxErrors.Load(),
		TxErrors:  c.txErrors.Load(),
	}
}

// StatsOf returns dev's frame counters, or the zero value when the backend does
// not implement StatsDevice. It lets callers stay on the Device interface and
// still report counters for the Linux, fd and Wintun paths.
func StatsOf(dev Device) FrameStats {
	if s, ok := dev.(StatsDevice); ok {
		return s.FrameStats()
	}
	return FrameStats{}
}
