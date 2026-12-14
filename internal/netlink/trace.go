package netlink

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// TraceSummary is the tracekit evidence found for one shared trace id.
type TraceSummary struct {
	Events int      `json:"events"`
	Names  []string `json:"names,omitempty"`
	Files  int      `json:"files"`
}

type traceLine struct {
	Trace string `json:"trace"`
	Event string `json:"event"`
}

// ScanTrace counts tracekit NDJSON events carrying traceID under dir.
//
// It accepts both "0x<hex>" (the wire format) and decimal ids so an operator
// can paste either form from tracekit query output. Files are scanned in sorted
// order; only .ndjson files are read so unrelated audit logs do not inflate the
// evidence.
func ScanTrace(dir, traceID string) (TraceSummary, error) {
	id, err := parseTraceID(traceID)
	if err != nil {
		return TraceSummary{}, err
	}
	if id == 0 {
		return TraceSummary{}, fmt.Errorf("netlink: trace id is required for trace evidence")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return TraceSummary{}, fmt.Errorf("netlink: trace dir %s: %w", dir, err)
	}
	if !info.IsDir() {
		return TraceSummary{}, fmt.Errorf("netlink: trace dir %s is not a directory", dir)
	}

	var files []string
	if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if strings.EqualFold(filepath.Ext(path), ".ndjson") {
			files = append(files, path)
		}
		return nil
	}); err != nil {
		return TraceSummary{}, fmt.Errorf("netlink: walk trace dir %s: %w", dir, err)
	}
	sort.Strings(files)

	summary := TraceSummary{Files: len(files)}
	seen := map[string]bool{}
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			return TraceSummary{}, fmt.Errorf("netlink: open trace file %s: %w", path, err)
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			var ev traceLine
			if err := json.Unmarshal([]byte(line), &ev); err != nil {
				continue // tolerate a partially written tail
			}
			if !traceIDMatches(ev.Trace, id) {
				continue
			}
			summary.Events++
			if ev.Event != "" && !seen[ev.Event] {
				seen[ev.Event] = true
				summary.Names = append(summary.Names, ev.Event)
			}
		}
		scanErr := sc.Err()
		closeErr := f.Close()
		if scanErr != nil {
			return TraceSummary{}, fmt.Errorf("netlink: scan trace file %s: %w", path, scanErr)
		}
		if closeErr != nil {
			return TraceSummary{}, fmt.Errorf("netlink: close trace file %s: %w", path, closeErr)
		}
	}
	sort.Strings(summary.Names)
	return summary, nil
}

func parseTraceID(s string) (uint64, error) {
	v := strings.TrimSpace(s)
	if v == "" {
		return 0, nil
	}
	if strings.HasPrefix(v, "0x") || strings.HasPrefix(v, "0X") {
		id, err := strconv.ParseUint(v[2:], 16, 64)
		if err != nil {
			return 0, fmt.Errorf("netlink: trace id %q: %w", s, err)
		}
		return id, nil
	}
	if id, err := strconv.ParseUint(v, 10, 64); err == nil {
		return id, nil
	}
	id, err := strconv.ParseUint(v, 16, 64)
	if err != nil {
		return 0, fmt.Errorf("netlink: trace id %q: want decimal or hex", s)
	}
	return id, nil
}

func traceIDMatches(wire string, want uint64) bool {
	id, err := parseTraceID(wire)
	return err == nil && id == want
}
