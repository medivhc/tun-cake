//go:build linux || windows

package tunio

import (
	"errors"
	"io"
	"os"
	"testing"
	"time"

	wgtun "golang.zx2c4.com/wireguard/tun"
)

type fakeNative struct {
	readData []byte
	written  []byte
	mtu      int
	name     string
	events   chan wgtun.Event
	closed   bool
}

func (f *fakeNative) Read(buf []byte, offset int) (int, error) {
	if len(buf) < offset+len(f.readData) {
		return 0, io.ErrShortBuffer
	}
	copy(buf[offset:], f.readData)
	return len(f.readData), nil
}

func (f *fakeNative) Write(buf []byte, offset int) (int, error) {
	f.written = append([]byte(nil), buf[offset:]...)
	// NativeTun.Write counts the 4-byte packet-info prefix as well.
	return len(buf), nil
}

func (f *fakeNative) MTU() (int, error)        { return f.mtu, nil }
func (f *fakeNative) Name() (string, error)    { return f.name, nil }
func (f *fakeNative) Events() chan wgtun.Event { return f.events }
func (f *fakeNative) Close() error {
	f.closed = true
	return nil
}

func TestAdapterStripsAndAddsPacketInfo(t *testing.T) {
	native := &fakeNative{
		readData: []byte{0x45, 0, 0, 20},
		mtu:      1500,
		name:     "tun-test0",
		events:   make(chan wgtun.Event, 2),
	}
	d := newWireguardDevice(native)
	defer d.Close()

	p := make([]byte, 64)
	n, err := d.Read(p)
	if err != nil || n != 4 {
		t.Fatalf("Read = %d, %v", n, err)
	}
	if got := p[:n]; string(got) != string(native.readData) {
		t.Fatalf("read data = %x", got)
	}
	if mtu, err := d.MTU(); err != nil || mtu != 1500 {
		t.Fatalf("MTU = %d, %v", mtu, err)
	}
	if name, err := d.Name(); err != nil || name != "tun-test0" {
		t.Fatalf("Name = %q, %v", name, err)
	}

	out := []byte{0x60, 0, 0, 0, 0, 0, 0, 0}
	nw, err := d.Write(out)
	if err != nil || nw != len(out) {
		t.Fatalf("Write = %d, %v", nw, err)
	}
	if string(native.written) != string(out) {
		t.Fatalf("written = %x", native.written)
	}
}

func TestAdapterEventsAndClose(t *testing.T) {
	native := &fakeNative{events: make(chan wgtun.Event, 2)}
	d := newWireguardDevice(native)

	native.events <- wgtun.EventUp
	select {
	case ev := <-d.Events():
		if ev != EventUp {
			t.Fatalf("event = %v", ev)
		}
	case <-time.After(time.Second):
		t.Fatal("event not forwarded")
	}

	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if !native.closed {
		t.Fatal("native device not closed")
	}
}

func TestOpenRejectsUnsupportedConfig(t *testing.T) {
	if _, err := Open(Config{MultiQueue: true}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("multi-queue error = %v", err)
	}
	if _, err := Open(Config{Name: "tun-cake-test", MTU: 40}); !errors.Is(err, ErrInvalidMTU) {
		t.Fatalf("invalid MTU error = %v", err)
	}
}

func TestOpenRealTUN(t *testing.T) {
	if os.Getenv("TUN_CAKE_E2E") == "" {
		t.Skip("set TUN_CAKE_E2E=1 with CAP_NET_ADMIN to create a real TUN")
	}
	d, err := Open(Config{Name: "tuncake-test0"})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if name, err := d.Name(); err != nil || name != "tuncake-test0" {
		t.Fatalf("Name = %q, %v", name, err)
	}
	if mtu, err := d.MTU(); err != nil || mtu <= 0 {
		t.Fatalf("MTU = %d, %v", mtu, err)
	}
}
