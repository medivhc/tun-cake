package bench

import (
	"net/netip"
	"sort"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/testgen"
	"github.com/medivhc/tun-cake/internal/trace"
)

// ACKFilterObservation is the deterministic A/B result for one ACK-filter mode
// on a shaped link. All byte/packet counters are absolute for the run; the wall
// duration is only a cost indicator and is not used as a throughput metric.
type ACKFilterObservation struct {
	Mode                 string        `json:"mode"`
	ACKs                 int           `json:"acks"`
	DataPackets          int           `json:"data_packets"`
	Queued               int           `json:"queued"`
	DeliveredDataBytes   uint64        `json:"delivered_data_bytes"`
	DeliveredDataPackets uint64        `json:"delivered_data_packets"`
	DeliveredACKs        uint64        `json:"delivered_acks"`
	AckDrops             uint64        `json:"ack_drops"`
	AckDropBytes         uint64        `json:"ack_drop_bytes"`
	Drops                uint64        `json:"drops"`
	VirtualSpan          time.Duration `json:"virtual_span_ns"`
	Wall                 time.Duration `json:"wall_ns"`
	DataSojournP99       time.Duration `json:"data_sojourn_p99_ns"`
}

var (
	tuneACKSrc  = netip.AddrFrom4([4]byte{10, 0, 0, 1})
	tuneACKDst  = netip.AddrFrom4([4]byte{10, 0, 0, 2})
	tuneDataDst = netip.AddrFrom4([4]byte{10, 0, 0, 3})
)

// RunACKFilterScenario drives a shaped link with redundant pure ACKs queued
// ahead of a small amount of data. It mirrors the W-14 acceptance test and is
// exposed so the ACK-filter tuning table can be reproduced from the CLI.
func RunACKFilterScenario(mode config.ACKFilterMode, ackCount, dataCount, payload int, rateBits uint64, horizon time.Duration) (ACKFilterObservation, error) {
	obs := ACKFilterObservation{Mode: mode.String(), ACKs: ackCount, DataPackets: dataCount}
	cfg := config.Default()
	cfg.ACKFilter = mode
	cfg.RateBits = rateBits
	cfg.Seed = 1
	cfg.MTU = 1500
	eng, err := engine.New(cfg, clock.NewVirtualClock(0), trace.Noop{})
	if err != nil {
		return obs, err
	}

	ackFlow := testgen.FlowSpec{
		Src: tuneACKSrc, Dst: tuneACKDst,
		SPort: 40000, DPort: 80, Proto: 6, ECT: true,
	}
	dataFlow := testgen.FlowSpec{
		Src: tuneACKSrc, Dst: tuneDataDst,
		SPort: 40001, DPort: 9000, Proto: 6, ECT: true,
	}
	for i := 0; i < ackCount; i++ {
		p := testgen.BuildTCP(ackFlow, 40, uint32(i+1), uint32(100+i*10), 0x10)
		b := newTuneBuffer(p)
		if _, err := eng.Enqueue(b, 0); err != nil {
			return obs, err
		}
	}
	for i := 0; i < dataCount; i++ {
		p := testgen.BuildTCP(dataFlow, 40+payload, uint32(i*payload+1), 1, 0x18)
		b := newTuneBuffer(p)
		if _, err := eng.Enqueue(b, 0); err != nil {
			return obs, err
		}
	}
	obs.Queued = eng.QueueLen()

	start := time.Now()
	var sojourns []time.Duration
	now := clock.Timestamp(0)
	deadline := clock.Timestamp(horizon)
	steps := 0
	for {
		steps++
		if steps > 50_000_000 {
			break
		}
		b, err := eng.Dequeue(now)
		if err != nil {
			return obs, err
		}
		if b != nil {
			if b.Info.HasPorts && b.Info.DPort == dataFlow.DPort {
				obs.DeliveredDataBytes += uint64(b.Len)
				obs.DeliveredDataPackets++
				sojourns = append(sojourns, time.Duration(now-b.EnqueueTS))
			} else if b.Info.HasPorts && b.Info.DPort == ackFlow.DPort {
				obs.DeliveredACKs++
			}
			continue
		}
		if eng.QueueLen() == 0 || now >= deadline {
			break
		}
		if dl, ok := eng.NextDeadline(now); ok && dl > now {
			now = dl
			if now > deadline {
				now = deadline
			}
		} else {
			now++
		}
	}
	obs.Wall = time.Since(start)
	obs.VirtualSpan = time.Duration(now)
	obs.DataSojournP99 = tunePercentile(sojourns, 0.99)
	snap := eng.SnapshotAt(now)
	obs.AckDrops = snap.Global.AckDrops
	obs.AckDropBytes = snap.Global.AckDropBytes
	obs.Drops = snap.Global.Drops
	return obs, nil
}

func newTuneBuffer(p []byte) *pkt.Buffer {
	b := &pkt.Buffer{}
	b.SetData(p)
	return b
}

func tunePercentile(v []time.Duration, p float64) time.Duration {
	if len(v) == 0 {
		return 0
	}
	s := append([]time.Duration(nil), v...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	rank := int(float64(len(s))*p) - 1
	if rank < 0 {
		rank = 0
	}
	if rank >= len(s) {
		rank = len(s) - 1
	}
	return s[rank]
}
