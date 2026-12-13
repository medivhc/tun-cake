//go:build linux || android

package tunio

import (
	"errors"
	"io"
	"os"
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// socketPair returns a datagram pair. Datagrams preserve the one-write /
// one-read boundary that an Android TUN has, without requiring CAP_NET_ADMIN.
func socketPair(t *testing.T) (devFD, peerFD int) {
	t.Helper()
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_DGRAM, 0)
	if err != nil {
		t.Fatalf("socketpair: %v", err)
	}
	t.Cleanup(func() {
		_ = unix.Close(fds[0])
		_ = unix.Close(fds[1])
	})
	return fds[0], fds[1]
}

func TestOpenFDReadsRawFrameWithoutPacketInfo(t *testing.T) {
	fd, peer := socketPair(t)
	frame := []byte{0x45, 0x00, 0x00, 0x1c, 0xde, 0xad, 0xbe, 0xef}
	if _, err := unix.Write(peer, frame); err != nil {
		t.Fatal(err)
	}

	d, err := OpenFD(fd, Config{Name: "tun-android-test", MTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	if name, err := d.Name(); err != nil || name != "tun-android-test" {
		t.Fatalf("Name = %q, %v", name, err)
	}
	if mtu, err := d.MTU(); err != nil || mtu != 1500 {
		t.Fatalf("MTU = %d, %v", mtu, err)
	}
	evd, ok := d.(EventDevice)
	if !ok {
		t.Fatal("fd device does not implement EventDevice")
	}
	select {
	case ev := <-evd.Events():
		if ev != EventUp {
			t.Fatalf("event = %v, want EventUp", ev)
		}
	case <-time.After(time.Second):
		t.Fatal("missing EventUp")
	}

	buf := make([]byte, 1500)
	n, err := d.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	if string(buf[:n]) != string(frame) {
		t.Fatalf("read %x, want %x (no 4-byte packet-info prefix)", buf[:n], frame)
	}
}

func TestOpenFDWritesRawFrame(t *testing.T) {
	fd, peer := socketPair(t)
	d, err := OpenFD(fd, Config{MTU: 1280})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	frame := []byte{0x60, 0, 0, 0, 0, 0, 0, 0}
	if n, err := d.Write(frame); err != nil || n != len(frame) {
		t.Fatalf("Write = %d, %v", n, err)
	}

	buf := make([]byte, 1500)
	n, err := unix.Read(peer, buf)
	if err != nil {
		t.Fatal(err)
	}
	if string(buf[:n]) != string(frame) {
		t.Fatalf("peer read %x, want %x", buf[:n], frame)
	}
}

func TestOpenFDRejectsBadConfig(t *testing.T) {
	fd, _ := socketPair(t)
	if _, err := OpenFD(-1, Config{}); err == nil {
		t.Fatal("negative fd accepted")
	}
	if _, err := OpenFD(fd, Config{MultiQueue: true}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("multi-queue error = %v", err)
	}
	if _, err := OpenFD(fd, Config{MTU: 40}); !errors.Is(err, ErrInvalidMTU) {
		t.Fatalf("small MTU error = %v", err)
	}

	d, err := OpenFD(fd, Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if mtu, _ := d.MTU(); mtu != 1500 {
		t.Fatalf("default MTU = %d, want 1500", mtu)
	}
	if name, _ := d.Name(); name != DefaultName {
		t.Fatalf("default name = %q, want %q", name, DefaultName)
	}
}

func TestOpenFDShortBufferDoesNotConsumePacket(t *testing.T) {
	fd, peer := socketPair(t)
	frame := []byte{0x45, 0, 0, 20}
	if _, err := unix.Write(peer, frame); err != nil {
		t.Fatal(err)
	}
	d, err := OpenFD(fd, Config{MTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	if _, err := d.Read(make([]byte, 1500-1)); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("short buffer error = %v, want io.ErrShortBuffer", err)
	}
	// The packet is still there, so a correctly sized read gets it.
	buf := make([]byte, 1500)
	n, err := d.Read(buf)
	if err != nil {
		t.Fatal(err)
	}
	if string(buf[:n]) != string(frame) {
		t.Fatalf("read %x, want %x", buf[:n], frame)
	}
}

func TestOpenFDDuplicatesDescriptor(t *testing.T) {
	fd, _ := socketPair(t)
	d, err := OpenFD(fd, Config{MTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	// OpenFD must not close the caller's descriptor.
	if _, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0); err != nil {
		t.Fatalf("caller fd was closed: %v", err)
	}
}

func TestDupCloseOnExecSetsCloseOnExec(t *testing.T) {
	fd, _ := socketPair(t)
	dup, err := dupCloseOnExec(fd)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(dup)

	flags, err := unix.FcntlInt(uintptr(dup), unix.F_GETFD, 0)
	if err != nil {
		t.Fatal(err)
	}
	if flags&unix.FD_CLOEXEC == 0 {
		t.Fatalf("duplicate fd %d does not have FD_CLOEXEC (flags %#x)", dup, flags)
	}
}

func TestOpenFDDuplicateIsCloseOnExec(t *testing.T) {
	fd, _ := socketPair(t)
	var want unix.Stat_t
	if err := unix.Fstat(fd, &want); err != nil {
		t.Fatal(err)
	}

	d, err := OpenFD(fd, Config{MTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	duplicates := 0
	for n := range openFileDescriptors(t) {
		if n == fd {
			continue
		}
		var got unix.Stat_t
		if err := unix.Fstat(n, &got); err != nil {
			continue
		}
		if got.Dev != want.Dev || got.Ino != want.Ino {
			continue
		}
		flags, err := unix.FcntlInt(uintptr(n), unix.F_GETFD, 0)
		if err != nil {
			continue
		}
		if flags&unix.FD_CLOEXEC == 0 {
			t.Fatalf("OpenFD duplicate fd %d is inheritable (flags %#x)", n, flags)
		}
		duplicates++
	}
	if duplicates == 0 {
		t.Fatal("OpenFD did not create a duplicate descriptor")
	}
}

func openFileDescriptors(t *testing.T) map[int]struct{} {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Skipf("/proc/self/fd unavailable: %v", err)
	}
	fds := make(map[int]struct{}, len(entries))
	for _, entry := range entries {
		n, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		fds[n] = struct{}{}
	}
	return fds
}

func TestOpenFDRejectsEmptyWrite(t *testing.T) {
	fd, _ := socketPair(t)
	d, err := OpenFD(fd, Config{MTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	if n, err := d.Write(nil); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("Write(nil) = %d, %v; want io.ErrShortBuffer", n, err)
	}
	if got := StatsOf(d); got.TxErrors != 1 {
		t.Fatalf("TxErrors = %d, want 1", got.TxErrors)
	}
}

func TestOpenFDCloseUnblocksRead(t *testing.T) {
	fd, _ := socketPair(t)
	d, err := OpenFD(fd, Config{MTU: 1500})
	if err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := d.Read(make([]byte, 1500))
		done <- err
	}()

	time.Sleep(20 * time.Millisecond)
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("blocked Read returned nil after Close")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Close did not unblock Read")
	}
}

func TestFDDeviceCloseIsIdempotent(t *testing.T) {
	fd, _ := socketPair(t)
	d, err := OpenFD(fd, Config{MTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatalf("second Close = %v", err)
	}
	if _, err := d.Read(make([]byte, 1500)); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("read after close = %v, want os.ErrClosed", err)
	}
}
