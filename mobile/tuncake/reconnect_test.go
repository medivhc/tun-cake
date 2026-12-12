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

// reconnectPacket builds a frame with a distinct IP ID so the reconnect phases
// cannot accidentally accept a leftover packet from the previous generation.
func reconnectPacket(id int) []byte {
	return testgen.BuildIPv4(testgen.FlowSpec{
		Src:   netip.MustParseAddr("10.8.0.2"),
		Dst:   netip.MustParseAddr("10.8.0.1"),
		SPort: 41000,
		DPort: 53,
		Proto: 17,
	}, 120, id)
}

// forwardFrame writes one frame into the socketpair peer and waits for the
// facade's engine to write the same bytes back on the VpnService fd.
func forwardFrame(t *testing.T, peer int, packet []byte) {
	t.Helper()
	if _, err := unix.Write(peer, packet); err != nil {
		t.Fatalf("write to fd peer: %v", err)
	}
	buf := make([]byte, 1500)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		n, err := unix.Read(peer, buf)
		if err == nil {
			if string(buf[:n]) != string(packet) {
				t.Fatalf("forwarded frame = %x, want %x", buf[:n], packet)
			}
			return
		}
		if err != unix.EAGAIN && err != unix.EWOULDBLOCK {
			t.Fatalf("read from fd peer: %v", err)
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("packet did not traverse OpenFD -> engine -> OpenFD")
}

// TestReconnectAfterStreamLoss covers the Android "断流 -> 重连" path at the
// facade level: the VpnService fd disappears mid-stream, the supervisor stays
// alive and reports the outage, then Rebuild with the re-established descriptor
// clears the error and forwards traffic again.
func TestReconnectAfterStreamLoss(t *testing.T) {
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

	waitFor(t, "running", Running)
	forwardFrame(t, peer, reconnectPacket(1))

	// Simulate the system revoking the VPN: the current generation is closed
	// and the stored fd becomes unusable. Running stays true because the
	// supervisor keeps retrying instead of tearing down the app.
	if err := Disconnect(); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "stream loss error", func() bool { return LastError() != "" })
	if !Running() {
		t.Fatal("supervisor stopped on stream loss")
	}

	var st map[string]any
	if err := json.Unmarshal([]byte(StatusJSON()), &st); err != nil {
		t.Fatalf("StatusJSON: %v", err)
	}
	if st["running"] != true {
		t.Fatalf("status running = %v, want true while reconnecting", st["running"])
	}
	if _, ok := st["fd"]; ok {
		t.Fatalf("status exposed a dead fd after disconnect: %v", st["fd"])
	}
	if errText, _ := st["last_error"].(string); errText == "" {
		t.Fatalf("status did not report the stream loss: %s", StatusJSON())
	}

	// Re-establish the VpnService fd and hand it to Rebuild, exactly like
	// TunCakeVpnService.ACTION_RECONNECT does on the device.
	fd2, peer2 := datagramPair(t)
	if err := unix.SetNonblock(peer2, true); err != nil {
		t.Fatal(err)
	}
	if err := Rebuild(fd2); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "reconnect error cleared", func() bool { return LastError() == "" })
	forwardFrame(t, peer2, reconnectPacket(2))

	// Decode into a fresh map: json.Unmarshal merges into an existing map and
	// would keep a stale last_error key from the disconnect status.
	var after map[string]any
	if err := json.Unmarshal([]byte(StatusJSON()), &after); err != nil {
		t.Fatalf("StatusJSON: %v", err)
	}
	if after["running"] != true {
		t.Fatalf("status running = %v, want true after reconnect", after["running"])
	}
	if errText, _ := after["last_error"].(string); errText != "" {
		t.Fatalf("last_error after reconnect = %q, want empty", errText)
	}
}

// TestDisconnectReconnectLifecycle covers the explicit Stop -> Start cycle the
// demo uses for a clean disconnect and reconnect (user presses Stop, then Start
// again). It also pins Disconnect's no-op behaviour while stopped.
func TestDisconnectReconnectLifecycle(t *testing.T) {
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

	waitFor(t, "running", Running)
	forwardFrame(t, peer, reconnectPacket(10))

	if err := Stop(); err != nil {
		t.Fatal(err)
	}
	if Running() {
		t.Fatal("still running after Stop")
	}
	if got := LastError(); got != "" {
		t.Fatalf("last error after stop = %q", got)
	}
	if err := Disconnect(); err != nil {
		t.Fatalf("Disconnect while stopped: %v", err)
	}

	fd2, peer2 := datagramPair(t)
	if err := unix.SetNonblock(peer2, true); err != nil {
		t.Fatal(err)
	}
	if err := Start(fd2, cfg); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "running after reconnect", Running)
	if got := LastError(); got != "" {
		t.Fatalf("last error after reconnect = %q", got)
	}
	forwardFrame(t, peer2, reconnectPacket(11))

	var st map[string]any
	if err := json.Unmarshal([]byte(StatusJSON()), &st); err != nil {
		t.Fatalf("StatusJSON: %v", err)
	}
	if st["running"] != true {
		t.Fatalf("status running = %v, want true after reconnect", st["running"])
	}
}
