//go:build linux || windows

package tunio

import (
	"io"
	"sync"

	wgtun "golang.zx2c4.com/wireguard/tun"
)

// nativeDevice is the subset of wireguard/tun.Device used by the adapter. It is
// an interface so the adapter can be unit-tested without /dev/net/tun or
// CAP_NET_ADMIN.
type nativeDevice interface {
	Read(buf []byte, offset int) (int, error)
	Write(buf []byte, offset int) (int, error)
	MTU() (int, error)
	Name() (string, error)
	Events() chan wgtun.Event
	Close() error
}

// wireguardDevice converts wireguard/tun's packet API to design §11's
// Device/EventDevice surface.
//
// wireguard/tun's Linux CreateTUN keeps IFF_NO_PI disabled (it uses the 4-byte
// packet-info header for link-state detection), so native Read/Write require a
// 4-byte prefix and a non-zero offset. The adapter hides that header and
// presents plain IP frames, with one reusable scratch buffer in each direction.
type wireguardDevice struct {
	dev  nativeDevice
	done chan struct{}

	events    chan Event
	closeOnce sync.Once
	closeErr  error

	readBuf  []byte
	writeBuf []byte
	frames   frameCounters
}

var (
	_ Device      = (*wireguardDevice)(nil)
	_ EventDevice = (*wireguardDevice)(nil)
	_ StatsDevice = (*wireguardDevice)(nil)
)

const tunPacketInfoLen = 4

func newWireguardDevice(dev nativeDevice) *wireguardDevice {
	d := &wireguardDevice{
		dev:    dev,
		done:   make(chan struct{}),
		events: make(chan Event, 16),
	}
	go d.pumpEvents()
	return d
}

// Read implements Device and strips the 4-byte Linux packet-info header.
func (d *wireguardDevice) Read(p []byte) (int, error) {
	need := len(p) + tunPacketInfoLen
	if cap(d.readBuf) < need {
		d.readBuf = make([]byte, need)
	}
	buf := d.readBuf[:need]
	n, err := d.dev.Read(buf, tunPacketInfoLen)
	if err != nil {
		d.frames.recordRxError()
		return 0, err
	}
	if n < 0 || n > len(p) {
		d.frames.recordRxError()
		return 0, io.ErrShortBuffer
	}
	copy(p[:n], buf[tunPacketInfoLen:tunPacketInfoLen+n])
	d.frames.recordRx(n)
	return n, nil
}

// Write implements Device and prepends the 4-byte Linux packet-info header.
func (d *wireguardDevice) Write(p []byte) (int, error) {
	need := len(p) + tunPacketInfoLen
	if cap(d.writeBuf) < need {
		d.writeBuf = make([]byte, need)
	}
	buf := d.writeBuf[:need]
	copy(buf[tunPacketInfoLen:], p)
	n, err := d.dev.Write(buf, tunPacketInfoLen)
	if err != nil {
		d.frames.recordTxError()
		return 0, err
	}
	// NativeTun.Write counts the 4-byte header as well.
	if n != need {
		d.frames.recordTxError()
		return 0, io.ErrShortWrite
	}
	d.frames.recordTx(len(p))
	return len(p), nil
}

// FrameStats implements StatsDevice.
func (d *wireguardDevice) FrameStats() FrameStats { return d.frames.snapshot() }

// MTU implements Device.
func (d *wireguardDevice) MTU() (int, error) { return d.dev.MTU() }

// Name implements Device.
func (d *wireguardDevice) Name() (string, error) { return d.dev.Name() }

// Events implements EventDevice.
func (d *wireguardDevice) Events() <-chan Event { return d.events }

// Close implements Device. It stops the event pump before closing the native
// device so a closed channel cannot race with the converter.
func (d *wireguardDevice) Close() error {
	d.closeOnce.Do(func() {
		close(d.done)
		d.closeErr = d.dev.Close()
	})
	return d.closeErr
}

func (d *wireguardDevice) pumpEvents() {
	defer close(d.events)
	for {
		select {
		case ev, ok := <-d.dev.Events():
			if !ok {
				return
			}
			mapped, ok := convertEvent(ev)
			if !ok {
				continue
			}
			select {
			case d.events <- mapped:
			case <-d.done:
				return
			}
		case <-d.done:
			return
		}
	}
}

func convertEvent(ev wgtun.Event) (Event, bool) {
	switch ev {
	case wgtun.EventUp:
		return EventUp, true
	case wgtun.EventDown:
		return EventDown, true
	case wgtun.EventMTUUpdate:
		return EventMTUUpdate, true
	default:
		return 0, false
	}
}
