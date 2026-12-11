package linkio_test

import (
	"errors"
	"testing"

	"github.com/medivhc/tun-cake/internal/linkio"
)

func TestDiscardCounts(t *testing.T) {
	var d linkio.Discard
	if err := d.WritePacket([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	if d.Packets != 1 || d.Bytes != 5 {
		t.Fatalf("discard = %+v", d)
	}
}

func TestTUNSinkWithoutDevice(t *testing.T) {
	s := &linkio.TUNSink{}
	if err := s.WritePacket(nil); !errors.Is(err, linkio.ErrNotImplemented) {
		t.Fatalf("error = %v", err)
	}
}
