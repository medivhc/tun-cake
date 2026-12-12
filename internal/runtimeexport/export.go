// Package runtimeexport writes a periodic, structured JSONL view of the
// engine's aggregate counters. It is deliberately separate from the HTTP
// endpoint: long-running sites can ship one append-only file to a log or
// analytics pipeline without running Prometheus, while the packet path only
// performs a non-blocking enqueue.
package runtimeexport

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/medivhc/tun-cake/internal/stats"
)

// Schema identifies the JSON object shape. Bump it when a field is removed or
// changes meaning, not when a new field is appended.
const Schema = "tun-cake.runtime/v1"

// Options configures a Writer.
type Options struct {
	Path     string
	Version  string
	TraceID  uint64
	Interval time.Duration
	// Queue bounds the number of snapshots waiting for the writer goroutine.
	// When the disk stalls, new samples are dropped instead of blocking the
	// engine goroutine. Zero uses a small default.
	Queue int

	// Now is replaceable for deterministic tests.
	Now func() time.Time
	// OnWrite is called from the writer goroutine after a record is appended.
	// It must not block. It is useful for emitting a tracekit event.
	OnWrite func(Record)
	// OnError is called once from the writer goroutine when a write fails.
	OnError func(error)
}

// Record is one line in the JSONL file. Cumulative fields come from the engine
// snapshot; interval fields are deltas since the previous successfully written
// record. The first record has zero interval fields.
type Record struct {
	Schema           string    `json:"schema"`
	Timestamp        time.Time `json:"ts"`
	Sequence         uint64    `json:"sequence"`
	Version          string    `json:"version,omitempty"`
	TraceID          string    `json:"trace_id,omitempty"`
	ExportIntervalNS int64     `json:"export_interval_ns"`
	CounterReset     bool      `json:"counter_reset,omitempty"`

	Global    stats.CounterSnapshot `json:"global"`
	Delta     DeltaRecord           `json:"delta"`
	Queue     QueueRecord           `json:"queue"`
	Latency   LatencyRecord         `json:"latency"`
	Drops     DropRecord            `json:"drops"`
	Conntrack ConntrackRecord       `json:"conntrack"`
	DRR       DRRRecord             `json:"drr"`
	Tins      []TinRecord           `json:"tins"`
}

// DeltaRecord carries changes since the previous record. DropRatio uses the
// same definition as tun_cake_drop_ratio: it includes ingress drops.
type DeltaRecord struct {
	DeliveredPackets uint64  `json:"delivered_packets"`
	DeliveredBytes   uint64  `json:"delivered_bytes"`
	Drops            uint64  `json:"drops"`
	IngressDrops     uint64  `json:"ingress_drops"`
	ECNMarks         uint64  `json:"ecn_marks"`
	AckDrops         uint64  `json:"ack_drops"`
	AckDropBytes     uint64  `json:"ack_drop_bytes"`
	DropRatio        float64 `json:"drop_ratio"`
}

// QueueRecord is the instantaneous engine queue view.
type QueueRecord struct {
	DepthPackets  int `json:"depth_packets"`
	DepthBytes    int `json:"depth_bytes"`
	ActiveQueues  int `json:"active_queues"`
	BacklogBytes  int `json:"backlog_bytes"`
	QueuedPackets int `json:"queued_packets"`
}

// LatencyRecord summarizes the engine's enqueue-to-dequeue sojourn. It is not
// an end-to-end TCP RTT.
type LatencyRecord struct {
	AverageNS   int64                   `json:"average_ns"`
	PeakNS      int64                   `json:"peak_ns"`
	BaseNS      int64                   `json:"base_ns"`
	SampleCount uint64                  `json:"sample_count"`
	RTT         stats.HistogramSnapshot `json:"rtt_histogram"`
}

