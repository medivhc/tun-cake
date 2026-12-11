// Command tunbench is a small UDP sender/receiver used by
// scripts/bench-tun.sh. It injects timestamped UDP datagrams through a real
// TUN device and measures one-way latency and loss on the receiving side.
//
// This helper deliberately uses only the standard library. Run it as root
// inside the network namespaces created by scripts/bench-tun.sh; it is not a
// general-purpose load generator.
package main

import (
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"net"
	"os"
	"sort"
	"sync"
	"time"
)

const (
	magic     = "TCB1"
	headerLen = 24 // magic(4) flow(2) phase(1) pad(1) seq(8) send_ns(8)
	minSize   = headerLen
)

type latencySummary struct {
	Samples int     `json:"samples"`
	P50NS   int64   `json:"p50_ns"`
	P90NS   int64   `json:"p90_ns"`
	P99NS   int64   `json:"p99_ns"`
	MaxNS   int64   `json:"max_ns"`
	MeanNS  float64 `json:"mean_ns"`
}

type sendResult struct {
	Mode         string  `json:"mode"`
	Flows        int     `json:"flows"`
	PacketSize   int     `json:"packet_size"`
	Sent         uint64  `json:"sent"`
	Bytes        uint64  `json:"bytes"`
	DurationS    float64 `json:"duration_s"`
	PPS          float64 `json:"pps"`
	OfferedMbps  float64 `json:"offered_mbps"`
	WriteErrors  uint64  `json:"write_errors"`
	TargetPPS    float64 `json:"target_pps"`
	WarmupSecond float64 `json:"warmup_s"`
}

type recvResult struct {
	Mode          string         `json:"mode"`
	PacketSize    int            `json:"packet_size"`
	Received      uint64         `json:"received"`
	WarmupPackets uint64         `json:"warmup_packets"`
	Malformed     uint64         `json:"malformed"`
	Duplicates    uint64         `json:"duplicates"`
	Gaps          uint64         `json:"gaps"`
	Bytes         uint64         `json:"bytes"`
	DurationS     float64        `json:"duration_s"`
	PPS           float64        `json:"pps"`
	ReceivedMbps  float64        `json:"received_mbps"`
	Latency       latencySummary `json:"latency_ns"`
}

func main() {
	mode := flag.String("mode", "send", "send|recv")
	addr := flag.String("addr", "10.99.1.2:9999", "destination (send) or listen address (recv)")
	size := flag.Int("size", 1200, "UDP payload bytes per packet (>=24)")
	pps := flag.Float64("pps", 0, "aggregate packets/s (send); 0 uses -mbps")
	mbps := flag.Float64("mbps", 0, "aggregate offered Mbit/s on the wire, IP+UDP (send)")
	flows := flag.Int("flows", 1, "parallel UDP flows (send)")
	duration := flag.Duration("duration", 10*time.Second, "measurement duration after warmup")
	warmup := flag.Duration("warmup", 2*time.Second, "warmup duration (send only)")
	idle := flag.Duration("idle", 2*time.Second, "receiver exits after this much silence")
	timeout := flag.Duration("timeout", 60*time.Second, "receiver hard timeout")
	jsonOut := flag.String("json-out", "", "write JSON result to this file (default stdout)")
	flag.Parse()

	if *size < minSize {
		fatalf("-size must be >= %d", minSize)
	}
	switch *mode {
	case "send":
		if *flows <= 0 {
			fatalf("-flows must be > 0")
		}
		targetPPS := *pps
		if targetPPS <= 0 {
			if *mbps <= 0 {
				fatalf("send: set -pps or -mbps")
			}
			wireBytes := float64(*size + 28) // IPv4 + UDP
			targetPPS = *mbps * 1e6 / (wireBytes * 8)
		}
		res := runSend(*addr, *size, targetPPS, *flows, *duration, *warmup)
		writeJSON(*jsonOut, res)
	case "recv":
		res := runRecv(*addr, *size, *idle, *timeout)
		writeJSON(*jsonOut, res)
	default:
		fatalf("unknown -mode %q (want send|recv)", *mode)
	}
}

