// Package tunio isolates the TUN implementation behind the small interfaces in
// design §11. Linux attaches wireguard/tun; Windows attaches a native Wintun
// session. No platform driver type leaks past this package.
//
// Every Device Read/Write is exactly one layer-3 IPv4/IPv6 packet. Platform
// packet-info prefixes are stripped by the backend, and GSO/vnet metadata is
// not used on Windows.
package tunio

import "errors"

// ErrUnsupported is returned for configurations this platform or the MVP does
// not support (for example multi-queue TUN, or non-Linux Open).
var ErrUnsupported = errors.New("tunio: unsupported configuration")

// ErrInvalidMTU is returned when the requested MTU cannot carry IPv4.
var ErrInvalidMTU = errors.New("tunio: invalid MTU")

// Device is the packet-oriented view of a TUN interface.
type Device interface {
	Read([]byte) (int, error)
	Write([]byte) (int, error)
	MTU() (int, error)
	Name() (string, error)
	Close() error
}

// Event is a link-state change reported by the kernel. The bit values match
// wireguard/tun's Event constants.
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

// DefaultName is used when Config.Name is empty.
const DefaultName = "tun-cake0"

// MaxPacketSize is the largest layer-3 packet a Device may read or write,
// corresponding to the 16-bit IPv4 total-length field.
const MaxPacketSize = 65535

// Config selects the interface.
type Config struct {
	Name       string
	MTU        int
	MultiQueue bool // MVP false
}
