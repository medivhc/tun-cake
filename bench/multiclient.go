package bench

import (
	"fmt"
	"net/netip"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/testgen"
)

// ClientSpec describes one concurrent client for the multi-client matrix.
// Each client owns Conns independent five-tuples; packets from all clients are
// interleaved round-robin, so every client offers the same packet count even
// when the connection fan-out is uneven.
type ClientSpec struct {
	Name  string     `json:"name"`
	Conns int        `json:"conns"`
	Src   netip.Addr `json:"src,omitempty"`
}

// ClientStats is the per-client accounting exposed by MultiClientResult.
type ClientStats struct {
	Name             string `json:"name"`
	Conns            int    `json:"conns"`
	OfferedPackets   uint64 `json:"offered_packets"`
	OfferedBytes     uint64 `json:"offered_bytes"`
	DeliveredPackets uint64 `json:"delivered_packets"`
	DeliveredBytes   uint64 `json:"delivered_bytes"`
}

// MultiClientProfile is a deterministic multi-client traffic profile. Packets
// are generated in virtual time with the same CBR/Poisson/burst rules as
// testgen.Profile, but the source address is grouped per client.
type MultiClientProfile struct {
	Name     string        `json:"name"`
	Clients  []ClientSpec  `json:"clients"`
	Packets  int           `json:"packets"`
	Sizes    []int         `json:"sizes,omitempty"`
	Size     int           `json:"size,omitempty"`
	Pattern  Pattern       `json:"pattern"`
	Interval time.Duration `json:"interval"`
	Burst    int           `json:"burst,omitempty"`
	BurstGap time.Duration `json:"burst_gap,omitempty"`
	Seed     uint64        `json:"seed"`
	ECT      bool          `json:"ect"`
}

// MultiClientResult embeds the ordinary Result and adds per-client delivery
// accounting plus a min/max fairness ratio (1.0 means every client received
// exactly the same number of bytes).
type MultiClientResult struct {
	Result
	Clients  []ClientStats `json:"clients"`
	Fairness float64       `json:"fairness_min_max"`
}

func (p MultiClientProfile) normalizedClients() ([]ClientSpec, error) {
	if len(p.Clients) == 0 {
		return nil, fmt.Errorf("bench: multiclient needs at least one client")
	}
	out := make([]ClientSpec, len(p.Clients))
	total := 0
	for i, c := range p.Clients {
		if c.Conns <= 0 {
			return nil, fmt.Errorf("bench: client %d has %d connections", i, c.Conns)
		}
		if c.Name == "" {
			c.Name = fmt.Sprintf("client-%d", i+1)
		}
		if !c.Src.IsValid() {
			c.Src = netip.AddrFrom4([4]byte{10, byte(i + 1), 0, 1})
		}
		out[i] = c
		total += c.Conns
	}
	if total > 65535 {
		return nil, fmt.Errorf("bench: %d total connections exceeds 65535", total)
	}
	return out, nil
}

func (p MultiClientProfile) baseProfile(clients []ClientSpec) Profile {
	total := 0
	for _, c := range clients {
		total += c.Conns
	}
	return Profile{
		Name:     p.Name,
		Packets:  p.Packets,
		Flows:    total,
		Sizes:    p.Sizes,
		Size:     p.Size,
		Pattern:  p.Pattern,
		Interval: p.Interval,
		Burst:    p.Burst,
		BurstGap: p.BurstGap,
		Seed:     p.Seed,
		ECT:      p.ECT,
	}
}

// Generate builds the multi-client packet slice. flowOwner maps each generated
// flow id to its client index.
func (p MultiClientProfile) generate() ([]testgen.Packet, []int, error) {
	clients, err := p.normalizedClients()
	if err != nil {
		return nil, nil, err
	}
	base := p.baseProfile(clients)
	if base.Name == "" {
		base.Name = "multiclient"
	}
	arrivals, err := base.Generate()
	if err != nil {
		return nil, nil, err
	}
	if p.Packets < 0 {
		return nil, nil, fmt.Errorf("bench: packets must be >= 0")
	}

	flowBase := make([]int, len(clients))
	flowOwner := make([]int, base.Flows)
	nextFlow := 0
	for ci, c := range clients {
		flowBase[ci] = nextFlow
		for j := 0; j < c.Conns; j++ {
			flowOwner[nextFlow] = ci
			nextFlow++
		}
	}

	sizes := base.EffectiveSizes()
	out := make([]testgen.Packet, p.Packets)
	dst := netip.AddrFrom4([4]byte{172, 16, 0, 1})
	for i := 0; i < p.Packets; i++ {
		ci := i % len(clients)
		conn := (i / len(clients)) % clients[ci].Conns
		flow := flowBase[ci] + conn
		spec := testgen.FlowSpec{
			Src:   clients[ci].Src,
			Dst:   dst,
			SPort: uint16(20000 + flow),
			DPort: 443,
			Proto: 6,
			ECT:   p.ECT,
		}
		data := testgen.BuildIPv4(spec, sizes[i%len(sizes)], i)
		out[i] = testgen.Packet{
			At:   arrivals[i].At,
			Flow: flow,
			Len:  len(data),
			Data: data,
		}
	}
	return out, flowOwner, nil
}

// Generate returns the packets in virtual-time order.
func (p MultiClientProfile) Generate() ([]testgen.Packet, error) {
	packets, _, err := p.generate()
	return packets, err
}

// RunMultiClient drives one Engine with round-robin traffic from every client
// and reports per-client delivery. The offered load is equal per client by
// construction; the fairness ratio measures whether host/flow isolation kept
// it that way through the scheduler.
func RunMultiClient(profile MultiClientProfile, cfg config.Config) (MultiClientResult, error) {
	packets, flowOwner, err := profile.generate()
	if err != nil {
		return MultiClientResult{}, err
	}
	clients, err := profile.normalizedClients()
	if err != nil {
		return MultiClientResult{}, err
	}
	base := profile.baseProfile(clients)
	if base.Name == "" {
		base.Name = "multiclient"
	}

	stats := make([]ClientStats, len(clients))
	srcToClient := make(map[netip.Addr]int, len(clients))
	for i, c := range clients {
		stats[i] = ClientStats{Name: c.Name, Conns: c.Conns}
		srcToClient[c.Src] = i
	}
	for _, p := range packets {
		ci := flowOwner[p.Flow]
		stats[ci].OfferedPackets++
		stats[ci].OfferedBytes += uint64(p.Len)
	}

	res, err := RunPackets(base, packets, cfg, func(b *pkt.Buffer) {
		if !b.Info.Src.IsValid() {
			return
		}
		if ci, ok := srcToClient[b.Info.Src]; ok {
			stats[ci].DeliveredPackets++
			stats[ci].DeliveredBytes += uint64(b.Len)
		}
	})
	if err != nil {
		return MultiClientResult{}, err
	}

	minBytes, maxBytes := uint64(0), uint64(0)
	for i, c := range stats {
		if c.OfferedPackets == 0 {
			continue
		}
		if i == 0 || c.DeliveredBytes < minBytes {
			minBytes = c.DeliveredBytes
		}
		if c.DeliveredBytes > maxBytes {
			maxBytes = c.DeliveredBytes
		}
	}
	fairness := 1.0
	if maxBytes > 0 {
		fairness = float64(minBytes) / float64(maxBytes)
	}
	res.Mode = "multiclient"
	return MultiClientResult{Result: res, Clients: stats, Fairness: fairness}, nil
}
