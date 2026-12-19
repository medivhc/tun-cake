package traceexport

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	tk "medivhc/tracekit"
)

// Aggregation modes supported by V05-04.
const (
	AggCount = "count"
	AggSum   = "sum"
	AggAvg   = "avg"
	AggP95   = "p95"
)

var aggCSVHeader = []string{
	"agg", "field", "group_by", "group", "value", "events", "samples", "skipped",
}

// aggResult matches the tracekit CLI/SDK aggregate row schema byte-for-byte.
type aggResult struct {
	Agg     string  `json:"agg"`
	Field   string  `json:"field"`
	GroupBy string  `json:"group_by,omitempty"`
	Group   string  `json:"group,omitempty"`
	Events  int64   `json:"events"`
	Samples int64   `json:"samples"`
	Skipped int64   `json:"skipped"`
	Value   float64 `json:"value"`
}

func validateAgg(mode string) error {
	switch mode {
	case AggCount, AggSum, AggAvg, AggP95:
		return nil
	default:
		return fmt.Errorf(`--agg: unknown %q (want "count", "sum", "avg", or "p95")`, mode)
	}
}

func normalizeGroupBy(group string) (string, error) {
	group = strings.TrimSpace(group)
	if group == "" {
		return "", nil
	}
	switch group {
	case "level", "event", "trace", "span", "parent":
		return group, nil
	}
	if strings.HasPrefix(group, "kv:") {
		key := strings.TrimSpace(strings.TrimPrefix(group, "kv:"))
		if key == "" {
			return "", fmt.Errorf("--group-by %q: missing kv field name (want kv:KEY)", group)
		}
		return "kv:" + key, nil
	}
	return "", fmt.Errorf("--group-by: unknown %q (want level|event|trace|span|parent|kv:KEY)", group)
}

func groupKey(ev tk.Event, groupBy string) string {
	switch groupBy {
	case "level":
		return ev.Level.String()
	case "event":
		return ev.Name
	case "trace":
		return formatID(ev.TraceID)
	case "span":
		return formatID(ev.SpanID)
	case "parent":
		return formatID(ev.ParentID)
	}
	key := strings.TrimPrefix(groupBy, "kv:")
	raw, ok := ev.KV[key]
	if !ok {
		return "(missing)"
	}
	return formatAggValue(raw)
}

func formatAggValue(v any) string {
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
		return strconv.FormatFloat(float64(x), 'g', -1, 64)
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

func numericValue(v any) (float64, bool) {
	switch x := v.(type) {
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	case float64:
		return x, true
	case float32:
		return float64(x), true
	case int:
		return float64(x), true
	case int8:
		return float64(x), true
	case int16:
		return float64(x), true
	case int32:
		return float64(x), true
	case int64:
		return float64(x), true
	case uint:
		return float64(x), true
	case uint8:
		return float64(x), true
	case uint16:
		return float64(x), true
	case uint32:
		return float64(x), true
	case uint64:
		return float64(x), true
	case string:
		if f, err := strconv.ParseFloat(x, 64); err == nil {
			return f, true
		}
		if d, err := time.ParseDuration(x); err == nil {
			return float64(d), true
		}
	}
	return 0, false
}

func nearestRank(values []float64, percentile float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sort.Float64s(values)
	rank := int(math.Ceil(percentile * float64(len(values))))
	if rank < 1 {
		rank = 1
	}
	if rank > len(values) {
		rank = len(values)
	}
	return values[rank-1]
}

type aggAccumulator struct {
	res    aggResult
	sum    float64
	values []float64
}

func (a *aggAccumulator) add(mode, field string, ev tk.Event) {
	a.addKV(mode, field, ev.KV)
}

func (a *aggAccumulator) addKV(mode, field string, kv map[string]any) {
	a.res.Events++
	if mode == AggCount {
		a.res.Samples++
		a.sum++
		return
	}
	raw, ok := kv[field]
	if !ok {
		a.res.Skipped++
		return
	}
	v, ok := numericValue(raw)
	if !ok {
		a.res.Skipped++
		return
	}
	a.res.Samples++
	a.sum += v
	if mode == AggP95 {
		a.values = append(a.values, v)
	}
}

func (a *aggAccumulator) finish(mode string) {
	switch mode {
	case AggCount:
		a.res.Value = float64(a.res.Events)
	case AggSum:
		a.res.Value = a.sum
	case AggAvg:
		if a.res.Samples > 0 {
			a.res.Value = a.sum / float64(a.res.Samples)
		}
	case AggP95:
		a.res.Value = nearestRank(a.values, 0.95)
	}
}

func aggregateQuery(f tk.QueryFilter, mode, field, groupBy string, top int) ([]aggResult, error) {
	if mode == AggCount {
		field = ""
	}
	if groupBy == "" {
		acc := &aggAccumulator{res: aggResult{Agg: mode, Field: field}}
		err := tk.Scan(f, func(ev tk.Event) error {
			acc.add(mode, field, ev)
			return nil
		})
		acc.finish(mode)
		return []aggResult{acc.res}, err
	}

	groups := make(map[string]*aggAccumulator)
	err := tk.Scan(f, func(ev tk.Event) error {
		key := groupKey(ev, groupBy)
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
		acc.add(mode, field, ev)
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

func aggCSVRow(res aggResult) []string {
	return []string{
		res.Agg,
		res.Field,
		res.GroupBy,
		res.Group,
		strconv.FormatFloat(res.Value, 'f', -1, 64),
		strconv.FormatInt(res.Events, 10),
		strconv.FormatInt(res.Samples, 10),
		strconv.FormatInt(res.Skipped, 10),
	}
}

func aggLogfmt(res aggResult) string {
	value := strconv.FormatFloat(res.Value, 'f', -1, 64)
	parts := []string{"agg=" + res.Agg}
	if res.Field != "" {
		parts = append(parts, "field="+quoteIfAmbiguous(res.Field))
	}
	if res.GroupBy != "" {
		parts = append(parts,
			"group_by="+quoteIfAmbiguous(res.GroupBy),
			"group="+quoteIfAmbiguous(res.Group))
	}
	parts = append(parts,
		"value="+value,
		fmt.Sprintf("events=%d", res.Events),
		fmt.Sprintf("samples=%d", res.Samples),
		fmt.Sprintf("skipped=%d", res.Skipped),
	)
	return strings.Join(parts, " ")
}

func writeAggResults(w io.Writer, results []aggResult, format string) error {
	switch format {
	case FormatJSONArray:
		payload, err := json.Marshal(results)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(w, "%s\n", payload)
		return err
	case FormatCSV:
		cw := csv.NewWriter(w)
		if err := cw.Write(aggCSVHeader); err != nil {
			return err
		}
		for _, res := range results {
			if err := cw.Write(aggCSVRow(res)); err != nil {
				return err
			}
		}
		cw.Flush()
		return cw.Error()
	case FormatLogfmt:
		for _, res := range results {
			if _, err := fmt.Fprintln(w, aggLogfmt(res)); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("trace export: unknown format %q (want json-array|csv|logfmt)", format)
	}
}

func exportAgg(w io.Writer, p Plan) error {
	if w == nil {
		return errors.New("trace export: nil writer")
	}
	results, err := aggregateQuery(p.Filter, p.Agg, p.AggField, p.GroupBy, p.Top)
	if err != nil {
		return err
	}
	bw := newBufferedWriter(w)
	if err := writeAggResults(bw, results, p.Format); err != nil {
		return err
	}
	return bw.Flush()
}
