package runtimeexport_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/runtimeexport"
	"github.com/medivhc/tun-cake/internal/stats"
)

func sampleSnapshot() stats.Snapshot {
	return stats.Snapshot{
		Global: stats.CounterSnapshot{
			Packets: 100, Bytes: 6400, Drops: 4, BlueDrops: 3, IngressDrops: 1,
			ECNMarks: 2, Overlimits: 5, AckDrops: 1, AckDropBytes: 60,
			ClassifyHits: 90, ClassifyMisses: 10,
		},
		Tins: []stats.TinSnapshot{
			{
				SentPackets: 80, SentBytes: 4800, Dropped: 3, ECNMarked: 2,
				AckDrops: 1, AckDropBytes: 60, BacklogBytes: 600, QueuedPackets: 2,
				ActiveSparse: 1, ActiveBulk: 2, AvgDelay: 5 * time.Millisecond,
				PeakDelay: 20 * time.Millisecond, BaseDelay: 7 * time.Millisecond,
				Target: 5 * time.Millisecond, Interval: 100 * time.Millisecond,
				FlowQuantum: 1514, TinQuantum: 3028, TinDeficit: -42,
			},
			{
				SentPackets: 20, SentBytes: 1600, Dropped: 1, BacklogBytes: 100,
				QueuedPackets: 1, ActiveSparse: 1, AvgDelay: 2 * time.Millisecond,
				PeakDelay: 8 * time.Millisecond, BaseDelay: 3 * time.Millisecond,
				Target: 10 * time.Millisecond, Interval: 200 * time.Millisecond,
				FlowQuantum: 1514, TinQuantum: 3028, TinDeficit: 7,
			},
		},
		Flows: []stats.FlowSnapshot{
			{Tin: 0, State: "bulk", Active: true, AgeNS: int64(3 * time.Second), IdleNS: int64(time.Second)},
			{Tin: 0, State: "idle", Active: false, AgeNS: int64(30 * time.Second), IdleNS: int64(5 * time.Second)},
			{Tin: 1, State: "sparse", Active: true, AgeNS: int64(time.Second)},
		},
		Connections:       stats.ConnectionSnapshot{New: 7, Closed: 4, Abnormal: 2},
		ActiveQueues:      2,
		QueueDepthPackets: 3,
		QueueDepthBytes:   700,
		RTT: stats.HistogramSnapshot{
			Bounds:  []time.Duration{time.Millisecond, 10 * time.Millisecond},
			Buckets: []uint64{60, 100},
			SumNS:   uint64(500 * time.Millisecond),
			Count:   100,
		},
	}
}

