package traceexport

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/medivhc/tun-cake/internal/runtimeexport"
	"github.com/medivhc/tun-cake/internal/stats"
	tk "medivhc/tracekit"
)

// RuntimeDefaultAggField is the default --agg-field for runtime snapshots.
// Trace events keep the V05-04 default "dur".
const RuntimeDefaultAggField = "global.packets"

var runtimeCSVHeader = []string{
	"schema", "ts", "ts_ns", "sequence", "version", "trace_id",
	"export_interval_ns", "counter_reset", "sequence_gap", "sequence_missing",
	"global", "delta", "queue", "latency", "drops", "conntrack", "drr", "tins",
}

// RuntimeRow is the canonical V05-05 batch-export view of one
// tun-cake.runtime/v1 JSONL record. Field order is fixed for json-array,
// CSV and logfmt; ts_ns, sequence_gap and sequence_missing are derived during
// the streaming scan.
type RuntimeRow struct {
	Schema           string                        `json:"schema"`
	Timestamp        time.Time                     `json:"ts"`
	TimeNS           int64                         `json:"ts_ns"`
	Sequence         uint64                        `json:"sequence"`
	Version          string                        `json:"version"`
	TraceID          string                        `json:"trace_id"`
	ExportIntervalNS int64                         `json:"export_interval_ns"`
	CounterReset     bool                          `json:"counter_reset"`
	SequenceGap      bool                          `json:"sequence_gap"`
	SequenceMissing  uint64                        `json:"sequence_missing"`
	Global           stats.CounterSnapshot         `json:"global"`
	Delta            runtimeexport.DeltaRecord     `json:"delta"`
	Queue            runtimeexport.QueueRecord     `json:"queue"`
	Latency          runtimeexport.LatencyRecord   `json:"latency"`
	Drops            runtimeexport.DropRecord      `json:"drops"`
	Conntrack        runtimeexport.ConntrackRecord `json:"conntrack"`
	DRR              runtimeexport.DRRRecord       `json:"drr"`
	Tins             []runtimeexport.TinRecord     `json:"tins"`
}

func normalizeRuntimeGroupBy(group string) (string, error) {
	group = strings.TrimSpace(group)
	if group == "" {
		return "", nil
	}
	switch group {
	case "trace", "sequence", "version", "schema":
		return group, nil
	}
	if strings.HasPrefix(group, "kv:") {
		key := strings.TrimSpace(strings.TrimPrefix(group, "kv:"))
		if key == "" {
			return "", fmt.Errorf("--group-by %q: missing runtime field name (want kv:KEY)", group)
		}
		return "kv:" + key, nil
	}
	return "", fmt.Errorf("--group-by: unknown %q for --runtime (want trace|sequence|version|schema|kv:KEY)", group)
}

func normalizeRuntimeFiles(in []string) ([]string, error) {
	parts := splitFiles(in)
	seen := make(map[string]bool, len(parts))
	out := make([]string, 0, len(parts))
	for _, name := range parts {
		if name == "-" {
			return nil, errors.New(`--runtime "-" is not supported (stdin is disabled)`)
		}
		clean := filepath.Clean(name)
		if seen[clean] {
			continue
		}
		seen[clean] = true
		out = append(out, clean)
	}
	sort.Strings(out)
	return out, nil
}

