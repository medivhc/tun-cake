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

func datagramPair(t *testing.T) (fd, peer int) {
	t.Helper()
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_DGRAM, 0)
	if err != nil {
		t.Fatalf("socketpair: %v", err)
	}
	t.Cleanup(func() {
		_ = unix.Close(fds[0])
		_ = unix.Close(fds[1])
	})
	return fds[0], fds[1]
}

func TestStartStopAndStatus(t *testing.T) {
	if err := Stop(); err != nil {
		t.Fatal(err)
	}
	fd, _ := datagramPair(t)
	if err := Start(fd, `{"tun":"android0","mtu":1500,"rate_bits":8000000}`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Stop() })

	waitFor(t, "running", Running)
	var st map[string]any
	if err := json.Unmarshal([]byte(StatusJSON()), &st); err != nil {
		t.Fatalf("StatusJSON: %v", err)
	}
	if st["running"] != true {
		t.Fatalf("status running = %v", st["running"])
	}
	if st["tun"] != "android0" || st["mtu"].(float64) != 1500 {
		t.Fatalf("status = %v", st)
	}

	if err := Stop(); err != nil {
		t.Fatal(err)
	}
	if Running() {
		t.Fatal("still running after Stop")
	}
	// Closing the fd during Stop produces a deliberate read error. It must not
	// leak into the UI as a permanent failure.
	if got := LastError(); got != "" {
		t.Fatalf("last error after stop = %q", got)
	}
}

func TestStartRejectsInvalidInput(t *testing.T) {
	if err := Stop(); err != nil {
		t.Fatal(err)
	}
	if err := Start(-1, `{}`); err == nil {
		t.Fatal("negative fd accepted")
	}
	fd, _ := datagramPair(t)
	if err := Start(fd, `{"bogus":true}`); err == nil {
		t.Fatal("unknown config key accepted")
	}
	if err := Rebuild(fd); err == nil {
		t.Fatal("Rebuild while stopped accepted")
	}

	// A bad config on restart must leave the existing generation running.
	if err := Start(fd, `{"tun":"android0","mtu":1500}`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Stop() })
	if err := Start(fd, `{"bogus":true}`); err == nil {
		t.Fatal("unknown config key accepted")
	}
	if !Running() {
		t.Fatal("invalid restart stopped the running engine")
	}
}

func TestEngineForwardsAcrossRebuild(t *testing.T) {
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

	var started map[string]any
	if err := json.Unmarshal([]byte(StatusJSON()), &started); err != nil {
		t.Fatalf("StatusJSON after start: %v", err)
	}
	if gotFD, ok := started["fd"].(float64); !ok || int(gotFD) != fd {
		t.Fatalf("status fd after start = %v, want %d", started["fd"], fd)
	}
	if started["tun"] != "android0" || started["mtu"].(float64) != 1500 {
		t.Fatalf("status after start = %v", started)
	}

	packet := testgen.BuildIPv4(testgen.FlowSpec{
		Src:   netip.MustParseAddr("10.0.0.1"),
		Dst:   netip.MustParseAddr("10.0.0.2"),
		SPort: 12345,
		DPort: 443,
		Proto: 6,
	}, 100, 1)

	roundTrip := func(peer int) {
		t.Helper()
		if _, err := unix.Write(peer, packet); err != nil {
			t.Fatal(err)
		}
		buf := make([]byte, 1500)
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			n, err := unix.Read(peer, buf)
			if err == nil {
				if string(buf[:n]) != string(packet) {
					t.Fatalf("forwarded packet = %x, want %x", buf[:n], packet)
				}
				return
			}
			if err != unix.EAGAIN && err != unix.EWOULDBLOCK {
				t.Fatal(err)
			}
			time.Sleep(2 * time.Millisecond)
		}
		t.Fatal("packet was not forwarded")
	}

	roundTrip(peer)

	fd2, peer2 := datagramPair(t)
	if err := unix.SetNonblock(peer2, true); err != nil {
		t.Fatal(err)
	}
	if err := Rebuild(fd2); err != nil {
		t.Fatal(err)
	}
	// The fd rebuild stage must update the descriptor the UI reports while
	// keeping the configuration from the previous generation.
	var rebuilt map[string]any
	if err := json.Unmarshal([]byte(StatusJSON()), &rebuilt); err != nil {
		t.Fatalf("StatusJSON after rebuild: %v", err)
	}
	if rebuilt["running"] != true {
		t.Fatalf("status running after rebuild = %v, want true", rebuilt["running"])
	}
	if gotFD, ok := rebuilt["fd"].(float64); !ok || int(gotFD) != fd2 {
		t.Fatalf("status fd after rebuild = %v, want %d", rebuilt["fd"], fd2)
	}
	if rebuilt["tun"] != "android0" || rebuilt["mtu"].(float64) != 1500 {
		t.Fatalf("status lost config across rebuild: %v", rebuilt)
	}
	roundTrip(peer2)
	// Closing the old generation surfaces a source.read error; the successful
	// new engine must clear it so UI does not show a permanent failure.
	waitFor(t, "rebuild error cleared", func() bool { return LastError() == "" })

	var settled map[string]any
	if err := json.Unmarshal([]byte(StatusJSON()), &settled); err != nil {
		t.Fatalf("StatusJSON after rebuild traffic: %v", err)
	}
	if errText, _ := settled["last_error"].(string); errText != "" {
		t.Fatalf("last_error after rebuild = %q, want empty", errText)
	}
	if gotFD, ok := settled["fd"].(float64); !ok || int(gotFD) != fd2 {
		t.Fatalf("status fd after rebuild traffic = %v, want %d", settled["fd"], fd2)
	}
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}