func TestWriterExportsStructuredRecords(t *testing.T) {
	path := filepath.Join(t.TempDir(), "runtime.jsonl")
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	w, err := runtimeexport.Open(runtimeexport.Options{
		Path:     path,
		Version:  "1.2.0-test",
		TraceID:  0xabc,
		Interval: time.Second,
		Now:      func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}

	first := sampleSnapshot()
	if !w.Write(first) {
		t.Fatal("first write was not accepted")
	}

	now = now.Add(time.Second)
	second := sampleSnapshot()
	second.Global.Packets = 150
	second.Global.Bytes = 9600
	second.Global.Drops = 6
	second.Global.BlueDrops = 4
	second.Global.IngressDrops = 2
	second.Tins[0].SentPackets = 120
	second.Tins[0].SentBytes = 7200
	second.Tins[0].Dropped = 5
	second.Tins[1].SentPackets = 30
	second.Tins[1].SentBytes = 2400
	second.Tins[1].Dropped = 1
	if !w.Write(second) {
		t.Fatal("second write was not accepted")
	}

	// Inside the export interval: throttled, not a queue drop.
	now = now.Add(500 * time.Millisecond)
	third := sampleSnapshot()
	third.Global.Packets = 999
	if w.Write(third) {
		t.Fatal("write inside the interval should be throttled")
	}
	if got := w.Dropped(); got != 0 {
		t.Fatalf("throttled write counted as dropped: %d", got)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	records := readRecords(t, path)
	if len(records) != 2 {
		t.Fatalf("records = %d, want 2", len(records))
	}
	r1, r2 := records[0], records[1]

	if r1.Schema != runtimeexport.Schema || r1.Sequence != 1 || r1.Version != "1.2.0-test" || r1.TraceID != "0xabc" {
		t.Fatalf("record 1 identity: %+v", r1)
	}
	if !r1.Timestamp.Equal(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)) {
		t.Fatalf("timestamp = %s", r1.Timestamp)
	}
	if r1.ExportIntervalNS != int64(time.Second) {
		t.Fatalf("export interval = %d", r1.ExportIntervalNS)
	}
	if r1.Queue.DepthPackets != 3 || r1.Queue.DepthBytes != 700 || r1.Queue.ActiveQueues != 2 ||
		r1.Queue.BacklogBytes != 700 || r1.Queue.QueuedPackets != 3 {
		t.Fatalf("queue = %+v", r1.Queue)
	}
	if r1.Latency.AverageNS != int64(5*time.Millisecond) || r1.Latency.PeakNS != int64(20*time.Millisecond) ||
		r1.Latency.BaseNS != int64(7*time.Millisecond) || r1.Latency.SampleCount != 100 {
		t.Fatalf("latency = %+v", r1.Latency)
	}
	if r1.Drops.Total != 4 || r1.Drops.Ingress != 1 || r1.Drops.Blue != 3 ||
		r1.Drops.Overlimit != 5 || r1.Drops.ECNMarks != 2 {
		t.Fatalf("drops = %+v", r1.Drops)
	}
	if r1.Drops.CumulativeRatio != 5.0/105.0 {
		t.Fatalf("cumulative ratio = %v", r1.Drops.CumulativeRatio)
	}
	if r1.Drops.AQMRatio != 4.0/104.0 {
		t.Fatalf("aqm ratio = %v", r1.Drops.AQMRatio)
	}
	if r1.Conntrack.Rows != 3 || r1.Conntrack.Active != 2 || r1.Conntrack.Idle != 1 ||
		r1.Conntrack.New != 7 || r1.Conntrack.Closed != 4 || r1.Conntrack.Abnormal != 2 ||
		r1.Conntrack.Bulk != 1 || r1.Conntrack.Sparse != 1 ||
		r1.Conntrack.ByState["idle"] != 1 || r1.Conntrack.OldestAgeNS != int64(30*time.Second) ||
		r1.Conntrack.MaxIdleNS != int64(5*time.Second) {
		t.Fatalf("conntrack = %+v", r1.Conntrack)
	}
	if len(r1.Tins) != 2 || r1.Tins[0].IntervalSentBytes != 0 || r1.Tins[0].IntervalSentPackets != 0 {
		t.Fatalf("first record must have zero deltas: %+v", r1.Tins)
	}
	if r1.DRR.AllocatedBytes != 0 || r1.DRR.Tins[0].Share != 0 {
		t.Fatalf("first record must have zero DRR allocation: %+v", r1.DRR)
	}
	if r1.CounterReset {
		t.Fatal("unexpected counter reset on first record")
	}

	if r2.Sequence != 2 || r2.Delta.DeliveredPackets != 50 || r2.Delta.DeliveredBytes != 3200 ||
		r2.Delta.Drops != 2 || r2.Delta.IngressDrops != 1 ||
		r2.Delta.DropRatio != 3.0/53.0 {
		t.Fatalf("delta = %+v", r2.Delta)
	}
	if r2.Tins[0].IntervalSentPackets != 40 || r2.Tins[0].IntervalSentBytes != 2400 ||
		r2.Tins[1].IntervalSentPackets != 10 || r2.Tins[1].IntervalSentBytes != 800 {
		t.Fatalf("tin deltas = %+v", r2.Tins)
	}
	if r2.DRR.AllocatedPackets != 50 || r2.DRR.AllocatedBytes != 3200 {
		t.Fatalf("drr totals = %+v", r2.DRR)
	}
	if r2.DRR.Tins[0].Share != 2400.0/3200.0 || r2.DRR.Tins[1].Share != 800.0/3200.0 {
		t.Fatalf("drr shares = %+v", r2.DRR.Tins)
	}
	if r2.CounterReset {
		t.Fatal("unexpected counter reset")
	}
}

func TestWriterFlagsCounterReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reset.jsonl")
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	w, err := runtimeexport.Open(runtimeexport.Options{
		Path: path,
		Now:  func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}

	first := sampleSnapshot()
	if !w.Write(first) {
		t.Fatal("first write was not accepted")
	}
	now = now.Add(time.Second)
	second := sampleSnapshot()
	second.Global.Packets = 10
	second.Global.Bytes = 640
	second.Tins[0].SentPackets = 10
	second.Tins[0].SentBytes = 640
	if !w.Write(second) {
		t.Fatal("second write was not accepted")
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}

	records := readRecords(t, path)
	if len(records) != 2 {
		t.Fatalf("records = %d, want 2", len(records))
	}
	if !records[1].CounterReset {
		t.Fatalf("second record should flag a counter reset: %+v", records[1])
	}
	if records[1].Delta.DeliveredPackets != 0 || records[1].Delta.DropRatio != 0 {
		t.Fatalf("reset record should zero deltas: %+v", records[1].Delta)
	}
	if records[1].Tins[0].IntervalSentBytes != 0 {
		t.Fatalf("reset record should zero tin deltas: %+v", records[1].Tins[0])
	}
}

func TestWriterDropsWhenTheQueueIsFull(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stall.jsonl")
	var once sync.Once
	started := make(chan struct{})
	release := make(chan struct{})
	w, err := runtimeexport.Open(runtimeexport.Options{
		Path:  path,
		Queue: 1,
		OnWrite: func(runtimeexport.Record) {
			once.Do(func() { close(started) })
			<-release
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if !w.Write(sampleSnapshot()) {
		t.Fatal("first write was not accepted")
	}
	<-started // the writer goroutine is now blocked in OnWrite
	if !w.Write(sampleSnapshot()) {
		t.Fatal("second write should fill the queue")
	}
	if w.Write(sampleSnapshot()) {
		t.Fatal("third write should be dropped while the writer is stalled")
	}
	if got := w.Dropped(); got != 1 {
		t.Fatalf("dropped = %d, want 1", got)
	}
	close(release)
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestOpenRejectsInvalidOptions(t *testing.T) {
	if _, err := runtimeexport.Open(runtimeexport.Options{}); err == nil {
		t.Fatal("empty path should fail")
	}
	if _, err := runtimeexport.Open(runtimeexport.Options{Path: filepath.Join(t.TempDir(), "x"), Interval: -time.Second}); err == nil {
		t.Fatal("negative interval should fail")
	}
}

func readRecords(t *testing.T, path string) []runtimeexport.Record {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	out := make([]runtimeexport.Record, 0, len(lines))
	for _, line := range lines {
		if line == "" {
			continue
		}
		var rec runtimeexport.Record
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("decode %q: %v", line, err)
		}
		out = append(out, rec)
	}
	return out
}
