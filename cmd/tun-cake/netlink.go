package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/medivhc/tun-cake/internal/netlink"
)

const netlinkUsage = `Usage:
  tun-cake netlink check [flags]   probe an i5-netlink registry
  tun-cake netlink demo  [flags]   run the self-contained chain rehearsal

The chain is quicktunnel -> tun-cake -> certwarden/certmesh -> logboat -> gopaste.
Every hop must expose /healthz and /metrics (requests_total, errors_total,
latency_ms_p99) and carry one shared PLTN_TRACE_ID in its tracekit NDJSON.
`

func netlinkCommand(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, netlinkUsage)
		return 2
	}
	switch args[0] {
	case "check":
		return netlinkCheckCommand(args[1:])
	case "demo":
		return netlinkDemoCommand(args[1:])
	case "help", "-h", "--help":
		fmt.Fprint(os.Stdout, netlinkUsage)
		return 0
	default:
		fmt.Fprintf(os.Stderr, "tun-cake netlink: unknown subcommand %q (want check|demo)\n", args[0])
		return 2
	}
}

func netlinkCheckCommand(args []string) int {
	fs := flag.NewFlagSet("netlink check", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	registry := fs.String("registry", "", "registry JSON path (also PLTN_NETLINK_REGISTRY)")
	traceID := fs.String("trace-id", "", "shared trace id (also PLTN_TRACE_ID)")
	asJSON := fs.Bool("json", false, "print the report as JSON")
	timeout := fs.Duration("timeout", 10*time.Second, "overall probe timeout")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: tun-cake netlink check [flags]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "tun-cake netlink check: unexpected argument %q\n", fs.Arg(0))
		return 2
	}
	reg, err := netlink.LoadRegistry(*registry)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tun-cake netlink check: %v\n", err)
		return 1
	}
	if strings.TrimSpace(*traceID) != "" {
		reg.TraceID = *traceID
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	report := netlink.Check(ctx, reg, nil)
	if *asJSON {
		if err := json.NewEncoder(os.Stdout).Encode(report); err != nil {
			fmt.Fprintf(os.Stderr, "tun-cake netlink check: %v\n", err)
			return 1
		}
	} else {
		writeNetlinkReport(os.Stdout, report)
	}
	if !report.OK {
		return 1
	}
	return 0
}

func netlinkDemoCommand(args []string) int {
	fs := flag.NewFlagSet("netlink demo", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	dir := fs.String("dir", "", "evidence directory (default: temporary; kept with -keep)")
	traceID := fs.String("trace-id", "", "shared trace id (default: random)")
	faultHop := fs.String("fault-hop", "quicktunnel", "hop to fail for the G-INT rehearsal")
	asJSON := fs.Bool("json", false, "print the report as JSON")
	keep := fs.Bool("keep", false, "keep the temporary evidence directory")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "Usage: tun-cake netlink demo [flags]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(os.Stderr, "tun-cake netlink demo: unexpected argument %q\n", fs.Arg(0))
		return 2
	}
	temp := strings.TrimSpace(*dir) == ""
	report, err := netlink.RunDemo(context.Background(), netlink.DemoOptions{
		Dir: *dir, TraceID: *traceID, FaultHop: *faultHop,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "tun-cake netlink demo: %v\n", err)
		return 1
	}
	if temp && !*keep {
		defer os.RemoveAll(report.Dir)
	}
	if *asJSON {
		if err := json.NewEncoder(os.Stdout).Encode(report); err != nil {
			fmt.Fprintf(os.Stderr, "tun-cake netlink demo: %v\n", err)
			return 1
		}
	} else {
		writeNetlinkDemo(os.Stdout, report)
	}
	if !report.Initial.OK || !report.FaultDetected || !report.Redispatch {
		return 1
	}
	return 0
}

func writeNetlinkReport(w io.Writer, report netlink.Report) {
	state := "FAIL"
	if report.OK {
		state = "PASS"
	}
	fmt.Fprintf(w, "netlink chain %s trace=%s %s (%d hops, %d ms)\n",
		report.Chain, report.TraceID, state, len(report.Hops), report.DurationMS)
	for _, h := range report.Hops {
		mark := "PASS"
		if !h.OK {
			mark = "FAIL"
		}
		double := ""
		if h.Double {
			double = " double"
		}
		fmt.Fprintf(w, "  %s %-12s%s health=%s version=%s requests=%g errors=%g p99_ms=%g trace_events=%d\n",
			mark, h.Hop, double, h.Status, h.Version, h.RequestsTotal, h.ErrorsTotal, h.LatencyP99MS, h.TraceEvents)
		if !h.OK && h.Error != "" {
			fmt.Fprintf(w, "       %s\n", h.Error)
		}
	}
	if len(report.Failed) > 0 {
		fmt.Fprintf(w, "  failed: %s\n", strings.Join(report.Failed, ","))
	}
}

func writeNetlinkDemo(w io.Writer, report netlink.DemoReport) {
	fmt.Fprintf(w, "i5-netlink demo: trace=%s dir=%s real_tun_cake=%v\n", report.TraceID, report.Dir, report.RealTunCake)
	fmt.Fprintln(w, "initial chain:")
	writeNetlinkReport(w, report.Initial)
	fmt.Fprintf(w, "fault injection: hop=%s detected=%v redispatch=%v\n", report.FaultHop, report.FaultDetected, report.Redispatch)
	for _, note := range report.Notes {
		fmt.Fprintf(w, "  note: %s\n", note)
	}
}
