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

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/trace"
	"github.com/medivhc/tun-cake/internal/tunio"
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

	eng, err := engine.New(cfg, clock.SystemClock{}, trace.Noop{})
	if err != nil {
		fatalf("engine: %v", err)
	}
	runner := engine.NewRunner(eng,
		&engine.TUNSource{Device: dev},
		&engine.TUNSink{Device: dev},
		clock.SystemClock{})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// Closing the device is what unblocks the reader goroutine's Read call when
	// the process receives SIGINT/SIGTERM.
	go func() {
		<-ctx.Done()
		_ = dev.Close()
	}()
	if err := runner.Run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		fatalf("run: %v", err)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "tun-cake: "+format+"\n", args...)
	os.Exit(1)
}