// DropRecord separates cumulative drops by mechanism. Total excludes ingress,
// matching tun_cake_drops_total; use CumulativeRatio when ingress must be
// included.
type DropRecord struct {
	Total           uint64  `json:"total"`
	Ingress         uint64  `json:"ingress"`
	Blue            uint64  `json:"blue"`
	Buffer          uint64  `json:"buffer"`
	Ack             uint64  `json:"ack"`
	Overlimit       uint64  `json:"overlimit"`
	ECNMarks        uint64  `json:"ecn_marks"`
	CumulativeRatio float64 `json:"cumulative_ratio"`
	AQMRatio        float64 `json:"aqm_ratio"`
}

// ConntrackRecord is the size and composition of the flow table. Rows includes
// idle entries retained for ConnTimeout.
type ConntrackRecord struct {
	Rows        int            `json:"rows"`
	Active      int            `json:"active"`
	Idle        int            `json:"idle"`
	New         uint64         `json:"new"`
	Closed      uint64         `json:"closed"`
	Abnormal    uint64         `json:"abnormal"`
	Sparse      int            `json:"sparse"`
	Bulk        int            `json:"bulk"`
	Decaying    int            `json:"decaying"`
	ByState     map[string]int `json:"by_state"`
	OldestAgeNS int64          `json:"oldest_age_ns"`
	MaxIdleNS   int64          `json:"max_idle_ns"`
}

// DRRRecord reports how delivered bytes were distributed across tins during
// the interval. Share is based on interval bytes, so it is zero on the first
// sample and after a counter reset.
type DRRRecord struct {
	AllocatedPackets uint64         `json:"allocated_packets"`
	AllocatedBytes   uint64         `json:"allocated_bytes"`
	Tins             []DRRTinRecord `json:"tins"`
}

// DRRTinRecord is the per-tin DRR allocation for one interval.
type DRRTinRecord struct {
	Tin         int     `json:"tin"`
	SentPackets uint64  `json:"sent_packets"`
	SentBytes   uint64  `json:"sent_bytes"`
	Share       float64 `json:"share"`
	FlowQuantum uint16  `json:"flow_quantum"`
	TinQuantum  uint16  `json:"tin_quantum"`
	TinDeficit  int32   `json:"tin_deficit"`
}

// TinRecord mirrors the per-tin snapshot and adds interval deltas.
type TinRecord struct {
	Tin                  int    `json:"tin"`
	SentPackets          uint64 `json:"sent_packets"`
	SentBytes            uint64 `json:"sent_bytes"`
	Dropped              uint64 `json:"dropped"`
	ECNMarked            uint64 `json:"ecn_marked"`
	AckDrops             uint64 `json:"ack_drops"`
	AckDropBytes         uint64 `json:"ack_drop_bytes"`
	BacklogBytes         int    `json:"backlog_bytes"`
	QueuedPackets        int    `json:"queued_packets"`
	ActiveSparse         int    `json:"active_sparse"`
	ActiveBulk           int    `json:"active_bulk"`
	ActiveDecaying       int    `json:"active_decaying"`
	AvgDelayNS           int64  `json:"avg_delay_ns"`
	PeakDelayNS          int64  `json:"peak_delay_ns"`
	BaseDelayNS          int64  `json:"base_delay_ns"`
	TargetNS             int64  `json:"target_ns"`
	IntervalNS           int64  `json:"interval_ns"`
	FlowQuantum          uint16 `json:"flow_quantum"`
	TinQuantum           uint16 `json:"tin_quantum"`
	TinDeficit           int32  `json:"tin_deficit"`
	IntervalSentPackets  uint64 `json:"interval_sent_packets"`
	IntervalSentBytes    uint64 `json:"interval_sent_bytes"`
	IntervalDropped      uint64 `json:"interval_dropped"`
	IntervalECNMarked    uint64 `json:"interval_ecn_marked"`
	IntervalAckDrops     uint64 `json:"interval_ack_drops"`
	IntervalAckDropBytes uint64 `json:"interval_ack_drop_bytes"`
}

