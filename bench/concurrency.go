package bench

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/pkt"
)

// ConnectionStats is the per-connection accounting for one concurrency run.
// A "connection" is one distinct five-tuple, i.e. one flow in the engine.
type ConnectionStats struct {
	Index            int    `json:"index"`
	OfferedPackets   uint64 `json:"offered_packets"`
	OfferedBytes     uint64 `json:"offered_bytes"`
	DeliveredPackets uint64 `json:"delivered_packets"`
	DeliveredBytes   uint64 `json:"delivered_bytes"`
}

// ConcurrencyResult embeds the ordinary Result and adds per-connection service
// accounting. Fairness is the min/max ratio of delivered/offered bytes across
// connections: 1.0 means every connection was served in proportion to what it
// offered, regardless of packet-size mix or which connections were busier.
type ConcurrencyResult struct {
	Result
	Connections   int               `json:"connections"`
	Fairness      float64           `json:"fairness_min_max"`
	MinService    float64           `json:"min_service_ratio"`
	MaxService    float64           `json:"max_service_ratio"`
	PerConnection []ConnectionStats `json:"per_connection"`
}

// ParseConnections parses a comma-separated gradient such as "1,8,64,256".
// Duplicates are removed while preserving the requested order so a typo cannot
// silently run the same point twice.
func ParseConnections(s string) ([]int, error) {
	if strings.TrimSpace(s) == "" {
		return nil, fmt.Errorf("bench: -conns is empty")
	}
	seen := make(map[int]bool)
	var out []int
	for _, raw := range strings.Split(s, ",") {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return nil, fmt.Errorf("bench: bad connection count %q (want >0)", raw)
		}
		if n > 65535 {
			return nil, fmt.Errorf("bench: connection count %d exceeds 65535", n)
		}
		if seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("bench: no connection counts parsed from %q", s)
	}
	return out, nil
}

type connectionKey struct {
	src, dst     netip.Addr
	sport, dport uint16
	proto        uint8
}

func keyForSpec(f FlowSpec) connectionKey {
	return connectionKey{
		src: f.Src, dst: f.Dst,
		sport: f.SPort, dport: f.DPort,
		proto: f.Proto,
	}
}

func keyForInfo(info pkt.Info) connectionKey {
	return connectionKey{
		src: info.Src, dst: info.Dst,
		sport: info.SPort, dport: info.DPort,
		proto: info.Proto,
	}
}

// RunConcurrency drives one Engine with a deterministic traffic profile and
// records delivery per connection. The offered load is identical to
// bench.Run; only the accounting is new.
func RunConcurrency(profile Profile, cfg config.Config) (ConcurrencyResult, error) {
	if err := profile.Validate(); err != nil {
		return ConcurrencyResult{}, err
	}
	pkts, err := profile.Generate()
	if err != nil {
		return ConcurrencyResult{}, err
	}

	// FlowFor(i) is exactly the five-tuple used by packet.Flow == i. Build the
	// reverse map once so the sink does not hash or allocate per packet.
	conns := make([]ConnectionStats, profile.Flows)
	index := make(map[connectionKey]int, profile.Flows)
	for i := 0; i < profile.Flows; i++ {
		conns[i].Index = i
		index[keyForSpec(profile.FlowFor(i))] = i
	}
	for _, p := range pkts {
		if p.Flow < 0 || p.Flow >= len(conns) {
			return ConcurrencyResult{}, fmt.Errorf("bench: packet flow %d out of range 0..%d", p.Flow, len(conns)-1)
		}
		conns[p.Flow].OfferedPackets++
		conns[p.Flow].OfferedBytes += uint64(p.Len)
	}

	res, err := RunPackets(profile, pkts, cfg, func(b *pkt.Buffer) {
		i, ok := index[keyForInfo(b.Info)]
		if !ok {
			return
		}
		conns[i].DeliveredPackets++
		conns[i].DeliveredBytes += uint64(b.Len)
	})
	if err != nil {
		return ConcurrencyResult{}, err
	}
	res.Mode = "concurrency"

	minService, maxService := 1.0, 0.0
	have := false
	for _, c := range conns {
		if c.OfferedBytes == 0 {
			continue
		}
		ratio := float64(c.DeliveredBytes) / float64(c.OfferedBytes)
		if !have || ratio < minService {
			minService = ratio
		}
		if !have || ratio > maxService {
			maxService = ratio
		}
		have = true
	}
	fairness := 1.0
	if have && maxService > 0 {
		fairness = minService / maxService
	}

	return ConcurrencyResult{
		Result:        res,
		Connections:   profile.Flows,
		Fairness:      fairness,
		MinService:    minService,
		MaxService:    maxService,
		PerConnection: conns,
	}, nil
}
