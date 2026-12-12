package contract_test

import (
	"context"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/session"
	"github.com/medivhc/tun-cake/internal/tunio"
)

// contractTUN is a blocking device, like a TUN with no traffic. Close is what
// wakes Read, matching the VpnService rebuild path.
type contractTUN struct {
	name   string
	mtu    int
	closed chan struct{}
	once   sync.Once
}

func newContractTUN() *contractTUN {
	return &contractTUN{name: "contract-tun", mtu: 1500, closed: make(chan struct{})}
}

func (d *contractTUN) Read([]byte) (int, error) {
	<-d.closed
	return 0, io.EOF
}
func (d *contractTUN) Write(p []byte) (int, error) { return len(p), nil }
func (d *contractTUN) MTU() (int, error)           { return d.mtu, nil }
func (d *contractTUN) Name() (string, error)       { return d.name, nil }
func (d *contractTUN) Close() error {
	d.once.Do(func() { close(d.closed) })
	return nil
}

// TestSupervisorInjectionContract pins the extension point issue #11 relies on
// for a future fwdstack composition: Source/Sink factories receive the exact
// device opened for that generation, and every rebuild recreates them while
// preserving the validated configuration.
func TestSupervisorInjectionContract(t *testing.T) {
	cfg := config.Default()
	cfg.TunName = "contract0"
	cfg.MTU = 1500
	cfg.RateBits = 0
	cfg.Seed = 1

	var mu sync.Mutex
	var devices []tunio.Device
	open := func() (tunio.Device, error) {
		d := newContractTUN()
		mu.Lock()
		devices = append(devices, d)
		mu.Unlock()
		return d, nil
	}

	engineCfgs := make(chan config.Config, 4)
	sourceDevs := make(chan tunio.Device, 4)
	sinkDevs := make(chan tunio.Device, 4)
	sup, err := session.New(session.Options{
		Config: cfg,
		Open:   open,
		Source: func(d tunio.Device) engine.PacketSource {
			sourceDevs <- d
			return &engine.TUNSource{Device: d}
		},
		Sink: func(d tunio.Device) engine.PacketSink {
			sinkDevs <- d
			return &engine.TUNSink{Device: d}
		},
		OnEngine:   func(e *engine.Engine) { engineCfgs <- e.Config() },
		BackoffMin: time.Millisecond,
		BackoffMax: time.Millisecond,
	})
	if err != nil {
		t.Fatalf("session.New: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- sup.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("supervisor did not stop after cancel")
		}
	})

	first := waitContractConfig(t, engineCfgs)
	assertContractConfig(t, first, cfg)
	firstSource := waitContractDevice(t, sourceDevs)
	firstSink := waitContractDevice(t, sinkDevs)
	if firstSource != firstSink {
		t.Fatal("source and sink factories received different devices")
	}
	mu.Lock()
	if len(devices) != 1 || devices[0] != firstSource {
		t.Fatalf("factories received %T, want the device returned by Open", firstSource)
	}
	mu.Unlock()

	sup.Rebuild()
	second := waitContractConfig(t, engineCfgs)
	assertContractConfig(t, second, cfg)
	secondSource := waitContractDevice(t, sourceDevs)
	secondSink := waitContractDevice(t, sinkDevs)
	if secondSource != secondSink {
		t.Fatal("rebuilt source and sink factories received different devices")
	}
	if secondSource == firstSource {
		t.Fatal("rebuild reused the old device generation")
	}
	mu.Lock()
	gotDevices := len(devices)
	mu.Unlock()
	if gotDevices != 2 {
		t.Fatalf("Open calls = %d, want 2 after one rebuild", gotDevices)
	}
}

func TestSupervisorCancelContract(t *testing.T) {
	cfg := config.Default()
	cfg.MTU = 1500
	opened := make(chan tunio.Device, 1)
	sup, err := session.New(session.Options{
		Config: cfg,
		Open: func() (tunio.Device, error) {
			d := newContractTUN()
			opened <- d
			return d, nil
		},
		BackoffMin: time.Millisecond,
		BackoffMax: time.Millisecond,
	})
	if err != nil {
		t.Fatalf("session.New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- sup.Run(ctx) }()
	dev := waitContractDevice(t, opened)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancel did not stop the supervisor")
	}
	select {
	case <-dev.(*contractTUN).closed:
	case <-time.After(time.Second):
		t.Fatal("cancel did not close the current device")
	}
}

func waitContractConfig(t *testing.T, ch <-chan config.Config) config.Config {
	t.Helper()
	select {
	case cfg := <-ch:
		return cfg
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for an engine generation")
		return config.Config{}
	}
}

func waitContractDevice(t *testing.T, ch <-chan tunio.Device) tunio.Device {
	t.Helper()
	select {
	case d := <-ch:
		return d
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for a device factory call")
		return nil
	}
}

func assertContractConfig(t *testing.T, got, want config.Config) {
	t.Helper()
	if got.TunName != want.TunName || got.MTU != want.MTU || got.RateBits != want.RateBits || got.Seed != want.Seed {
		t.Fatalf("engine config = %+v, want %+v", got, want)
	}
}
