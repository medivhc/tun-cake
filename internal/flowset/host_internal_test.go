package flowset

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/config"
)

func TestEachHostHonoursFlowMode(t *testing.T) {
	cases := []struct {
		mode  config.FlowMode
		hosts []bool // expected {src, dst} callbacks
	}{
		{config.FlowNone, []bool{}},
		{config.FlowSrcIP, []bool{}},
		{config.FlowDstIP, []bool{}},
		{config.FlowHosts, []bool{}},
		{config.FlowFlows, []bool{}},
		{config.FlowDualSrc, []bool{true}},
		{config.FlowDualDst, []bool{false}},
		{config.FlowTriple, []bool{true, false}},
	}
	for _, tc := range cases {
		tin := &Tin{FlowMode: tc.mode}
		f := &Flow{SrcHost: 1, DstHost: 2}
		var srcCalls, dstCalls int
		tin.eachHost(f, func(_ *Host, isSrc bool) {
			if isSrc {
				srcCalls++
			} else {
				dstCalls++
			}
		})
		wantSrc, wantDst := 0, 0
		for _, isSrc := range tc.hosts {
			if isSrc {
				wantSrc++
			} else {
				wantDst++
			}
		}
		if srcCalls != wantSrc || dstCalls != wantDst {
			t.Errorf("mode %v: callbacks src=%d dst=%d, want %d/%d",
				tc.mode, srcCalls, dstCalls, wantSrc, wantDst)
		}
	}
}

func TestEachHostSkipsOutOfRangeSlots(t *testing.T) {
	tin := &Tin{FlowMode: config.FlowTriple}
	f := &Flow{SrcHost: uint16(len(tin.Hosts)), DstHost: Queues}
	calls := 0
	tin.eachHost(f, func(*Host, bool) { calls++ })
	if calls != 0 {
		t.Fatalf("out-of-range hosts produced %d callbacks", calls)
	}
}

func TestEachHostNilSafety(t *testing.T) {
	var nilTin *Tin
	nilTin.eachHost(&Flow{}, func(*Host, bool) { t.Fatal("called on nil tin") })
	(&Tin{FlowMode: config.FlowTriple}).eachHost(nil, func(*Host, bool) { t.Fatal("called for nil flow") })
}

func TestHostBulkCountSelectsDirection(t *testing.T) {
	h := &Host{SrcBulkCount: 3, DstBulkCount: 4}
	if p := hostBulkCount(h, true); p != &h.SrcBulkCount || *p != 3 {
		t.Fatalf("src counter = %v", p)
	}
	if p := hostBulkCount(h, false); p != &h.DstBulkCount || *p != 4 {
		t.Fatalf("dst counter = %v", p)
	}
}

func TestRefundBacklogClampsAndMirrorsFlow(t *testing.T) {
	tin := &Tin{}
	f := &Flow{Index: 2, Backlog: 10}
	tin.TinBacklog = 100
	tin.RefundBacklog(f, 30)
	if tin.TinBacklog != 70 || tin.Backlogs[2] != 10 {
		t.Fatalf("after refund: tin=%d backlogs=%d", tin.TinBacklog, tin.Backlogs[2])
	}
	tin.RefundBacklog(f, 1000)
	if tin.TinBacklog != 0 {
		t.Fatalf("tin backlog = %d, want clamp at 0", tin.TinBacklog)
	}

	var nilTin *Tin
	nilTin.RefundBacklog(f, 1)
	tin.RefundBacklog(nil, 1)
}

func TestFlowModeNilTin(t *testing.T) {
	var nilTin *Tin
	if got := nilTin.flowMode(); got != config.FlowNone {
		t.Fatalf("flowMode = %v, want none", got)
	}
	tin := &Tin{FlowMode: config.FlowTriple}
	if got := tin.flowMode(); got != config.FlowTriple {
		t.Fatalf("flowMode = %v", got)
	}
}

func TestHostLoadForUsesExplicitMode(t *testing.T) {
	tin := &Tin{FlowMode: config.FlowNone}
	tin.Hosts[1].SrcBulkCount = 5
	tin.Hosts[2].DstBulkCount = 3
	f := &Flow{SrcHost: 1, DstHost: 2}

	if got := tin.HostLoadFor(f, config.FlowNone); got != 1 {
		t.Fatalf("none load = %d", got)
	}
	if got := tin.HostLoadFor(f, config.FlowDualSrc); got != 5 {
		t.Fatalf("dual-src load = %d", got)
	}
	if got := tin.HostLoadFor(f, config.FlowDualDst); got != 3 {
		t.Fatalf("dual-dst load = %d", got)
	}
	if got := tin.HostLoadFor(f, config.FlowTriple); got != 5 {
		t.Fatalf("triple load = %d", got)
	}
	if got := tin.HostLoad(f); got != 1 {
		t.Fatalf("HostLoad used stale mode: %d", got)
	}
}
