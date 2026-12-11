package stats_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/stats"
)

func TestCountersSnapshot(t *testing.T) {
	c := &stats.Counters{}
	c.Packet(100)
	c.Packet(50)
	c.Drop()
	c.ECNMark()
	c.BlueDrop()
	c.ClassifyHit()
	c.ClassifyHit()
	c.ClassifyMiss()
	s := c.Snapshot()
	if s.Packets != 2 || s.Bytes != 150 || s.Drops != 1 || s.ECNMarks != 1 || s.BlueDrops != 1 {
		t.Fatalf("snapshot = %+v", s)
	}
	if s.ClassifyHits != 2 || s.ClassifyMisses != 1 {
		t.Fatalf("classify counters = %+v", s)
	}
}

func TestCollector(t *testing.T) {
	c := stats.NewCollector()
	c.SetTins([]stats.TinSnapshot{{BacklogBytes: 10}})
	c.SetActiveQueues(3)
	c.Global.Packet(1)
	s := c.Snapshot()
	if len(s.Tins) != 1 || s.Tins[0].BacklogBytes != 10 || s.ActiveQueues != 3 || s.Global.Packets != 1 {
		t.Fatalf("collector snapshot = %+v", s)
	}
}
