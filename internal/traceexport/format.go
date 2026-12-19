package traceexport

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	tk "medivhc/tracekit"
)

var csvHeader = []string{"ts", "ts_ns", "level", "event", "trace", "span", "parent", "kv"}

func newBufferedWriter(w io.Writer) *bufio.Writer {
	return bufio.NewWriterSize(w, 64<<10)
}

func newFormatWriter(w io.Writer, format string) (FormatWriter, error) {
	if w == nil {
		return nil, fmt.Errorf("trace export: nil writer")
	}
	switch format {
	case FormatJSONArray:
		if _, err := io.WriteString(w, "["); err != nil {
			return nil, err
		}
		return &jsonArrayWriter{w: w}, nil
	case FormatCSV:
		cw := csv.NewWriter(w)
		if err := cw.Write(csvHeader); err != nil {
			return nil, err
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			return nil, err
		}
		return &csvEventWriter{w: cw}, nil
	case FormatLogfmt:
		return &logfmtWriter{w: w}, nil
	default:
		return nil, fmt.Errorf("trace export: unknown format %q (want json-array|csv|logfmt)", format)
	}
}

type jsonArrayWriter struct {
	w     io.Writer
	first bool
}

func (j *jsonArrayWriter) Write(ev *tk.Event) error {
	if ev == nil {
		return fmt.Errorf("trace export: nil event")
	}
	payload, err := ev.MarshalJSON()
	if err != nil {
		return err
	}
	if j.first {
		if _, err := io.WriteString(j.w, ","); err != nil {
			return err
		}
	}
	j.first = true
	_, err = j.w.Write(payload)
	return err
}

func (j *jsonArrayWriter) Close() error {
	_, err := io.WriteString(j.w, "]\n")
	return err
}

type csvEventWriter struct {
	w *csv.Writer
}

func (c *csvEventWriter) Write(ev *tk.Event) error {
	if ev == nil {
		return fmt.Errorf("trace export: nil event")
	}
	tsNS := eventTimeNS(ev)
	parent := ""
	if ev.ParentID != 0 {
		parent = formatID(ev.ParentID)
	}
	row := []string{
		formatUTC(tsNS),
		strconv.FormatInt(tsNS, 10),
		ev.Level.String(),
		ev.Name,
		formatID(ev.TraceID),
		formatID(ev.SpanID),
		parent,
		marshalKV(ev.KV),
	}
	if err := c.w.Write(row); err != nil {
		return err
	}
	// Flush every row so a long export can be tailed and write errors surface
	// at the row that caused them.
	c.w.Flush()
	return c.w.Error()
}

func (c *csvEventWriter) Close() error {
	c.w.Flush()
	return c.w.Error()
}

type logfmtWriter struct {
	w io.Writer
}

func (l *logfmtWriter) Write(ev *tk.Event) error {
	if ev == nil {
		return fmt.Errorf("trace export: nil event")
	}
	var b strings.Builder
	b.Grow(160)
	b.WriteString("ts=")
	b.WriteString(formatUTC(eventTimeNS(ev)))
	b.WriteString(" level=")
	b.WriteString(ev.Level.String())
	b.WriteString(" event=")
	b.WriteString(quoteIfAmbiguous(ev.Name))
	b.WriteString(" trace=")
	b.WriteString(formatID(ev.TraceID))
	b.WriteString(" span=")
	b.WriteString(formatID(ev.SpanID))
	if ev.ParentID != 0 {
		b.WriteString(" parent=")
		b.WriteString(formatID(ev.ParentID))
	}
	if ev.Truncated {
		b.WriteString(" truncated=true")
	}
	if len(ev.KV) > 0 {
		keys := make([]string, 0, len(ev.KV))
		for k := range ev.KV {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			b.WriteByte(' ')
			b.WriteString(quoteIfAmbiguous(k))
			b.WriteByte('=')
			b.WriteString(formatKVValue(ev.KV[k]))
		}
	}
	b.WriteByte('\n')
	_, err := io.WriteString(l.w, b.String())
	return err
}

func (l *logfmtWriter) Close() error { return nil }

// quoteIfAmbiguous matches tracekit's logfmt presentation rule: bare tokens
// stay bare, anything with whitespace/quotes/equals/backslash is quoted.
func quoteIfAmbiguous(s string) string {
	if s == "" || strings.ContainsAny(s, " \t\r\n\"'=\\") {
		return strconv.Quote(s)
	}
	return s
}

func formatKVValue(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return quoteIfAmbiguous(x)
	case bool:
		return strconv.FormatBool(x)
	case json.Number:
		return x.String()
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(x), 'g', -1, 32)
	case int:
		return strconv.FormatInt(int64(x), 10)
	case int8:
		return strconv.FormatInt(int64(x), 10)
	case int16:
		return strconv.FormatInt(int64(x), 10)
	case int32:
		return strconv.FormatInt(int64(x), 10)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint:
		return strconv.FormatUint(uint64(x), 10)
	case uint8:
		return strconv.FormatUint(uint64(x), 10)
	case uint16:
		return strconv.FormatUint(uint64(x), 10)
	case uint32:
		return strconv.FormatUint(uint64(x), 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	default:
		if b, err := json.Marshal(x); err == nil {
			return string(b)
		}
		return fmt.Sprint(x)
	}
}
