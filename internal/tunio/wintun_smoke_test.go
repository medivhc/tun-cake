package tunio

import (
	"bytes"
	"testing"
)

// TestWintunPacketLoopSmoke is the minimal Wintun data-plane smoke test: one
// packet is taken from the receive ring, passed through the Device contract
// and written back through the send ring. It pins the cross-platform invariant
// that neither direction adds or removes framing bytes, without requiring the
// Wintun driver or a Windows runner.
func TestWintunPacketLoopSmoke(t *testing.T) {
	packet := []byte{
		0x45, 0x00, 0x00, 0x1c, // IPv4, total length 28
		0xab, 0xcd, 0x00, 0x00,
		0x40, 0x11, 0x00, 0x00,
		10, 0, 0, 1,
		10, 0, 0, 2,
		0x04, 0xd2, 0x00, 0x35, // ports 1234 -> 53
		0x00, 0x08, 0x00, 0x00, // UDP length, checksum
	}

	session := newFakeWintunSession(packet)
	dev := newWintunDevice(session, "wintun-smoke0", 1500)
	defer dev.Close()

	buf := make([]byte, 1500)
	n, err := dev.Read(buf)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if n != len(packet) || !bytes.Equal(buf[:n], packet) {
		t.Fatalf("Read = %x (%d bytes), want %x", buf[:n], n, packet)
	}

	n, err = dev.Write(buf[:n])
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if n != len(packet) {
		t.Fatalf("Write = %d bytes, want %d", n, len(packet))
	}
	if len(session.sent) != 1 || !bytes.Equal(session.sent[0], packet) {
		t.Fatalf("send ring = %x, want exactly %x", session.sent, packet)
	}
	if session.released != 1 {
		t.Fatalf("released receive packets = %d, want 1", session.released)
	}
}
