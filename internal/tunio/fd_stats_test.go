//go:build linux || android

package tunio

import (
	"errors"
	"io"
	"testing"

	"golang.org/x/sys/unix"
)

func TestFDDeviceFrameStats(t *testing.T) {
	fd, peer := socketPair(t)
	frame := []byte{0x45, 0, 0, 0x1c, 0xde, 0xad, 0xbe, 0xef}
	if _, err := unix.Write(peer, frame); err != nil {
		t.Fatal(err)
	}

	d, err := OpenFD(fd, Config{MTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	if _, err := d.Read(make([]byte, 1500)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write(frame); err != nil {
		t.Fatal(err)
	}

	sd, ok := d.(StatsDevice)
	if !ok {
		t.Fatal("fd device does not implement StatsDevice")
	}
	want := FrameStats{
		RxPackets: 1, RxBytes: uint64(len(frame)),
		TxPackets: 1, TxBytes: uint64(len(frame)),
	}
	if got := sd.FrameStats(); got != want {
		t.Fatalf("FrameStats = %+v, want %+v", got, want)
	}
}

func TestFDDeviceReadErrorCounts(t *testing.T) {
	fd, _ := socketPair(t)
	d, err := OpenFD(fd, Config{MTU: 1500})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()

	if _, err := d.Read(make([]byte, 10)); !errors.Is(err, io.ErrShortBuffer) {
		t.Fatalf("Read error = %v, want io.ErrShortBuffer", err)
	}
	got := d.(StatsDevice).FrameStats()
	if got.RxPackets != 0 || got.RxErrors != 1 {
		t.Fatalf("FrameStats = %+v, want rx_packets=0 rx_errors=1", got)
	}
}
