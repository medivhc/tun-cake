//go:build linux || android

package tunio

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync"

	"golang.org/x/sys/unix"
)

// fdFile is the subset of *os.File used by fdDevice. Keeping it behind an
// interface lets the queue-full drop path run without a TUN device: a fake can
// return ENOBUFS/EAGAIN deterministically instead of relying on kernel socket
// buffers.
type fdFile interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	Close() error
}

// fdDevice is the packet-oriented backend used when the platform hands us a
// TUN file descriptor instead of a device name. Android's VpnService is the
// main user: establish() returns a descriptor for a raw IP interface with no
// packet-info header and no vnet header.
//
// The implementation only depends on read(2)/write(2) on the descriptor, so it
// is deliberately independent of wireguard/tun. The event surface is minimal:
// Android has no netlink link-state channel, so one EventUp is queued at open
// time and Close closes the channel.
type fdDevice struct {
	file fdFile
	mtu  int
	name string

	events chan Event

	frames frameCounters

	closeOnce sync.Once
	closeErr  error
}

var (
	_ Device      = (*fdDevice)(nil)
	_ EventDevice = (*fdDevice)(nil)
	_ StatsDevice = (*fdDevice)(nil)
)

// dupCloseOnExec duplicates fd and marks the duplicate close-on-exec in one
// fcntl call. Doing Dup followed by CloseOnExec leaves a window where a
// concurrent exec (for example Android Runtime.exec in the host app) could
// inherit the TUN descriptor; F_DUPFD_CLOEXEC closes that window.
func dupCloseOnExec(fd int) (int, error) {
	return unix.FcntlInt(uintptr(fd), unix.F_DUPFD_CLOEXEC, 0)
}

// OpenFD wraps an already-open TUN file descriptor, such as the one returned by
// Android VpnService.establish().
//
// OpenFD duplicates fd with close-on-exec set, sets the duplicate non-blocking
// so Close can interrupt a pending Read through the Go poller, and takes
// ownership of the duplicate only. The caller keeps ownership of fd and must
// close it (on Android, close the ParcelFileDescriptor). Passing an fd that is
// not a TUN descriptor is allowed but produces whatever read/write semantics
// that descriptor has.
//
// cfg.MTU is required for correct framing: Android exposes no MTU ioctl on this
// path, so a zero MTU falls back to 1500. Reads with a buffer smaller than the
// configured MTU fail with io.ErrShortBuffer instead of silently truncating an
// IP packet.
func OpenFD(fd int, cfg Config) (Device, error) {
	if fd < 0 {
		return nil, fmt.Errorf("tunio: invalid file descriptor %d", fd)
	}
	if cfg.MultiQueue {
		return nil, fmt.Errorf("%w: multi-queue TUN is not in the MVP", ErrUnsupported)
	}

	name := cfg.Name
	if name == "" {
		name = DefaultName
	}
	mtu := cfg.MTU
	if mtu <= 0 {
		mtu = 1500
	}
	if mtu < 68 {
		return nil, fmt.Errorf("%w: %d (IPv4 minimum is 68)", ErrInvalidMTU, mtu)
	}

	dup, err := dupCloseOnExec(fd)
	if err != nil {
		return nil, fmt.Errorf("tunio: dup fd %d: %w", fd, err)
	}
	// The caller's descriptor may be blocking. Make the duplicate pollable so
	// os.File can cancel a blocked Read when the VPN is rebuilt.
	if err := unix.SetNonblock(dup, true); err != nil {
		_ = unix.Close(dup)
		return nil, fmt.Errorf("tunio: set non-blocking fd %d: %w", fd, err)
	}

	file := os.NewFile(uintptr(dup), "tun:"+name)
	if file == nil {
		_ = unix.Close(dup)
		return nil, fmt.Errorf("tunio: wrap fd %d", fd)
	}

	d := newFDDevice(file, name, mtu)
	return d, nil
}

// newFDDevice builds the platform-neutral fd backend around an already-owned
// descriptor. The caller keeps ownership of file; Close closes it exactly once.
func newFDDevice(file fdFile, name string, mtu int) *fdDevice {
	d := &fdDevice{
		file:   file,
		mtu:    mtu,
		name:   name,
		events: make(chan Event, 1),
	}
	d.events <- EventUp
	return d
}

// Read implements Device. Android TUN returns exactly one IP packet per read;
// there is no 4-byte packet-info prefix on this path.
func (d *fdDevice) Read(p []byte) (int, error) {
	if len(p) < d.mtu {
		d.frames.recordRxError()
		return 0, io.ErrShortBuffer
	}
	n, err := d.file.Read(p)
	if err != nil {
		d.frames.recordRxError()
		return 0, err
	}
	if n == 0 {
		d.frames.recordRxError()
		return 0, io.ErrNoProgress
	}
	d.frames.recordRx(n)
	return n, nil
}

// Write implements Device. The frame is written as-is, without a packet-info
// prefix or vnet header. A zero-length frame is rejected instead of reporting
// a successful no-op, matching the Wintun backend and the engine's invariant
// that every write carries one complete IP packet.
func (d *fdDevice) Write(p []byte) (int, error) {
	if len(p) == 0 {
		d.frames.recordTxError()
		return 0, io.ErrShortBuffer
	}
	n, err := d.file.Write(p)
	if err != nil {
		if errors.Is(err, unix.EAGAIN) || errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.ENOBUFS) {
			// The kernel TUN queue is full. Android and Wintun expose the
			// same backpressure as a full ring: dropping this frame is
			// deliberate, so report it as consumed and count a Tx error
			// instead of surfacing a transient error that would stick in the
			// facade's last_error until the next rebuild.
			d.frames.recordTxError()
			return len(p), nil
		}
		d.frames.recordTxError()
		return n, err
	}
	if n != len(p) {
		d.frames.recordTxError()
		return n, io.ErrShortWrite
	}
	d.frames.recordTx(n)
	return n, nil
}

// FrameStats implements StatsDevice.
func (d *fdDevice) FrameStats() FrameStats { return d.frames.snapshot() }

// MTU implements Device.
func (d *fdDevice) MTU() (int, error) { return d.mtu, nil }

// Name implements Device.
func (d *fdDevice) Name() (string, error) { return d.name, nil }

// Events implements EventDevice.
func (d *fdDevice) Events() <-chan Event { return d.events }

// Close implements Device. It is safe to call more than once.
func (d *fdDevice) Close() error {
	d.closeOnce.Do(func() {
		close(d.events)
		d.closeErr = d.file.Close()
	})
	return d.closeErr
}
