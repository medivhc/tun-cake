// Package linkio contains packet sinks: discard, pcap replay and the TUN
// adapter (design §11). W-02 ships Discard and the interfaces; W-10/W-15 add
// UDP/raw/pcap implementations.
package linkio

import (
	"errors"
	"io"

	"github.com/medivhc/tun-cake/internal/tunio"
)

// ErrNotImplemented marks sinks scheduled for W-10.
var ErrNotImplemented = errors.New("linkio: not implemented (W-10)")

// Sink accepts fully formed IP packets.
type Sink interface {
	WritePacket([]byte) error
	Close() error
}

// Discard counts or ignores packets. It is the default test sink.
type Discard struct {
	Packets uint64
	Bytes   uint64
}

// WritePacket implements Sink.
func (d *Discard) WritePacket(p []byte) error {
	d.Packets++
	d.Bytes += uint64(len(p))
	return nil
}

// Close implements Sink.
func (d *Discard) Close() error { return nil }

// TUNSink writes packets to a tunio.Device.
type TUNSink struct{ Device tunio.Device }

// WritePacket implements Sink.
func (s *TUNSink) WritePacket(p []byte) error {
	if s.Device == nil {
		return ErrNotImplemented
	}
	n, err := s.Device.Write(p)
	if err != nil {
		return err
	}
	if n != len(p) {
		return io.ErrShortWrite
	}
	return nil
}

// Close implements Sink.
func (s *TUNSink) Close() error {
	if s.Device == nil {
		return nil
	}
	return s.Device.Close()
}

// UDPTunnel is a placeholder for the UDP encapsulation sink.
type UDPTunnel struct{}

// WritePacket implements Sink.
func (*UDPTunnel) WritePacket([]byte) error { return ErrNotImplemented }

// Close implements Sink.
func (*UDPTunnel) Close() error { return nil }

// RAW is a placeholder for the raw-IP sink (needs CAP_NET_RAW).
type RAW struct{}

// WritePacket implements Sink.
func (*RAW) WritePacket([]byte) error { return ErrNotImplemented }

// Close implements Sink.
func (*RAW) Close() error { return nil }
