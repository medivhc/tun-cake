package tunio

import (
	"errors"
	"io"
	"os"
	"sync"
)

// ErrWintunRingEmpty and ErrWintunRingFull are internal translations of the
// Wintun ring status codes. They keep the packet-boundary adapter testable on
// every platform without importing the Windows-only wintun package here.
var (
	errWintunRingEmpty = errors.New("tunio: wintun receive ring empty")
	errWintunRingFull  = errors.New("tunio: wintun send ring full")
	errWintunTooLarge  = errors.New("tunio: packet exceeds wintun limit")
	errWintunShortRing = errors.New("tunio: wintun send ring returned a short buffer")
)

// wintunPacketSizeMax is WINTUN_MAX_IP_PACKET_SIZE.
const wintunPacketSizeMax = MaxPacketSize

// wintunSession is the packet-ring subset of golang.zx2c4.com/wintun.Session.
// The interface keeps Wintun's OS handles out of the packet-boundary logic and
// lets the contract tests run on CI hosts that have no Wintun driver.
type wintunSession interface {
	ReceivePacket() ([]byte, error)
	ReleaseReceivePacket([]byte)
	AllocateSendPacket(int) ([]byte, error)
	SendPacket([]byte)
	WaitReadable() error
	Wake()
	End() error
}

// wintunDevice adapts a Wintun session to Device. Wintun exchanges exactly one
// layer-3 IPv4/IPv6 packet per ReceivePacket/AllocateSendPacket call: there is
// no Linux IFF_NO_PI packet-info header and no GSO/vnet header. Read copies the
// packet out of the driver ring before releasing it, so the returned frame is
// stable and the ring slot can be reused immediately.
type wintunDevice struct {
	session wintunSession
	name    string
	mtu     int

	events chan Event
	mu     sync.Mutex
	closed bool

	running   sync.WaitGroup
	closeOnce sync.Once
	closeErr  error

	frames frameCounters
}

var (
	_ Device      = (*wintunDevice)(nil)
	_ EventDevice = (*wintunDevice)(nil)
	_ StatsDevice = (*wintunDevice)(nil)
)

func newWintunDevice(session wintunSession, name string, mtu int) *wintunDevice {
	d := &wintunDevice{
		session: session,
		name:    name,
		mtu:     mtu,
		events:  make(chan Event, 1),
	}
	// Wintun has no link-state callback in this dependency version. Starting a
	// session is the point at which the adapter is usable, so publish EventUp
	// once; later MTU changes are not observable from the data plane.
	d.events <- EventUp
	return d
}

// enter registers an in-flight read/write. It returns false after Close has
// started, which prevents Add racing with WaitGroup.Wait.
func (d *wintunDevice) enter() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return false
	}
	d.running.Add(1)
	return true
}

func (d *wintunDevice) isClosed() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.closed
}

// Read implements Device. It returns exactly one packet and never a stream
// fragment: the Wintun ring is message-oriented.
func (d *wintunDevice) Read(p []byte) (int, error) {
	if !d.enter() {
		d.frames.recordRxError()
		return 0, os.ErrClosed
	}
	defer d.running.Done()

	for {
		if d.isClosed() {
			d.frames.recordRxError()
			return 0, os.ErrClosed
		}
		packet, err := d.session.ReceivePacket()
		switch {
		case err == nil:
			n := len(packet)
			if n == 0 {
				// A Wintun ring never yields an empty packet. Treat a corrupt
				// or truncated driver response as an error instead of returning
				// (0, nil), which would violate the Device contract and feed an
				// empty frame to the engine.
				d.session.ReleaseReceivePacket(packet)
				d.frames.recordRxError()
				return 0, io.ErrNoProgress
			}
			if n > len(p) {
				d.session.ReleaseReceivePacket(packet)
				d.frames.recordRxError()
				return 0, io.ErrShortBuffer
			}
			copy(p, packet)
			d.session.ReleaseReceivePacket(packet)
			d.frames.recordRx(n)
			return n, nil
		case errors.Is(err, errWintunRingEmpty):
			if err := d.session.WaitReadable(); err != nil {
				d.frames.recordRxError()
				if d.isClosed() {
					return 0, os.ErrClosed
				}
				return 0, err
			}
		default:
			d.frames.recordRxError()
			return 0, err
		}
	}
}

// Write implements Device. A full send ring is treated as a drop, matching
// WireGuard's Windows backend: returning a transient error would make the
// Runner tear down the data path even though the driver is healthy.
func (d *wintunDevice) Write(p []byte) (int, error) {
	if !d.enter() {
		d.frames.recordTxError()
		return 0, os.ErrClosed
	}
	defer d.running.Done()

	if len(p) == 0 {
		d.frames.recordTxError()
		return 0, io.ErrShortBuffer
	}
	if len(p) > wintunPacketSizeMax {
		d.frames.recordTxError()
		return 0, errWintunTooLarge
	}
	packet, err := d.session.AllocateSendPacket(len(p))
	if errors.Is(err, errWintunRingFull) {
		// A full ring is a deliberate drop so the Runner keeps running. Count
		// it as a Tx error: the frame never reached the wire even though Write
		// reports success.
		d.frames.recordTxError()
		return len(p), nil
	}
	if err != nil {
		d.frames.recordTxError()
		return 0, err
	}
	if len(packet) != len(p) {
		// The driver must hand back a buffer of exactly the requested size.
		// Never send a truncated frame or report success for a short slot.
		d.frames.recordTxError()
		return 0, errWintunShortRing
	}
	copy(packet, p)
	d.session.SendPacket(packet)
	d.frames.recordTx(len(p))
	return len(p), nil
}

// FrameStats implements StatsDevice.
func (d *wintunDevice) FrameStats() FrameStats { return d.frames.snapshot() }

// MTU implements Device. Wintun has no MTU query API; the value is the
// requested/derived MTU used by the AQM timing model.
func (d *wintunDevice) MTU() (int, error) { return d.mtu, nil }

// Name implements Device.
func (d *wintunDevice) Name() (string, error) { return d.name, nil }

// Events implements EventDevice.
func (d *wintunDevice) Events() <-chan Event { return d.events }

// Close implements Device. It stops new operations, wakes a blocked Read,
// waits for in-flight ring access, then ends the session and closes the
// adapter.
func (d *wintunDevice) Close() error {
	d.closeOnce.Do(func() {
		d.mu.Lock()
		d.closed = true
		d.mu.Unlock()

		d.session.Wake()
		d.running.Wait()
		d.closeErr = d.session.End()
		close(d.events)
	})
	return d.closeErr
}
