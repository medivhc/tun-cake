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
		case "help":
			os.Exit(helpCommand(os.Args[2:]))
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
  tun-cake help [command]     show this help, or flags for status/flows
  tun-cake version            print the version

Examples:
  tun-cake -rate 100000000 -flow triple -tin besteffort
  sudo tun-cake -run -tun tun-cake0 -rate 100000000 -socket /run/tun-cake.sock
  tun-cake status -socket /run/tun-cake.sock
  tun-cake flows -active -sort backlog -limit 20

Query flags: tun-cake status -h | tun-cake flows -h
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

func helpCommand(args []string) int {
	return helpCommandTo(args, os.Stdout, os.Stderr)
}

func helpCommandTo(args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		cfg := config.Default()
		fs, _ := newDaemonFlagSet(&cfg, "")
		printDaemonUsage(fs, out)
		return 0
	}
	cmd := strings.ToLower(strings.TrimSpace(args[0]))
	if len(args) > 1 {
		fmt.Fprintf(errOut, "tun-cake help: unexpected argument %q\n", args[1])
		return 2
	}
	switch cmd {
	case "help", "-h", "--help":
		cfg := config.Default()
		fs, _ := newDaemonFlagSet(&cfg, "")
		printDaemonUsage(fs, out)
	case "status":
		fs, _, _, _ := newStatusFlagSet()
		fs.SetOutput(out)
		fs.Usage()
	case "flows", "connections", "conntrack":
		fs, _ := newFlowsFlagSet()
		fs.SetOutput(out)
		fs.Usage()
	default:
		fmt.Fprintf(errOut, "tun-cake help: unknown command %q (want status|flows)\n", cmd)
		return 2
	}
	return 0
}

