// Package session supervises a tun-cake Engine over a replaceable TUN device.
//
// The Linux daemon owns its TUN for the whole process lifetime, so cmd/tun-cake
// can use engine.Runner directly. Android is different: VpnService can revoke
// or re-establish the interface at any time. A Supervisor keeps the parsed
// configuration and rebuilds the Engine/Runner pair around each new device
// instead of making the application manage engine internals.
package session

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/stats"
	"github.com/medivhc/tun-cake/internal/trace"
	"github.com/medivhc/tun-cake/internal/tunio"
)

// DeviceFactory opens the next device generation. It is called again after a
// device error, a Rebuild request, or a failed open.
type DeviceFactory func() (tunio.Device, error)

// SourceFactory adapts a device to the engine's ingress. The default is
// engine.TUNSource. A composition layer such as fwdstack can inject its own
// source without changing the lifecycle code.
type SourceFactory func(tunio.Device) engine.PacketSource

// SinkFactory adapts the engine's egress. The default writes back to the TUN
// (in-place qdisc semantics); a forwarding stack can instead consume packets.
type SinkFactory func(tunio.Device) engine.PacketSink

// Options configures a Supervisor. Config is validated by New.
type Options struct {
	Config   config.Config
	Clock    clock.Clock
	Observer trace.Observer
	Open     DeviceFactory

	Source SourceFactory
	Sink   SinkFactory

	// OnError receives open/read/write errors. It must not block.
	OnError func(stage string, err error)
	// OnSnapshot receives a snapshot every StatsInterval from the current
	// engine. Counters restart when the device generation is rebuilt.
	OnSnapshot func(stats.Snapshot)
	// OnEngine is called after each Engine creation. It is intended for
	// diagnostics and tests; the callback must not retain mutable state.
	OnEngine func(*engine.Engine)

	// BackoffMin/Max bound the delay between failed opens or unexpected
	// device exits. Defaults are 100ms and 5s.
	BackoffMin time.Duration
	BackoffMax time.Duration
}

// Supervisor owns the current device and runs engine generations until its
// context is cancelled. It is safe to call Rebuild from any goroutine.
type Supervisor struct {
	cfg      config.Config
	clk      clock.Clock
	observer trace.Observer
	open     DeviceFactory
	source   SourceFactory
	sink     SinkFactory

	onError    func(stage string, err error)
	onSnapshot func(stats.Snapshot)
	onEngine   func(*engine.Engine)

	backoffMin time.Duration
	backoffMax time.Duration

	// generation increments on every external Rebuild. A generation recorded
	// before Open tells the loop whether the device it just opened is stale.
	generation atomic.Uint64
	rebuildCh  chan struct{}

	mu       sync.Mutex
	current  tunio.Device
	cfgMTU   int
	mtuKnown bool
}

// New validates opts and returns a Supervisor. A nil Clock or Observer uses the
// production defaults.
func New(opts Options) (*Supervisor, error) {
	if opts.Open == nil {
		return nil, errors.New("session: nil device factory")
	}
	if err := opts.Config.Validate(); err != nil {
		return nil, err
	}
	clk := opts.Clock
	if clk == nil {
		clk = clock.SystemClock{}
	}
	obs := opts.Observer
	if obs == nil {
		obs = trace.Noop{}
	}
	src := opts.Source
	if src == nil {
		src = func(dev tunio.Device) engine.PacketSource { return &engine.TUNSource{Device: dev} }
	}
	sink := opts.Sink
	if sink == nil {
		sink = func(dev tunio.Device) engine.PacketSink { return &engine.TUNSink{Device: dev} }
	}
	min := opts.BackoffMin
	if min <= 0 {
		min = 100 * time.Millisecond
	}
	max := opts.BackoffMax
	if max <= 0 {
		max = 5 * time.Second
	}
	if max < min {
		max = min
	}
	return &Supervisor{
		cfg:        opts.Config,
		clk:        clk,
		observer:   obs,
		open:       opts.Open,
		source:     src,
		sink:       sink,
		onError:    opts.OnError,
		onSnapshot: opts.OnSnapshot,
		onEngine:   opts.OnEngine,
		backoffMin: min,
		backoffMax: max,
		rebuildCh:  make(chan struct{}, 1),
		cfgMTU:     opts.Config.MTU,
	}, nil
}

// Config returns the current configuration. The MTU may be filled in from the
// first device when the caller passed 0.
func (s *Supervisor) Config() config.Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg := s.cfg
	if s.mtuKnown {
		cfg.MTU = s.cfgMTU
	}
	return cfg
}

// Rebuild asks the supervisor to replace the current device generation. It
// closes the current device to interrupt a blocked Read; the next Open call is
// expected to return the replacement (for Android, the new VpnService fd).
func (s *Supervisor) Rebuild() {
	s.generation.Add(1)
	s.mu.Lock()
	dev := s.current
	s.mu.Unlock()
	if dev != nil {
		_ = dev.Close()
	}
	select {
	case s.rebuildCh <- struct{}{}:
	default:
	}
}

