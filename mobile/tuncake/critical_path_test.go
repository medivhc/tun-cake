//go:build linux || android

package tuncake

import (
	"encoding/json"
	"net/netip"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/testgen"
	"golang.org/x/sys/unix"
)

// TestServiceCriticalPath mirrors the issue #11 / P27 Android acceptance path
// on the host, where CI can execute it:
//
//	service start -> tunnel attached -> traffic forwarded -> clean stop
//
// A datagram socket pair stands in for the VpnService fd. The real-device
// script asserts the same phases through logcat tokens; this test proves the
// facade + session + engine + fd backend agree without an Android device.
func TestServiceCriticalPath(t *testing.T) {
	if err := Stop(); err != nil {
		t.Fatal(err)
	}
	fd, peer := datagramPair(t)
	if err := unix.SetNonblock(peer, true); err != nil {
		t.Fatal(err)
	}

	cfg := `{"tun":"android0","mtu":1500,"rate_bits":0,"stats_interval":"10ms"}`
	if err := Start(fd, cfg); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Stop() })

	// 1. Service start: the facade reports an attached supervisor.
	waitFor(t, "running", Running)
	var status map[string]any
	if err := json.Unmarshal([]byte(StatusJSON()), &status); err != nil {
		t.Fatalf("StatusJSON: %v", err)
	}
	if status["running"] != true {
		t.Fatalf("status running = %v, want true", status["running"])
	}
	if mtu, _ := status["mtu"].(float64); mtu != 1500 {
		t.Fatalf("status mtu = %v, want 1500", status["mtu"])
	}
	if status["tun"] != "android0" {
		t.Fatalf("status tun = %v, want android0", status["tun"])
	}
	if gotFD, ok := status["fd"].(float64); !ok || int(gotFD) != fd {
		t.Fatalf("status fd = %v, want the VpnService fd %d", status["fd"], fd)
	}

	// 2/3. Tunnel + forwarding: write one IP frame to the "VpnService" peer and
	// require the engine to deliver the same bytes back on that fd.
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
			if string(buf[:n]) != string(packet) {
				t.Fatalf("forwarded frame = %x, want %x", buf[:n], packet)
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

	// 4. The forwarded packet is visible in the same statusJSON the Android UI
	// and scripts/e2e-android.sh read.
	waitFor(t, "statusJSON packet counter", func() bool {
		var st map[string]any
		if err := json.Unmarshal([]byte(StatusJSON()), &st); err != nil {
			return false
		}
		snap, _ := st["snapshot"].(map[string]any)
		global, _ := snap["global"].(map[string]any)
		packets, _ := global["packets"].(float64)
		return packets > 0
	})

	// 5. Clean stop: no running generation and no deliberate-close error leaks
	// into the UI.
	if err := Stop(); err != nil {
		t.Fatal(err)
	}
	if Running() {
		t.Fatal("still running after Stop")
	}
	if got := LastError(); got != "" {
		t.Fatalf("last error after stop = %q", got)
	}
	// The same status document the demo panel renders must also report the
	// stopped generation, otherwise the UI could keep showing running:true
	// after SMOKE_STOP.
	var stopped map[string]any
	if err := json.Unmarshal([]byte(StatusJSON()), &stopped); err != nil {
		t.Fatalf("StatusJSON after stop: %v", err)
	}
	if stopped["running"] != false {
		t.Fatalf("status running after stop = %v, want false", stopped["running"])
	}
	if fd, ok := stopped["fd"]; ok {
		t.Fatalf("status still exposed fd %v after stop", fd)
	}
}
