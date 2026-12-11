// Package overflow implements CAKE's per-flow backlog heap, which drops from
// the longest queue when the buffer limit is exceeded (design §5.5).
//
// W-02 provides a simple max-heap; W-12/W-13 add the overflow_timeout batching
// and the exact NET_XMIT_CN bookkeeping.
package overflow

import (
	"github.com/medivhc/tun-cake/internal/flowset"
	"github.com/medivhc/tun-cake/internal/pkt"
)

// Entry identifies a flow inside the heap.
type Entry struct {
	Tin  uint8
	Flow int
}

// Heap is a max-heap keyed by Tin.Backlogs[Flow].
type Heap struct {
	entries []Entry
	tins    []*flowset.Tin
}

// Start builds the heap for all tins. Existing entries are discarded.
func (h *Heap) Start(tins []*flowset.Tin) {
	h.tins = tins
	h.entries = h.entries[:0]
	for ti, t := range tins {
		if t == nil {
			continue
		}
		for fi := range t.Flows {
			h.entries = append(h.entries, Entry{Tin: uint8(ti), Flow: fi})
		}
	}
	for i := len(h.entries)/2 - 1; i >= 0; i-- {
		h.siftDown(i)
	}
}

// Fix restores the heap property after one flow's backlog changed. The simple
// implementation sifts up then down; W-13 can keep an index map if profiling
// shows it matters.
func (h *Heap) Fix(tin uint8, flow int) {
	i := h.indexOf(tin, flow)
	if i < 0 {
		return
	}
	h.siftUp(i)
	h.siftDown(h.indexOf(tin, flow))
}

// FixUp restores the heap after a backlog increase.
func (h *Heap) FixUp(tin uint8, flow int) {
	if i := h.indexOf(tin, flow); i >= 0 {
		h.siftUp(i)
	}
}

// DropLongest removes one packet from the flow with the largest backlog and
// returns it, or nil if the heap is empty.
func (h *Heap) DropLongest(tins []*flowset.Tin) (tin uint8, flow int, dropped *pkt.Buffer) {
	if len(h.entries) == 0 {
		h.tins = tins
		return 0, 0, nil
	}
	if h.tins == nil {
		h.tins = tins
	}
	for len(h.entries) > 0 {
		e := h.entries[0]
		t := h.tins[e.Tin]
		if t == nil {
			h.removeRoot()
			continue
		}
		f := &t.Flows[e.Flow]
		b := t.DequeueHead(f)
		if b == nil {
			h.removeRoot()
			continue
		}
		f.Dropped++
		h.siftDown(0)
		return e.Tin, e.Flow, b
	}
	return 0, 0, nil
}

// Len returns the number of tracked flows.
func (h *Heap) Len() int { return len(h.entries) }

func (h *Heap) backlog(e Entry) int {
	if int(e.Tin) >= len(h.tins) || h.tins[e.Tin] == nil {
		return 0
	}
	if e.Flow < 0 || e.Flow >= len(h.tins[e.Tin].Backlogs) {
		return 0
	}
	return h.tins[e.Tin].Backlogs[e.Flow]
}

func (h *Heap) indexOf(tin uint8, flow int) int {
	for i, e := range h.entries {
		if e.Tin == tin && e.Flow == flow {
			return i
		}
	}
	return -1
}

func (h *Heap) removeRoot() {
	n := len(h.entries) - 1
	h.entries[0] = h.entries[n]
	h.entries = h.entries[:n]
	if n > 0 {
		h.siftDown(0)
	}
}

func (h *Heap) siftUp(i int) {
	for i > 0 {
		p := (i - 1) / 2
		if h.backlog(h.entries[p]) >= h.backlog(h.entries[i]) {
			return
		}
		h.entries[p], h.entries[i] = h.entries[i], h.entries[p]
		i = p
	}
}

func (h *Heap) siftDown(i int) {
	n := len(h.entries)
	for {
		l, r, largest := 2*i+1, 2*i+2, i
		if l < n && h.backlog(h.entries[l]) > h.backlog(h.entries[largest]) {
			largest = l
		}
		if r < n && h.backlog(h.entries[r]) > h.backlog(h.entries[largest]) {
			largest = r
		}
		if largest == i {
			return
		}
		h.entries[i], h.entries[largest] = h.entries[largest], h.entries[i]
		i = largest
	}
}
