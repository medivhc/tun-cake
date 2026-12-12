package session

import (
	"context"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/tunio"
)

// fakeDevice blocks in Read until Close, mimicking a TUN whose fd is revoked
// underneath the runner. Close is idempotent and unblocks Read.
type fakeDevice struct {
	mtu    int
	name   string
	closed chan struct{}
	once   sync.Once
	reads  atomic.Int64
}

func newFakeDevice() *fakeDevice {
	return &fakeDevice{mtu: 1400, name: "fake-tun", closed: make(chan struct{})}
}

func (f *fakeDevice) Read(p []byte) (int, error) {
	f.reads.Add(1)
	<-f.closed
	return 0, io.EOF
}

func (f *fakeDevice) Write(p []byte) (int, error) { return len(p), nil }
func (f *fakeDevice) MTU() (int, error)           { return f.mtu, nil }
func (f *fakeDevice) Name() (string, error)       { return f.name, nil }

func (f *fakeDevice) Close() error {
	f.once.Do(func() { close(f.closed) })
	return nil
}

func baseConfig() config.Config {
	cfg := config.Default()
	cfg.TunName = "android0"
	cfg.MTU = 1400
	cfg.RateBits = 8_000_000
	cfg.Seed = 42
	return cfg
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

func TestSupervisorRebuildReusesConfig(t *testing.T) {
	cfg := baseConfig()
	var opens atomic.Int64

	var mu sync.Mutex
	var engineCfgs []config.Config
	var devices []*fakeDevice

	sup, err := New(Options{
		Config: cfg,
		Open: func() (tunio.Device, error) {
			opens.Add(1)
			d := newFakeDevice()
			mu.Lock()
			devices = append(devices, d)
			mu.Unlock()
			return d, nil
		},
		OnEngine: func(e *engine.Engine) {
			mu.Lock()
			engineCfgs = append(engineCfgs, e.Config())
			mu.Unlock()
		},
		BackoffMin: time.Millisecond,
		BackoffMax: 5 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- sup.Run(ctx) }()

	waitFor(t, "first engine", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(engineCfgs) == 1
	})
	sup.Rebuild()
	waitFor(t, "second engine", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(engineCfgs) == 2
	})
	sup.Rebuild()
	waitFor(t, "third engine", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(engineCfgs) == 3
	})

	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}

	mu.Lock()
	defer mu.Unlock()
	if len(engineCfgs) != 3 {
		t.Fatalf("engine generations = %d, want 3", len(engineCfgs))
	}
	for i, got := range engineCfgs {
		if got.TunName != cfg.TunName || got.MTU != cfg.MTU || got.RateBits != cfg.RateBits || got.Seed != cfg.Seed {
			t.Fatalf("engine %d config = %+v, want %+v", i, got, cfg)
		}
	}
	for i, d := range devices {
		select {
		case <-d.closed:
		default:
			t.Fatalf("device %d was not closed", i)
		}
	}
}

func TestSupervisorRetriesOpenErrors(t *testing.T) {
	cfg := baseConfig()
	var opens atomic.Int64
	var errs atomic.Int64

	sup, err := New(Options{
		Config: cfg,
		Open: func() (tunio.Device, error) {
			if opens.Add(1) < 3 {
				return nil, errors.New("temporary open failure")
			}
			return newFakeDevice(), nil
		},
		OnError: func(stage string, err error) {
			if stage == "device.open" {
				errs.Add(1)
			}
		},
		BackoffMin: time.Millisecond,
		BackoffMax: 2 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- sup.Run(ctx) }()

	waitFor(t, "successful open", func() bool { return opens.Load() >= 3 })
	waitFor(t, "two open errors", func() bool { return errs.Load() >= 2 })

	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
}

func TestSupervisorDiscoversMTU(t *testing.T) {
	cfg := baseConfig()
	cfg.MTU = 0
	// Default config validation allows MTU=0. The fake device reports 1400.
	sup, err := New(Options{
		Config: cfg,
		Open:   func() (tunio.Device, error) { return newFakeDevice(), nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	got := sup.Config()
	if got.MTU != 0 {
		t.Fatalf("MTU before Run = %d, want 0", got.MTU)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- sup.Run(ctx) }()

	waitFor(t, "MTU discovery", func() bool { return sup.Config().MTU == 1400 })
	cancel()
	<-done
}

func TestSupervisorCancelUnblocksRead(t *testing.T) {
	cfg := baseConfig()
	var opened atomic.Bool
	sup, err := New(Options{
		Config: cfg,
		Open: func() (tunio.Device, error) {
			opened.Store(true)
			return newFakeDevice(), nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- sup.Run(ctx) }()

	waitFor(t, "device open", opened.Load)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancel did not unblock Read")
	}
}

func TestNewRejectsInvalidOptions(t *testing.T) {
	if _, err := New(Options{}); err == nil {
		t.Fatal("nil Open accepted")
	}
	cfg := baseConfig()
	cfg.Interval = 0
	if _, err := New(Options{Config: cfg, Open: func() (tunio.Device, error) { return newFakeDevice(), nil }}); err == nil {
		t.Fatal("invalid config accepted")
	}
}
