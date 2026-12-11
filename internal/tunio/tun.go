// Package tunio isolates the TUN implementation behind a small interface
// (design §11). W-02 ships the interface; W-10 wires wireguard/tun and MTU/
// event handling behind it.
package tunio

import "errors"

// ErrNotImplemented is returned until W-10 attaches the real TUN device.
var ErrNotImplemented = errors.New("tunio: not implemented (W-10)")

// Device is the packet-oriented view of a TUN interface.
type Device interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	MTU() (int, error)
	Name() (string, error)
	Close() error
}

// Event is a link-state change reported by the kernel.
type Event int

const (
	EventUp Event = 1 << iota
	EventDown
	EventMTUUpdate
)

// EventDevice additionally reports link events.
type EventDevice interface {
	Device
	Events() <-chan Event
}

// Config selects the interface.
type Config struct {
	Name       string
	MTU        int
	MultiQueue bool // MVP false
}

// Open attaches to (or creates) the named TUN device. W-10 implements this with
// wireguard/tun's tun.CreateTUN; the dependency must stay behind Device.
func Open(cfg Config) (Device, error) {
	return nil, ErrNotImplemented
}
