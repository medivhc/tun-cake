// Command tun-cake is the daemon entry point. It parses flags, validates the
// configuration and either prints it (default) or, with -run, attaches the TUN
// device and starts the Reader/AQM loop.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/trace"
	"github.com/medivhc/tun-cake/internal/tunio"
	tk "medivhc/tracekit"
)

func main() {
	cfg := config.Default()

	flag.StringVar(&cfg.TunName, "tun", cfg.TunName, "TUN interface name")
	flag.IntVar(&cfg.MTU, "mtu", cfg.MTU, "MTU (0 = read from device)")
	flag.Uint64Var(&cfg.RateBits, "rate", cfg.RateBits, "shaping rate in bit/s (0 = unlimited)")
	flag.DurationVar(&cfg.Interval, "interval", cfg.Interval, "Cobalt interval (alias: rtt)")
	flag.DurationVar(&cfg.Target, "target", cfg.Target, "Cobalt target sojourn")
	flag.BoolVar(&cfg.ECN, "ecn", cfg.ECN, "mark ECN-capable packets instead of dropping")
	flag.BoolVar(&cfg.Wash, "wash", cfg.Wash, "clear packet DSCP on enqueue (preserves ECN)")
	flag.IntVar(&cfg.Limit, "limit", cfg.Limit, "hard packet limit")
	flag.Uint64Var(&cfg.Seed, "seed", cfg.Seed, "hash/BLUE seed (0 = random; tests pin it)")
	run := flag.Bool("run", false, "open the TUN device and start the packet pipeline")
	traceDir := flag.String("trace-dir", "./out", "tracekit NDJSON directory (empty = memory only)")
	traceLevel := flag.String("trace-level", "info", "tracekit minimum level: trace|debug|info|warn|error|fatal")

	flag.Func("flow", "flow isolation: none|src|dst|hosts|flows|dual-src|dual-dst|triple",
		func(s string) error {
			m, err := config.ParseFlowMode(s)
			if err != nil {
				return err
			}
			cfg.FlowMode = m
			return nil
		})
	flag.Func("tin", "tin layout: besteffort|diffserv3|diffserv4|diffserv8|precedence",
		func(s string) error {
			m, err := config.ParseTinMode(s)
			if err != nil {
				return err
			}
			cfg.TinMode = m
			return nil
		})
	flag.Func("ack-filter", "ACK filter: none|filter|aggressive",
		func(s string) error {
			m, err := config.ParseACKFilterMode(s)
			if err != nil {
				return err
			}
			cfg.ACKFilter = m
			return nil
		})
	flag.Parse()

	if err := cfg.Validate(); err != nil {
		fatalf("%v", err)
	}

	if !*run {
		fmt.Printf("tun-cake configuration: %s\n", cfg)
		fmt.Printf("internal rate: %d B/s (MIN_RATE clamped at 64 B/s)\n", cfg.RateBytes())
		return
	}

	dev, err := tunio.Open(tunio.Config{Name: cfg.TunName, MTU: cfg.MTU})
	if err != nil {
		fatalf("open TUN: %v", err)
	}
	defer dev.Close()

	if cfg.MTU <= 0 {
		if mtu, err := dev.MTU(); err == nil {
			cfg.MTU = mtu
		}
	}
	name, _ := dev.Name()
	fmt.Fprintf(os.Stderr, "tun-cake: attached %s mtu=%d rate=%d bit/s\n", name, cfg.MTU, cfg.RateBits)

	tr, err := initTrace(*traceDir, *traceLevel)
	if err != nil {
		fatalf("tracekit: %v", err)
	}
	session := tr.StartSpan(tk.Span{}, "tun-cake.session")
	tr.EmitSpan(session, tk.LevelInfo, "session.start",
		tk.Uint("trace_id", session.TraceID),
		tk.Str("tun", name),
		tk.Int("mtu", int64(cfg.MTU)),
		tk.Uint("rate", cfg.RateBits),
		tk.Bool("ecn", cfg.ECN),
	)
	fmt.Fprintf(os.Stderr, "tun-cake: trace %#x dir=%s\n", session.TraceID, *traceDir)

	eng, err := engine.New(cfg, clock.SystemClock{}, trace.NewKitObserver(tr, session))
	if err != nil {
		tr.EmitSpan(session, tk.LevelError, "engine.error", tk.Str("err", err.Error()))
		tr.End(session)
		_ = tr.Close()
		fatalf("engine: %v", err)
	}
	runner := engine.NewRunner(eng,
		&engine.TUNSource{Device: dev},
		&engine.TUNSink{Device: dev},
		clock.SystemClock{})
	runner.OnError = func(stage string, err error) {
		tr.EmitSpan(session, tk.LevelError, "runner.error",
			tk.Str("stage", stage), tk.Str("err", err.Error()))
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Closing the device is what unblocks the reader goroutine's Read call when
	// the process receives SIGINT/SIGTERM.
	go func() {
		<-ctx.Done()
		_ = dev.Close()
	}()

	started := time.Now()
	runErr := runner.Run(ctx)
	if runErr != nil && !errors.Is(runErr, context.Canceled) && !errors.Is(runErr, context.DeadlineExceeded) {
		tr.EmitSpan(session, tk.LevelError, "session.error", tk.Str("err", runErr.Error()))
	}
	tr.EmitSpan(session, tk.LevelInfo, "session.stop",
		tk.Uint("trace_id", session.TraceID),
		tk.Dur("uptime", time.Since(started)),
	)
	tr.End(session)
	// fatalf calls os.Exit, so flush the NDJSON segments explicitly instead of
	// relying on a deferred Close.
	if err := tr.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "tun-cake: tracekit close: %v\n", err)
	}
	if runErr != nil && !errors.Is(runErr, context.Canceled) && !errors.Is(runErr, context.DeadlineExceeded) {
		fatalf("run: %v", runErr)
	}
}

// initTrace configures the process-wide tracekit tracer. An empty dir keeps
// events in the in-memory ring only.
func initTrace(dir, level string) (*tk.Tracer, error) {
	lvl, ok := tk.ParseLevel(level)
	if !ok {
		return nil, fmt.Errorf("invalid level %q", level)
	}
	return tk.Init(tk.Config{
		Capacity:      32768,
		Dir:           dir,
		FlushInterval: 100 * time.Millisecond,
		MinLevel:      lvl,
	})
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "tun-cake: "+format+"\n", args...)
	os.Exit(1)
}
