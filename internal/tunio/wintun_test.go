package tunio

import (
	"bytes"
	"errors"
	"io"
	"os"
	"sync"
	"testing"
	"time"
)

// fakeWintunSession models the message-oriented Wintun ring without a driver.
// It records copy/release activity so the packet-boundary contract can assert
// that no header bytes are added or removed.
type fakeWintunSession struct {
	mu       sync.Mutex
	packets  [][]byte
	released int
	sent     [][]byte
	allocErr error
	recvErr  error
	// shortAlloc, when non-zero, makes AllocateSendPacket return a buffer of
	// that size instead of the requested size (corrupt-driver simulation).
	shortAlloc int
	wake       chan struct{}
	waiting    chan struct{}
	ended      bool
	endErr     error
	closeOnce  sync.Once
}

func newFakeWintunSession(packets ...[]byte) *fakeWintunSession {
	return &fakeWintunSession{
		packets: packets,
		wake:    make(chan struct{}, 1),
		waiting: make(chan struct{}, 1),
	}
}

func (f *fakeWintunSession) ReceivePacket() ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.packets) > 0 {
		p := f.packets[0]
		f.packets = f.packets[1:]
		return p, nil
	}
	if f.recvErr != nil {
		return nil, f.recvErr
	}
	return nil, errWintunRingEmpty
}

func (f *fakeWintunSession) ReleaseReceivePacket(packet []byte) {
	f.mu.Lock()
	f.released++
	f.mu.Unlock()
}

func (f *fakeWintunSession) AllocateSendPacket(size int) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.allocErr != nil {
		return nil, f.allocErr
	}
	if f.shortAlloc > 0 {
		return make([]byte, f.shortAlloc), nil
	}
	return make([]byte, size), nil
}

func (f *fakeWintunSession) SendPacket(packet []byte) {
	f.mu.Lock()
	f.sent = append(f.sent, append([]byte(nil), packet...))
	f.mu.Unlock()
}

func (f *fakeWintunSession) WaitReadable() error {
	select {
	case f.waiting <- struct{}{}:
	default:
	}
	<-f.wake
	return nil
}

func (f *fakeWintunSession) Wake() {
	f.closeOnce.Do(func() { close(f.wake) })
}

func (f *fakeWintunSession) End() error {
	f.mu.Lock()
	f.ended = true
	f.mu.Unlock()
	return f.endErr
}

func TestWintunReadPreservesPacketBoundaries(t *testing.T) {
	first := []byte{0x45, 0, 0, 20, 1, 2, 3, 4}
	second := []byte{0x60, 0, 0, 0, 0, 0, 0, 0, 5, 6}
	session := newFakeWintunSession(first, second)
	d := newWintunDevice(session, "tun-cake-test", 1500)
	defer d.Close()

	buf := make([]byte, 64)
	n, err := d.Read(buf)
	if err != nil || n != len(first) {
		t.Fatalf("first Read = %d, %v", n, err)
	}
	if string(buf[:n]) != string(first) {
		t.Fatalf("first packet = %x, want %x (no packet-info prefix)", buf[:n], first)
	}
	n, err = d.Read(buf)
	if err != nil || n != len(second) {
		t.Fatalf("second Read = %d, %v", n, err)
	}
	if string(buf[:n]) != string(second) {
		t.Fatalf("second packet = %x, want %x", buf[:n], second)
	}
	if session.released != 2 {
		t.Fatalf("released packets = %d, want 2", session.released)
	}
}

func TestWintunReadShortBufferReleasesPacket(t *testing.T) {
	session := newFakeWintunSession([]byte{0x45, 0, 0, 20, 1, 2, 3, 4})
	d := newWintunDevice(session, "tun-cake-test", 1500)
	defer d.Close()

	if _, err := d.Read(make([]byte, 4)); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("Read error = %v, want io.ErrShortBuffer", err)
	}
	if session.released != 1 {
		t.Fatalf("released packets = %d, want 1", session.released)
	}
}

func TestWintunReadRejectsEmptyRingPacket(t *testing.T) {
	session := newFakeWintunSession([]byte{})
	d := newWintunDevice(session, "tun-cake-test", 1500)
	defer d.Close()

	if _, err := d.Read(make([]byte, 64)); !errors.Is(err, io.ErrNoProgress) {
		t.Fatalf("Read error = %v, want io.ErrNoProgress", err)
	}
	if session.released != 1 {
		t.Fatalf("released packets = %d, want 1", session.released)
	}
	if got := d.FrameStats(); got.RxErrors != 1 {
		t.Fatalf("RxErrors = %d, want 1", got.RxErrors)
	}
}

