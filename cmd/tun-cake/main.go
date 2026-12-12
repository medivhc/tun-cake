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
	"strings"
	"syscall"
	"time"

	"github.com/medivhc/tun-cake/internal/clock"
	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
	"github.com/medivhc/tun-cake/internal/engine"
	"github.com/medivhc/tun-cake/internal/logging"
	"github.com/medivhc/tun-cake/internal/trace"
	"github.com/medivhc/tun-cake/internal/tunio"
	tk "medivhc/tracekit"
)

// version is reported by `status` and `-version`. It is a var so release
// builds can override it with -ldflags "-X main.version=...".
var version = "1.0.0"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "status":
			os.Exit(statusCommand(os.Args[2:]))
		case "flows", "connections", "conntrack":
			os.Exit(flowsCommand(os.Args[2:]))
		}
	}
	runDaemon()
}

func runDaemon() {
	// Configuration precedence is: built-in defaults < JSON file < explicit
	// flags. LoadArgs scans argv first so the file values become flag defaults.
	cfg, cfgPath, err := config.LoadArgs(os.Args[1:])
	if err != nil {
		fatalf("%v", err)
	}

	configFile := flag.String("config", cfgPath, "JSON config file (defaults < file < flags)")
	logLevel := flag.String("log-level", "info", "log level: debug|info|warn|error")
	logFormat := flag.String("log-format", "text", "log format: text|json")
	metricsListen := flag.String("metrics-listen", "", "HTTP listen address for /metrics, /healthz and /status (empty disables)")

	flag.StringVar(&cfg.TunName, "tun", cfg.TunName, "TUN interface name")
	flag.IntVar(&cfg.MTU, "mtu", cfg.MTU, "MTU (0 = read from device)")
	flag.Uint64Var(&cfg.RateBits, "rate", cfg.RateBits, "shaping rate in bit/s (0 = unlimited)")
	flag.DurationVar(&cfg.Interval, "interval", cfg.Interval, "Cobalt interval (alias: rtt)")
	flag.DurationVar(&cfg.Interval, "rtt", cfg.Interval, "alias for -interval; CAKE RTT parameter")
	flag.DurationVar(&cfg.Target, "target", cfg.Target, "Cobalt target sojourn")
	flag.BoolVar(&cfg.ECN, "ecn", cfg.ECN, "mark ECN-capable packets instead of dropping")
	flag.BoolVar(&cfg.Wash, "wash", cfg.Wash, "clear packet DSCP on enqueue (preserves ECN)")
	flag.IntVar(&cfg.Limit, "limit", cfg.Limit, "hard packet limit")
	flag.Uint64Var(&cfg.Seed, "seed", cfg.Seed, "hash/BLUE seed (0 = random; tests pin it)")
	run := flag.Bool("run", false, "open the TUN device and start the packet pipeline")
	traceDir := flag.String("trace-dir", "./out", "tracekit NDJSON directory (empty = memory only)")
	traceLevel := flag.String("trace-level", "info", "tracekit minimum level: trace|debug|info|warn|error|fatal")
	socketPath := flag.String("socket", control.DefaultSocketPath, "control socket for status/flows (empty disables)")
	flag.DurationVar(&cfg.StatsInterval, "stats-interval", cfg.StatsInterval, "snapshot publish interval")
	flag.DurationVar(&cfg.ConnTimeout, "conn-timeout", cfg.ConnTimeout, "idle connection retention in the flow table")
	showVersion := flag.Bool("version", false, "print version and exit")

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

	if *showVersion {
		fmt.Println(version)
		return
	}
	log, err := logging.New(os.Stderr, logging.Options{Level: *logLevel, Format: *logFormat})
	if err != nil {
		fatalf("%v", err)
	}
	slog.SetDefault(log)
	if *configFile != "" {
		log.Info("config loaded", "path", *configFile)
	}
	if err := cfg.Validate(); err != nil {
		fatalf("%v", err)
	}

	if !*run {
		fmt.Printf("tun-cake configuration: %s\n", cfg)
		fmt.Printf("internal rate: %d B/s (MIN_RATE clamped at 64 B/s)\n", cfg.RateBytes())
		fmt.Printf("control socket: %s\n", *socketPath)
		fmt.Printf("metrics listen: %s\n", *metricsListen)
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
	log.Info("trace session started", "trace_id", fmt.Sprintf("%#x", session.TraceID), "dir", *traceDir)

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
		log.Error("runner error", "stage", stage, "err", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var pub *control.Publisher
	var srv *control.Server
	var httpSrv *http.Server
	if *socketPath != "" || *metricsListen != "" {
		pub = control.NewPublisher(cfg, *socketPath, version, os.Getpid())
		runner.OnSnapshot = pub.Publish
	}
	if *socketPath != "" {
		srv, err = control.Listen(pub, *socketPath)
		if err != nil {
			tr.EmitSpan(session, tk.LevelError, "control.error", tk.Str("err", err.Error()))
			tr.End(session)
			_ = tr.Close()
			fatalf("control: %v", err)
		}
		go func() {
			if serveErr := srv.Serve(ctx); serveErr != nil {
				tr.EmitSpan(session, tk.LevelError, "control.error", tk.Str("err", serveErr.Error()))
				log.Error("control server", "err", serveErr)
			}
		}()
		log.Info("control socket ready", "path", *socketPath)
	}
	if *metricsListen != "" {
		ln, listenErr := net.Listen("tcp", *metricsListen)
		if listenErr != nil {
			tr.EmitSpan(session, tk.LevelError, "metrics.error", tk.Str("err", listenErr.Error()))
			tr.End(session)
			_ = tr.Close()
			fatalf("metrics listen %s: %v", *metricsListen, listenErr)
		}
		httpSrv = &http.Server{
			Handler:           control.NewHTTPHandler(pub, version),
			ReadHeaderTimeout: 5 * time.Second,
		}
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
	if srv != nil {
		_ = srv.Close()
	}
	if httpSrv != nil {
		_ = httpSrv.Close()
	}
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

func statusCommand(args []string) int { return statusCommandTo(args, os.Stdout) }

func statusCommandTo(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	socket := fs.String("socket", control.DefaultSocketPath, "control socket path")
	format := fs.String("format", control.FormatTable, "output format: table|json")
	asJSON := fs.Bool("json", false, "shorthand for -format=json")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "tun-cake status: unexpected argument %q\n", fs.Arg(0))
		return 2
	}
	if *asJSON {
		*format = control.FormatJSON
	}
	fmtName, err := control.NormalizeFormat(*format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tun-cake status: %v\n", err)
		return 2
	}
	st, err := control.NewClient(*socket).Status()
	if err != nil {
		fmt.Fprintf(os.Stderr, "tun-cake status: %v\n", err)
		return 1
	}
	if err := control.WriteStatus(out, st, fmtName); err != nil {
		fmt.Fprintf(os.Stderr, "tun-cake status: %v\n", err)
		return 1
	}
	return 0
}

func flowsCommand(args []string) int { return flowsCommandTo(args, os.Stdout) }

func flowsCommandTo(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("flows", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	socket := fs.String("socket", control.DefaultSocketPath, "control socket path")
	format := fs.String("format", control.FormatTable, "output format: table|json")
	asJSON := fs.Bool("json", false, "shorthand for -format=json")
	tin := fs.Int("tin", control.AllTins, "only this tin (-1 = all)")
	hash := fs.Int64("hash", -1, "only this flow hash (-1 = all)")
	state := fs.String("state", "", "only this flow state: idle|sparse|sparse_wait|bulk|decaying")
	activeOnly := fs.Bool("active", false, "only flows with queued packets")
	minQLen := fs.Int("min-qlen", 0, "only flows with at least this many queued packets")
	sortKey := fs.String("sort", control.SortQLen, "sort: "+strings.Join(control.SortKeys(), "|"))
	limit := fs.Int("limit", 0, "maximum rows (0 = all)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "tun-cake flows: unexpected argument %q\n", fs.Arg(0))
		return 2
	}
	if *asJSON {
		*format = control.FormatJSON
	}
	fmtName, err := control.NormalizeFormat(*format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tun-cake flows: %v\n", err)
		return 2
	}
	if *hash < -1 || *hash > 0xffffffff {
		fmt.Fprintf(os.Stderr, "tun-cake flows: -hash must be -1 or a uint32\n")
		return 2
	}
	if *tin < control.AllTins {
		fmt.Fprintf(os.Stderr, "tun-cake flows: -tin must be >= %d\n", control.AllTins)
		return 2
	}
	if *limit < 0 {
		fmt.Fprintf(os.Stderr, "tun-cake flows: -limit must be >= 0\n")
		return 2
	}
	key := strings.ToLower(strings.TrimSpace(*sortKey))
	if !control.ValidSortKey(key) {
		fmt.Fprintf(os.Stderr, "tun-cake flows: -sort must be one of %s\n", strings.Join(control.SortKeys(), "|"))
		return 2
	}
	filter := control.FlowFilter{
		Tin:        *tin,
		State:      *state,
		ActiveOnly: *activeOnly,
		MinQLen:    *minQLen,
	}
	if *hash >= 0 {
		h := uint32(*hash)
		filter.Hash = &h
	}
	res, err := control.NewClient(*socket).Flows(filter, key, *limit)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tun-cake flows: %v\n", err)
		return 1
	}
	if err := control.WriteFlows(out, res, fmtName); err != nil {
		fmt.Fprintf(os.Stderr, "tun-cake flows: %v\n", err)
		return 1
	}
	return 0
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
