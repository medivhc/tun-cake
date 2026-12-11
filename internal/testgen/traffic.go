// Package testgen builds deterministic synthetic IP traffic for tun-cake
// tests and benchmarks.
//
// It intentionally has no dependency on a real TUN device: packets are built in
// memory and can be fed through engine.Engine with a VirtualClock, so results
// are deterministic and CI-friendly. The bench command and the integration test
// suite share this generator so their scenarios stay in sync.
package testgen

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/rand"
	"net/netip"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
)

// Pattern selects the packet arrival process.
type Pattern uint8

const (
	// CBR is constant bit rate: one packet every Interval (or Burst packets
	// at the same instant, then BurstGap between groups).
	CBR Pattern = iota
	// Poisson uses exponentially distributed inter-arrival times with mean
	// Interval. It needs a non-zero Interval.
	Poisson
)

// String implements fmt.Stringer.
func (p Pattern) String() string {
	switch p {
	case Poisson:
		return "poisson"
	default:
		return "cbr"
	}
}

// ParsePattern parses the CLI spelling of a Pattern.
func ParsePattern(s string) (Pattern, error) {
	switch s {
	case "cbr", "constant":
		return CBR, nil
	case "poisson", "exp":
		return Poisson, nil
	default:
		return CBR, fmt.Errorf("bench: unknown pattern %q (want cbr|poisson)", s)
	}
}

// FlowSpec describes one synthetic five-tuple.
type FlowSpec struct {
	Src, Dst     netip.Addr
	SPort, DPort uint16
	Proto        uint8 // 6=TCP, 17=UDP
	DSCP         uint8
	ECT          bool // ECT(0) when true
}

// Packet is one generated IP packet and its virtual enqueue time.
type Packet struct {
	At   clock.Timestamp
	Flow int
	Len  int
	Data []byte
}

// Profile is a deterministic synthetic traffic description.
type Profile struct {
	Name     string
	Packets  int           // number of packets to generate
	Flows    int           // number of distinct five-tuples (1..65535)
	Sizes    []int         // packet sizes cycled per packet; empty uses Size
	Size     int           // single packet size when Sizes is empty
	Pattern  Pattern       // CBR or Poisson
	Interval time.Duration // mean inter-arrival; 0 means "all at Start"
	Start    clock.Timestamp
	Seed     uint64
	Burst    int           // packets per burst (CBR only, <=1 means off)
	BurstGap time.Duration // gap between bursts; <=0 falls back to Interval

	MixedProto bool // alternate TCP/UDP per flow
	DSCP       uint8
	// DSCPs, when non-empty, is a per-flow DSCP cycle that overrides DSCP.
	// It lets a single deterministic profile spread flows across diffserv tins.
	DSCPs []uint8
	ECT   bool
	// ECTFlows, when > 0, marks flows [0,ECTFlows) ECT(0) and the rest
	// Not-ECT. Zero uses ECT for every flow. Used by mixed-ECN integration
	// tests.
	ECTFlows int
}

// DefaultProfile is a 10k pps mixed-size profile that fits in a few tens of MB.
func DefaultProfile() Profile {
	return Profile{
		Name:       "default-mixed",
		Packets:    100000,
		Flows:      100,
		Sizes:      []int{64, 512, 1500},
		Pattern:    CBR,
		Interval:   100 * time.Microsecond, // 10k pps
		Seed:       12345,
		MixedProto: true,
		ECT:        true,
	}
}

// Validate checks the profile before generation.
func (p Profile) Validate() error {
	if p.Packets < 0 {
		return fmt.Errorf("bench: packets must be >= 0")
	}
	if p.Flows <= 0 || p.Flows > 65535 {
		return fmt.Errorf("bench: flows must be in 1..65535 (got %d)", p.Flows)
	}
	sizes := p.effectiveSizes()
	for _, s := range sizes {
		if s < 40 || s > 65535 {
			return fmt.Errorf("bench: packet size %d out of range 40..65535", s)
		}
	}
	if len(p.Sizes) == 0 && p.Size == 0 && p.Packets > 0 {
		return fmt.Errorf("bench: set Size or Sizes")
	}
	if p.Pattern == Poisson && p.Interval <= 0 && p.Packets > 1 {
		return fmt.Errorf("bench: poisson needs Interval > 0")
	}
	if p.Interval < 0 {
		return fmt.Errorf("bench: interval must be >= 0")
	}
	if p.Burst < 0 {
		return fmt.Errorf("bench: burst must be >= 0")
	}
	return nil
}

func (p Profile) effectiveSizes() []int {
	if len(p.Sizes) > 0 {
		return p.Sizes
	}
	if p.Size > 0 {
		return []int{p.Size}
	}
	return []int{1500}
}

// EffectiveSizes returns the packet-size cycle after defaults. It is exported
// for the benchmark harness and tests that report the scenario shape.
func (p Profile) EffectiveSizes() []int { return p.effectiveSizes() }

// FlowFor returns the deterministic five-tuple for flow i.
func (p Profile) FlowFor(i int) FlowSpec {
	n := uint32(i + 1)
	dscp := p.DSCP
	if len(p.DSCPs) > 0 {
		dscp = p.DSCPs[i%len(p.DSCPs)]
	}
	f := FlowSpec{
		Src:   netip.AddrFrom4([4]byte{10, byte(n >> 16), byte(n >> 8), byte(n)}),
		Dst:   netip.AddrFrom4([4]byte{172, 16, byte(n >> 8), byte(n)}),
		SPort: uint16(1024 + (i % 60000)),
		DSCP:  dscp & 0x3f,
		ECT:   p.ECT,
	}
	if p.ECTFlows > 0 {
		f.ECT = i < p.ECTFlows
	}
	if p.MixedProto && i%2 == 1 {
		f.Proto = 17
		f.DPort = 53
	} else {
		f.Proto = 6
		f.DPort = 443
	}
	return f
}