func TestWintunReadWakesAndCloses(t *testing.T) {
	session := newFakeWintunSession()
	d := newWintunDevice(session, "tun-cake-test", 1500)

	got := make(chan error, 1)
	go func() {
		_, err := d.Read(make([]byte, 64))
		got <- err
	}()

	select {
	case <-session.waiting:
	case <-time.After(time.Second):
		t.Fatal("Read did not wait for the ring")
	}

	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-got:
		if !errors.Is(err, os.ErrClosed) {
			t.Fatalf("Read error = %v, want os.ErrClosed", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Read did not return after Close")
	}
	if !session.ended {
		t.Fatal("session was not ended")
	}
}

func TestWintunWriteCopiesOnePacketAndDropsOnFullRing(t *testing.T) {
	session := newFakeWintunSession()
	d := newWintunDevice(session, "tun-cake-test", 1500)
	defer d.Close()

	packet := []byte{0x45, 0, 0, 20, 9, 8, 7}
	n, err := d.Write(packet)
	if err != nil || n != len(packet) {
		t.Fatalf("Write = %d, %v", n, err)
	}
	if len(session.sent) != 1 || string(session.sent[0]) != string(packet) {
		t.Fatalf("sent = %x, want exactly %x", session.sent, packet)
	}

	session.mu.Lock()
	session.allocErr = errWintunRingFull
	session.mu.Unlock()
	n, err = d.Write(packet)
	if err != nil || n != len(packet) {
		t.Fatalf("full-ring Write = %d, %v; want a silent drop", n, err)
	}
	if len(session.sent) != 1 {
		t.Fatalf("full ring sent %d packets, want 1", len(session.sent))
	}
}

func TestWintunWriteRejectsBadLengths(t *testing.T) {
	session := newFakeWintunSession()
	d := newWintunDevice(session, "tun-cake-test", 1500)
	defer d.Close()

	if _, err := d.Write(nil); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("Write(nil) error = %v, want io.ErrShortBuffer", err)
	}
	if _, err := d.Write(make([]byte, wintunPacketSizeMax+1)); !errors.Is(err, errWintunTooLarge) {
		t.Fatalf("oversize Write error = %v, want errWintunTooLarge", err)
	}
}

func TestWintunWriteRejectsShortSendRing(t *testing.T) {
	session := newFakeWintunSession()
	session.shortAlloc = 4
	d := newWintunDevice(session, "tun-cake-test", 1500)
	defer d.Close()

	packet := make([]byte, 10)
	n, err := d.Write(packet)
	if !errors.Is(err, errWintunShortRing) {
		t.Fatalf("short-ring Write error = %v, want errWintunShortRing", err)
	}
	if n != 0 {
		t.Fatalf("short-ring Write = %d bytes, want 0", n)
	}
	if len(session.sent) != 0 {
		t.Fatalf("short ring sent %d packets, want 0", len(session.sent))
	}
	if got := d.FrameStats(); got.TxErrors != 1 {
		t.Fatalf("TxErrors = %d, want 1", got.TxErrors)
	}
}

func TestWintunMetaAndEvents(t *testing.T) {
	session := newFakeWintunSession()
	d := newWintunDevice(session, "tun-cake-test", 1420)

	if name, err := d.Name(); err != nil || name != "tun-cake-test" {
		t.Fatalf("Name = %q, %v", name, err)
	}
	if mtu, err := d.MTU(); err != nil || mtu != 1420 {
		t.Fatalf("MTU = %d, %v", mtu, err)
	}
	select {
	case ev := <-d.Events():
		if ev != EventUp {
			t.Fatalf("event = %v, want EventUp", ev)
		}
	default:
		t.Fatal("Wintun session did not publish EventUp")
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatalf("second Close = %v", err)
	}
	if _, ok := <-d.Events(); ok {
		t.Fatal("event channel was not closed")
	}
}

// TestWintunBurstLoopPreservesPackets is the offline E2E path: a burst of
// IPv4/IPv6 packets crosses receive ring -> Device.Read -> Device.Write ->
// send ring without framing changes, and the cumulative frame counters match
// the burst exactly.
func TestWintunBurstLoopPreservesPackets(t *testing.T) {
	const count = 64
	packets := make([][]byte, count)
	for i := range packets {
		if i%2 == 0 {
			packets[i] = []byte{0x45, 0x00, 0x00, 0x14, byte(i), 0x01, 0x00, 0x00,
				0x40, 0x11, 10, 99, 0, 1, 10, 99, 0, 2, 0x04, 0xd2}
		} else {
			packets[i] = []byte{0x60, 0, 0, 0, 0, 0, 0, 0, 0x3b, 0x40,
				0xfd, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1,
				0xfd, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, byte(i)}
		}
	}

	session := newFakeWintunSession(packets...)
	dev := newWintunDevice(session, "wintun-burst", 1500)
	defer dev.Close()

	buf := make([]byte, 1500)
	var rxBytes, txBytes uint64
	for i, want := range packets {
		n, err := dev.Read(buf)
		if err != nil {
			t.Fatalf("packet %d Read: %v", i, err)
		}
		if n != len(want) || !bytes.Equal(buf[:n], want) {
			t.Fatalf("packet %d Read = %x, want %x", i, buf[:n], want)
		}
		n, err = dev.Write(buf[:n])
		if err != nil {
			t.Fatalf("packet %d Write: %v", i, err)
		}
		if n != len(want) {
			t.Fatalf("packet %d Write = %d, want %d", i, n, len(want))
		}
		rxBytes += uint64(len(want))
		txBytes += uint64(len(want))
	}

	session.mu.Lock()
	sent := append([][]byte(nil), session.sent...)
	session.mu.Unlock()
	if len(sent) != count {
		t.Fatalf("send ring has %d packets, want %d", len(sent), count)
	}
	for i := range packets {
		if !bytes.Equal(sent[i], packets[i]) {
			t.Fatalf("send packet %d = %x, want %x", i, sent[i], packets[i])
		}
	}

	want := FrameStats{
		RxPackets: count,
		RxBytes:   rxBytes,
		TxPackets: count,
		TxBytes:   txBytes,
	}
	if got := dev.FrameStats(); got != want {
		t.Fatalf("FrameStats = %+v, want %+v", got, want)
	}
}