// Writer appends records to Path from its own goroutine.
type Writer struct {
	version  string
	traceID  uint64
	interval time.Duration
	now      func() time.Time
	onWrite  func(Record)
	onError  func(error)

	f  *os.File
	in chan job
	wg sync.WaitGroup

	mu        sync.Mutex
	closed    bool
	hasLast   bool
	last      time.Time
	closeOnce sync.Once
	loopErr   error
	closeErr  error
	failed    atomic.Bool
	dropped   atomic.Uint64
}

type job struct {
	at   time.Time
	snap stats.Snapshot
}

// Open creates the parent directory, opens Path in append mode and starts the
// writer goroutine.
func Open(opts Options) (*Writer, error) {
	if opts.Path == "" {
		return nil, errors.New("runtimeexport: empty path")
	}
	if opts.Interval < 0 {
		return nil, errors.New("runtimeexport: interval must be >= 0")
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Queue <= 0 {
		opts.Queue = 8
	}
	dir := filepath.Dir(opts.Path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("runtimeexport: create directory: %w", err)
		}
	}
	f, err := os.OpenFile(opts.Path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	if err != nil {
		return nil, fmt.Errorf("runtimeexport: open %s: %w", opts.Path, err)
	}
	w := &Writer{
		version:  opts.Version,
		traceID:  opts.TraceID,
		interval: opts.Interval,
		now:      opts.Now,
		onWrite:  opts.OnWrite,
		onError:  opts.OnError,
		f:        f,
		in:       make(chan job, opts.Queue),
	}
	w.wg.Add(1)
	go w.loop()
	return w, nil
}

// Write enqueues a snapshot. It never blocks the caller: when the writer is
// behind, the sample is dropped and Dropped increments. It returns false when
// the interval has not elapsed, the writer is closed/failed, or the queue is
// full.
func (w *Writer) Write(s stats.Snapshot) bool {
	if w == nil {
		return false
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return false
	}
	if w.failed.Load() {
		w.dropped.Add(1)
		return false
	}
	at := w.now()
	if w.interval > 0 && w.hasLast && at.Sub(w.last) < w.interval {
		return false
	}
	select {
	case w.in <- job{at: at, snap: s}:
		w.last = at
		w.hasLast = true
		return true
	default:
		w.dropped.Add(1)
		return false
	}
}

// Dropped returns the number of samples discarded because the writer queue was
// full or the writer had failed.
func (w *Writer) Dropped() uint64 {
	if w == nil {
		return 0
	}
	return w.dropped.Load()
}

// Close drains queued samples, closes the file and returns the first write or
// close error. It is safe to call more than once.
func (w *Writer) Close() error {
	if w == nil {
		return nil
	}
	w.closeOnce.Do(func() {
		w.mu.Lock()
		w.closed = true
		close(w.in)
		w.mu.Unlock()

		w.wg.Wait()
		closeErr := w.f.Close()
		if w.loopErr != nil {
			w.closeErr = w.loopErr
		} else {
			w.closeErr = closeErr
		}
	})
	return w.closeErr
}

func (w *Writer) loop() {
	defer w.wg.Done()
	var (
		prev     stats.Snapshot
		havePrev bool
		seq      uint64
	)
	for j := range w.in {
		if w.failed.Load() {
			continue
		}
		seq++
		rec := buildRecord(j.at, j.snap, prev, havePrev, seq, w.version, w.traceID, w.interval)
		if err := w.writeRecord(rec); err != nil {
			w.loopErr = err
			w.failed.Store(true)
			if w.onError != nil {
				w.onError(err)
			}
			continue
		}
		prev, havePrev = j.snap, true
		if w.onWrite != nil {
			w.onWrite(rec)
		}
	}
}

func (w *Writer) writeRecord(rec Record) error {
	line, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("runtimeexport: marshal: %w", err)
	}
	line = append(line, '\n')
	if _, err := w.f.Write(line); err != nil {
		return fmt.Errorf("runtimeexport: write: %w", err)
	}
	return nil
}

