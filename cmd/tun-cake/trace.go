package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/medivhc/tun-cake/internal/traceexport"
	tk "medivhc/tracekit"
)

const traceUsage = `Usage:
  tun-cake trace export [flags]   export tracekit NDJSON or runtime JSONL (read-only)

Subcommands:
  export   filter and stream segments or snapshots as json-array, csv or logfmt

The export reads tracekit NDJSON segments or tun-cake.runtime/v1 JSONL files
only; it never modifies or deletes inputs. Run 'tun-cake trace export -h' for
the full flag list.
`

const traceExportUsageHeader = `Usage: tun-cake trace export [flags]

Read tracekit NDJSON segments in name order and stream matching events to
json-array (default), csv, or logfmt. Input segments are opened read-only.
Use --runtime FILE to select the tun-cake.runtime/v1 JSONL schema instead;
runtime and tracekit inputs are never mixed in one scan.

Examples:
  tun-cake trace export --dir ./out --last 10m --event 'queue.*'
  tun-cake trace export --file ./out/tracekit-1.ndjson --format csv -o traces.csv
  tun-cake trace export --dir ./out --agg p95 --agg-field dur --group-by event --top 5
  tun-cake trace export --runtime ./runtime.jsonl --last 10m --trace 0x10 --format csv

Flags:
`

func traceCommand(args []string) int {
	return traceCommandTo(args, os.Stdout, os.Stderr)
}

func traceCommandTo(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, traceUsage)
		return 2
	}
	switch args[0] {
	case "export":
		return traceExportCommandTo(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		if len(args) == 1 {
			fmt.Fprint(stdout, traceUsage)
			return 0
		}
		if strings.EqualFold(args[1], "export") {
			if len(args) > 2 {
				fmt.Fprintf(stderr, "tun-cake trace: unexpected argument %q\n", args[2])
				return 2
			}
			printTraceExportUsage(stdout)
			return 0
		}
		fmt.Fprintf(stderr, "tun-cake trace: unknown subcommand %q (want export)\n", args[1])
		return 2
	default:
		fmt.Fprintf(stderr, "tun-cake trace: unknown subcommand %q (want export)\n", args[0])
		return 2
	}
}

type exportFiles []string

func (f *exportFiles) String() string { return strings.Join(*f, ",") }

func (f *exportFiles) Set(v string) error {
	for _, part := range strings.Split(v, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			*f = append(*f, part)
		}
	}
	return nil
}

type exportKVs []string

func (k *exportKVs) String() string { return strings.Join(*k, ";") }

func (k *exportKVs) Set(v string) error {
	*k = append(*k, v)
	return nil
}

type traceExportFlags struct {
	dir      *string
	files    exportFiles
	runtime  exportFiles
	event    *string
	level    *string
	last     *string
	from     *string
	to       *string
	trace    *string
	span     *string
	kvs      exportKVs
	format   *string
	limit    *int
	skipBad  *bool
	output   *string
	agg      *string
	aggField *string
	groupBy  *string
	top      *int
}

