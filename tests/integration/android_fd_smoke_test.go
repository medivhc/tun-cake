//go:build linux || android

package integration_test

import (
	"bytes"
	"context"
	"net/netip"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/stats"
	"github.com/medivhc/tun-cake/internal/testgen"
	"github.com/medivhc/tun-cake/internal/trace"
	"github.com/medivhc/tun-cake/internal/tunio"
	"golang.org/x/sys/unix"
)

// TestAndroidFDEngineSmoke is the minimal Android data-path smoke test. A
// datagram socket pair stands in for the VpnService fd so the test runs on the
// Linux host without CAP_NET_ADMIN, while exercising the exact backend compiled
// for GOOS=android: OpenFD -> engine.Runner -> OpenFD.
func TestAndroidFDEngineSmoke(t *testing.T) {
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_DGRAM, 0)
	if err != nil {
		t.Fatalf("socketpair: %v", err)
	}
	t.Cleanup(func() {
		_ = unix.Close(fds[0])
		_ = unix.Close(fds[1])
	})
	fd, peer := fds[0], fds[1]
	if err := unix.SetNonblock(peer, true); err != nil {
		t.Fatal(err)
	}

	cfg := config.Default()
	cfg.TunName = "android-smoke0"
	cfg.MTU = 1500
	cfg.RateBits = 0
	cfg.Seed = 1
	cfg.StatsInterval = 10 * time.Millisecond

	dev, err := tunio.OpenFD(fd, tunio.Config{Name: cfg.TunName, MTU: cfg.MTU})
	if err != nil {
		t.Fatalf("OpenFD: %v", err)
	}

	eng, err := engine.New(cfg, clock.SystemClock{}, trace.Noop{})
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	runner := engine.NewRunner(
		eng,
		&engine.TUNSource{Device: dev},
		&engine.TUNSink{Device: dev},
		clock.SystemClock{},
	)
	// Snapshots are published from the engine goroutine; polling
	// eng.Snapshot() from the test would race with Runner.
	snapshots := make(chan stats.Snapshot, 4)
	runner.OnSnapshot = func(s stats.Snapshot) {
		select {
		case snapshots <- s:
		default:
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- runner.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		// Closing the fd is what unblocks Runner's pending read.
		_ = dev.Close()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("runner did not stop after Close")
		}
	})

	packet := testgen.BuildIPv4(testgen.FlowSpec{
		Src:   netip.MustParseAddr("10.8.0.2"),
		Dst:   netip.MustParseAddr("10.8.0.1"),
		SPort: 40000,
		DPort: 53,
		Proto: 17,
	}, 120, 1)
	if _, err := unix.Write(peer, packet); err != nil {
		t.Fatalf("write to fd peer: %v", err)
	}

	buf := make([]byte, 1500)
	deadline := time.Now().Add(3 * time.Second)
	for {
		n, err := unix.Read(peer, buf)
		if err == nil {
			if !bytes.Equal(buf[:n], packet) {
				t.Fatalf("engine output = %x, want the original frame %x", buf[:n], packet)
			}
			break
		}
		if err != unix.EAGAIN && err != unix.EWOULDBLOCK {
			t.Fatalf("read from fd peer: %v", err)
		}
		if time.Now().After(deadline) {
			t.Fatal("packet did not traverse OpenFD -> engine -> OpenFD")
		}
		time.Sleep(2 * time.Millisecond)
	}

	for {
		select {
		case snap := <-snapshots:
			if snap.Global.Packets == 0 {
				continue
			}
			return
		case <-time.After(3 * time.Second):
			t.Fatal("engine snapshot did not record the forwarded packet")
		}
	}
}
