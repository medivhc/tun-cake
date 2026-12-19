// Command tun-cake is the daemon entry point. Without a subcommand it parses
// daemon flags, validates the configuration and either prints it (default) or,
// with -run, attaches the TUN device and starts the Reader/AQM loop.
//
// Subcommands query a running daemon over its Unix control socket:
//
//	tun-cake status [-socket path] [-format table|json]
//	tun-cake flows  [-socket path] [-tin N] [-state s] [-sort key] [-limit N]
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/logging"
	"github.com/medivhc/tun-cake/internal/runtimeexport"
	"github.com/medivhc/tun-cake/internal/stats"
	"github.com/medivhc/tun-cake/internal/trace"
	"github.com/medivhc/tun-cake/internal/tunio"
	tk "medivhc/tracekit"
)

// version is reported by `status` and `-version`. It is a var so release
// builds can override it with -ldflags "-X main.version=...".
var version = "0.4.0"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "status":
			os.Exit(statusCommand(os.Args[2:]))
		case "flows", "connections", "conntrack":
			os.Exit(flowsCommand(os.Args[2:]))
		case "help":
			os.Exit(helpCommand(os.Args[2:]))
		case "netlink":
			os.Exit(netlinkCommand(os.Args[2:]))
		case "trace":
			os.Exit(traceCommand(os.Args[2:]))
		case "version":
			fmt.Println(version)
			os.Exit(0)
		}
	}
	runDaemon()
}

// daemonUsage is printed by -h/help. Keep the subcommand list in sync with
// main() and docs/manual/cli.md.
const daemonUsage = `tun-cake - userspace CAKE qdisc at the TUN layer

Usage:
  tun-cake [flags]            print the effective config (add -run to start)
  tun-cake status [flags]     query the latest snapshot from a running daemon
  tun-cake flows  [flags]     query the connection table (aliases: connections, conntrack)
  tun-cake netlink check|demo W-I5 fleet chain check / contract rehearsal
  tun-cake trace export [flags] export tracekit NDJSON as json-array|csv|logfmt
  tun-cake help [command]     show this help, or details for status/flows/netlink/trace/version
  tun-cake version            print the version (alias: -version)

Examples:
  tun-cake -rate 100000000 -flow triple -tin besteffort
  sudo tun-cake -run -tun tun-cake0 -rate 100000000 -socket /run/tun-cake.sock
  tun-cake status -socket /run/tun-cake.sock
  tun-cake flows -active -sort backlog -limit 20

Query flags: tun-cake status -h | tun-cake flows -h
Trace export: tun-cake trace export -h
Documentation: docs/manual/cli.md

Flags:
`

// printDaemonUsage writes the synopsis and all daemon flags to out without
// changing where later parse errors are reported.
func printDaemonUsage(fs *flag.FlagSet, out io.Writer) {
	prev := fs.Output()
	fs.SetOutput(out)
	defer fs.SetOutput(prev)
	fmt.Fprint(out, daemonUsage)
	fs.PrintDefaults()
}

// daemonFlags keeps the parsed pointers together so runDaemon stays readable.
type daemonFlags struct {
	configFile    *string
	logLevel      *string
	logFormat     *string
	metricsListen *string
	exportJSON    *string
	exportEvery   *time.Duration
	run           *bool
	traceDir      *string
	traceLevel    *string
	traceCapacity *int
	traceFlush    *time.Duration
	traceID       *string
	parentSpan    *string
	chainID       *string
	node          *string
	socketPath    *string
	showVersion   *bool
}

