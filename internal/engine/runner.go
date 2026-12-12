package engine

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/pkt"
	"github.com/medivhc/tun-cake/internal/stats"
	"github.com/medivhc/tun-cake/internal/tunio"
)

// Runner owns the packet source/sink goroutines around Engine. It is the only
// place that reads real time (through clock.Clock) and it never holds a lock on
// the scheduling state.
type Runner struct {
	Engine *Engine
	Source PacketSource
	Sink   PacketSink
	Clock  clock.Clock
	Pool   *pkt.Pool

	IngressQueue int
	BatchSize    int

	// OnError, when set, receives source read, dequeue and sink write errors.
	// It may be called from the reader goroutine, so implementations must be
	// safe for concurrent use. It must not block the packet path.
	OnError func(stage string, err error)

	// OnSnapshot, when set, receives a read-only engine snapshot every
	// Config.StatsInterval. It is called from the engine goroutine, so it must
	// not block or mutate the snapshot. The control server publishes it for
	// status/flows queries without touching engine state.
	OnSnapshot func(stats.Snapshot)
}

// NewRunner builds a Runner with the engine's configuration defaults.
func NewRunner(e *Engine, src PacketSource, sink PacketSink, clk clock.Clock) *Runner {
	if clk == nil {
		clk = clock.SystemClock{}
	}
	// Size the read buffers to the device MTU instead of always reserving the
	// maximum IPv4 datagram size. The ingress queue can hold thousands of
	// packets; at 64 KiB each that is hundreds of MiB of resident memory for a
	// 1500-byte link, which is exactly the growth a long soak exposes. When the
	// MTU is not known yet (0) keep the protocol maximum.
	maxPacket := 65535
	if e != nil && e.cfg.MTU > 0 {
		maxPacket = e.cfg.MTU
	}
	if maxPacket < 64 {
		maxPacket = 64
	}
	return &Runner{
		Engine:       e,
		Source:       src,
		Sink:         sink,
		Clock:        clk,
		Pool:         pkt.NewPool(maxPacket),
		IngressQueue: e.cfg.IngressQueue,
		BatchSize:    e.cfg.BatchSize,
	}
}

// reportError forwards an optional error observation without blocking.
func (r *Runner) reportError(stage string, err error) {
	if r != nil && r.OnError != nil {
		r.OnError(stage, err)
	}
}

// FrameStats returns the TUN frame counters reported by the configured source
// or sink. The source is preferred because TUNSource and TUNSink usually share
// one device and its counters cover both directions. A nil Runner, or adapters
// that do not implement FrameStatsReporter, yield the zero value.
func (r *Runner) FrameStats() stats.TunFrameSnapshot {
	if r == nil {
		return stats.TunFrameSnapshot{}
	}
	fs := r.frameStats()
	return stats.TunFrameSnapshot{
		RxPackets: fs.RxPackets,
		RxBytes:   fs.RxBytes,
		TxPackets: fs.TxPackets,
		TxBytes:   fs.TxBytes,
		RxErrors:  fs.RxErrors,
		TxErrors:  fs.TxErrors,
	}
}

func (r *Runner) frameStats() tunio.FrameStats {
	if rep, ok := r.Source.(FrameStatsReporter); ok {
		if fs := rep.FrameStats(); fs != (tunio.FrameStats{}) {
			return fs
		}
	}
	if rep, ok := r.Sink.(FrameStatsReporter); ok {
		return rep.FrameStats()
	}
	return tunio.FrameStats{}
}

// Run reads, enqueues, drains and writes until ctx is cancelled or the source
// is closed. W-15 adds the deterministic trace assertions on top of this loop.
func (r *Runner) Run(ctx context.Context) error {
	if r == nil || r.Engine == nil || r.Source == nil || r.Sink == nil {
		return errors.New("engine: incomplete runner")
	}
	if r.Pool == nil {
		r.Pool = pkt.NewPool(65535)
	}
	if r.IngressQueue <= 0 {
		r.IngressQueue = 1024
	}
	if r.BatchSize <= 0 {
		r.BatchSize = 64
	}

	in := make(chan *pkt.Buffer, r.IngressQueue)
	errCh := make(chan error, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(in)
		for {
			b := r.Pool.Get()
			if err := r.Source.ReadPacket(b); err != nil {
				r.Pool.Put(b)
				if errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
					return
				}
				r.reportError("source.read", err)
				select {
				case errCh <- err:
				default:
				}
				return
			}
			select {
			case in <- b:
			case <-ctx.Done():
				r.Pool.Put(b)
				return
			default:
				// Never block the TUN reader: drop the new packet.
				r.Engine.stats.Global.IngressDrop()
				r.Pool.Put(b)
			}
		}
	}()

	timer := r.Clock.NewTimer(clock.Never)
	defer timer.Stop()

	var snapTimer clock.Timer
	var snapC <-chan struct{}
	var nextSnapshot clock.Timestamp
	if r.OnSnapshot != nil {
		snapTimer = r.Clock.NewTimer(clock.Never)
		defer snapTimer.Stop()
		snapC = snapTimer.C()
	}
	publishSnapshot := func(now clock.Timestamp) {
		if r.OnSnapshot == nil {
			return
		}
		interval := clock.Timestamp(r.Engine.cfg.StatsInterval)
		if interval <= 0 {
			interval = clock.Timestamp(time.Second)
		}
		if nextSnapshot == 0 || now >= nextSnapshot {
			snap := r.Engine.SnapshotAt(now)
			snap.TUN = r.FrameStats()
			r.OnSnapshot(snap)
			nextSnapshot = now + interval
			snapTimer.Reset(nextSnapshot)
		}
	}

	for {
		now := r.Clock.Now()
		publishSnapshot(now)
		for i := 0; i < r.BatchSize; i++ {
			// Check cancellation per packet, not per batch: a batch under
			// sustained overload can take long enough to delay shutdown.
			select {
			case <-ctx.Done():
				wg.Wait()
				return ctx.Err()
			default:
			}
			b, err := r.Engine.Dequeue(now)
			if err != nil {
				r.reportError("engine.dequeue", err)
				return err
			}
			if b == nil {
				break
			}
			if err := r.Sink.WritePacket(b); err != nil {
				r.reportError("sink.write", err)
				r.Pool.Put(b)
				continue
			}
			r.Pool.Put(b)
		}

		if deadline, ok := r.Engine.NextDeadline(now); ok {
			timer.Reset(deadline)
		} else {
			timer.Stop()
		}

		select {
		case b, ok := <-in:
			if !ok {
				select {
				case err := <-errCh:
					wg.Wait()
					return err
				default:
					return nil
				}
			}
			res, err := r.Engine.Enqueue(b, r.Clock.Now())
			if err != nil || !res.Queued {
				r.Pool.Put(b)
			}
		case err := <-errCh:
			wg.Wait()
			return err
		case <-timer.C():
		case <-snapC:
		case <-ctx.Done():
			wg.Wait()
			return ctx.Err()
		}
	}
}
