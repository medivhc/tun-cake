//go:build linux

package contract_test

import (
	"errors"
	"io"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/medivhc/tun-cake/internal/tunio"
)

// TestTunioOpenFDErrorContract pins the Linux/Android fd-backend error surface
// documented in docs/contracts.md §9: invalid arguments return the exported
// sentinels, descriptor failures are wrapped so errors.Is still works, and
// OpenFD takes ownership of the duplicate only.
func TestTunioOpenFDErrorContract(t *testing.T) {
	if _, err := tunio.OpenFD(-1, tunio.Config{}); err == nil ||
		!strings.Contains(err.Error(), "invalid file descriptor") {
		t.Errorf("OpenFD(-1) = %v", err)
	}

	if _, err := tunio.OpenFD(0, tunio.Config{MultiQueue: true}); !errors.Is(err, tunio.ErrUnsupported) {
		t.Errorf("OpenFD(MultiQueue) = %v, want tunio.ErrUnsupported", err)
	}

	if _, err := tunio.OpenFD(0, tunio.Config{MTU: 67}); !errors.Is(err, tunio.ErrInvalidMTU) {
		t.Errorf("OpenFD(MTU=67) = %v, want tunio.ErrInvalidMTU", err)
	}

	closed, err := os.Open("/dev/null")
	if err != nil {
		t.Fatalf("open /dev/null: %v", err)
	}
	closedFD := int(closed.Fd())
	if err := closed.Close(); err != nil {
		t.Fatalf("close /dev/null: %v", err)
	}
	if _, err := tunio.OpenFD(closedFD, tunio.Config{}); err == nil ||
		!errors.Is(err, syscall.EBADF) || !strings.Contains(err.Error(), "dup fd") {
		t.Errorf("OpenFD(closed fd) = %v, want a wrapped EBADF", err)
	}

	// OpenFD duplicates the caller's descriptor: closing the Device must not
	// close the original fd, and the caller still owns it.
	orig, err := os.OpenFile("/dev/null", os.O_RDWR, 0)
	if err != nil {
		t.Fatalf("open /dev/null rw: %v", err)
	}
	dev, err := tunio.OpenFD(int(orig.Fd()), tunio.Config{})
	if err != nil {
		orig.Close()
		t.Fatalf("OpenFD(/dev/null) = %v", err)
	}
	if name, err := dev.Name(); err != nil || name != tunio.DefaultName {
		t.Errorf("Name() = %q, %v; want %q", name, err, tunio.DefaultName)
	}
	if mtu, err := dev.MTU(); err != nil || mtu != 1500 {
		t.Errorf("MTU() = %d, %v; want the 1500 fallback", mtu, err)
	}
	if err := dev.Close(); err != nil {
		t.Errorf("Device.Close = %v", err)
	}
	if err := dev.Close(); err != nil {
		t.Errorf("second Device.Close = %v, want nil", err)
	}
	if _, err := orig.Write([]byte("x")); err != nil {
		t.Errorf("caller fd was closed by OpenFD: %v", err)
	}
	if err := orig.Close(); err != nil {
		t.Errorf("caller Close = %v", err)
	}

	// A read buffer below the configured MTU is rejected before the kernel
	// read, so the packet is not consumed.
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	pipeDev, err := tunio.OpenFD(int(r.Fd()), tunio.Config{MTU: 1500})
	if err != nil {
		r.Close()
		w.Close()
		t.Fatalf("OpenFD(pipe) = %v", err)
	}
	if _, err := pipeDev.Read(make([]byte, 100)); !errors.Is(err, io.ErrShortBuffer) {
		t.Errorf("short Read = %v, want io.ErrShortBuffer", err)
	}
	if _, err := w.Write([]byte("hello")); err != nil {
		t.Fatalf("pipe write: %v", err)
	}
	buf := make([]byte, 1500)
	n, err := pipeDev.Read(buf)
	if err != nil || n != 5 || string(buf[:n]) != "hello" {
		t.Errorf("Read after short buffer = %d, %v, %q", n, err, buf[:n])
	}
	pipeDev.Close()
	r.Close()
	w.Close()
}
