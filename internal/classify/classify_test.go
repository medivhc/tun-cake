package classify_test

import (
	"encoding/binary"
	"testing"

	"github.com/medivhc/tun-cake/internal/classify"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/pkt"
)

func packet(dscp, ecn byte, sport, dport uint16) []byte {
	p := make([]byte, 40)
	p[0] = 0x45
	p[1] = dscp<<2 | ecn
	binary.BigEndian.PutUint16(p[2:4], uint16(len(p)))
	p[8] = 64
	p[9] = 6
	copy(p[12:16], []byte{192, 0, 2, 1})
	copy(p[16:20], []byte{198, 51, 100, 2})
	binary.BigEndian.PutUint16(p[20:22], sport)
	binary.BigEndian.PutUint16(p[22:24], dport)
	p[32] = 0x50
	return p
}

func classifyPacket(t *testing.T, c classify.Classifier, p []byte) classify.Result {
	t.Helper()
	b := &pkt.Buffer{}
	b.SetData(p)
	r, err := c.Classify(b)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestBestEffortTinAndHashes(t *testing.T) {
	c := classify.NewBestEffort(config.FlowTriple)
	a := classifyPacket(t, c, packet(46, 2, 1234, 80))
	b := classifyPacket(t, c, packet(0, 0, 1234, 80))
	if a.Tin != 0 || b.Tin != 0 {
		t.Fatalf("tin = %d/%d", a.Tin, b.Tin)
	}
	if a.FlowHash != b.FlowHash {
		t.Fatal("DSCP/ECN must not affect the flow hash")
	}
	other := classifyPacket(t, c, packet(46, 2, 4321, 80))
	if other.FlowHash == a.FlowHash {
		t.Fatal("different ports must produce a different flow hash")
	}
	if c.TinCount() != 1 || c.FlowMode() != config.FlowTriple {
		t.Fatalf("classifier metadata: %d/%v", c.TinCount(), c.FlowMode())
	}
}

func TestWashKeepsECN(t *testing.T) {
	cfg := config.Default()
	cfg.Wash = true
	b := &pkt.Buffer{}
	b.SetData(packet(46, 2, 1234, 80))
	res, err := classify.New(cfg).Classify(b)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Wash {
		t.Fatal("wash flag not set")
	}
	if got := b.Bytes()[1]; got != 2 {
		t.Fatalf("TOS = %#x, want 0x2", got)
	}
}

func TestDiffservTinCounts(t *testing.T) {
	for mode, want := range map[config.TinMode]int{
		config.TinBestEffort: 1,
		config.TinDiffserv3:  3,
		config.TinDiffserv4:  4,
		config.TinDiffserv8:  8,
		config.TinPrecedence: 8,
	} {
		if got := classify.TinCount(mode); got != want {
			t.Fatalf("%v count = %d, want %d", mode, got, want)
		}
	}
}
