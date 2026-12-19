// Package traceexport implements the read-only `tun-cake trace export`
// pipeline. It reuses tracekit's QueryFilter/Scan semantics for selection and
// streaming, and renders matching events as json-array, csv or logfmt.
package traceexport

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	tk "medivhc/tracekit"
)

// DefaultDir matches the daemon's -trace-dir default.
const DefaultDir = "./out"

// Supported export formats.
const (
	FormatJSONArray = "json-array"
	FormatCSV       = "csv"
	FormatLogfmt    = "logfmt"
)

// Options is the raw CLI-facing filter and output configuration.
type Options struct {
	Dir        string
	Files      []string
	Runtime    []string
	RuntimeSet bool
	Event      string
	Level      string
	Last       string
	From       string
	To         string
	Trace      string
	Span       string
	KV         []string
	Format     string
	Limit      int
	SkipBad    bool

	// Aggregation options (V05-04). AggFieldSet distinguishes an explicit
	// --agg-field from the default "dur" when --agg is absent.
	Agg         string
	AggField    string
	AggFieldSet bool
	GroupBy     string
	Top         int

	// Now is the clock used for relative time forms. Nil selects time.Now.
	Now func() time.Time
}

// Plan is a validated filter and output format ready to stream.
type Plan struct {
	Filter       tk.QueryFilter
	Format       string
	Agg          string
	AggField     string
	GroupBy      string
	Top          int
	RuntimeFiles []string
}

// Build validates Options and maps them onto tracekit's QueryFilter. Every
// error returned here is a usage/validation error (CLI exit code 2).
func Build(o Options) (Plan, error) {
	var p Plan

	format := strings.TrimSpace(o.Format)
	if format == "" {
		format = FormatJSONArray
	}
	switch format {
	case FormatJSONArray, FormatCSV, FormatLogfmt:
	default:
		return p, fmt.Errorf("--format: unknown format %q (want json-array|csv|logfmt)", o.Format)
	}
	p.Format = format

	if o.Limit < 0 {
		return p, errors.New("--limit must be >= 0")
	}

	runtimeFiles, err := normalizeRuntimeFiles(o.Runtime)
	if err != nil {
		return p, err
	}
	if (o.RuntimeSet || len(o.Runtime) > 0) && len(runtimeFiles) == 0 {
		return p, errors.New("--runtime: file path must not be empty")
	}
	runtimeMode := len(runtimeFiles) > 0
	files := splitFiles(o.Files)
	if runtimeMode {
		if o.Dir != "" || len(files) > 0 {
			return p, errors.New("--runtime cannot be combined with --dir or --file")
		}
		if o.Event != "" {
			return p, errors.New("--event is not supported with --runtime")
		}
		if strings.TrimSpace(o.Level) != "" {
			return p, errors.New("--level is not supported with --runtime")
		}
		if o.Span != "" {
			return p, errors.New("--span is not supported with --runtime")
		}
		if len(o.KV) > 0 {
			return p, errors.New("--kv is not supported with --runtime")
		}
	}

	agg := o.Agg
	if agg == "" {
		if o.AggFieldSet || o.AggField != "" {
			return p, errors.New("--agg-field requires --agg")
		}
		if o.GroupBy != "" {
			return p, errors.New("--group-by requires --agg")
		}
		if o.Top != 0 {
			return p, errors.New("--top requires --agg")
		}
	} else {
		if err := validateAgg(agg); err != nil {
			return p, err
		}
		if o.Top < 0 {
			return p, errors.New("--top: must be >= 0 (0 = all groups)")
		}
		if o.Top != 0 && strings.TrimSpace(o.GroupBy) == "" {
			return p, errors.New("--top requires --group-by")
		}
		var group string
		var err error
		if runtimeMode {
			group, err = normalizeRuntimeGroupBy(o.GroupBy)
		} else {
			group, err = normalizeGroupBy(o.GroupBy)
		}
		if err != nil {
			return p, err
		}
		field := strings.TrimSpace(o.AggField)
		if agg != AggCount {
			if field == "" {
				if o.AggFieldSet {
					return p, errors.New("--agg-field: field name must not be empty")
				}
				if runtimeMode {
					field = RuntimeDefaultAggField
				} else {
					field = "dur"
				}
			}
		}
		p.Agg = agg
		p.AggField = field
		p.GroupBy = group
		p.Top = o.Top
	}

	if runtimeMode {
		p.RuntimeFiles = runtimeFiles
	} else {
		for _, name := range files {
			if name == "-" {
				return p, errors.New(`--file "-" is not supported (stdin is disabled)`)
			}
		}
		if o.Dir == "" && len(files) == 0 {
			return p, errors.New("provide --dir DIR or --file FILE")
		}
	}

	f := tk.QueryFilter{
		Dir:     o.Dir,
		Files:   files,
		Event:   o.Event,
		Limit:   o.Limit,
		SkipBad: o.SkipBad,
	}
	if runtimeMode {
		f.Dir = ""
		f.Files = nil
		f.Event = ""
	}

	if f.Trace, err = optionalID(o.Trace); err != nil {
		return p, fmt.Errorf("--trace: %w", err)
	}
	if f.Span, err = optionalID(o.Span); err != nil {
		return p, fmt.Errorf("--span: %w", err)
	}
	if o.Event != "" && strings.ContainsAny(o.Event, "*?[") {
		if _, err := path.Match(o.Event, ""); err != nil {
			return p, fmt.Errorf("--event %q: invalid glob: %w", o.Event, err)
		}
	}
	if o.Last != "" && (o.From != "" || o.To != "") {
		return p, errors.New("--last cannot be combined with --from or --to")
	}
	now := time.Now()
	if o.Now != nil {
		now = o.Now()
	}
	if f.Since, err = parseTime(o.From, now); err != nil {
		return p, fmt.Errorf("--from: %w", err)
	}
	if f.Until, err = parseTime(o.To, now); err != nil {
		return p, fmt.Errorf("--to: %w", err)
	}
	if o.Last != "" {
		back, err := parseAgo(o.Last)
		if err != nil {
			return p, fmt.Errorf("--last: %w", err)
		}
		f.Since = now.Add(-back)
		f.Until = now
	}
	if !f.Since.IsZero() && !f.Until.IsZero() && f.Since.After(f.Until) {
		return p, fmt.Errorf("--from %s is after --to %s",
			f.Since.Format(time.RFC3339Nano), f.Until.Format(time.RFC3339Nano))
	}
	if strings.TrimSpace(o.Level) != "" {
		lvl, ok := tk.ParseLevel(strings.ToLower(strings.TrimSpace(o.Level)))
		if !ok {
			return p, fmt.Errorf("--level: unknown level %q (want trace|debug|info|warn|error|fatal)", o.Level)
		}
		f.MinLevel = &lvl
	}
	for _, raw := range o.KV {
		kf, err := parseKVFilter(raw)
		if err != nil {
			return p, fmt.Errorf("--kv %q: %w", raw, err)
		}
		f.KV = append(f.KV, kf)
	}

	p.Filter = f
	return p, nil
}