func decodeRuntimeLine(line []byte) (*RuntimeRow, error) {
	if len(bytes.TrimSpace(line)) == 0 {
		return nil, errors.New("empty line")
	}
	var rec runtimeexport.Record
	if err := json.Unmarshal(line, &rec); err != nil {
		return nil, fmt.Errorf("decode runtime JSONL: %w", err)
	}
	if rec.Schema != runtimeexport.Schema {
		return nil, fmt.Errorf("schema %q (want %q)", rec.Schema, runtimeexport.Schema)
	}
	if rec.Timestamp.IsZero() {
		return nil, errors.New("missing ts")
	}
	if rec.Sequence == 0 {
		return nil, errors.New("missing sequence")
	}
	if rec.ExportIntervalNS < 0 {
		return nil, errors.New("export_interval_ns must be >= 0")
	}
	traceID := strings.TrimSpace(rec.TraceID)
	if traceID != "" {
		id, err := tk.ParseID(traceID)
		if err != nil {
			return nil, fmt.Errorf("trace_id %q: %w", rec.TraceID, err)
		}
		traceID = formatID(id)
	}
	tins := rec.Tins
	if tins == nil {
		tins = []runtimeexport.TinRecord{}
	}
	drr := rec.DRR
	if drr.Tins == nil {
		drr.Tins = []runtimeexport.DRRTinRecord{}
	}
	conntrack := rec.Conntrack
	if conntrack.ByState == nil {
		conntrack.ByState = map[string]int{}
	}
	ts := rec.Timestamp.UTC()
	return &RuntimeRow{
		Schema:           rec.Schema,
		Timestamp:        ts,
		TimeNS:           ts.UnixNano(),
		Sequence:         rec.Sequence,
		Version:          rec.Version,
		TraceID:          traceID,
		ExportIntervalNS: rec.ExportIntervalNS,
		CounterReset:     rec.CounterReset,
		Global:           rec.Global,
		Delta:            rec.Delta,
		Queue:            rec.Queue,
		Latency:          rec.Latency,
		Drops:            rec.Drops,
		Conntrack:        conntrack,
		DRR:              drr,
		Tins:             tins,
	}, nil
}

func applyRuntimeSequence(row *RuntimeRow, last map[string]uint64) {
	key := row.TraceID
	if prev, ok := last[key]; ok {
		switch {
		case row.Sequence > prev+1:
			row.SequenceGap = true
			row.SequenceMissing = row.Sequence - prev - 1
		case row.Sequence <= prev:
			// A duplicate or backwards sequence is a continuity break too.
			row.SequenceGap = true
		}
	}
	last[key] = row.Sequence
}

func runtimeRowMatches(row *RuntimeRow, f tk.QueryFilter) bool {
	if !f.Since.IsZero() && row.Timestamp.Before(f.Since) {
		return false
	}
	if !f.Until.IsZero() && row.Timestamp.After(f.Until) {
		return false
	}
	if f.Trace != nil {
		if row.TraceID == "" {
			return false
		}
		id, err := tk.ParseID(row.TraceID)
		if err != nil || id != *f.Trace {
			return false
		}
	}
	return true
}

func scanRuntime(files []string, f tk.QueryFilter, fn func(*RuntimeRow) error) error {
	lastSeq := make(map[string]uint64)
	matched := 0
	for _, name := range files {
		done, err := scanRuntimeFile(name, f, lastSeq, &matched, fn)
		if err != nil {
			return err
		}
		if done {
			return nil
		}
	}
	return nil
}

func scanRuntimeFile(name string, f tk.QueryFilter, lastSeq map[string]uint64, matched *int, fn func(*RuntimeRow) error) (bool, error) {
	fh, err := os.Open(name)
	if err != nil {
		return false, fmt.Errorf("--runtime %q: %w", name, err)
	}
	defer fh.Close()

	sc := bufio.NewScanner(fh)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		row, err := decodeRuntimeLine(sc.Bytes())
		if err != nil {
			if f.SkipBad {
				continue
			}
			return false, fmt.Errorf("%s:%d: %w", name, lineNo, err)
		}
		// Sequence continuity is tracked over the raw stream, before filters,
		// so a filtered view still reports real gaps and the true line order.
		applyRuntimeSequence(row, lastSeq)
		if !runtimeRowMatches(row, f) {
			continue
		}
		if err := fn(row); err != nil {
			return false, err
		}
		*matched++
		if f.Limit > 0 && *matched >= f.Limit {
			return true, nil
		}
	}
	if err := sc.Err(); err != nil {
		return false, fmt.Errorf("%s: %w", name, err)
	}
	return false, nil
}

type runtimeFormatWriter interface {
	Write(row *RuntimeRow) error
	Close() error
}

