package contract_test

import (
	"errors"
	"io"
	"runtime"
	"testing"

	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/tunio"
)

var (
	_ tunio.Device        = (*fakeTUNDevice)(nil)
	_ engine.PacketSource = (*engine.TUNSource)(nil)
	_ engine.PacketSink   = (*engine.TUNSink)(nil)
)

// fakeTUNDevice implements tunio.Device with injectable read/write behaviour,
// so the frame adapter contracts can be exercised without /dev/net/tun.
type fakeTUNDevice struct {
	readFn  func([]byte) (int, error)
	writeFn func([]byte) (int, error)
	mtu     int
	name    string
	closed  bool
}

func (f *fakeTUNDevice) Read(p []byte) (int, error) {
	if f.readFn == nil {
		return 0, io.EOF
	}
	return f.readFn(p)
}

func (f *fakeTUNDevice) Write(p []byte) (int, error) {
	if f.writeFn == nil {
		return len(p), nil
	}
	return f.writeFn(p)
}

func (f *fakeTUNDevice) MTU() (int, error)     { return f.mtu, nil }
func (f *fakeTUNDevice) Name() (string, error) { return f.name, nil }
func (f *fakeTUNDevice) Close() error {
	f.closed = true
	return nil
}

// TestTUNSourceGuardContract pins the rejected read inputs: nil adapter, nil
// device, nil buffer and a buffer with no read space.
func TestTUNSourceGuardContract(t *testing.T) {
	var nilSource *engine.TUNSource
	if err := nilSource.ReadPacket(&pkt.Buffer{Data: make([]byte, 64)}); err == nil {
		t.Fatal("nil TUNSource accepted a read")
	}

	src := &engine.TUNSource{}
	if err := src.ReadPacket(&pkt.Buffer{Data: make([]byte, 64)}); err == nil {
		t.Fatal("TUNSource with nil device accepted a read")
	}

	src = &engine.TUNSource{Device: &fakeTUNDevice{}}
	if err := src.ReadPacket(nil); err == nil {
		t.Fatal("TUNSource accepted a nil buffer")
	}
	if err := src.ReadPacket(&pkt.Buffer{}); err == nil {
		t.Fatal("TUNSource accepted a buffer with nil Data")
	}
	if err := src.ReadPacket(&pkt.Buffer{Data: make([]byte, 0)}); err == nil {
		t.Fatal("TUNSource accepted a buffer with zero read space")
	}
}

// TestTUNSourceReadContract pins the read adapter: it fills Data, sets Len and
// resets derived fields (AdjustedLen, Info) while preserving out-of-band Meta.
func TestTUNSourceReadContract(t *testing.T) {
	frame := []byte{0x45, 0x00, 0x00, 0x14, 0xde, 0xad}
	var readSpace int
	d := &fakeTUNDevice{readFn: func(p []byte) (int, error) {
		readSpace = len(p)
		copy(p, frame)
		return len(frame), nil
	}}
	b := &pkt.Buffer{
		Data:        make([]byte, 64),
		Len:         3,
		AdjustedLen: 99,
		Info:        pkt.Info{Parsed: true, IPVersion: 6},
		Meta:        pkt.Meta{FwMark: 7, Priority: 3},
	}
	if err := (&engine.TUNSource{Device: d}).ReadPacket(b); err != nil {
		t.Fatal(err)
	}
	if readSpace != len(b.Data) {
		t.Fatalf("device read space = %d, want %d", readSpace, len(b.Data))
	}
	if b.Len != len(frame) {
		t.Fatalf("Len = %d, want %d", b.Len, len(frame))
	}
	if string(b.Bytes()) != string(frame) {
		t.Fatalf("frame = %x, want %x", b.Bytes(), frame)
	}
	if b.AdjustedLen != 0 || b.Info.Parsed || b.Info.IPVersion != 0 {
		t.Fatalf("derived state not reset: adjusted=%d info=%+v", b.AdjustedLen, b.Info)
	}
	if b.Meta.FwMark != 7 || b.Meta.Priority != 3 {
		t.Fatalf("Meta was modified: %+v", b.Meta)
	}
}

// TestTUNSourceShortReadContract pins io.ErrShortBuffer for impossible device
// lengths rather than silently trusting them.
func TestTUNSourceShortReadContract(t *testing.T) {
	cases := map[string]func([]byte) (int, error){
		"overlong": func(p []byte) (int, error) { return len(p) + 1, nil },
		"negative": func(p []byte) (int, error) { return -1, nil },
	}
	for name, readFn := range cases {
		t.Run(name, func(t *testing.T) {
			src := &engine.TUNSource{Device: &fakeTUNDevice{readFn: readFn}}
			err := src.ReadPacket(&pkt.Buffer{Data: make([]byte, 64)})
			if !errors.Is(err, io.ErrShortBuffer) {
				t.Fatalf("ReadPacket error = %v, want io.ErrShortBuffer", err)
			}
		})
	}
}

