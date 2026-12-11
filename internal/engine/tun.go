package engine

import (
	"errors"
	"io"

	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/tunio"
)

// TUNSource adapts tunio.Device to PacketSource. It performs only the frame
// read; classify/parse happens inside Engine.Enqueue.
type TUNSource struct {
	Device tunio.Device
}

// ReadPacket implements PacketSource. The caller's Buffer.Data provides the
// read space; Len is updated to the number of bytes returned by the device.
func (s *TUNSource) ReadPacket(b *pkt.Buffer) error {
	if s == nil || s.Device == nil {
		return errors.New("engine: nil TUN source")
	}
	if b == nil || len(b.Data) == 0 {
		return errors.New("engine: empty packet buffer")
	}
	n, err := s.Device.Read(b.Data)
	if err != nil {
		return err
	}
	if n < 0 || n > len(b.Data) {
		return io.ErrShortBuffer
	}
	b.Len = n
	b.AdjustedLen = 0
	b.Info = pkt.Info{}
	return nil
}

// TUNSink adapts tunio.Device to PacketSink.
type TUNSink struct {
	Device tunio.Device
}

// WritePacket implements PacketSink.
func (s *TUNSink) WritePacket(b *pkt.Buffer) error {
	if s == nil || s.Device == nil {
		return errors.New("engine: nil TUN sink")
	}
	if b == nil {
		return errors.New("engine: nil packet")
	}
	n, err := s.Device.Write(b.Bytes())
	if err != nil {
		return err
	}
	if n != b.Len {
		return io.ErrShortWrite
	}
	return nil
}
