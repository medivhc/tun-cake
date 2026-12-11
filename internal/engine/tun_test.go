package engine_test

import (
	"testing"

	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
)

type fakeTUN struct {
	read    []byte
	written []byte
	mtu     int
	name    string
	closed  bool
}

func (f *fakeTUN) Read(p []byte) (int, error) {
	n := copy(p, f.read)
	return n, nil
}

func (f *fakeTUN) Write(p []byte) (int, error) {
	f.written = append([]byte(nil), p...)
	return len(p), nil
}

func (f *fakeTUN) MTU() (int, error)     { return f.mtu, nil }
func (f *fakeTUN) Name() (string, error) { return f.name, nil }
func (f *fakeTUN) Close() error          { f.closed = true; return nil }

func TestTUNSourceParsesFrame(t *testing.T) {
	f := &fakeTUN{read: packet(60)}
	s := &engine.TUNSource{Device: f}
	b := &pkt.Buffer{Data: make([]byte, 2048)}
	if err := s.ReadPacket(b); err != nil {
		t.Fatal(err)
	}
	if b.Len != 60 {
		t.Fatalf("Len = %d", b.Len)
	}
	if err := b.Parse(); err != nil {
		t.Fatal(err)
	}
	if b.Info.IPVersion != 4 || b.Info.Proto != 6 || !b.Info.HasPorts {
		t.Fatalf("info = %+v", b.Info)
	}
}

func TestTUNSinkWritesFrame(t *testing.T) {
	f := &fakeTUN{}
	s := &engine.TUNSink{Device: f}
	b := &pkt.Buffer{}
	b.SetData(packet(60))
	if err := s.WritePacket(b); err != nil {
		t.Fatal(err)
	}
	if len(f.written) != 60 {
		t.Fatalf("written %d bytes", len(f.written))
	}
}

func TestTUNAdaptersRejectNilDevice(t *testing.T) {
	b := &pkt.Buffer{Data: make([]byte, 64)}
	if err := (&engine.TUNSource{}).ReadPacket(b); err == nil {
		t.Fatal("expected nil source error")
	}
	if err := (&engine.TUNSink{}).WritePacket(b); err == nil {
		t.Fatal("expected nil sink error")
	}
	if err := (&engine.TUNSource{Device: &fakeTUN{}}).ReadPacket(nil); err == nil {
		t.Fatal("expected nil buffer error")
	}
	if err := (&engine.TUNSink{Device: &fakeTUN{}}).WritePacket(nil); err == nil {
		t.Fatal("expected nil packet error")
	}
}