// Generate builds the whole profile in memory. For very large (millions of
// packets) profiles prefer a streaming consumer; the harness keeps this simple
// on purpose.
func (p Profile) Generate() ([]Packet, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	sizes := p.effectiveSizes()
	out := make([]Packet, 0, p.Packets)
	var rng *rand.Rand
	if p.Pattern == Poisson {
		rng = rand.New(rand.NewSource(int64(p.Seed)))
	}
	t := p.Start
	for i := 0; i < p.Packets; i++ {
		if i > 0 {
			switch p.Pattern {
			case Poisson:
				u := rng.Float64()
				for u == 0 {
					u = rng.Float64()
				}
				gap := time.Duration(-math.Log(1-u) * float64(p.Interval))
				if gap < 0 {
					gap = 0
				}
				t += clock.Timestamp(gap)
			default:
				if p.Burst > 1 {
					if i%p.Burst == 0 {
						gap := p.BurstGap
						if gap <= 0 {
							gap = p.Interval
						}
						t += clock.Timestamp(gap)
					}
				} else if p.Interval > 0 {
					t += clock.Timestamp(p.Interval)
				}
			}
		}
		size := sizes[i%len(sizes)]
		flow := i % p.Flows
		data := BuildIPv4(p.FlowFor(flow), size, i)
		out = append(out, Packet{At: t, Flow: flow, Len: len(data), Data: data})
	}
	return out, nil
}

// TotalBytes sums the wire length of a packet slice.
func TotalBytes(pkts []Packet) uint64 {
	var n uint64
	for _, p := range pkts {
		n += uint64(p.Len)
	}
	return n
}

// BuildIPv4 builds a minimal but valid IPv4 TCP/UDP packet. The TCP/UDP
// checksum is left zero (the classifier only needs ports/flags); the IPv4
// header checksum is filled in so pcap captures are well-formed.
func BuildIPv4(f FlowSpec, size, seq int) []byte {
	proto := f.Proto
	if proto != 6 && proto != 17 {
		proto = 6
	}
	l4 := 8
	if proto == 6 {
		l4 = 20
	}
	if size < 20+l4 {
		size = 20 + l4
	}
	if size > 65535 {
		size = 65535
	}
	p := make([]byte, size)
	p[0] = 0x45 // IPv4, IHL=5
	binary.BigEndian.PutUint16(p[2:4], uint16(size))
	binary.BigEndian.PutUint16(p[4:6], uint16(seq))
	p[6] = 0x40 // DF
	p[8] = 64   // TTL
	p[9] = proto
	tos := (f.DSCP & 0x3f) << 2
	if f.ECT {
		tos |= 0x02 // ECT(0)
	}
	p[1] = tos
	src := f.Src
	if !src.Is4() {
		src = netip.AddrFrom4([4]byte{10, 0, 0, 1})
	}
	dst := f.Dst
	if !dst.Is4() {
		dst = netip.AddrFrom4([4]byte{10, 0, 0, 2})
	}
	src4 := src.As4()
	dst4 := dst.As4()
	copy(p[12:16], src4[:])
	copy(p[16:20], dst4[:])
	binary.BigEndian.PutUint16(p[20:22], f.SPort)
	binary.BigEndian.PutUint16(p[22:24], f.DPort)

	switch proto {
	case 6:
		binary.BigEndian.PutUint32(p[24:28], uint32(seq)) // seq
		binary.BigEndian.PutUint32(p[28:32], 1)           // ack
		p[32] = 0x50                                      // data offset 5
		p[33] = 0x10                                      // ACK
		binary.BigEndian.PutUint16(p[34:36], 65535)       // window
	case 17:
		binary.BigEndian.PutUint16(p[24:26], uint16(size-20)) // UDP length
	}
	// Deterministic payload so the compiler cannot merge identical buffers.
	for i := 20 + l4; i < size; i++ {
		p[i] = byte(seq + i)
	}
	putIPv4Checksum(p)
	return p
}

// BuildTCP builds an IPv4 TCP segment with explicit sequence, acknowledgement
// and flags. It is used by ACK-filter scenarios that need cumulative ACKs.
// The IP checksum remains valid because the TCP header is outside its scope.
func BuildTCP(f FlowSpec, size int, seq, ack uint32, flags uint8) []byte {
	if size < 40 {
		size = 40
	}
	f.Proto = 6
	p := BuildIPv4(f, size, int(seq))
	binary.BigEndian.PutUint32(p[24:28], seq)
	binary.BigEndian.PutUint32(p[28:32], ack)
	p[33] = flags
	return p
}

func putIPv4Checksum(p []byte) {
	if len(p) < 20 {
		return
	}
	p[10], p[11] = 0, 0
	var sum uint32
	for i := 0; i+1 < 20; i += 2 {
		sum += uint32(binary.BigEndian.Uint16(p[i : i+2]))
	}
	for sum>>16 != 0 {
		sum = (sum & 0xffff) + (sum >> 16)
	}
	binary.BigEndian.PutUint16(p[10:12], ^uint16(sum))
}
