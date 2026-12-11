package integration_test

import (
	"encoding/binary"
	"sort"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/stats"
	"github.com/medivhc/tun-cake/internal/testgen"
)

// departure is one packet delivered by the engine under a virtual clock.
type departure struct {
	At      clock.Timestamp
	Flow    int
	Len     int
	Sojourn clock.Timestamp
	Marked  bool
}

type runResult struct {
	Delivered     []departure
	Enqueued      uint64
	Dropped       uint64
	Bytes         uint64
	Span          time.Duration
	Snapshot      stats.Snapshot
	Engine        *engine.Engine
	FlowDelivered map[int]int
	FlowDropped   map[int]uint64
	FlowMarked    map[int]uint64
	BadChecksum   int
	// BadOrder counts packets whose per-flow IP ID went backwards. The
	// generator gives every packet a globally increasing ID, so within one
	// flow the IDs must still increase: that proves per-flow FIFO order is
	// preserved while flows are multiplexed.
	BadOrder int
	// DupIDs counts IP IDs seen more than once. Under the small profiles used
	// by these tests the ID space (16 bit) is not wrapped.
	DupIDs int
	// FlowBytes tracks delivered wire bytes per flow for byte-fairness checks.
	FlowBytes map[int]uint64
}

// runProfile generates profile and drives a real engine with it.
func runProfile(t *testing.T, profile testgen.Profile, cfg config.Config) *runResult {
	t.Helper()
	return runProfileN(t, profile, cfg, 0)
}

// runProfileN is runProfile with a delivery budget (see runPacketsN).
func runProfileN(t *testing.T, profile testgen.Profile, cfg config.Config, maxDeliver int) *runResult {
	t.Helper()
	packets, err := profile.Generate()
	if err != nil {
		t.Fatal(err)
	}
	return runPacketsN(t, profile, packets, cfg, maxDeliver)
}

// runPackets drives a real engine with pre-generated packets. It is
// single-goroutine and VirtualClock-based so multi-flow assertions are exact.
func runPackets(t *testing.T, profile testgen.Profile, packets []testgen.Packet, cfg config.Config) *runResult {
	t.Helper()
	return runPacketsN(t, profile, packets, cfg, 0)
}

// runPacketsN is runPackets with an optional delivery budget. maxDeliver > 0
// stops after that many packets, which lets fairness tests observe the
// scheduler mid-run while every flow is still backlogged.
func runPacketsN(t *testing.T, profile testgen.Profile, packets []testgen.Packet, cfg config.Config, maxDeliver int) *runResult {
	t.Helper()
	startTs := profile.Start
	if len(packets) > 0 {
		startTs = packets[0].At
	}
	clk := clock.NewVirtualClock(startTs)
	eng, err := engine.New(cfg, clk, nil)
	if err != nil {
		t.Fatal(err)
	}
	pool := pkt.NewPool(65535)

	flowBySport := make(map[uint16]int, len(packets))
	for _, p := range packets {
		if len(p.Data) >= 22 {
			flowBySport[binary.BigEndian.Uint16(p.Data[20:22])] = p.Flow
		}
	}
	hashToFlow := make(map[uint32]int, profile.Flows)

	res := &runResult{
		Engine:        eng,
		FlowDelivered: make(map[int]int, profile.Flows),
		FlowDropped:   make(map[int]uint64, profile.Flows),
		FlowMarked:    make(map[int]uint64, profile.Flows),
		FlowBytes:     make(map[int]uint64, profile.Flows),
	}
	lastID := make(map[int]int, profile.Flows)
	seenID := make(map[uint16]struct{}, len(packets))
	next := 0
	stalls := 0

	done := func() bool {
		if maxDeliver > 0 && len(res.Delivered) >= maxDeliver {
			return true
		}
		return next >= len(packets) && eng.QueueLen() == 0
	}

	for !done() {
		now := clk.Now()
		progressed := false

		for next < len(packets) && packets[next].At <= now {
			b := pool.Get()
			b.SetData(packets[next].Data)
			r, err := eng.Enqueue(b, now)
			if err != nil || !r.Queued {
				pool.Put(b)
				res.Dropped++
			} else {
				res.Enqueued++
				hashToFlow[r.FlowHash] = packets[next].Flow
			}
			next++
			progressed = true
		}

		before := eng.QueueLen()
		for !done() {
			b, err := eng.Dequeue(now)
			if err != nil {
				t.Fatal(err)
			}
			if b == nil {
				break
			}
			marked := len(b.Data) > 1 && b.Data[1]&0x03 == 3
			if marked && !validIPv4Checksum(b.Data[:b.Len]) {
				res.BadChecksum++
			}
			flow := flowBySport[b.Info.SPort]
			id := int(binary.BigEndian.Uint16(b.Data[4:6]))
			if prev, ok := lastID[flow]; ok && id < prev {
				res.BadOrder++
			}
			lastID[flow] = id
			if _, dup := seenID[uint16(id)]; dup {
				res.DupIDs++
			} else {
				seenID[uint16(id)] = struct{}{}
			}
			res.Delivered = append(res.Delivered, departure{
				At: now, Flow: flow, Len: b.Len,
				Sojourn: now - b.EnqueueTS, Marked: marked,
			})
			res.FlowDelivered[flow]++
			res.FlowBytes[flow] += uint64(b.Len)
			res.Bytes += uint64(b.Len)
			pool.Put(b)
			progressed = true
		}
		if eng.QueueLen() < before {
			// AQM drops also count as progress and may be the only thing
			// Dequeue does this call.
			progressed = true
		}

		if done() {
			break
		}

		cand := clock.Never
		if next < len(packets) && packets[next].At > now {
			cand = packets[next].At
		}
		if dl, ok := eng.NextDeadline(now); ok && dl > now && dl < cand {
			cand = dl
		}
		if cand == clock.Never {
			if progressed {
				// Another pass at the same virtual instant: an AQM drop may
				// have exposed a different flow.
				continue
			}
			if next < len(packets) {
				cand = packets[next].At
			}
			if cand <= now {
				cand = now + 1
			}
		}
		if cand <= now {
			cand = now + 1
		}
		clk.AdvanceTo(cand)
		if progressed {
			stalls = 0
		} else {
			stalls++
			if stalls > 1_000_000 {
				t.Fatalf("no progress at %d ns (queued=%d next=%d/%d)", now, eng.QueueLen(), next, len(packets))
			}
		}
	}

	res.Span = time.Duration(clk.Now() - startTs)
	res.Snapshot = eng.Snapshot()
	for _, tin := range eng.Table().Tins {
		for i := range tin.Flows {
			f := &tin.Flows[i]
			if flow, ok := hashToFlow[f.Hash]; ok {
				res.FlowDropped[flow] += f.Dropped
				res.FlowMarked[flow] += f.ECNMarked
			}
		}
	}
	return res
}

func validIPv4Checksum(p []byte) bool {
	if len(p) < 20 || p[0]>>4 != 4 {
		return false
	}
	var sum uint32
	for i := 0; i+1 < 20; i += 2 {
		sum += uint32(p[i])<<8 | uint32(p[i+1])
	}
	for sum>>16 != 0 {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	return uint16(sum) == 0xffff
}

func percentile(ds []time.Duration, p float64) time.Duration {
	if len(ds) == 0 {
		return 0
	}
	sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
	rank := int(p*float64(len(ds))) - 1
	if rank < 0 {
		rank = 0
	}
	if rank >= len(ds) {
		rank = len(ds) - 1
	}
	return ds[rank]
}