func buildRecord(at time.Time, s stats.Snapshot, prev stats.Snapshot, havePrev bool, seq uint64, version string, traceID uint64, interval time.Duration) Record {
	rec := Record{
		Schema:           Schema,
		Timestamp:        at.UTC(),
		Sequence:         seq,
		Version:          version,
		ExportIntervalNS: interval.Nanoseconds(),
		Global:           s.Global,
	}
	if traceID != 0 {
		rec.TraceID = fmt.Sprintf("%#x", traceID)
	}

	rec.Queue = QueueRecord{
		DepthPackets: s.QueueDepthPackets,
		DepthBytes:   s.QueueDepthBytes,
		ActiveQueues: s.ActiveQueues,
	}
	rec.Latency = LatencyRecord{
		AverageNS:   s.RTT.Average().Nanoseconds(),
		SampleCount: s.RTT.Count,
		RTT:         s.RTT,
	}
	for _, t := range s.Tins {
		rec.Queue.BacklogBytes += t.BacklogBytes
		rec.Queue.QueuedPackets += t.QueuedPackets
		if t.PeakDelay.Nanoseconds() > rec.Latency.PeakNS {
			rec.Latency.PeakNS = t.PeakDelay.Nanoseconds()
		}
		if t.BaseDelay.Nanoseconds() > rec.Latency.BaseNS {
			rec.Latency.BaseNS = t.BaseDelay.Nanoseconds()
		}
	}

	rec.Drops = DropRecord{
		Total:           s.Global.Drops,
		Ingress:         s.Global.IngressDrops,
		Blue:            s.Global.BlueDrops,
		Buffer:          s.Global.BufferDrops,
		Ack:             s.Global.AckDrops,
		Overlimit:       s.Global.Overlimits,
		ECNMarks:        s.Global.ECNMarks,
		CumulativeRatio: ratio(s.Global.Drops+s.Global.IngressDrops, s.Global.Packets+s.Global.Drops+s.Global.IngressDrops),
		AQMRatio:        ratio(s.Global.Drops, s.Global.Packets+s.Global.Drops),
	}

	rec.Conntrack = conntrackRecord(s.Flows)
	rec.Conntrack.New = s.Connections.New
	rec.Conntrack.Closed = s.Connections.Closed
	rec.Conntrack.Abnormal = s.Connections.Abnormal
	rec.Tins = make([]TinRecord, 0, len(s.Tins))
	reset := false
	var prevTins []stats.TinSnapshot
	if havePrev {
		prevTins = prev.Tins
	}
	for i, t := range s.Tins {
		tr := TinRecord{
			Tin:            i,
			SentPackets:    t.SentPackets,
			SentBytes:      t.SentBytes,
			Dropped:        t.Dropped,
			ECNMarked:      t.ECNMarked,
			AckDrops:       t.AckDrops,
			AckDropBytes:   t.AckDropBytes,
			BacklogBytes:   t.BacklogBytes,
			QueuedPackets:  t.QueuedPackets,
			ActiveSparse:   t.ActiveSparse,
			ActiveBulk:     t.ActiveBulk,
			ActiveDecaying: t.ActiveDecaying,
			AvgDelayNS:     t.AvgDelay.Nanoseconds(),
			PeakDelayNS:    t.PeakDelay.Nanoseconds(),
			BaseDelayNS:    t.BaseDelay.Nanoseconds(),
			TargetNS:       t.Target.Nanoseconds(),
			IntervalNS:     t.Interval.Nanoseconds(),
			FlowQuantum:    t.FlowQuantum,
			TinQuantum:     t.TinQuantum,
			TinDeficit:     t.TinDeficit,
		}
		if havePrev && i < len(prevTins) {
			tr.IntervalSentPackets, reset = delta(tr.SentPackets, prevTins[i].SentPackets, reset)
			tr.IntervalSentBytes, reset = delta(tr.SentBytes, prevTins[i].SentBytes, reset)
			tr.IntervalDropped, reset = delta(tr.Dropped, prevTins[i].Dropped, reset)
			tr.IntervalECNMarked, reset = delta(tr.ECNMarked, prevTins[i].ECNMarked, reset)
			tr.IntervalAckDrops, reset = delta(tr.AckDrops, prevTins[i].AckDrops, reset)
			tr.IntervalAckDropBytes, reset = delta(tr.AckDropBytes, prevTins[i].AckDropBytes, reset)
		}
		rec.Tins = append(rec.Tins, tr)
	}

	if havePrev {
		rec.Delta.DeliveredPackets, reset = delta(s.Global.Packets, prev.Global.Packets, reset)
		rec.Delta.DeliveredBytes, reset = delta(s.Global.Bytes, prev.Global.Bytes, reset)
		rec.Delta.Drops, reset = delta(s.Global.Drops, prev.Global.Drops, reset)
		rec.Delta.IngressDrops, reset = delta(s.Global.IngressDrops, prev.Global.IngressDrops, reset)
		rec.Delta.ECNMarks, reset = delta(s.Global.ECNMarks, prev.Global.ECNMarks, reset)
		rec.Delta.AckDrops, reset = delta(s.Global.AckDrops, prev.Global.AckDrops, reset)
		rec.Delta.AckDropBytes, reset = delta(s.Global.AckDropBytes, prev.Global.AckDropBytes, reset)
	}
	if reset {
		rec.CounterReset = true
		rec.Delta = DeltaRecord{}
		for i := range rec.Tins {
			rec.Tins[i].IntervalSentPackets = 0
			rec.Tins[i].IntervalSentBytes = 0
			rec.Tins[i].IntervalDropped = 0
			rec.Tins[i].IntervalECNMarked = 0
			rec.Tins[i].IntervalAckDrops = 0
			rec.Tins[i].IntervalAckDropBytes = 0
		}
	}
	rec.Delta.DropRatio = ratio(
		rec.Delta.Drops+rec.Delta.IngressDrops,
		rec.Delta.DeliveredPackets+rec.Delta.Drops+rec.Delta.IngressDrops,
	)
	rec.DRR = drrRecord(rec.Tins)
	return rec
}