func runSend(addr string, size int, targetPPS float64, flows int, duration, warmup time.Duration) sendResult {
	dst, err := net.ResolveUDPAddr("udp4", addr)
	if err != nil {
		fatalf("resolve %s: %v", addr, err)
	}
	perFlow := targetPPS / float64(flows)
	period := time.Duration(float64(time.Second) / perFlow)
	if period <= 0 {
		period = time.Nanosecond
	}

	start := time.Now()
	warmupEnd := start.Add(warmup)
	end := warmupEnd.Add(duration)

	type flowResult struct {
		sent  uint64
		bytes uint64
		errs  uint64
		first time.Time
		last  time.Time
	}
	results := make([]flowResult, flows)
	var wg sync.WaitGroup
	for i := 0; i < flows; i++ {
		wg.Add(1)
		go func(flow int) {
			defer wg.Done()
			conn, err := net.DialUDP("udp4", nil, dst)
			if err != nil {
				results[flow].errs++
				return
			}
			defer conn.Close()
			_ = conn.SetWriteBuffer(4 << 20)
			buf := make([]byte, size)
			copy(buf[:4], magic)
			binary.LittleEndian.PutUint16(buf[4:6], uint16(flow))
			var seq uint64
			var r flowResult
			next := start
			for {
				now := time.Now()
				if !now.Before(end) {
					break
				}
				if now.Before(next) {
					time.Sleep(next.Sub(now))
					now = time.Now()
					if !now.Before(end) {
						break
					}
				}
				phase := byte(0)
				if !now.Before(warmupEnd) {
					phase = 1
				}
				buf[6] = phase
				binary.LittleEndian.PutUint64(buf[8:16], seq)
				binary.LittleEndian.PutUint64(buf[16:24], uint64(now.UnixNano()))
				n, err := conn.Write(buf)
				if err != nil {
					r.errs++
				} else if phase == 1 {
					r.sent++
					r.bytes += uint64(n)
					if r.first.IsZero() {
						r.first = now
					}
					r.last = now
				}
				seq++
				next = next.Add(period)
				// If the scheduler fell far behind, resynchronise instead
				// of emitting an artificial burst.
				if now.Sub(next) > 20*time.Millisecond {
					next = now
				}
			}
			results[flow] = r
		}(i)
	}
	wg.Wait()

	var out sendResult
	out.Mode = "send"
	out.Flows = flows
	out.PacketSize = size
	out.TargetPPS = targetPPS
	out.WarmupSecond = warmup.Seconds()
	first := time.Time{}
	last := time.Time{}
	for _, r := range results {
		out.Sent += r.sent
		out.Bytes += r.bytes
		out.WriteErrors += r.errs
		if !r.first.IsZero() && (first.IsZero() || r.first.Before(first)) {
			first = r.first
		}
		if r.last.After(last) {
			last = r.last
		}
	}
	if !first.IsZero() && last.After(first) {
		elapsed := last.Sub(first).Seconds()
		out.DurationS = elapsed
		out.PPS = float64(out.Sent) / elapsed
		wireBytes := out.Bytes + out.Sent*28 // IPv4 + UDP headers
		out.OfferedMbps = float64(wireBytes*8) / elapsed / 1e6
	}
	return out
}

func runRecv(addr string, size int, idle, timeout time.Duration) recvResult {
	laddr, err := net.ResolveUDPAddr("udp4", addr)
	if err != nil {
		fatalf("resolve %s: %v", addr, err)
	}
	conn, err := net.ListenUDP("udp4", laddr)
	if err != nil {
		fatalf("listen %s: %v", addr, err)
	}
	defer conn.Close()
	_ = conn.SetReadBuffer(64 << 20)

	var out recvResult
	out.Mode = "recv"
	out.PacketSize = size
	var latencies []int64
	lastSeq := make(map[uint16]uint64)
	seen := make(map[uint16]bool)
	first := time.Time{}
	last := time.Time{}
	overall := time.Now().Add(timeout)
	buf := make([]byte, 65536)

	for {
		if time.Now().After(overall) {
			break
		}
		deadline := time.Now().Add(idle)
		if deadline.After(overall) {
			deadline = overall
		}
		_ = conn.SetReadDeadline(deadline)
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				if out.Received > 0 {
					break
				}
				continue
			}
			break
		}
		now := time.Now()
		if n < headerLen || string(buf[:4]) != magic {
			out.Malformed++
			continue
		}
		flow := binary.LittleEndian.Uint16(buf[4:6])
		phase := buf[6]
		seq := binary.LittleEndian.Uint64(buf[8:16])
		sendNS := int64(binary.LittleEndian.Uint64(buf[16:24]))
		if phase == 0 {
			out.WarmupPackets++
			continue
		}
		out.Received++
		out.Bytes += uint64(n)
		if first.IsZero() {
			first = now
		}
		last = now

		if seen[flow] {
			if seq <= lastSeq[flow] {
				out.Duplicates++
			} else if seq > lastSeq[flow]+1 {
				out.Gaps += seq - lastSeq[flow] - 1
			}
		}
		seen[flow] = true
		lastSeq[flow] = seq

		lat := now.UnixNano() - sendNS
		if lat > 0 && lat < int64(60*time.Second) {
			latencies = append(latencies, lat)
		}
	}
	if !first.IsZero() && last.After(first) {
		out.DurationS = last.Sub(first).Seconds()
		out.PPS = float64(out.Received) / out.DurationS
		wireBytes := out.Bytes + out.Received*28 // IPv4 + UDP headers
		out.ReceivedMbps = float64(wireBytes*8) / out.DurationS / 1e6
	}
	out.Latency = summarize(latencies)
	return out
}

func summarize(xs []int64) latencySummary {
	n := len(xs)
	if n == 0 {
		return latencySummary{}
	}
	sort.Slice(xs, func(i, j int) bool { return xs[i] < xs[j] })
	var sum float64
	for _, x := range xs {
		sum += float64(x)
	}
	quantile := func(p float64) int64 {
		if n == 1 {
			return xs[0]
		}
		idx := int(math.Ceil(p*float64(n))) - 1
		if idx < 0 {
			idx = 0
		}
		if idx >= n {
			idx = n - 1
		}
		return xs[idx]
	}
	return latencySummary{
		Samples: n,
		P50NS:   quantile(0.50),
		P90NS:   quantile(0.90),
		P99NS:   quantile(0.99),
		MaxNS:   xs[n-1],
		MeanNS:  sum / float64(n),
	}
}

func writeJSON(path string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fatalf("json: %v", err)
	}
	b = append(b, '\n')
	if path == "" {
		_, _ = os.Stdout.Write(b)
		return
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		fatalf("write %s: %v", path, err)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "tunbench: "+format+"\n", args...)
	os.Exit(2)
}