// Disconnect closes the current device to model a lost interface (for Android,
// VpnService revoking the VPN or the fd becoming unusable). Unlike Rebuild, it
// does not bump the generation: Run keeps retrying Open, and the caller must
// provide a working device through Rebuild to recover. Calling it when no
// device is attached is a no-op.
func (s *Supervisor) Disconnect() {
	s.mu.Lock()
	dev := s.current
	s.mu.Unlock()
	if dev != nil {
		_ = dev.Close()
	}
}

// Run opens devices and runs engine generations until ctx is cancelled. A
// device error or Rebuild request does not stop the supervisor; it reopens with
// the same configuration after a short backoff. Invalid configuration is
// rejected by New, so Run only returns on context cancellation or a failed
// engine construction that cannot be fixed by reopening.
func (s *Supervisor) Run(ctx context.Context) error {
	if s == nil {
		return errors.New("session: nil supervisor")
	}
	if ctx == nil {
		ctx = context.Background()
	}

	// Closing the current device is what unblocks Runner's Read on cancel.
	stopWatch := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			s.closeCurrent()
		case <-stopWatch:
		}
	}()
	defer close(stopWatch)

	backoff := s.backoffMin
	for {
		if err := ctx.Err(); err != nil {
			s.closeCurrent()
			return err
		}

		gen := s.generation.Load()
		dev, err := s.open()
		if err != nil {
			s.report("device.open", err)
			if s.generation.Load() == gen {
				if !s.sleep(ctx, backoff) {
					s.closeCurrent()
					return ctx.Err()
				}
				backoff = nextBackoff(backoff, s.backoffMax)
			}
			continue
		}

		s.setCurrent(dev)
		if s.generation.Load() != gen {
			// A rebuild landed while Open was in flight. Discard this device
			// and immediately open the new generation.
			s.clearCurrent(dev)
			_ = dev.Close()
			backoff = s.backoffMin
			continue
		}

		cfg := s.Config()
		if cfg.MTU <= 0 {
			if mtu, mtuErr := dev.MTU(); mtuErr == nil && mtu > 0 {
				s.setMTU(mtu)
				cfg.MTU = mtu
			}
		}

		eng, err := engine.New(cfg, s.clk, s.observer)
		if err != nil {
			s.clearCurrent(dev)
			_ = dev.Close()
			return err
		}
		if s.onEngine != nil {
			s.onEngine(eng)
		}

		runner := engine.NewRunner(eng, s.source(dev), s.sink(dev), s.clk)
		// Ignore source/sink errors from a generation that has already been
		// replaced: closing the old device during Rebuild interrupts its Read,
		// and that deliberate error must not overwrite the new generation's
		// healthy state (Android reconnect would otherwise show a stale error).
		runGen := gen
		runner.OnError = func(stage string, err error) {
			if s.generation.Load() == runGen {
				s.report(stage, err)
			}
		}
		runner.OnSnapshot = s.onSnapshot

		runErr := runner.Run(ctx)
		s.clearCurrent(dev)
		_ = dev.Close()

		if err := ctx.Err(); err != nil {
			return err
		}
		if s.generation.Load() != gen {
			backoff = s.backoffMin
			continue
		}
		if runErr != nil && !errors.Is(runErr, io.EOF) && !errors.Is(runErr, context.Canceled) {
			s.report("runner.run", runErr)
		}
		if !s.sleep(ctx, backoff) {
			return ctx.Err()
		}
		backoff = nextBackoff(backoff, s.backoffMax)
	}
}

func (s *Supervisor) report(stage string, err error) {
	if s.onError != nil {
		s.onError(stage, err)
	}
}

func (s *Supervisor) setCurrent(dev tunio.Device) {
	s.mu.Lock()
	s.current = dev
	s.mu.Unlock()
}

func (s *Supervisor) clearCurrent(dev tunio.Device) {
	s.mu.Lock()
	if s.current == dev {
		s.current = nil
	}
	s.mu.Unlock()
}

func (s *Supervisor) closeCurrent() {
	s.mu.Lock()
	dev := s.current
	s.mu.Unlock()
	if dev != nil {
		_ = dev.Close()
	}
}

func (s *Supervisor) setMTU(mtu int) {
	s.mu.Lock()
	s.cfgMTU = mtu
	s.mtuKnown = true
	s.mu.Unlock()
}

func (s *Supervisor) sleep(ctx context.Context, d time.Duration) bool {
	timer := s.clk.NewTimer(s.clk.Now() + clock.Timestamp(d))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C():
		return true
	case <-s.rebuildCh:
		return true
	}
}

func nextBackoff(cur, max time.Duration) time.Duration {
	next := cur * 2
	if next > max {
		return max
	}
	return next
}

func (s *Supervisor) String() string {
	cfg := s.Config()
	return fmt.Sprintf("session(%s mtu=%d rate=%d)", cfg.TunName, cfg.MTU, cfg.RateBits)
}
