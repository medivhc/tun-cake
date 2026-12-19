package control

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/medivhc/tun-cake/internal/stats"
)

// Output formats accepted by the query subcommands.
const (
	FormatTable = "table"
	FormatJSON  = "json"
)

// NormalizeFormat validates a user-supplied output format.
func NormalizeFormat(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", FormatTable:
		return FormatTable, nil
	case FormatJSON:
		return FormatJSON, nil
	default:
		return "", fmt.Errorf("unknown output format %q (want table|json)", s)
	}
}

// WriteStatus renders a status reply as JSON or a human-readable table.
func WriteStatus(w io.Writer, st *Status, format string) error {
	if st == nil {
		return fmt.Errorf("control: nil status")
	}
	f, err := NormalizeFormat(format)
	if err != nil {
		return err
	}
	if f == FormatJSON {
		return writeJSON(w, st)
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintf(tw, "tun-cake status\n")
	writeKV(tw, "version", st.Version)
	writeKV(tw, "pid", strconv.Itoa(st.PID))
	writeKV(tw, "uptime", humanDuration(st.UptimeNS))
	writeKV(tw, "snapshot", st.SnapshotAt.Format(time.RFC3339Nano))
	writeKV(tw, "socket", st.Socket)
	writeKV(tw, "tun", fmt.Sprintf("%s (mtu=%d)", st.Config.Tun, st.Config.MTU))
	writeKV(tw, "rate", humanBitRate(st.Config.RateBits))
	writeKV(tw, "flow mode", st.Config.FlowMode)
	writeKV(tw, "tin mode", st.Config.TinMode)
	writeKV(tw, "cobalt", fmt.Sprintf("interval=%s target=%s",
		humanDuration(st.Config.IntervalNS), humanDuration(st.Config.TargetNS)))
	writeKV(tw, "conn timeout", humanDuration(st.Config.ConnTimeoutNS))
	writeKV(tw, "classify", fmt.Sprintf("%.2f%% hit (hits=%d misses=%d)",
		st.ClassifyHitRate, st.Global.ClassifyHits, st.Global.ClassifyMisses))
	writeKV(tw, "packets", fmt.Sprintf("%d (bytes=%s)", st.Global.Packets, humanBytes(int64(st.Global.Bytes))))
	writeKV(tw, "drops", fmt.Sprintf("%d (blue=%d overlimit=%d ack=%d buffer=%d ingress=%d)",
		st.Global.Drops, st.Global.BlueDrops, st.Global.Overlimits,
		st.Global.AckDrops, st.Global.BufferDrops, st.Global.IngressDrops))
	writeKV(tw, "ecn marks", strconv.FormatUint(st.Global.ECNMarks, 10))
	writeKV(tw, "queues", fmt.Sprintf("active=%d flows=%d active_flows=%d",
		st.ActiveQueues, st.FlowCount, st.ActiveFlows))
	writeKV(tw, "connections", fmt.Sprintf("new=%d closed=%d abnormal=%d",
		st.Connections.New, st.Connections.Closed, st.Connections.Abnormal))
	writeKV(tw, "trace cache", fmt.Sprintf("capacity=%d ring_len=%d emitted=%d dropped=%d truncated=%d rejected=%d written=%d write_errors=%d segments=%d",
		st.Trace.Capacity, st.Trace.RingLen, st.Trace.Emitted, st.Trace.Dropped,
		st.Trace.Truncated, st.Trace.Rejected, st.Trace.Written,
		st.Trace.WriteErrors, st.Trace.Segments))
	writeKV(tw, "trace disk", fmt.Sprintf("persist=%t closed=%t segment_files=%d segment_bytes=%s",
		st.Trace.Persist, st.Trace.Closed, st.Trace.SegmentFiles,
		humanBytes(st.Trace.SegmentBytes)))
	if err := tw.Flush(); err != nil {
		return err
	}

	fmt.Fprintf(w, "\ntins\n")
	tw = tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "TIN\tBACKLOG\tSENT\tBYTES\tDROPS\tACKDROPS\tECN\tHIT%\tACTIVE(S/B/D)\tAVG DELAY")
	if len(st.Tins) == 0 {
		fmt.Fprintln(tw, "-\t-\t-\t-\t-\t-\t-\t-\t-\t-")
	}
	for i, t := range st.Tins {
		fmt.Fprintf(tw, "%d\t%s\t%d\t%s\t%d\t%d\t%d\t%.2f%%\t%d/%d/%d\t%s\n",
			i, humanBytes(int64(t.BacklogBytes)), t.SentPackets, humanBytes(int64(t.SentBytes)),
			t.Dropped, t.AckDrops, t.ECNMarked, ratio(t.ClassifyHits, t.ClassifyMisses),
			t.ActiveSparse, t.ActiveBulk, t.ActiveDecaying, humanDuration(int64(t.AvgDelay)))
	}
	return tw.Flush()
}

