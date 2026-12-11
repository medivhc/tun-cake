package control

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/stats"
)

func sampleSnapshot() stats.Snapshot {
	return stats.Snapshot{
		Global: stats.CounterSnapshot{
			Packets: 100, Bytes: 6400, Drops: 4, ECNMarks: 2,
			ClassifyHits: 90, ClassifyMisses: 10,
		},
		Tins: []stats.TinSnapshot{{
			SentPackets: 100, SentBytes: 6400, Dropped: 4, ECNMarked: 2,
			ClassifyHits: 90, ClassifyMisses: 10, BacklogBytes: 640,
		}},
		Flows: []stats.FlowSnapshot{
			{
				Tin: 0, Hash: 0x11, State: "bulk", Active: true, QLen: 2, Backlog: 128,
				Dropped: 1, Packets: 10, Bytes: 640, IdleNS: int64(time.Second),
				IPVersion: 4, Proto: "tcp", Src: "10.0.0.1", Dst: "10.0.0.2",
				SPort: 1234, DPort: 80,
			},
			{
				Tin: 0, Hash: 0x22, State: "idle", Active: false,
				Packets: 2, Bytes: 128, IdleNS: int64(5 * time.Second),
				IPVersion: 4, Proto: "udp", Src: "10.0.0.3", Dst: "10.0.0.4",
				SPort: 53, DPort: 5353,
			},
		},
		ActiveQueues: 1,
	}
}

func TestPublisherStatus(t *testing.T) {
	cfg := config.Default()
	p := NewPublisher(cfg, "/tmp/tun-cake-test.sock", "1.2.3", 4242)
	if p.Status() != nil {
		t.Fatal("status before first publish must be nil")
	}
	s := sampleSnapshot()
	p.PublishAt(s, p.started.Add(5*time.Second))
	st := p.Status()
	if st == nil {
		t.Fatal("nil status after publish")
	}
	if st.Version != "1.2.3" || st.PID != 4242 || st.Socket != "/tmp/tun-cake-test.sock" {
		t.Fatalf("identity: %+v", st)
	}
	if st.UptimeNS != int64(5*time.Second) {
		t.Fatalf("uptime=%d", st.UptimeNS)
	}
	if st.FlowCount != 2 || st.ActiveFlows != 1 {
		t.Fatalf("flow counts: total=%d active=%d", st.FlowCount, st.ActiveFlows)
	}
	if st.ClassifyHitRate != 90 {
		t.Fatalf("hit rate=%v want 90", st.ClassifyHitRate)
	}
	if st.Global.Packets != 100 || st.Config.Tun != cfg.TunName {
		t.Fatalf("payload not embedded: %+v", st)
	}

	// The publisher must own its copy: mutating the caller's slice cannot change
	// a later status response.
	s.Flows[0].Hash = 0xdead
	s.Tins[0].Dropped = 999
	if got := p.Status().flows[0].Hash; got != 0x11 {
		t.Fatalf("published flow mutated through caller slice: %#x", got)
	}
	if got := p.Status().Tins[0].Dropped; got != 4 {
		t.Fatalf("published tin mutated through caller slice: %d", got)
	}
}

func TestSelectFlows(t *testing.T) {
	flows := sampleSnapshot().Flows
	all := FlowFilter{Tin: AllTins}
	byHash := func(res FlowResult) []uint32 {
		out := make([]uint32, len(res.Flows))
		for i, f := range res.Flows {
			out[i] = f.Hash
		}
		return out
	}

	res, err := SelectFlows(flows, all, SortHash, 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 2 || res.Shown != 2 || byHash(res)[0] != 0x11 || byHash(res)[1] != 0x22 {
		t.Fatalf("sort hash: %+v", res)
	}

	res, err = SelectFlows(flows, all, SortQLen, 0)
	if err != nil {
		t.Fatal(err)
	}
	if byHash(res)[0] != 0x11 || byHash(res)[1] != 0x22 {
		t.Fatalf("sort qlen: %v", byHash(res))
	}

	res, err = SelectFlows(flows, all, SortHash, 1)
	if err != nil || res.Total != 2 || res.Shown != 1 || res.Flows[0].Hash != 0x11 {
		t.Fatalf("limit: %+v err=%v", res, err)
	}

	cases := []struct {
		name   string
		filter FlowFilter
		want   int
	}{
		{"tin", FlowFilter{Tin: 0}, 2},
		{"other tin", FlowFilter{Tin: 1}, 0},
		{"active", FlowFilter{Tin: AllTins, ActiveOnly: true}, 1},
		{"state", FlowFilter{Tin: AllTins, State: "BULK"}, 1},
		{"min qlen", FlowFilter{Tin: AllTins, MinQLen: 2}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := SelectFlows(flows, tc.filter, SortHash, 0)
			if err != nil {
				t.Fatal(err)
			}
			if res.Total != tc.want || res.Shown != tc.want {
				t.Fatalf("total=%d shown=%d want %d", res.Total, res.Shown, tc.want)
			}
		})
	}

	h := uint32(0x22)
	res, err = SelectFlows(flows, FlowFilter{Tin: AllTins, Hash: &h}, SortHash, 0)
	if err != nil || res.Shown != 1 || res.Flows[0].Hash != 0x22 {
		t.Fatalf("hash filter: %+v err=%v", res, err)
	}

	if _, err := SelectFlows(flows, all, "nope", 0); err == nil {
		t.Fatal("unknown sort key accepted")
	}
	if _, err := SelectFlows(flows, FlowFilter{Tin: -2}, SortHash, 0); err == nil {
		t.Fatal("invalid tin accepted")
	}

	empty, err := SelectFlows(nil, all, SortHash, 0)
	if err != nil || empty.Total != 0 || empty.Flows == nil {
		t.Fatalf("empty result must be a non-nil slice: %+v err=%v", empty, err)
	}
}

