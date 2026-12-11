// Command tun-cake is the daemon entry point. W-02 only parses flags, validates
// the configuration and prints it; W-10 attaches the TUN device and W-15 starts
// the Runner.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/medivhc/tun-cake/internal/config"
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
		fmt.Fprintf(os.Stderr, "tun-cake: %v\n", err)
		os.Exit(2)
	}

	fmt.Printf("tun-cake configuration: %s\n", cfg)
	fmt.Printf("internal rate: %d B/s (MIN_RATE clamped at 64 B/s)\n", cfg.RateBytes())
}