// WriteFlows renders the connection table as JSON or a human-readable table.
func WriteFlows(w io.Writer, res *FlowResult, format string) error {
	if res == nil {
		return fmt.Errorf("control: nil flow result")
	}
	f, err := NormalizeFormat(format)
	if err != nil {
		return err
	}
	if f == FormatJSON {
		return writeJSON(w, res)
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "TIN\tHASH\tSTATE\tACT\tQLEN\tBACKLOG\tDROPS\tACKDROPS\tECN\tPKTS\tBYTES\tIDLE\tPROTO\tFLOW")
	for _, fl := range res.Flows {
		active := "-"
		if fl.Active {
			active = "*"
		}
		state := fl.State
		if state == "" {
			state = "-"
		}
		proto := fl.Proto
		if proto == "" {
			proto = "-"
		}
		fmt.Fprintf(tw, "%d\t0x%08x\t%s\t%s\t%d\t%s\t%d\t%d\t%d\t%d\t%s\t%s\t%s\t%s\n",
			fl.Tin, fl.Hash, state, active, fl.QLen, humanBytes(int64(fl.Backlog)),
			fl.Dropped, fl.AckDropped, fl.ECNMarked, fl.Packets, humanBytes(int64(fl.Bytes)),
			humanDuration(fl.IdleNS), proto, flowTuple(fl))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(w, "\nshowing %d of %d flows\n", res.Shown, res.Total)
	return nil
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func writeKV(w io.Writer, key, value string) {
	fmt.Fprintf(w, "  %s\t%s\n", key, value)
}

func flowTuple(f stats.FlowSnapshot) string {
	src := endpoint(f.Src, f.SPort)
	dst := endpoint(f.Dst, f.DPort)
	if src == "-" && dst == "-" {
		return "-"
	}
	return src + " -> " + dst
}

func endpoint(addr string, port uint16) string {
	if addr == "" {
		return "-"
	}
	if port == 0 {
		return addr
	}
	return net.JoinHostPort(addr, strconv.Itoa(int(port)))
}

func ratio(hits, misses uint64) float64 {
	return hitRate(stats.CounterSnapshot{ClassifyHits: hits, ClassifyMisses: misses})
}

func humanDuration(ns int64) string {
	if ns <= 0 {
		return "0s"
	}
	d := time.Duration(ns)
	if d < time.Microsecond {
		return d.String()
	}
	return d.Round(time.Microsecond).String()
}

func humanBytes(n int64) string {
	if n < 0 {
		return "-" + humanBytes(-n)
	}
	const unit = int64(1024)
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := unit, 0
	for n/div >= unit && exp < 4 {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

func humanBitRate(bits uint64) string {
	if bits == 0 {
		return "unlimited"
	}
	const unit = float64(1000)
	v := float64(bits)
	exp := 0
	for v >= unit && exp < 5 {
		v /= unit
		exp++
	}
	suffix := []string{"bit/s", "kbit/s", "Mbit/s", "Gbit/s", "Tbit/s", "Pbit/s"}[exp]
	return fmt.Sprintf("%.1f %s", v, suffix)
}