// daemonFlags keeps the parsed pointers together so runDaemon stays readable.
type daemonFlags struct {
	configFile    *string
	logLevel      *string
	logFormat     *string
	metricsListen *string
	run           *bool
	traceDir      *string
	traceLevel    *string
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
		run:           fs.Bool("run", false, "open the TUN device and start the packet pipeline"),
		traceDir:      fs.String("trace-dir", "./out", "tracekit NDJSON directory (empty = memory only)"),
		traceLevel:    fs.String("trace-level", "info", "tracekit minimum level: trace|debug|info|warn|error|fatal"),
		socketPath:    fs.String("socket", control.DefaultSocketPath, "control socket for status/flows (empty disables)"),
		showVersion:   fs.Bool("version", false, "print version and exit"),
	}

	fs.StringVar(&cfg.TunName, "tun", cfg.TunName, "TUN interface name")
	fs.IntVar(&cfg.MTU, "mtu", cfg.MTU, "MTU (0 = read from device)")
	fs.Uint64Var(&cfg.RateBits, "rate", cfg.RateBits, "shaping rate in bit/s (0 = unlimited)")
	fs.DurationVar(&cfg.Interval, "interval", cfg.Interval, "Cobalt interval (alias: rtt)")
	fs.DurationVar(&cfg.Interval, "rtt", cfg.Interval, "alias for -interval; CAKE RTT parameter")
	fs.DurationVar(&cfg.Target, "target", cfg.Target, "Cobalt target sojourn")
	fs.BoolVar(&cfg.ECN, "ecn", cfg.ECN, "mark ECN-capable packets instead of dropping")
	fs.BoolVar(&cfg.Wash, "wash", cfg.Wash, "clear packet DSCP on enqueue (preserves ECN)")
	fs.IntVar(&cfg.Limit, "limit", cfg.Limit, "packet limit used for bufferLimit; overflow is not enforced yet")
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
	fs.Parse(os.Args[1:])
	if fs.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "tun-cake: unexpected argument %q (try `tun-cake help`)\n", fs.Arg(0))
		os.Exit(2)
	}

	if *f.showVersion {
		fmt.Println(version)
		return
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

	if !*f.run {
		fmt.Printf("tun-cake configuration: %s\n", cfg)
		fmt.Printf("internal rate: %d B/s (MIN_RATE clamped at 64 B/s)\n", cfg.RateBytes())
		fmt.Printf("control socket: %s\n", *f.socketPath)
		fmt.Printf("metrics listen: %s\n", *f.metricsListen)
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

	tr, err := initTrace(*f.traceDir, *f.traceLevel)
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
	log.Info("trace session started", "trace_id", fmt.Sprintf("%#x", session.TraceID), "dir", *f.traceDir)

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
	if *f.socketPath != "" || *f.metricsListen != "" {
		pub = control.NewPublisher(cfg, *f.socketPath, version, os.Getpid())
		runner.OnSnapshot = pub.Publish
	}
	if *f.socketPath != "" {
		srv, err = control.Listen(pub, *f.socketPath)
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
		log.Info("control socket ready", "path", *f.socketPath)
	}
	if *f.metricsListen != "" {
		ln, listenErr := net.Listen("tcp", *f.metricsListen)
		if listenErr != nil {
			tr.EmitSpan(session, tk.LevelError, "metrics.error", tk.Str("err", listenErr.Error()))
			tr.End(session)
			_ = tr.Close()
			fatalf("metrics listen %s: %v", *f.metricsListen, listenErr)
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

// newStatusFlagSet is shared by statusCommandTo and `help status` so the
// documented flags and the built-in help cannot drift apart.
func newStatusFlagSet() (*flag.FlagSet, *string, *string, *bool) {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: tun-cake status [flags]")
		fs.PrintDefaults()
	}
	socket := fs.String("socket", control.DefaultSocketPath, "control socket path")
	format := fs.String("format", control.FormatTable, "output format: table|json")
	asJSON := fs.Bool("json", false, "shorthand for -format=json")
	return fs, socket, format, asJSON
}

func statusCommandTo(args []string, out io.Writer) int {
	fs, socket, format, asJSON := newStatusFlagSet()
	fs.SetOutput(os.Stderr)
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

type flowsFlags struct {
	socket     *string
	format     *string
	asJSON     *bool
	tin        *int
	hash       *int64
	state      *string
	activeOnly *bool
	minQLen    *int
	sortKey    *string
	limit      *int
}

// newFlowsFlagSet is shared by flowsCommandTo and `help flows`.
func newFlowsFlagSet() (*flag.FlagSet, *flowsFlags) {
	fs := flag.NewFlagSet("flows", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: tun-cake flows [flags]")
		fs.PrintDefaults()
	}
	f := &flowsFlags{
		socket:     fs.String("socket", control.DefaultSocketPath, "control socket path"),
		format:     fs.String("format", control.FormatTable, "output format: table|json"),
		asJSON:     fs.Bool("json", false, "shorthand for -format=json"),
		tin:        fs.Int("tin", control.AllTins, "only this tin (-1 = all)"),
		hash:       fs.Int64("hash", -1, "only this flow hash (-1 = all)"),
		state:      fs.String("state", "", "only this flow state: "+strings.Join(control.FlowStates(), "|")),
		activeOnly: fs.Bool("active", false, "only flows with queued packets"),
		minQLen:    fs.Int("min-qlen", 0, "only flows with at least this many queued packets (>= 0)"),
		sortKey:    fs.String("sort", control.SortQLen, "sort: "+strings.Join(control.SortKeys(), "|")),
		limit:      fs.Int("limit", 0, "maximum rows (0 = all)"),
	}
	return fs, f
}

func flowsCommandTo(args []string, out io.Writer) int {
	fs, f := newFlowsFlagSet()
	fs.SetOutput(os.Stderr)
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
	if *f.asJSON {
		*f.format = control.FormatJSON
	}
	fmtName, err := control.NormalizeFormat(*f.format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tun-cake flows: %v\n", err)
		return 2
	}
	if *f.hash < -1 || *f.hash > 0xffffffff {
		fmt.Fprintf(os.Stderr, "tun-cake flows: -hash must be -1 or a uint32\n")
		return 2
	}
	if *f.tin < control.AllTins {
		fmt.Fprintf(os.Stderr, "tun-cake flows: -tin must be >= %d\n", control.AllTins)
		return 2
	}
	if *f.limit < 0 {
		fmt.Fprintf(os.Stderr, "tun-cake flows: -limit must be >= 0\n")
		return 2
	}
	if *f.minQLen < 0 {
		fmt.Fprintf(os.Stderr, "tun-cake flows: -min-qlen must be >= 0\n")
		return 2
	}
	if *f.state != "" && !control.ValidFlowState(*f.state) {
		fmt.Fprintf(os.Stderr, "tun-cake flows: -state must be one of %s\n", strings.Join(control.FlowStates(), "|"))
		return 2
	}
	key := strings.ToLower(strings.TrimSpace(*f.sortKey))
	if !control.ValidSortKey(key) {
		fmt.Fprintf(os.Stderr, "tun-cake flows: -sort must be one of %s\n", strings.Join(control.SortKeys(), "|"))
		return 2
	}
	filter := control.FlowFilter{
		Tin:        *f.tin,
		State:      *f.state,
		ActiveOnly: *f.activeOnly,
		MinQLen:    *f.minQLen,
	}
	if *f.hash >= 0 {
		h := uint32(*f.hash)
		filter.Hash = &h
	}
	res, err := control.NewClient(*f.socket).Flows(filter, key, *f.limit)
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
