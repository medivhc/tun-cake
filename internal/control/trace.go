package control

import (
	"os"
	"path/filepath"

	"medivhc/tracekit"
)

const traceSegmentPattern = "tracekit-*.ndjson"

// TraceStatus is the read-only view of the tracekit ring and persistence
// counters exposed through `status` and /metrics. Every counter comes from
// tracekit.Stats(); SegmentFiles and SegmentBytes are derived from a read-only
// scan of tracekit-*.ndjson in the configured trace directory.
type TraceStatus struct {
	Capacity     int    `json:"capacity"`
	Emitted      uint64 `json:"emitted"`
	Dropped      uint64 `json:"dropped"`
	Truncated    uint64 `json:"truncated"`
	Written      uint64 `json:"written"`
	WriteErrors  uint64 `json:"write_errors"`
	Rejected     uint64 `json:"rejected"`
	RingLen      int    `json:"ring_len"`
	Segments     uint64 `json:"segments"`
	Persist      bool   `json:"persist"`
	Closed       bool   `json:"closed"`
	SegmentFiles int    `json:"segment_files"`
	SegmentBytes int64  `json:"segment_bytes"`
}

// TraceStatusFromStats maps tracekit.Stats() into the control-plane view. Disk
// fields are scanned only when persistence is enabled and dir is non-empty; a
// memory-only tracer or a failed scan reports zero files and zero bytes.
func TraceStatusFromStats(st tracekit.Stats, dir string) TraceStatus {
	out := TraceStatus{
		Capacity:    st.Capacity,
		Emitted:     st.Emitted,
		Dropped:     st.Dropped,
		Truncated:   st.Truncated,
		Written:     st.Written,
		WriteErrors: st.WriteErrors,
		Rejected:    st.Rejected,
		RingLen:     st.RingLen,
		Segments:    st.Segments,
		Persist:     st.Persist,
		Closed:      st.Closed,
	}
	if st.Persist && dir != "" {
		out.SegmentFiles, out.SegmentBytes = scanTraceSegments(dir)
	}
	return out
}

// scanTraceSegments counts tracekit NDJSON segments currently present in dir.
// It is read-only and never creates or modifies files. Any error leaves the
// result at zero so a slow or unreadable trace directory cannot block or fail
// snapshot publication.
func scanTraceSegments(dir string) (files int, bytes int64) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, 0
	}
	for _, entry := range entries {
		ok, err := filepath.Match(traceSegmentPattern, entry.Name())
		if err != nil || !ok {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		files++
		bytes += info.Size()
	}
	return files, bytes
}