func newRuntimeFormatWriter(w io.Writer, format string) (runtimeFormatWriter, error) {
	if w == nil {
		return nil, errors.New("trace export: nil writer")
	}
	switch format {
	case FormatJSONArray:
		if _, err := io.WriteString(w, "["); err != nil {
			return nil, err
		}
		return &runtimeJSONArrayWriter{w: w}, nil
	case FormatCSV:
		cw := csv.NewWriter(w)
		if err := cw.Write(runtimeCSVHeader); err != nil {
			return nil, err
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			return nil, err
		}
		return &runtimeCSVWriter{w: cw}, nil
	case FormatLogfmt:
		return &runtimeLogfmtWriter{w: w}, nil
	default:
		return nil, fmt.Errorf("trace export: unknown format %q (want json-array|csv|logfmt)", format)
	}
}

type runtimeJSONArrayWriter struct {
	w     io.Writer
	first bool
}

func (j *runtimeJSONArrayWriter) Write(row *RuntimeRow) error {
	if row == nil {
		return errors.New("trace export: nil runtime row")
	}
	payload, err := json.Marshal(row)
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

func (j *runtimeJSONArrayWriter) Close() error {
	_, err := io.WriteString(j.w, "]\n")
	return err
}

type runtimeCSVWriter struct {
	w *csv.Writer
}

func (c *runtimeCSVWriter) Write(row *RuntimeRow) error {
	if row == nil {
		return errors.New("trace export: nil runtime row")
	}
	if err := c.w.Write(runtimeCSVRow(row)); err != nil {
		return err
	}
	c.w.Flush()
	return c.w.Error()
}

func (c *runtimeCSVWriter) Close() error {
	c.w.Flush()
	return c.w.Error()
}

func runtimeJSONField(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(raw)
}

func runtimeCSVRow(row *RuntimeRow) []string {
	return []string{
		row.Schema,
		formatUTC(row.TimeNS),
		strconv.FormatInt(row.TimeNS, 10),
		strconv.FormatUint(row.Sequence, 10),
		row.Version,
		row.TraceID,
		strconv.FormatInt(row.ExportIntervalNS, 10),
		strconv.FormatBool(row.CounterReset),
		strconv.FormatBool(row.SequenceGap),
		strconv.FormatUint(row.SequenceMissing, 10),
		runtimeJSONField(row.Global),
		runtimeJSONField(row.Delta),
		runtimeJSONField(row.Queue),
		runtimeJSONField(row.Latency),
		runtimeJSONField(row.Drops),
		runtimeJSONField(row.Conntrack),
		runtimeJSONField(row.DRR),
		runtimeJSONField(row.Tins),
	}
}

type runtimeLogfmtWriter struct {
	w io.Writer
}

func (l *runtimeLogfmtWriter) Write(row *RuntimeRow) error {
	if row == nil {
		return errors.New("trace export: nil runtime row")
	}
	parts := []string{
		"schema=" + quoteIfAmbiguous(row.Schema),
		"ts=" + formatUTC(row.TimeNS),
		"ts_ns=" + strconv.FormatInt(row.TimeNS, 10),
		"sequence=" + strconv.FormatUint(row.Sequence, 10),
		"version=" + quoteIfAmbiguous(row.Version),
		"trace_id=" + quoteIfAmbiguous(row.TraceID),
		"export_interval_ns=" + strconv.FormatInt(row.ExportIntervalNS, 10),
		"counter_reset=" + strconv.FormatBool(row.CounterReset),
		"sequence_gap=" + strconv.FormatBool(row.SequenceGap),
		"sequence_missing=" + strconv.FormatUint(row.SequenceMissing, 10),
		"global=" + quoteIfAmbiguous(runtimeJSONField(row.Global)),
		"delta=" + quoteIfAmbiguous(runtimeJSONField(row.Delta)),
		"queue=" + quoteIfAmbiguous(runtimeJSONField(row.Queue)),
		"latency=" + quoteIfAmbiguous(runtimeJSONField(row.Latency)),
		"drops=" + quoteIfAmbiguous(runtimeJSONField(row.Drops)),
		"conntrack=" + quoteIfAmbiguous(runtimeJSONField(row.Conntrack)),
		"drr=" + quoteIfAmbiguous(runtimeJSONField(row.DRR)),
		"tins=" + quoteIfAmbiguous(runtimeJSONField(row.Tins)),
	}
	_, err := io.WriteString(l.w, strings.Join(parts, " ")+"\n")
	return err
}

func (l *runtimeLogfmtWriter) Close() error { return nil }

func flattenRuntimeMap(prefix string, v any, out map[string]any) {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			key := k
			if prefix != "" {
				key = prefix + "." + k
			}
			flattenRuntimeMap(key, val, out)
		}
	case []any:
		for i, val := range x {
			key := prefix + "." + strconv.Itoa(i)
			flattenRuntimeMap(key, val, out)
		}
	default:
		if prefix != "" {
			out[prefix] = v
		}
	}
}