// newDaemonFlagSet registers the daemon flags. cfg holds file-loaded defaults;
// helpCommandTo passes config.Default() so `tun-cake help` is independent of
// the working directory and any config file.
func newDaemonFlagSet(cfg *config.Config, cfgPath string) (*flag.FlagSet, *daemonFlags) {
	fs := flag.NewFlagSet("tun-cake", flag.ExitOnError)
	fs.SetOutput(os.Stderr)
	f := &daemonFlags{
		configFile:    fs.String("config", cfgPath, "JSON config file (defaults < file < flags)"),
		logLevel:      fs.String("log-level", "info", "log level: debug|info|warn|error"),
		logFormat:     fs.String("log-format", "text", "log format: text|json"),
		metricsListen: fs.String("metrics-listen", "", "HTTP listen address for /metrics, /healthz and /status (empty disables)"),
		exportJSON:    fs.String("export-json", "", "append runtime metrics as JSONL to this file (empty disables)"),
		exportEvery:   fs.Duration("export-interval", 0, "runtime JSONL export interval (0 = stats-interval)"),
		run:           fs.Bool("run", false, "open the TUN device and start the packet pipeline"),
		traceDir:      fs.String("trace-dir", "./out", "tracekit NDJSON directory (empty = memory only)"),
		traceLevel:    fs.String("trace-level", "info", "tracekit minimum level: trace|debug|info|warn|error|fatal"),
		traceCapacity: fs.Int("trace-capacity", defaultTraceCapacity, "tracekit ring capacity (0 = default 32768; <= 1048576, rounded up to a power of two)"),
		traceFlush:    fs.Duration("trace-flush", defaultTraceFlush, "tracekit background flush interval (0 = default 100ms; 1ms..10s)"),
		traceID:       fs.String("trace-id", envOr("PLTN_TRACE_ID", ""), "join an upstream trace id (decimal or hex; also PLTN_TRACE_ID)"),
		parentSpan:    fs.String("parent-span", envOr("PLTN_PARENT_SPAN_ID", ""), "upstream parent span id (requires -trace-id; also PLTN_PARENT_SPAN_ID)"),
		chainID:       fs.String("chain-id", envOr("PLTN_CHAIN_ID", ""), "fleet chain id recorded on session events (also PLTN_CHAIN_ID)"),
		node:          fs.String("node", envOr("PLTN_NODE", defaultNodeName()), "node name recorded on session events (also PLTN_NODE)"),
		socketPath:    fs.String("socket", control.DefaultSocketPath, "control socket for status/flows (empty disables)"),
		showVersion:   fs.Bool("version", false, "print version and exit"),
	}

	fs.StringVar(&cfg.TunName, "tun", cfg.TunName, "TUN interface name")
	fs.IntVar(&cfg.MTU, "mtu", cfg.MTU, "MTU (0 = read from device)")
	fs.Uint64Var(&cfg.RateBits, "rate", cfg.RateBits, "shaping rate in bit/s (0 = unlimited)")
	fs.DurationVar(&cfg.Interval, "interval", cfg.Interval, "Cobalt interval (alias: rtt)")
	fs.DurationVar(&cfg.Interval, "rtt", cfg.Interval, "alias for -interval; CAKE RTT parameter")
	fs.DurationVar(&cfg.Target, "target", cfg.Target, "Cobalt target sojourn")
	fs.BoolVar(&cfg.RTTAuto, "rtt-auto", cfg.RTTAuto, "adapt target/interval from the smoothed RTT proxy")
	fs.BoolVar(&cfg.ECN, "ecn", cfg.ECN, "mark ECN-capable packets instead of dropping")
	fs.BoolVar(&cfg.Wash, "wash", cfg.Wash, "clear packet DSCP on enqueue (preserves ECN)")
	fs.IntVar(&cfg.Limit, "limit", cfg.Limit, "hard packet limit; overflow drops the longest queue")
	fs.Uint64Var(&cfg.Seed, "seed", cfg.Seed, "hash/BLUE seed (0 = random; tests pin it)")
	fs.DurationVar(&cfg.StatsInterval, "stats-interval", cfg.StatsInterval, "snapshot publish interval")
	fs.DurationVar(&cfg.ConnTimeout, "conn-timeout", cfg.ConnTimeout, "idle connection retention in the flow table")

	fs.Func("flow", "flow isolation: none|src|dst|hosts|flows|dual-src|dual-dst|triple",
		func(s string) error {
			m, err := config.ParseFlowMode(s)
			if err != nil {
				return err
			}
			cfg.FlowMode = m
			return nil
		})
	fs.Func("tin", "tin layout: besteffort|diffserv3|diffserv4|diffserv8|precedence",
		func(s string) error {
			m, err := config.ParseTinMode(s)
			if err != nil {
				return err
			}
			cfg.TinMode = m
			return nil
		})
	fs.Func("ack-filter", "ACK filter: none|filter|aggressive",
		func(s string) error {
			m, err := config.ParseACKFilterMode(s)
			if err != nil {
				return err
			}
			cfg.ACKFilter = m
			return nil
		})

	fs.Usage = func() { printDaemonUsage(fs, os.Stderr) }
	return fs, f
}

