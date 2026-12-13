//go:build linux || android

// Package tuncake is the gomobile facade used by the Android example app.
//
// Kotlin obtains a TUN descriptor from VpnService.establish(), passes the
// ParcelFileDescriptor's fd to Start, and calls Rebuild with the new fd after
// VpnService re-establishes the interface. All engine state stays in Go; the
// Android layer only owns the ParcelFileDescriptor lifecycle.
package tuncake

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/session"
	"github.com/medivhc/tun-cake/internal/stats"
	"github.com/medivhc/tun-cake/internal/tunio"
)

// Version is the mobile facade version. Keep it in sync with the example app
// (android/app/build.gradle.kts) and cmd/tun-cake.
const Version = "0.4.0"

var (
	// opMu serializes Start and Stop so a VpnService restart cannot race with
	// the previous supervisor shutdown.
	opMu sync.Mutex
	svc  = &service{}
)

// errDisconnected is reported through LastError while the demo simulates a
// lost VpnService fd. Rebuild with the re-established descriptor clears it.
var errDisconnected = errors.New("tuncake: disconnected, waiting for Rebuild")

type service struct {
	mu       sync.Mutex
	fd       atomic.Int64
	cfg      config.Config
	cfgValid bool
	sup      *session.Supervisor
	cancel   context.CancelFunc
	done     chan struct{}
	running  bool

	// disconnected stops Open from reusing a stale descriptor after
	// Disconnect. Rebuild installs the new fd and clears it.
	disconnected atomic.Bool

	snapshot    stats.Snapshot
	hasSnapshot bool
	lastErr     string
}

// Start attaches a tun-cake engine to fd and returns immediately after the
// supervisor is running. fd is the integer descriptor from
// ParcelFileDescriptor.getFd(); the caller keeps ownership and must close the
// descriptor. configJSON accepts the same keys as a tun-cake JSON config file.
//
// Android has no MTU ioctl on the VpnService path, so the config should set
// "mtu" explicitly. A missing MTU defaults to 1500.
func Start(fd int, configJSON string) error {
	opMu.Lock()
	defer opMu.Unlock()

	if fd < 0 {
		return fmt.Errorf("tuncake: invalid fd %d", fd)
	}
	cfg, err := config.LoadBytes([]byte(configJSON))
	if err != nil {
		return err
	}
	if cfg.MTU == 0 {
		cfg.MTU = 1500
	}
	if err := cfg.Validate(); err != nil {
		return err
	}

	// A failed config parse must not tear down an already running generation.
	svc.stop()
	sup, err := session.New(session.Options{
		Config: cfg,
		Clock:  clock.SystemClock{},
		Open: func() (tunio.Device, error) {
			if svc.disconnected.Load() {
				return nil, errDisconnected
			}
			fd := int(svc.fd.Load())
			return tunio.OpenFD(fd, tunio.Config{Name: cfg.TunName, MTU: cfg.MTU})
		},
		OnError: func(stage string, err error) {
			svc.recordError(stage, err)
		},
		OnSnapshot: func(s stats.Snapshot) {
			svc.recordSnapshot(s)
		},
		OnEngine: func(*engine.Engine) {
			// A fresh generation means the previous fd error (normally the
			// deliberate close during Rebuild) has been recovered.
			svc.clearError()
		},
	})
	if err != nil {
		return err
	}

	// Publish the descriptor only after session.New accepted the config; a
	// rejected restart must not leave statusJSON pointing at an unattached fd.
	svc.fd.Store(int64(fd))
	svc.disconnected.Store(false)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	svc.mu.Lock()
	svc.cfg = cfg
	svc.cfgValid = true
	svc.sup = sup
	svc.cancel = cancel
	svc.done = done
	svc.running = true
	svc.hasSnapshot = false
	svc.lastErr = ""
	svc.mu.Unlock()

	go func() {
		err := sup.Run(ctx)
		svc.mu.Lock()
		if svc.sup == sup {
			svc.sup = nil
			svc.running = false
			svc.cancel = nil
		}
		if err != nil && !errors.Is(err, context.Canceled) {
			svc.lastErr = err.Error()
		}
		svc.mu.Unlock()
		close(done)
	}()
	return nil
}

