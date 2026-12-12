// Package bench contains the software performance harness used for tun-cake
// baselines. The synthetic traffic generator itself lives in internal/testgen
// and is aliased here so the benchmark command and integration tests share one
// scenario definition.
package bench

import "github.com/medivhc/tun-cake/internal/testgen"

// Pattern selects the packet arrival process.
type Pattern = testgen.Pattern

const (
	// CBR is constant bit rate.
	CBR = testgen.CBR
	// Poisson uses exponentially distributed inter-arrival times.
	Poisson = testgen.Poisson
)

// FlowSpec describes one synthetic five-tuple.
type FlowSpec = testgen.FlowSpec

// Packet is one generated IP packet and its virtual enqueue time.
type Packet = testgen.Packet

// Profile is a deterministic synthetic traffic description.
type Profile = testgen.Profile

// ParsePattern parses the CLI spelling of a Pattern.
func ParsePattern(s string) (Pattern, error) { return testgen.ParsePattern(s) }

// DefaultProfile is a 10k pps mixed-size profile.
func DefaultProfile() Profile { return testgen.DefaultProfile() }

// BuildIPv4 builds a minimal but valid IPv4 TCP/UDP packet.
func BuildIPv4(f FlowSpec, size, seq int) []byte { return testgen.BuildIPv4(f, size, seq) }

// BuildTCP builds an IPv4 TCP segment with explicit sequence, ack and flags.
func BuildTCP(f FlowSpec, size int, seq, ack uint32, flags uint8) []byte {
	return testgen.BuildTCP(f, size, seq, ack, flags)
}

// TotalBytes sums the wire length of a packet slice.
func TotalBytes(pkts []Packet) uint64 { return testgen.TotalBytes(pkts) }