func runDaemon() {
	// Configuration precedence is: built-in defaults < JSON file < explicit
	// flags. LoadArgs scans argv first so the file values become flag defaults.
	cfg, cfgPath, err := config.LoadArgs(os.Args[1:])
	if err != nil {
		fatalf("%v", err)
	}

	fs, f := newDaemonFlagSet(&cfg, cfgPath)
	if err := applyEnvDefaults(fs); err != nil {
		fatalf("%v", err)
	}
	fs.Parse(os.Args[1:])
	if fs.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "tun-cake: unexpected argument %q (try `tun-cake help`)\n", fs.Arg(0))
		os.Exit(2)
	}

	if *f.showVersion {
		fmt.Println(version)
		return
	}
	if *f.exportEvery < 0 {
		fatalf("export-interval must be >= 0")
	}
	log, err := logging.New(os.Stderr, logging.Options{Level: *f.logLevel, Format: *f.logFormat})
	if err != nil {
		fatalf("%v", err)
	}
	slog.SetDefault(log)
	if *f.configFile != "" {
		log.Info("config loaded", "path", *f.configFile)
	}
	if err := cfg.Validate(); err != nil {
		fatalf("%v", err)
	}
	traceID, parentSpanID, err := parseTraceSelection(*f.traceID, *f.parentSpan)
	if err != nil {
		fatalf("%v", err)
	}
	traceCfg, clampedFlush, err := resolveTraceConfig(*f.traceDir, *f.traceLevel, *f.traceCapacity, *f.traceFlush)
	if err != nil {
		fatalf("%v", err)
	}
	if clampedFlush {
		log.Warn("trace flush interval clamped", "requested", *f.traceFlush, "effective", traceCfg.FlushInterval, "min", minTraceFlush)
	}

	if !*f.run {
		fmt.Printf("tun-cake configuration: %s\n", cfg)
		fmt.Printf("internal rate: %d B/s (MIN_RATE clamped at 64 B/s)\n", cfg.RateBytes())
		fmt.Printf("control socket: %s\n", *f.socketPath)
		fmt.Printf("metrics listen: %s\n", *f.metricsListen)
		fmt.Printf("runtime export: %s\n", *f.exportJSON)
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
	log.Info("attached", "tun", name, "mtu", cfg.MTU, "rate_bits", cfg.RateBits)

	tr, err := initTraceConfig(traceCfg)
	if err != nil {
		fatalf("tracekit: %v", err)
	}
	session := trace.JoinSpan(tr, traceID, parentSpanID)
	tr.EmitSpan(session, tk.LevelInfo, trace.EventSessionStart,
		tk.Uint("trace_id", session.TraceID),
		tk.Str("service", "tun-cake"),
		tk.Str("node", *f.node),
		tk.Str("chain_id", *f.chainID),
		tk.Str("tun", name),
		tk.Int("mtu", int64(cfg.MTU)),
		tk.Uint("rate", cfg.RateBits),
		tk.Bool("ecn", cfg.ECN),
	)
	log.Info("trace session started", "trace_id", fmt.Sprintf("%#x", session.TraceID), "dir", *f.traceDir)

	eng, err := engine.New(cfg, clock.SystemClock{}, trace.NewKitObserver(tr, session))
	if err != nil {
		abortSession(tr, session, trace.EventEngineError, "engine", err)
	}
	runner := engine.NewRunner(eng,
		&engine.TUNSource{Device: dev},
		&engine.TUNSink{Device: dev},
		clock.SystemClock{})
	runner.OnError = func(stage string, err error) {
		tr.EmitSpan(session, tk.LevelError, trace.EventRunnerError,
			tk.Str("stage", stage), tk.Str("err", err.Error()))
		log.Error("runner error", "stage", stage, "err", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var exp *runtimeexport.Writer
	if *f.exportJSON != "" {
		interval := *f.exportEvery
		if interval <= 0 {
			interval = cfg.StatsInterval
			if interval <= 0 {
				interval = time.Second
			}
		}
		exp, err = runtimeexport.Open(runtimeexport.Options{
			Path:     *f.exportJSON,
			Version:  version,
			TraceID:  session.TraceID,
			Interval: interval,
			OnWrite: func(rec runtimeexport.Record) {
				tr.EmitSpan(session, tk.LevelDebug, trace.EventRuntimeExport,
					tk.Str("path", *f.exportJSON),
					tk.Str("schema", rec.Schema),
					tk.Uint("sequence", rec.Sequence),
					tk.Int("flows", int64(rec.Conntrack.Rows)),
					tk.Int("queue_depth_bytes", int64(rec.Queue.DepthBytes)),
					tk.Uint("drops", rec.Drops.Total),
					tk.Uint("ingress_drops", rec.Drops.Ingress),
				)
			},
			OnError: func(exportErr error) {
				log.Warn("runtime export failed", "path", *f.exportJSON, "err", exportErr)
				tr.EmitSpan(session, tk.LevelWarn, trace.EventRuntimeExport,
					tk.Str("path", *f.exportJSON), tk.Str("err", exportErr.Error()))
			},
		})
		if err != nil {
			abortSession(tr, session, trace.EventRuntimeExport, "runtime export", err)
		}
		defer exp.Close()
		log.Info("runtime export ready", "path", *f.exportJSON, "interval", interval)
	}

	var pub *control.Publisher
	var srv *control.Server
	var httpSrv *http.Server
	var snapshotSinks []func(stats.Snapshot)
	if *f.socketPath != "" || *f.metricsListen != "" {
		pub = control.NewPublisher(cfg, *f.socketPath, version, os.Getpid())
		pub.SetTraceProvider(func() control.TraceStatus {
			return control.TraceStatusFromStats(tr.Stats(), traceCfg.Dir)
		})
		snapshotSinks = append(snapshotSinks, pub.Publish)
	}
	if exp != nil {
		snapshotSinks = append(snapshotSinks, func(s stats.Snapshot) { exp.Write(s) })
	}
	if len(snapshotSinks) > 0 {
		runner.OnSnapshot = func(s stats.Snapshot) {
			for _, sink := range snapshotSinks {
				sink(s)
			}
		}
	}
	if *f.socketPath != "" {
		srv, err = control.Listen(pub, *f.socketPath)
		if err != nil {
			abortSession(tr, session, trace.EventControlError, "control", err)
		}
		go func() {
			if serveErr := srv.Serve(ctx); serveErr != nil {
				tr.EmitSpan(session, tk.LevelError, trace.EventControlError, tk.Str("err", serveErr.Error()))
				log.Error("control server", "err", serveErr)
			}
		}()
		log.Info("control socket ready", "path", *f.socketPath)
	}
	if *f.metricsListen != "" {
		ln, listenErr := net.Listen("tcp", *f.metricsListen)
		if listenErr != nil {
			abortSession(tr, session, trace.EventMetricsError, "metrics listen "+*f.metricsListen, listenErr)
		}
		httpSrv = control.NewHTTPServer(pub, version)
		go func() {
			if serveErr := httpSrv.Serve(ln); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
				log.Error("metrics server", "err", serveErr)
			}
		}()
		go func() {
			<-ctx.Done()
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			_ = httpSrv.Shutdown(shutdownCtx)
		}()
		log.Info("metrics listener ready", "addr", ln.Addr().String())
	}

	// Closing the device is what unblocks the reader goroutine's Read call when
	// the process receives SIGINT/SIGTERM.
	go func() {
		<-ctx.Done()
		_ = dev.Close()
	}()

	started := time.Now()
	runErr := runner.Run(ctx)
	if exp != nil {
		if closeErr := exp.Close(); closeErr != nil {
			log.Warn("runtime export close", "path", *f.exportJSON, "err", closeErr)
			tr.EmitSpan(session, tk.LevelWarn, trace.EventRuntimeExport,
				tk.Str("path", *f.exportJSON), tk.Str("err", closeErr.Error()))
		}
	}
	if srv != nil {
		_ = srv.Close()
	}
	if httpSrv != nil {
		_ = httpSrv.Close()
	}
	if runErr != nil && !errors.Is(runErr, context.Canceled) && !errors.Is(runErr, context.DeadlineExceeded) {
		tr.EmitSpan(session, tk.LevelError, trace.EventSessionError, tk.Str("err", runErr.Error()))
	}
	tr.EmitSpan(session, tk.LevelInfo, trace.EventSessionStop,
		tk.Uint("trace_id", session.TraceID),
		tk.Str("service", "tun-cake"),
		tk.Str("node", *f.node),
		tk.Str("chain_id", *f.chainID),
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

// abortSession flushes the trace session before a fatal startup error. It does
// not return; fatalf exits the process.
func abortSession(tr *tk.Tracer, session tk.Span, kind, prefix string, err error) {
	tr.EmitSpan(session, tk.LevelError, kind, tk.Str("err", err.Error()))
	tr.End(session)
	_ = tr.Close()
	fatalf("%s: %v", prefix, err)
}

const (
	// defaultTraceCapacity matches the 0.4.0 initTrace constant. The tracekit
	// SDK defaults to 65536, but keeping 32768 preserves the released default;
	// -trace-capacity 65536 opts into the SDK default explicitly.
	defaultTraceCapacity = 32768
	maxTraceCapacity     = 1 << 20

	defaultTraceFlush = 100 * time.Millisecond
	minTraceFlush     = time.Millisecond
	maxTraceFlush     = 10 * time.Second
)

// resolveTraceConfig validates the trace cache flags and returns the immutable
// tracekit config. Both dry-run and -run call this before touching the TUN
// device, so invalid values fail fast. A zero capacity or flush interval means
// the tun-cake process default, not the tracekit SDK capacity default.
func resolveTraceConfig(dir, level string, capacity int, flush time.Duration) (tk.Config, bool, error) {
	lvl, ok := tk.ParseLevel(level)
	if !ok {
		return tk.Config{}, false, fmt.Errorf("tracekit: invalid level %q", level)
	}
	if capacity < 0 {
		return tk.Config{}, false, fmt.Errorf("trace-capacity must be >= 0")
	}
	if capacity > maxTraceCapacity {
		return tk.Config{}, false, fmt.Errorf("trace-capacity must be <= %d", maxTraceCapacity)
	}
	if capacity == 0 {
		capacity = defaultTraceCapacity
	}
	if flush < 0 {
		return tk.Config{}, false, fmt.Errorf("trace-flush must be >= 0")
	}
	if flush > maxTraceFlush {
		return tk.Config{}, false, fmt.Errorf("trace-flush must be <= %s", maxTraceFlush)
	}
	clamped := false
	if flush == 0 {
		flush = defaultTraceFlush
	} else if flush < minTraceFlush {
		flush = minTraceFlush
		clamped = true
	}
	return tk.Config{
		Capacity:      capacity,
		Dir:           dir,
		FlushInterval: flush,
		MinLevel:      lvl,
	}, clamped, nil
}

// initTrace configures the process-wide tracekit tracer with the 0.4.0
// defaults. An empty dir keeps events in the in-memory ring only.
func initTrace(dir, level string) (*tk.Tracer, error) {
	lvl, ok := tk.ParseLevel(level)
	if !ok {
		return nil, fmt.Errorf("invalid level %q", level)
	}
	return tk.Init(tk.Config{
		Capacity:      defaultTraceCapacity,
		Dir:           dir,
		FlushInterval: defaultTraceFlush,
		MinLevel:      lvl,
	})
}

// initTraceConfig configures the process-wide tracekit tracer from an already
// validated trace config.
func initTraceConfig(cfg tk.Config) (*tk.Tracer, error) {
	return tk.Init(cfg)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "tun-cake: "+format+"\n", args...)
	os.Exit(1)
}