// TestTUNSourceErrorContract pins that device read errors are returned as-is.
func TestTUNSourceErrorContract(t *testing.T) {
	sentinel := errors.New("device read failed")
	src := &engine.TUNSource{Device: &fakeTUNDevice{
		readFn: func([]byte) (int, error) { return 0, sentinel },
	}}
	if err := src.ReadPacket(&pkt.Buffer{Data: make([]byte, 64)}); !errors.Is(err, sentinel) {
		t.Fatalf("ReadPacket error = %v, want %v", err, sentinel)
	}
}

// TestTUNSinkGuardContract pins the rejected write inputs.
func TestTUNSinkGuardContract(t *testing.T) {
	var nilSink *engine.TUNSink
	if err := nilSink.WritePacket(&pkt.Buffer{}); err == nil {
		t.Fatal("nil TUNSink accepted a write")
	}

	sink := &engine.TUNSink{}
	if err := sink.WritePacket(&pkt.Buffer{}); err == nil {
		t.Fatal("TUNSink with nil device accepted a write")
	}

	sink = &engine.TUNSink{Device: &fakeTUNDevice{}}
	if err := sink.WritePacket(nil); err == nil {
		t.Fatal("TUNSink accepted a nil packet")
	}
}

// TestTUNSinkWriteContract pins that only Data[:Len] reaches the device.
func TestTUNSinkWriteContract(t *testing.T) {
	var written []byte
	d := &fakeTUNDevice{writeFn: func(p []byte) (int, error) {
		written = append([]byte(nil), p...)
		return len(p), nil
	}}
	b := &pkt.Buffer{Data: []byte{1, 2, 3, 4}, Len: 2}
	if err := (&engine.TUNSink{Device: d}).WritePacket(b); err != nil {
		t.Fatal(err)
	}
	if string(written) != string([]byte{1, 2}) {
		t.Fatalf("written = %v, want [1 2]", written)
	}
}

// TestTUNSinkErrorContract pins io.ErrShortWrite and device error propagation.
func TestTUNSinkErrorContract(t *testing.T) {
	t.Run("short", func(t *testing.T) {
		d := &fakeTUNDevice{writeFn: func(p []byte) (int, error) { return len(p) - 1, nil }}
		err := (&engine.TUNSink{Device: d}).WritePacket(&pkt.Buffer{Data: []byte{1, 2}, Len: 2})
		if !errors.Is(err, io.ErrShortWrite) {
			t.Fatalf("WritePacket error = %v, want io.ErrShortWrite", err)
		}
	})
	t.Run("device-error", func(t *testing.T) {
		sentinel := errors.New("device write failed")
		d := &fakeTUNDevice{writeFn: func([]byte) (int, error) { return 0, sentinel }}
		err := (&engine.TUNSink{Device: d}).WritePacket(&pkt.Buffer{Data: []byte{1, 2}, Len: 2})
		if !errors.Is(err, sentinel) {
			t.Fatalf("WritePacket error = %v, want %v", err, sentinel)
		}
	})
}

// TestTUNOpenConfigContract pins the validation that happens before touching
// the kernel interface, so it is safe on a machine without CAP_NET_ADMIN.
func TestTUNOpenConfigContract(t *testing.T) {
	if runtime.GOOS != "linux" {
		if _, err := tunio.Open(tunio.Config{}); !errors.Is(err, tunio.ErrUnsupported) {
			t.Fatalf("Open on %s = %v, want ErrUnsupported", runtime.GOOS, err)
		}
		return
	}
	if _, err := tunio.Open(tunio.Config{MultiQueue: true}); !errors.Is(err, tunio.ErrUnsupported) {
		t.Fatalf("Open(multi-queue) error = %v, want ErrUnsupported", err)
	}
	if _, err := tunio.Open(tunio.Config{MTU: 60}); !errors.Is(err, tunio.ErrInvalidMTU) {
		t.Fatalf("Open(MTU 60) error = %v, want ErrInvalidMTU", err)
	}
}

// TestTUNConstantsContract pins the default name and link-event bit values.
func TestTUNConstantsContract(t *testing.T) {
	if tunio.DefaultName != "tun-cake0" {
		t.Fatalf("DefaultName = %q, want tun-cake0", tunio.DefaultName)
	}
	if tunio.EventUp != 1 || tunio.EventDown != 2 || tunio.EventMTUUpdate != 4 {
		t.Fatalf("event bits = %d/%d/%d, want 1/2/4",
			tunio.EventUp, tunio.EventDown, tunio.EventMTUUpdate)
	}
}