// newTraceExportFlagSet is shared by traceExportCommandTo and `help trace
// export` so the documented flags cannot drift from the parser.
func newTraceExportFlagSet() (*flag.FlagSet, *traceExportFlags) {
	fs := flag.NewFlagSet("trace export", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	f := &traceExportFlags{
		dir:      fs.String("dir", traceexport.DefaultDir, "tracekit NDJSON directory"),
		event:    fs.String("event", "", "event name or glob (e.g. queue.* or *drop*)"),
		level:    fs.String("level", "", "minimum level: trace|debug|info|warn|error|fatal"),
		last:     fs.String("last", "", "relative time window, shorthand for --from now-D --to now"),
		from:     fs.String("from", "", "lower time bound: RFC3339, date, Unix, or relative duration"),
		to:       fs.String("to", "", "inclusive upper time bound (same forms as --from)"),
		trace:    fs.String("trace", "", "trace id (decimal or 0x hex)"),
		span:     fs.String("span", "", "span id (decimal or 0x hex)"),
		format:   fs.String("format", traceexport.FormatJSONArray, "output format: json-array|csv|logfmt"),
		limit:    fs.Int("limit", 0, "maximum matching events (0 = all); stops scanning once reached"),
		skipBad:  fs.Bool("skip-bad", false, "skip malformed lines instead of failing"),
		output:   fs.String("o", "", "write output to this file instead of stdout"),
		agg:      fs.String("agg", "", "aggregate: count|sum|avg|p95"),
		aggField: fs.String("agg-field", "dur", "numeric field for --agg (trace default dur; runtime default global.packets; ignored by count)"),
		groupBy:  fs.String("group-by", "", "group by level|event|trace|span|parent|kv:KEY (runtime: trace|sequence|version|schema|kv:KEY)"),
		top:      fs.Int("top", 0, "keep the top N aggregate groups ranked by value (0 = all)"),
	}
	fs.Var(&f.files, "file", "segment file or directory (repeatable/comma-separated)")
	fs.Var(&f.runtime, "runtime", "tun-cake.runtime/v1 JSONL file (repeatable/comma-separated; excludes --dir/--file)")
	fs.Var(&f.kvs, "kv", "kv filter: k=v, k!=v, k~substr, k>=n, k exists (repeatable)")
	return fs, f
}

func printTraceExportUsage(out io.Writer) {
	fs, _ := newTraceExportFlagSet()
	fs.SetOutput(out)
	fmt.Fprint(out, traceExportUsageHeader)
	fs.PrintDefaults()
}

func traceExportCommandTo(args []string, stdout, stderr io.Writer) int {
	fs, f := newTraceExportFlagSet()
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printTraceExportUsage(stderr)
			return 0
		}
		fmt.Fprintf(stderr, "tun-cake trace export: %v\n", err)
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "tun-cake trace export: unexpected argument %q\n", fs.Arg(0))
		return 2
	}

	// The documented default is ./out, but an explicit --file selection should
	// not silently also scan ./out. Explicit --dir + --file still combine via
	// tracekit.Files semantics.
	dirSet := false
	runtimeSet := false
	aggFieldSet := false
	fs.Visit(func(fl *flag.Flag) {
		switch fl.Name {
		case "dir":
			dirSet = true
		case "runtime":
			runtimeSet = true
		case "agg-field":
			aggFieldSet = true
		}
	})
	dir := *f.dir
	if !dirSet && (len(f.files) > 0 || len(f.runtime) > 0 || runtimeSet) {
		dir = ""
	}

	aggField := ""
	if aggFieldSet {
		aggField = *f.aggField
	}
	plan, err := traceexport.Build(traceexport.Options{
		Dir:         dir,
		Files:       []string(f.files),
		Runtime:     []string(f.runtime),
		RuntimeSet:  runtimeSet,
		Event:       *f.event,
		Level:       *f.level,
		Last:        *f.last,
		From:        *f.from,
		To:          *f.to,
		Trace:       *f.trace,
		Span:        *f.span,
		KV:          []string(f.kvs),
		Format:      *f.format,
		Limit:       *f.limit,
		SkipBad:     *f.skipBad,
		Agg:         *f.agg,
		AggField:    aggField,
		AggFieldSet: aggFieldSet,
		GroupBy:     *f.groupBy,
		Top:         *f.top,
	})
	if err != nil {
		fmt.Fprintf(stderr, "tun-cake trace export: %v\n", err)
		return 2
	}
	if err := traceexport.ValidatePlanSources(plan); err != nil {
		fmt.Fprintf(stderr, "tun-cake trace export: %v\n", err)
		return 1
	}

	var out io.Writer = stdout
	var fh *os.File
	if *f.output != "" {
		// Resolve the segment list before creating the output. This avoids
		// sweeping a newly created *.ndjson output file back into the scan and
		// refuses to overwrite one of the read-only input segments.
		if err := pinOutputInputs(&plan, *f.output); err != nil {
			fmt.Fprintf(stderr, "tun-cake trace export: %v\n", err)
			return 1
		}
		fh, err = os.Create(*f.output)
		if err != nil {
			fmt.Fprintf(stderr, "tun-cake trace export: -o %q: %v\n", *f.output, err)
			return 1
		}
		out = fh
	}
	err = traceexport.Export(out, plan)
	if fh != nil {
		if cerr := fh.Close(); err == nil && cerr != nil {
			err = fmt.Errorf("-o %q: %v", *f.output, cerr)
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "tun-cake trace export: %v\n", err)
		return 1
	}
	return 0
}

// pinOutputInputs resolves the input segments once via tracekit.Files and
// makes sure the -o target is not one of them. The plan then scans exactly
// that list, so writing the output cannot change the input selection.
func pinOutputInputs(plan *traceexport.Plan, outputPath string) error {
	runtimeMode := len(plan.RuntimeFiles) > 0
	var files []string
	if runtimeMode {
		files = append([]string(nil), plan.RuntimeFiles...)
	} else {
		var err error
		files, err = tk.Files(plan.Filter)
		if err != nil {
			return fmt.Errorf("select segments: %w", err)
		}
	}
	overlapMsg := "output path is also an input segment (export is read-only)"
	if runtimeMode {
		overlapMsg = "output path is also an input runtime file (export is read-only)"
	}
	outAbs, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("-o %q: %w", outputPath, err)
	}
	outInfo, outStatErr := os.Stat(outputPath)
	for _, name := range files {
		inAbs, err := filepath.Abs(name)
		if err == nil && filepath.Clean(inAbs) == filepath.Clean(outAbs) {
			return fmt.Errorf("-o %q: %s", outputPath, overlapMsg)
		}
		if outStatErr == nil {
			if inInfo, err := os.Stat(name); err == nil && os.SameFile(outInfo, inInfo) {
				return fmt.Errorf("-o %q: %s", outputPath, overlapMsg)
			}
		}
	}
	if runtimeMode {
		plan.RuntimeFiles = files
	} else {
		plan.Filter.Dir = ""
		plan.Filter.Files = files
	}
	return nil
}
