package control

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/stats"
)

func TestFlowStateAndSortKeyHelpers(t *testing.T) {
	if got := FlowStates(); len(got) == 0 || got[0] != "idle" {
		t.Fatalf("FlowStates = %v", got)
	}
	if got := SortKeys(); len(got) == 0 || got[0] != SortTin {
		t.Fatalf("SortKeys = %v", got)
	}
	for _, state := range FlowStates() {
		if !ValidFlowState(state) || !ValidFlowState(strings.ToUpper(state)) {
			t.Errorf("state %q not accepted", state)
		}
	}
	if ValidFlowState("") || ValidFlowState("nope") {
		t.Error("unknown state accepted")
	}
	for _, key := range SortKeys() {
		if !ValidSortKey(key) {
			t.Errorf("sort key %q not accepted", key)
		}
	}
	if ValidSortKey("") || ValidSortKey("nope") {
		t.Error("unknown sort key accepted")
	}
}

func TestSelectFlowsEverySortKey(t *testing.T) {
	rows := []stats.FlowSnapshot{
		{Tin: 0, Hash: 1, QLen: 1, Backlog: 100, Dropped: 0, Bytes: 10, IdleNS: 5},
		{Tin: 0, Hash: 2, QLen: 3, Backlog: 50, Dropped: 2, Bytes: 30, IdleNS: 1},
		{Tin: 1, Hash: 3, QLen: 2, Backlog: 200, Dropped: 1, Bytes: 20, IdleNS: 9},
	}
	cases := []struct {
		key  string
		want []uint32
	}{
		{SortHash, []uint32{1, 2, 3}},
		{SortTin, []uint32{2, 1, 3}},
		{SortQLen, []uint32{2, 3, 1}},
		{SortBacklog, []uint32{3, 1, 2}},
		{SortDrops, []uint32{2, 3, 1}},
		{SortBytes, []uint32{2, 3, 1}},
		{SortIdle, []uint32{3, 1, 2}},
	}
	for _, tc := range cases {
		t.Run(tc.key, func(t *testing.T) {
			res, err := SelectFlows(rows, FlowFilter{Tin: AllTins}, tc.key, 0)
			if err != nil {
				t.Fatal(err)
			}
			for i, want := range tc.want {
				if res.Flows[i].Hash != want {
					t.Fatalf("order = %v, want %v", hashes(res.Flows), tc.want)
				}
			}
		})
	}

	// Ties fall back to hash order so output stays deterministic.
	tied := []stats.FlowSnapshot{{Hash: 9, QLen: 1}, {Hash: 3, QLen: 1}}
	res, err := SelectFlows(tied, FlowFilter{Tin: AllTins}, SortQLen, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Flows[0].Hash != 3 {
		t.Fatalf("tie order = %v", hashes(res.Flows))
	}
}

func hashes(rows []stats.FlowSnapshot) []uint32 {
	out := make([]uint32, len(rows))
	for i, row := range rows {
		out[i] = row.Hash
	}
	return out
}

func TestSelectFlowsNormalizesSortKey(t *testing.T) {
	res, err := SelectFlows([]stats.FlowSnapshot{{Hash: 2}, {Hash: 1}}, FlowFilter{Tin: AllTins}, "  HASH ", 1)
	if err != nil {
		t.Fatal(err)
	}
	if res.Shown != 1 || res.Flows[0].Hash != 1 {
		t.Fatalf("result = %+v", res)
	}
}

func TestNormalizeFormat(t *testing.T) {
	cases := map[string]string{"": FormatTable, " table ": FormatTable, "JSON": FormatJSON}
	for in, want := range cases {
		got, err := NormalizeFormat(in)
		if err != nil || got != want {
			t.Errorf("NormalizeFormat(%q) = %q, %v", in, got, err)
		}
	}
	if _, err := NormalizeFormat("yaml"); err == nil {
		t.Fatal("unknown format accepted")
	}
}

func TestWritersRejectNilAndBadFormat(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteStatus(&buf, nil, FormatTable); err == nil {
		t.Fatal("nil status accepted")
	}
	if err := WriteFlows(&buf, nil, FormatTable); err == nil {
		t.Fatal("nil flow result accepted")
	}
	st := &Status{}
	if err := WriteStatus(&buf, st, "yaml"); err == nil {
		t.Fatal("bad status format accepted")
	}
	res := &FlowResult{}
	if err := WriteFlows(&buf, res, "yaml"); err == nil {
		t.Fatal("bad flows format accepted")
	}
}

func TestHumanFormatters(t *testing.T) {
	durations := []struct {
		ns   int64
		want string
	}{
		{-1, "0s"},
		{0, "0s"},
		{500, "500ns"},
		{1500, "2µs"}, // rounded to the nearest microsecond
		{int64(time.Millisecond), "1ms"},
	}
	for _, tc := range durations {
		if got := humanDuration(tc.ns); got != tc.want {
			t.Errorf("humanDuration(%d) = %q, want %q", tc.ns, got, tc.want)
		}
	}

	bytesCases := []struct {
		n    int64
		want string
	}{
		{0, "0 B"},
		{-5, "-5 B"},
		{1023, "1023 B"},
		{1024, "1.0 KiB"},
		{1536, "1.5 KiB"},
		{1 << 20, "1.0 MiB"},
	}
	for _, tc := range bytesCases {
		if got := humanBytes(tc.n); got != tc.want {
			t.Errorf("humanBytes(%d) = %q, want %q", tc.n, got, tc.want)
		}
	}

	bits := []struct {
		in   uint64
		want string
	}{
		{0, "unlimited"},
		{999, "999.0 bit/s"},
		{1000, "1.0 kbit/s"},
		{2_500_000, "2.5 Mbit/s"},
	}
	for _, tc := range bits {
		if got := humanBitRate(tc.in); got != tc.want {
			t.Errorf("humanBitRate(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestTupleAndEndpointFormatting(t *testing.T) {
	if got := endpoint("", 80); got != "-" {
		t.Fatalf("empty endpoint = %q", got)
	}
	if got := endpoint("10.0.0.1", 0); got != "10.0.0.1" {
		t.Fatalf("portless endpoint = %q", got)
	}
	if got := endpoint("10.0.0.1", 80); got != "10.0.0.1:80" {
		t.Fatalf("endpoint = %q", got)
	}
	if got := flowTuple(stats.FlowSnapshot{}); got != "-" {
		t.Fatalf("empty tuple = %q", got)
	}
	got := flowTuple(stats.FlowSnapshot{Src: "10.0.0.1", SPort: 1234, Dst: "10.0.0.2", DPort: 80})
	if got != "10.0.0.1:1234 -> 10.0.0.2:80" {
		t.Fatalf("tuple = %q", got)
	}
}

func TestHitRateAndRatio(t *testing.T) {
	if got := hitRate(stats.CounterSnapshot{}); got != 0 {
		t.Fatalf("empty hit rate = %v", got)
	}
	if got := hitRate(stats.CounterSnapshot{ClassifyHits: 3, ClassifyMisses: 1}); got != 75 {
		t.Fatalf("hit rate = %v", got)
	}
	if got := ratio(1, 3); got != 25 {
		t.Fatalf("ratio = %v", got)
	}
}

func TestPublisherNilSafetyAndConfigView(t *testing.T) {
	var p *Publisher
	if p.Status() != nil {
		t.Fatal("nil publisher returned status")
	}
	p.PublishAt(stats.Snapshot{}, time.Now()) // must not panic

	cfg := config.Default()
	cfg.FlowMode = config.FlowDualSrc
	cfg.TinMode = config.TinDiffserv4
	cfg.Interval = 50 * time.Millisecond
	cfg.Target = 2 * time.Millisecond
	cfg.ConnTimeout = time.Minute
	cfg.StatsInterval = 2 * time.Second
	view := configView(cfg)
	if view.FlowMode != "dual-src" || view.TinMode != "diffserv4" ||
		view.IntervalNS != int64(50*time.Millisecond) ||
		view.TargetNS != int64(2*time.Millisecond) ||
		view.ConnTimeoutNS != int64(time.Minute) ||
		view.StatsIntervalNS != int64(2*time.Second) {
		t.Fatalf("config view = %+v", view)
	}
}
