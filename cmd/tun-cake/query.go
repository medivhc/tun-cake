package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/medivhc/tun-cake/internal/config"
	"github.com/medivhc/tun-cake/internal/control"
)

// parseQueryFlags performs the flag/argument handling shared by the status and
// flows subcommands. It returns (exitCode, done); done is true when the caller
// must return immediately, either because parsing failed or -h was requested.
func parseQueryFlags(cmd string, fs *flag.FlagSet, args []string) (int, bool) {
	fs.SetOutput(os.Stderr)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0, true
		}
		return 2, true
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "tun-cake %s: unexpected argument %q\n", cmd, fs.Arg(0))
		return 2, true
	}
	return 0, false
}

// normalizeQueryFormat resolves the -json shorthand and validates -format.
// The error is reported with the subcommand name on stderr.
func normalizeQueryFormat(cmd, format string, asJSON bool) (string, bool) {
	if asJSON {
		format = control.FormatJSON
	}
	f, err := control.NormalizeFormat(format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tun-cake %s: %v\n", cmd, err)
		return "", false
	}
	return f, true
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
	if cmd == "trace" && len(args) >= 2 && strings.EqualFold(strings.TrimSpace(args[1]), "export") {
		if len(args) > 2 {
			fmt.Fprintf(errOut, "tun-cake help: unexpected argument %q\n", args[2])
			return 2
		}
		printTraceExportUsage(out)
		return 0
	}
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
	case "netlink":
		fmt.Fprint(out, netlinkUsage)
		fmt.Fprintln(out, "Flags: tun-cake netlink check -h | tun-cake netlink demo -h")
	case "trace":
		fmt.Fprint(out, traceUsage)
		fmt.Fprintln(out, "Flags: tun-cake trace export -h")
	case "version":
		fmt.Fprintf(out, "Usage: tun-cake version\nPrint the tun-cake version (%s). Also available as tun-cake -version.\n", version)
	default:
		// Keep the legacy wording: tests/contract pins this exact string.
		fmt.Fprintf(errOut, "tun-cake help: unknown command %q (want status|flows|version)\n", cmd)
		return 2
	}
	return 0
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
	if code, done := parseQueryFlags("status", fs, args); done {
		return code
	}
	fmtName, ok := normalizeQueryFormat("status", *format, *asJSON)
	if !ok {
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
	if code, done := parseQueryFlags("flows", fs, args); done {
		return code
	}
	fmtName, ok := normalizeQueryFormat("flows", *f.format, *f.asJSON)
	if !ok {
		return 2
	}
	if code, ok := validateFlowsFlags(f); !ok {
		return code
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
	key := strings.ToLower(strings.TrimSpace(*f.sortKey))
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

// validateFlowsFlags checks the flows query filters, printing the first error.
// It returns (exitCode, ok); ok is false when the caller must stop with exitCode.
func validateFlowsFlags(f *flowsFlags) (int, bool) {
	fail := func(format string, args ...any) (int, bool) {
		fmt.Fprintf(os.Stderr, "tun-cake flows: "+format+"\n", args...)
		return 2, false
	}
	if *f.hash < -1 || *f.hash > 0xffffffff {
		return fail("-hash must be -1 or a uint32")
	}
	if *f.tin < control.AllTins {
		return fail("-tin must be >= %d", control.AllTins)
	}
	if *f.limit < 0 {
		return fail("-limit must be >= 0")
	}
	if *f.minQLen < 0 {
		return fail("-min-qlen must be >= 0")
	}
	if *f.state != "" && !control.ValidFlowState(*f.state) {
		return fail("-state must be one of %s", strings.Join(control.FlowStates(), "|"))
	}
	key := strings.ToLower(strings.TrimSpace(*f.sortKey))
	if !control.ValidSortKey(key) {
		return fail("-sort must be one of %s", strings.Join(control.SortKeys(), "|"))
	}
	return 0, true
}