// Rebuild asks the running engine to replace its TUN generation with fd. The
// caller normally calls VpnService.establish() first and closes the previous
// ParcelFileDescriptor after this returns. Rebuild is a no-op error when the
// engine is not running.
func Rebuild(fd int) error {
	if fd < 0 {
		return fmt.Errorf("tuncake: invalid fd %d", fd)
	}
	svc.mu.Lock()
	if !svc.running || svc.sup == nil {
		svc.mu.Unlock()
		return errors.New("tuncake: not running")
	}
	svc.fd.Store(int64(fd))
	svc.disconnected.Store(false)
	sup := svc.sup
	svc.mu.Unlock()

	sup.Rebuild()
	return nil
}

// Disconnect models VpnService losing its interface while the supervisor stays
// alive: the current device is closed, the stored fd is invalidated and Open
// fails until Rebuild receives the re-established descriptor. LastError reports
// the outage and Running stays true; Rebuild clears the error and resumes the
// packet path. It is a no-op when the facade is stopped and is intended for the
// Android demo smoke path and reconnect tests.
func Disconnect() error {
	svc.mu.Lock()
	sup := svc.sup
	running := svc.running
	if running && sup != nil {
		svc.fd.Store(-1)
		svc.disconnected.Store(true)
	}
	svc.mu.Unlock()
	if !running || sup == nil {
		return nil
	}
	sup.Disconnect()
	return nil
}

// Stop cancels the supervisor and waits for the engine goroutine to exit. It is
// safe to call when not running.
func Stop() error {
	opMu.Lock()
	defer opMu.Unlock()
	return svc.stop()
}

// Running reports whether a supervisor is currently attached.
func Running() bool {
	svc.mu.Lock()
	defer svc.mu.Unlock()
	return svc.running
}

// LastError returns the most recent open/read/write error, or "".
func LastError() string {
	svc.mu.Lock()
	defer svc.mu.Unlock()
	return svc.lastErr
}

// StatusJSON returns a JSON document with the current configuration, counters
// and the latest engine snapshot. It never returns an empty string.
func StatusJSON() string {
	svc.mu.Lock()
	st := status{
		Running: svc.running,
		LastErr: svc.lastErr,
	}
	if fd := int(svc.fd.Load()); fd >= 0 {
		st.FD = fd
	}
	if svc.cfgValid {
		st.Tun = svc.cfg.TunName
		st.MTU = svc.cfg.MTU
		st.RateBits = svc.cfg.RateBits
	}
	if svc.hasSnapshot {
		snap := svc.snapshot
		st.Snapshot = &snap
	}
	svc.mu.Unlock()

	data, err := json.Marshal(st)
	if err != nil {
		return fmt.Sprintf(`{"running":%t,"error":%q}`, st.Running, err.Error())
	}
	return string(data)
}

func (s *service) stop() error {
	s.mu.Lock()
	cancel := s.cancel
	done := s.done
	s.cancel = nil
	s.done = nil
	s.sup = nil
	s.running = false
	s.fd.Store(-1)
	s.disconnected.Store(false)
	s.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			return errors.New("tuncake: stop timed out")
		}
	}
	// Stopping deliberately closes the fd; that Read error is not a failure.
	s.mu.Lock()
	s.lastErr = ""
	s.mu.Unlock()
	return nil
}

func (s *service) recordError(stage string, err error) {
	if err == nil {
		return
	}
	s.mu.Lock()
	s.lastErr = stage + ": " + err.Error()
	s.mu.Unlock()
}

func (s *service) clearError() {
	s.mu.Lock()
	s.lastErr = ""
	s.mu.Unlock()
}

func (s *service) recordSnapshot(snap stats.Snapshot) {
	s.mu.Lock()
	s.snapshot = snap
	s.hasSnapshot = true
	s.mu.Unlock()
}

type status struct {
	Running  bool            `json:"running"`
	FD       int             `json:"fd,omitempty"`
	Tun      string          `json:"tun,omitempty"`
	MTU      int             `json:"mtu,omitempty"`
	RateBits uint64          `json:"rate_bits,omitempty"`
	LastErr  string          `json:"last_error,omitempty"`
	Snapshot *stats.Snapshot `json:"snapshot,omitempty"`
}
