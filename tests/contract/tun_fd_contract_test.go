//go:build linux || android

package contract_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/tunio"
	"golang.org/x/sys/unix"
)

func fdContractPair(t *testing.T) (fd, peer int) {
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

// TestOpenFDValidationContract pins the public OpenFD boundary conditions that
// the Android facade relies on: negative descriptors, multi-queue, the IPv4
// MTU floor and the zero-MTU fallback.
func TestOpenFDValidationContract(t *testing.T) {
	fd, _ := fdContractPair(t)

	if _, err := tunio.OpenFD(-1, tunio.Config{}); err == nil {
		t.Fatal("OpenFD(-1) accepted a negative descriptor")
	}
	if _, err := tunio.OpenFD(fd, tunio.Config{MultiQueue: true}); !errors.Is(err, tunio.ErrUnsupported) {
		t.Fatalf("OpenFD(multi-queue) error = %v, want ErrUnsupported", err)
	}
	if _, err := tunio.OpenFD(fd, tunio.Config{MTU: 67}); !errors.Is(err, tunio.ErrInvalidMTU) {
		t.Fatalf("OpenFD(MTU 67) error = %v, want ErrInvalidMTU", err)
	}

	dev, err := tunio.OpenFD(fd, tunio.Config{})
	if err != nil {
		t.Fatalf("OpenFD(zero MTU): %v", err)
	}
	defer dev.Close()
	if mtu, err := dev.MTU(); err != nil || mtu != 1500 {
		t.Fatalf("zero-MTU fallback = %d, %v; want 1500", mtu, err)
	}
	if name, err := dev.Name(); err != nil || name != tunio.DefaultName {
		t.Fatalf("default name = %q, %v; want %q", name, err, tunio.DefaultName)
	}
}

// TestOpenFDFramingContract pins the Android frame boundary contract: a datagram
// is one raw IP packet with no packet-info prefix, and an undersized read
// leaves the packet queued instead of consuming or truncating it.
func TestOpenFDFramingContract(t *testing.T) {
	fd, peer := fdContractPair(t)
	if err := unix.SetNonblock(peer, true); err != nil {
		t.Fatal(err)
	}
	dev, err := tunio.OpenFD(fd, tunio.Config{Name: "contract-android0", MTU: 1500})
	if err != nil {
		t.Fatalf("OpenFD: %v", err)
	}
	defer dev.Close()

	frame := []byte{0x45, 0, 0, 0x1c, 0xde, 0xad, 0xbe, 0xef, 0x40, 0x11}
	if _, err := unix.Write(peer, frame); err != nil {
		t.Fatal(err)
	}
	if _, err := dev.Read(make([]byte, 1500-1)); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("undersized Read = %v, want io.ErrShortBuffer", err)
	}

	buf := make([]byte, 1500)
	n, err := dev.Read(buf)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !bytes.Equal(buf[:n], frame) {
		t.Fatalf("Read = %x, want the raw frame %x", buf[:n], frame)
	}

	if n, err := dev.Write(buf[:n]); err != nil || n != len(frame) {
		t.Fatalf("Write = %d, %v; want %d, nil", n, err, len(frame))
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		n, err := unix.Read(peer, buf)
		if err == nil {
			if !bytes.Equal(buf[:n], frame) {
				t.Fatalf("peer read %x, want the same raw frame %x", buf[:n], frame)
			}
			return
		}
		if err != unix.EAGAIN && err != unix.EWOULDBLOCK {
			t.Fatalf("peer read: %v", err)
		}
		if time.Now().After(deadline) {
			t.Fatal("frame written through OpenFD never reached the peer")
		}
		time.Sleep(time.Millisecond)
	}
}

// TestOpenFDLifecycleContract pins descriptor ownership and shutdown: OpenFD
// only owns its duplicate, Close is idempotent, and Close unblocks a pending
// Read so VpnService rebuilds do not leak goroutines.
func TestOpenFDLifecycleContract(t *testing.T) {
	fd, _ := fdContractPair(t)
	dev, err := tunio.OpenFD(fd, tunio.Config{MTU: 1500})
	if err != nil {
		t.Fatalf("OpenFD: %v", err)
	}

	readDone := make(chan error, 1)
	go func() {
		_, err := dev.Read(make([]byte, 1500))
		readDone <- err
	}()
	time.Sleep(20 * time.Millisecond)

	if err := dev.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	select {
	case err := <-readDone:
		if err == nil {
			t.Fatal("blocked Read returned nil after Close")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Close did not unblock Read")
	}
	if err := dev.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := dev.Read(make([]byte, 1500)); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("Read after Close = %v, want os.ErrClosed", err)
	}
	// OpenFD must not close the caller's descriptor.
	if _, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0); err != nil {
		t.Fatalf("caller fd was closed by OpenFD.Close: %v", err)
	}
}

// TestOpenFDDuplicateIsCloseOnExecContract pins the Android descriptor
// inheritance rule: the descriptor owned by the Go engine must not leak into a
// child process spawned by the host app (Runtime.exec, WebView, etc.).
func TestOpenFDDuplicateIsCloseOnExecContract(t *testing.T) {
	fd, _ := fdContractPair(t)
	var want unix.Stat_t
	if err := unix.Fstat(fd, &want); err != nil {
		t.Fatal(err)
	}
	dev, err := tunio.OpenFD(fd, tunio.Config{MTU: 1500})
	if err != nil {
		t.Fatalf("OpenFD: %v", err)
	}
	defer dev.Close()

	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Skipf("/proc/self/fd unavailable: %v", err)
	}
	duplicates := 0
	for _, entry := range entries {
		n, err := strconv.Atoi(entry.Name())
		if err != nil || n == fd {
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