func conntrackRecord(flows []stats.FlowSnapshot) ConntrackRecord {
	out := ConntrackRecord{ByState: make(map[string]int, 6)}
	for i := range flows {
		f := &flows[i]
		out.Rows++
		if f.Active {
			out.Active++
		} else {
			out.Idle++
		}
		state := f.State
		if state == "" {
			state = "unknown"
		}
		out.ByState[state]++
		switch state {
		case "sparse":
			out.Sparse++
		case "bulk":
			out.Bulk++
		case "decaying":
			out.Decaying++
		}
		if f.AgeNS > out.OldestAgeNS {
			out.OldestAgeNS = f.AgeNS
		}
		if f.IdleNS > out.MaxIdleNS {
			out.MaxIdleNS = f.IdleNS
		}
	}
	return out
}

func drrRecord(tins []TinRecord) DRRRecord {
	out := DRRRecord{Tins: make([]DRRTinRecord, 0, len(tins))}
	for _, t := range tins {
		out.AllocatedPackets += t.IntervalSentPackets
		out.AllocatedBytes += t.IntervalSentBytes
	}
	for _, t := range tins {
		out.Tins = append(out.Tins, DRRTinRecord{
			Tin:         t.Tin,
			SentPackets: t.IntervalSentPackets,
			SentBytes:   t.IntervalSentBytes,
			Share:       ratio(t.IntervalSentBytes, out.AllocatedBytes),
			FlowQuantum: t.FlowQuantum,
			TinQuantum:  t.TinQuantum,
			TinDeficit:  t.TinDeficit,
		})
	}
	return out
}

func delta(cur, prev uint64, reset bool) (uint64, bool) {
	if cur < prev {
		return 0, true
	}
	return cur - prev, reset
}

func ratio(n, d uint64) float64 {
	if d == 0 {
		return 0
	}
	return float64(n) / float64(d)
}
