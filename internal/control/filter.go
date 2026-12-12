package control

import (
	"fmt"
	"sort"
	"strings"

	"github.com/medivhc/tun-cake/internal/stats"
)

// SelectFlows applies a filter, sort order and row limit to a published
// connection table. It never mutates the input slice.
func SelectFlows(flows []stats.FlowSnapshot, filter FlowFilter, sortKey string, limit int) (FlowResult, error) {
	if filter.Tin < -1 {
		return FlowResult{}, fmt.Errorf("control: invalid tin %d", filter.Tin)
	}
	sortKey = strings.ToLower(strings.TrimSpace(sortKey))
	if sortKey == "" {
		sortKey = SortTin
	}
	if !ValidSortKey(sortKey) {
		return FlowResult{}, fmt.Errorf("control: unknown sort key %q (want %s)", sortKey, strings.Join(SortKeys(), "|"))
	}

	rows := make([]stats.FlowSnapshot, 0, len(flows))
	for _, f := range flows {
		if filter.Tin >= 0 && int(f.Tin) != filter.Tin {
			continue
		}
		if filter.Hash != nil && f.Hash != *filter.Hash {
			continue
		}
		if filter.State != "" && !strings.EqualFold(filter.State, f.State) {
			continue
		}
		if filter.ActiveOnly && !f.Active {
			continue
		}
		if filter.MinQLen > 0 && f.QLen < filter.MinQLen {
			continue
		}
		rows = append(rows, f)
	}
	sortFlows(rows, sortKey)

	total := len(rows)
	if limit > 0 && len(rows) > limit {
		rows = rows[:limit]
	}
	if rows == nil {
		rows = []stats.FlowSnapshot{}
	}
	return FlowResult{Total: total, Shown: len(rows), Flows: rows}, nil
}

// FlowStates returns the scheduler states accepted by flows -state, in
// display order.
func FlowStates() []string {
	return []string{"idle", "sparse", "sparse_wait", "bulk", "decaying"}
}

// ValidFlowState reports whether state is a known scheduler state. The match
// is case-insensitive, mirroring SelectFlows.
func ValidFlowState(state string) bool {
	state = strings.TrimSpace(state)
	for _, s := range FlowStates() {
		if strings.EqualFold(state, s) {
			return true
		}
	}
	return false
}

// SortKeys returns the accepted sort keys in display order.
func SortKeys() []string {
	return []string{SortTin, SortQLen, SortBacklog, SortDrops, SortBytes, SortIdle, SortHash}
}

// ValidSortKey reports whether key is accepted by SelectFlows.
func ValidSortKey(key string) bool {
	for _, k := range SortKeys() {
		if key == k {
			return true
		}
	}
	return false
}

func sortFlows(rows []stats.FlowSnapshot, key string) {
	// Every comparison ends with hash so the output is deterministic even when
	// counters tie (common right after startup).
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		tie := func() bool { return a.Hash < b.Hash }
		switch key {
		case SortQLen:
			if a.QLen != b.QLen {
				return a.QLen > b.QLen
			}
			if a.Backlog != b.Backlog {
				return a.Backlog > b.Backlog
			}
		case SortBacklog:
			if a.Backlog != b.Backlog {
				return a.Backlog > b.Backlog
			}
		case SortDrops:
			if a.Dropped != b.Dropped {
				return a.Dropped > b.Dropped
			}
		case SortBytes:
			if a.Bytes != b.Bytes {
				return a.Bytes > b.Bytes
			}
		case SortIdle:
			if a.IdleNS != b.IdleNS {
				return a.IdleNS > b.IdleNS
			}
		case SortHash:
			return a.Hash < b.Hash
		default: // SortTin
			if a.Tin != b.Tin {
				return a.Tin < b.Tin
			}
			if a.QLen != b.QLen {
				return a.QLen > b.QLen
			}
		}
		return tie()
	})
}