func TestWriteStatusFormats(t *testing.T) {
	cfg := config.Default()
	p := NewPublisher(cfg, "/tmp/sock", "9.9.9", 1)
	p.PublishAt(sampleSnapshot(), p.started.Add(time.Minute))
	st := p.Status()

	var jsonBuf bytes.Buffer
	if err := WriteStatus(&jsonBuf, st, FormatJSON); err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(jsonBuf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, jsonBuf.String())
	}
	if decoded["classify_hit_rate"].(float64) != 90 {
		t.Fatalf("classify_hit_rate=%v", decoded["classify_hit_rate"])
	}
	if decoded["active_flows"].(float64) != 1 {
		t.Fatalf("active_flows=%v", decoded["active_flows"])
	}
	if _, ok := decoded["global"].(map[string]any); !ok {
		t.Fatalf("global snapshot missing: %v", decoded)
	}

	var table bytes.Buffer
	if err := WriteStatus(&table, st, FormatTable); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"tun-cake status", "classify", "90.00% hit", "tins", "TIN", "0/0/0"} {
		if !strings.Contains(table.String(), want) {
			t.Fatalf("table missing %q:\n%s", want, table.String())
		}
	}

	if err := WriteStatus(&table, st, "yaml"); err == nil {
		t.Fatal("unknown format accepted")
	}
}

func TestWriteFlowsFormats(t *testing.T) {
	res, err := SelectFlows(sampleSnapshot().Flows, FlowFilter{Tin: AllTins}, SortHash, 0)
	if err != nil {
		t.Fatal(err)
	}

	var jsonBuf bytes.Buffer
	if err := WriteFlows(&jsonBuf, &res, FormatJSON); err != nil {
		t.Fatal(err)
	}
	var decoded FlowResult
	if err := json.Unmarshal(jsonBuf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, jsonBuf.String())
	}
	if decoded.Total != 2 || decoded.Shown != 2 || len(decoded.Flows) != 2 {
		t.Fatalf("decoded: %+v", decoded)
	}
	if decoded.Flows[0].Src != "10.0.0.1" || decoded.Flows[0].Proto != "tcp" {
		t.Fatalf("tuple lost in JSON: %+v", decoded.Flows[0])
	}

	var table bytes.Buffer
	if err := WriteFlows(&table, &res, FormatTable); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"TIN", "0x00000011", "10.0.0.1:1234 -> 10.0.0.2:80", "showing 2 of 2 flows"} {
		if !strings.Contains(table.String(), want) {
			t.Fatalf("table missing %q:\n%s", want, table.String())
		}
	}
}

func TestServerClientRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tun-cake.sock")
	cfg := config.Default()
	pub := NewPublisher(cfg, path, "test", 99)
	srv, err := Listen(pub, path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Serve(ctx) }()

	client := NewClient(path)
	client.Timeout = 2 * time.Second
	if _, err := client.Status(); err == nil {
		t.Fatal("status before first publish should fail")
	}

	pub.Publish(sampleSnapshot())
	st, err := client.Status()
	if err != nil {
		t.Fatal(err)
	}
	if st.PID != 99 || st.Global.Packets != 100 {
		t.Fatalf("status over socket: %+v", st)
	}

	flows, err := client.Flows(FlowFilter{Tin: AllTins, ActiveOnly: true}, SortHash, 0)
	if err != nil {
		t.Fatal(err)
	}
	if flows.Shown != 1 || flows.Flows[0].Hash != 0x11 {
		t.Fatalf("flows over socket: %+v", flows)
	}

	if _, err := client.Do(Request{Op: "bogus"}); err == nil {
		t.Fatal("unknown op accepted")
	}
	if _, err := Listen(pub, path); err == nil {
		t.Fatal("second listener on a live socket accepted")
	}

	cancel()
	if err := srv.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatalf("serve returned %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("socket not removed: %v", err)
	}
}

func TestListenReplacesStaleSocket(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stale.sock")
	ln, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	if ul, ok := ln.(*net.UnixListener); ok {
		ul.SetUnlinkOnClose(false)
	}
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("stale socket missing: %v", err)
	}
	pub := NewPublisher(config.Default(), path, "test", 1)
	srv, err := Listen(pub, path)
	if err != nil {
		t.Fatalf("stale socket rejected: %v", err)
	}
	if err := srv.Close(); err != nil {
		t.Fatal(err)
	}
}