// ValidatePlanSources fails fast on missing trace segments or runtime JSONL
// files before scanning.
func ValidatePlanSources(p Plan) error {
	if len(p.RuntimeFiles) > 0 {
		for _, name := range p.RuntimeFiles {
			info, err := os.Stat(name)
			if err != nil {
				return fmt.Errorf("--runtime %q: %w", name, err)
			}
			if info.IsDir() {
				return fmt.Errorf("--runtime %q is a directory (provide a JSONL file)", name)
			}
		}
		return nil
	}
	return ValidateSources(p.Filter)
}

// ValidateSources fails fast on a missing --dir/--file before scanning. An
// existing empty directory is a valid source ("no segments yet").
func ValidateSources(f tk.QueryFilter) error {
	if f.Dir != "" {
		info, err := os.Stat(f.Dir)
		if err != nil {
			return fmt.Errorf("--dir %q: %w", f.Dir, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("--dir %q is not a directory (use --file for one segment)", f.Dir)
		}
	}
	for _, name := range f.Files {
		if _, err := os.Stat(name); err != nil {
			return fmt.Errorf("--file %q: %w", name, err)
		}
	}
	return nil
}

func splitFiles(in []string) []string {
	var out []string
	for _, item := range in {
		for _, part := range strings.Split(item, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				out = append(out, part)
			}
		}
	}
	return out
}

func optionalID(s string) (*uint64, error) {
	if strings.TrimSpace(s) == "" {
		return nil, nil
	}
	v, err := tk.ParseID(s)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

// parseTime accepts tracekit.ParseTime forms (RFC3339/RFC3339Nano, date,
// date-time, Unix seconds/nanoseconds) plus relative durations ("10m") and
// now/today/yesterday. Relative durations mean "that long ago".
func parseTime(s string, now time.Time) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}
	switch strings.ToLower(s) {
	case "now":
		return now, nil
	case "today":
		return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()), nil
	case "yesterday":
		return time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, now.Location()), nil
	}
	// A bare integer is a Unix timestamp (seconds, or nanoseconds when large),
	// matching tracekit.ParseTime; relative durations require a unit.
	if _, err := strconv.ParseInt(s, 10, 64); err == nil {
		return tk.ParseTime(s)
	}
	if d, err := time.ParseDuration(s); err == nil {
		if d < 0 {
			return time.Time{}, fmt.Errorf("relative time %q must be positive (use %s)", s, -d)
		}
		return now.Add(-d), nil
	}
	return tk.ParseTime(s)
}