func runtimeFlatMap(row *RuntimeRow) map[string]any {
	out := make(map[string]any)
	raw, err := json.Marshal(row)
	if err != nil {
		return out
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return out
	}
	flattenRuntimeMap("", m, out)
	return out
}

func runtimeGroupValue(row *RuntimeRow, flat map[string]any, groupBy string) string {
	switch groupBy {
	case "trace":
		if row.TraceID == "" {
			return "(missing)"
		}
		return row.TraceID
	case "sequence":
		return strconv.FormatUint(row.Sequence, 10)
	case "version":
		if row.Version == "" {
			return "(missing)"
		}
		return row.Version
	case "schema":
		return row.Schema
	}
	key := strings.TrimPrefix(groupBy, "kv:")
	raw, ok := flat[key]
	if !ok {
		return "(missing)"
	}
	return formatAggValue(raw)
}

func aggregateRuntime(files []string, f tk.QueryFilter, mode, field, groupBy string, top int) ([]aggResult, error) {
	if mode == AggCount {
		field = ""
	}
	if groupBy == "" {
		acc := &aggAccumulator{res: aggResult{Agg: mode, Field: field}}
		err := scanRuntime(files, f, func(row *RuntimeRow) error {
			acc.addKV(mode, field, runtimeFlatMap(row))
			return nil
		})
		acc.finish(mode)
		return []aggResult{acc.res}, err
	}

	groups := make(map[string]*aggAccumulator)
	err := scanRuntime(files, f, func(row *RuntimeRow) error {
		flat := runtimeFlatMap(row)
		key := runtimeGroupValue(row, flat, groupBy)
		acc := groups[key]
		if acc == nil {
			acc = &aggAccumulator{res: aggResult{
				Agg:     mode,
				Field:   field,
				GroupBy: groupBy,
				Group:   key,
			}}
			groups[key] = acc
		}
		acc.addKV(mode, field, flat)
		return nil
	})
	if err != nil {
		return nil, err
	}
	results := make([]aggResult, 0, len(groups))
	for _, acc := range groups {
		acc.finish(mode)
		results = append(results, acc.res)
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Value != results[j].Value {
			return results[i].Value > results[j].Value
		}
		return results[i].Group < results[j].Group
	})
	if top > 0 && len(results) > top {
		results = results[:top]
	}
	return results, nil
}

// ExportRuntime streams runtime JSONL rows to w in the selected format.
func exportRuntime(w io.Writer, p Plan) error {
	if w == nil {
		return errors.New("trace export: nil writer")
	}
	if p.Agg != "" {
		results, err := aggregateRuntime(p.RuntimeFiles, p.Filter, p.Agg, p.AggField, p.GroupBy, p.Top)
		if err != nil {
			return err
		}
		bw := newBufferedWriter(w)
		if err := writeAggResults(bw, results, p.Format); err != nil {
			return err
		}
		return bw.Flush()
	}
	bw := newBufferedWriter(w)
	enc, err := newRuntimeFormatWriter(bw, p.Format)
	if err != nil {
		return err
	}
	scanErr := scanRuntime(p.RuntimeFiles, p.Filter, func(row *RuntimeRow) error {
		return enc.Write(row)
	})
	if scanErr != nil {
		// Like trace NDJSON export, never terminate an incomplete json-array.
		return scanErr
	}
	if err := enc.Close(); err != nil {
		return err
	}
	return bw.Flush()
}
