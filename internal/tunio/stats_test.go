//go:build linux || windows

package tunio

import (
	"errors"
	"io"
	"testing"

	wgtun "golang.zx2c4.com/wireguard/tun"
)

// plainDevice implements Device but not StatsDevice.
type plainDevice struct{}

func (plainDevice) Read([]byte) (int, error)  { return 0, io.EOF }
func (plainDevice) Write([]byte) (int, error) { return 0, io.EOF }
func (plainDevice) MTU() (int, error)         { return 1500, nil }
func (plainDevice) Name() (string, error)     { return "plain", nil }
func (plainDevice) Close() error              { return nil }

// scriptedNative lets the stats tests drive read/write return values without a
// real TUN. It is separate from fakeNative because fakeNative only models the
// happy path used by the framing tests.
type scriptedNative struct {
	readN    int
	readErr  error
	writeN   int
	writeErr error
	events   chan wgtun.Event
}

func (s *scriptedNative) Read([]byte, int) (int, error)  { return s.readN, s.readErr }
func (s *scriptedNative) Write([]byte, int) (int, error) { return s.writeN, s.writeErr }
func (s *scriptedNative) MTU() (int, error)              { return 1500, nil }
func (s *scriptedNative) Name() (string, error)          { return "scripted", nil }
func (s *scriptedNative) Events() chan wgtun.Event       { return s.events }
func (s *scriptedNative) Close() error                   { return nil }

func TestStatsOfPlainDeviceIsZero(t *testing.T) {
	if got := StatsOf(plainDevice{}); got != (FrameStats{}) {
		t.Fatalf("StatsOf(plain) = %+v, want zero", got)
	}
}

func TestWireguardDeviceFrameStats(t *testing.T) {
	native := &fakeNative{
		readData: []byte{0x45, 0, 0, 20},
		mtu:      1500,
		name:     "tun-test0",
		events:   make(chan wgtun.Event, 1),
	}
	d := newWireguardDevice(native)
	defer d.Close()

	if _, err := d.Read(make([]byte, 64)); err != nil {
		t.Fatal(err)
	}
	out := []byte{0x60, 0, 0, 0}
	if _, err := d.Write(out); err != nil {
		t.Fatal(err)
	}

	want := FrameStats{RxPackets: 1, RxBytes: 4, TxPackets: 1, TxBytes: 4}
	if got := d.FrameStats(); got != want {
		t.Fatalf("FrameStats = %+v, want %+v", got, want)
	}
	if got := StatsOf(d); got != want {
		t.Fatalf("StatsOf(device) = %+v, want %+v", got, want)
	}
}

func TestWireguardDeviceFrameErrors(t *testing.T) {
	native := &scriptedNative{
		readErr:  errors.New("read failed"),
		writeErr: errors.New("write failed"),
		events:   make(chan wgtun.Event),
	}
	d := newWireguardDevice(native)
	defer d.Close()

	if _, err := d.Read(make([]byte, 64)); err == nil {
		t.Fatal("Read succeeded, want error")
	}
	if _, err := d.Write([]byte{1, 2, 3}); err == nil {
		t.Fatal("Write succeeded, want error")
	}

	got := d.FrameStats()
	if got.RxPackets != 0 || got.RxBytes != 0 || got.TxPackets != 0 || got.TxBytes != 0 {
		t.Fatalf("success counters advanced on error: %+v", got)
	}
	if got.RxErrors != 1 || got.TxErrors != 1 {
		t.Fatalf("error counters = %+v, want rx=1 tx=1", got)
	}
}

func TestWireguardDeviceShortWriteCountsError(t *testing.T) {
	native := &scriptedNative{writeN: 1, events: make(chan wgtun.Event)}
	d := newWireguardDevice(native)
	defer d.Close()

	if _, err := d.Write([]byte{1, 2, 3}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("Write error = %v, want io.ErrShortWrite", err)
	}
	got := d.FrameStats()
	if got.TxPackets != 0 || got.TxErrors != 1 {
		t.Fatalf("FrameStats = %+v, want tx_packets=0 tx_errors=1", got)
	}
}

func TestWintunDeviceFrameStats(t *testing.T) {
	session := newFakeWintunSession([]byte{0x45, 0, 0, 20})
	d := newWintunDevice(session, "tun-cake-test", 1500)
	defer d.Close()

	if _, err := d.Read(make([]byte, 64)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write([]byte{0x60, 0, 0, 0}); err != nil {
		t.Fatal(err)
	}

	want := FrameStats{RxPackets: 1, RxBytes: 4, TxPackets: 1, TxBytes: 4}
	if got := d.FrameStats(); got != want {
		t.Fatalf("FrameStats = %+v, want %+v", got, want)
	}
}

func TestWintunDeviceShortBufferCountsRxError(t *testing.T) {
	session := newFakeWintunSession([]byte{0x45, 0, 0, 20})
	d := newWintunDevice(session, "tun-cake-test", 1500)
	defer d.Close()

	if _, err := d.Read(make([]byte, 2)); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("Read error = %v, want io.ErrShortBuffer", err)
	}
	got := d.FrameStats()
	if got.RxPackets != 0 || got.RxErrors != 1 {
		t.Fatalf("FrameStats = %+v, want rx_packets=0 rx_errors=1", got)
	}
}

func TestWintunDeviceSendRingFullCountsTxError(t *testing.T) {
	session := newFakeWintunSession()
	session.allocErr = errWintunRingFull
	d := newWintunDevice(session, "tun-cake-test", 1500)
	defer d.Close()

	n, err := d.Write([]byte{0x45, 0, 0, 20})
	if err != nil || n != 4 {
		t.Fatalf("Write = %d, %v; want 4, nil (ring-full drop)", n, err)
	}
	got := d.FrameStats()
	if got.TxPackets != 0 || got.TxErrors != 1 {
		t.Fatalf("FrameStats = %+v, want tx_packets=0 tx_errors=1", got)
	}
}