func parseAgo(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if d, err := time.ParseDuration(s); err == nil {
		if d < 0 {
			return 0, errors.New("duration must be positive")
		}
		return d, nil
	}
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return 0, errors.New("duration must be positive")
		}
		return time.Duration(v * float64(time.Second)), nil
	}
	return 0, fmt.Errorf("invalid duration %q", s)
}

// parseKVFilter implements the tracekit --kv grammar:
//
//	key             key exists
//	!key            key does not exist
//	key=value       exact string match (also key==value)
//	key!=value      not equal; missing keys count as not equal
//	key~substr      substring match
//	key!~substr     substring is absent
//	key>n key>=n key<n key<=n
//	                numeric/duration comparison
func parseKVFilter(s string) (tk.KVFilter, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return tk.KVFilter{}, errors.New("empty filter")
	}
	if strings.HasPrefix(s, "!") && !strings.ContainsAny(s[1:], "=~<>!") {
		key := strings.TrimSpace(s[1:])
		if key == "" {
			return tk.KVFilter{}, errors.New("missing key before !")
		}
		return tk.KVFilter{Key: key, Op: "!exists"}, nil
	}

	type opDef struct{ sym, op string }
	ops := []opDef{
		{"!=", "!="}, {"!~", "!~"}, {">=", ">="}, {"<=", "<="},
		{"==", "="}, {"~", "~"}, {">", ">"}, {"<", "<"}, {"=", "="},
	}
	idx, sym, op := -1, "", ""
	for _, d := range ops {
		if i := strings.Index(s, d.sym); i >= 0 && (idx == -1 || i < idx) {
			idx, sym, op = i, d.sym, d.op
		}
	}
	if idx == -1 {
		// Accept both tracekit's bare-key exists form ("key") and the
		// documented phrase form ("key exists").
		if strings.HasSuffix(s, " exists") {
			key := strings.TrimSpace(strings.TrimSuffix(s, " exists"))
			if key == "" {
				return tk.KVFilter{}, errors.New("missing key before \"exists\"")
			}
			return tk.KVFilter{Key: key, Op: "exists"}, nil
		}
		return tk.KVFilter{Key: s, Op: "exists"}, nil
	}
	key := strings.TrimSpace(s[:idx])
	value := s[idx+len(sym):]
	if key == "" {
		return tk.KVFilter{}, fmt.Errorf("missing key before %q", sym)
	}
	if op == "=" {
		op = ""
	}
	if (op == "~" || op == "!~") && value == "" {
		return tk.KVFilter{}, errors.New("substring filter needs a value")
	}
	return tk.KVFilter{Key: key, Value: value, Op: op}, nil
}

// Export streams matching events to w. Memory use is bounded by the current
// event and the buffered writers; the whole directory is never collected.
func Export(w io.Writer, p Plan) error {
	if w == nil {
		return errors.New("trace export: nil writer")
	}
	if len(p.RuntimeFiles) > 0 {
		return exportRuntime(w, p)
	}
	if p.Agg != "" {
		return exportAgg(w, p)
	}
	bw := newBufferedWriter(w)
	enc, err := newFormatWriter(bw, p.Format)
	if err != nil {
		return err
	}
	scanErr := tk.Scan(p.Filter, func(ev tk.Event) error {
		return enc.Write(&ev)
	})
	if scanErr != nil {
		// Do not close/flush a failed stream: an incomplete json-array must
		// not be terminated with "]" or mistaken for a complete export.
		return scanErr
	}
	closeErr := enc.Close()
	if closeErr != nil {
		return closeErr
	}
	return bw.Flush()
}

func eventTimeNS(ev *tk.Event) int64 {
	tsNS := ev.TimeNS
	if tsNS == 0 && !ev.Time.IsZero() {
		tsNS = ev.Time.UnixNano()
	}
	return tsNS
}

func formatUTC(tsNS int64) string {
	return time.Unix(0, tsNS).UTC().Format(time.RFC3339Nano)
}

// formatID matches tracekit's tkwire.FormatID without importing its internal
// package: zero renders as "0", otherwise lowercase 0x-prefixed hex.
func formatID(id uint64) string {
	if id == 0 {
		return "0"
	}
	return "0x" + strconv.FormatUint(id, 16)
}

func marshalKV(kv map[string]any) string {
	if len(kv) == 0 {
		return "{}"
	}
	payload, err := json.Marshal(kv)
	if err != nil {
		return "{}"
	}
	return string(payload)
}

// FormatWriter renders one stream of events to an io.Writer.
type FormatWriter interface {
	Write(ev *tk.Event) error
	Close() error
}
