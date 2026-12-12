// Package overflow implements CAKE's per-flow backlog heap, which drops from
// the longest queue when the buffer limit is exceeded (design §5.5).
//
// The heap keeps only flows with a non-zero backlog and an index table for
// O(1) lookup, so the engine can keep it in sync on every enqueue/dequeue
// without scanning all 1024×MaxTins slots. This is the simplified maintenance
// strategy the design allows: the interface stays O(log N) and the exact
// cake_get_flow_quantum/overflow semantics are preserved.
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

// Heap is a max-heap keyed by flow backlog.
type Heap struct {
	entries []Entry
	tins    []*flowset.Tin
	pos     []int32 // tin*Queues+flow -> heap index, or -1
}

const absent = -1

// Start rebuilds the heap for all tins. Existing entries are discarded and
// only flows that already have a backlog are inserted.
func (h *Heap) Start(tins []*flowset.Tin) {
	h.tins = tins
	h.entries = h.entries[:0]
	n := len(tins) * flowset.Queues
	if cap(h.pos) < n {
		h.pos = make([]int32, n)
	} else {
		h.pos = h.pos[:n]
	}
	for i := range h.pos {
		h.pos[i] = absent
	}
	for ti, t := range tins {
		if t == nil {
			continue
		}
		for fi := range t.Flows {
			if t.Flows[fi].Backlog > 0 {
				h.push(Entry{Tin: uint8(ti), Flow: fi})
			}
		}
	}
	for i := len(h.entries)/2 - 1; i >= 0; i-- {
		h.siftDown(i)
	}
}

// Len returns the number of tracked (non-empty) flows.
func (h *Heap) Len() int { return len(h.entries) }

// Longest returns the flow with the largest backlog without removing it.
func (h *Heap) Longest() (uint8, int, bool) {
	if len(h.entries) == 0 {
		return 0, 0, false
	}
	e := h.entries[0]
	return e.Tin, e.Flow, true
}

// Update synchronises one flow after its backlog changed. It inserts the flow
// when it becomes non-empty, removes it when it drains, and re-heapifies it
// otherwise. O(1) lookup plus O(log N) sift.
func (h *Heap) Update(tin uint8, flow int) {
	if int(tin) >= len(h.tins) || h.tins[tin] == nil {
		return
	}
	key := heapKey(tin, flow)
	if key < 0 || key >= len(h.pos) || flow < 0 || flow >= flowset.Queues {
		return
	}
	backlog := h.tins[tin].Flows[flow].Backlog
	i := h.pos[key]
	if backlog <= 0 {
		if i != absent {
			h.removeAt(int(i))
		}
		return
	}
	if i == absent {
		h.push(Entry{Tin: tin, Flow: flow})
		return
	}
	h.fix(int(i))
}

// Remove drops a flow from the heap if present.
func (h *Heap) Remove(tin uint8, flow int) {
	key := heapKey(tin, flow)
	if key < 0 || key >= len(h.pos) {
		return
	}
	if i := h.pos[key]; i != absent {
		h.removeAt(int(i))
	}
}

// Fix restores the heap invariant after a backlog change.
func (h *Heap) Fix(tin uint8, flow int) { h.Update(tin, flow) }

// FixUp restores the heap after a backlog increase.
func (h *Heap) FixUp(tin uint8, flow int) { h.Update(tin, flow) }

// DropLongest removes one packet from the flow with the largest backlog and
// returns it, or nil if the heap is empty. The heap stays in sync: the caller
// should still account the drop (stats, Cobalt state, trace).
func (h *Heap) DropLongest(tins []*flowset.Tin) (tin uint8, flow int, dropped *pkt.Buffer) {
	if tins != nil && h.tins == nil {
		h.Start(tins)
	}
	if tins != nil && len(tins) != len(h.tins) {
		h.Start(tins)
	}
	for len(h.entries) > 0 {
		e := h.entries[0]
		t := h.tins[e.Tin]
		if t == nil {
			h.removeAt(0)
			continue
		}
		f := &t.Flows[e.Flow]
		b := t.DequeueHead(f)
		if b == nil {
			h.removeAt(0)
			continue
		}
		f.Dropped++
		h.Update(e.Tin, e.Flow)
		return e.Tin, e.Flow, b
	}
	return 0, 0, nil
}

func heapKey(tin uint8, flow int) int {
	if flow < 0 || flow >= flowset.Queues {
		return -1
	}
	return int(tin)*flowset.Queues + flow
}

func (h *Heap) backlog(e Entry) int {
	if int(e.Tin) >= len(h.tins) || h.tins[e.Tin] == nil {
		return 0
	}
	if e.Flow < 0 || e.Flow >= len(h.tins[e.Tin].Flows) {
		return 0
	}
	return h.tins[e.Tin].Flows[e.Flow].Backlog
}

func (h *Heap) push(e Entry) {
	key := heapKey(e.Tin, e.Flow)
	if key < 0 || key >= len(h.pos) {
		return
	}
	h.pos[key] = int32(len(h.entries))
	h.entries = append(h.entries, e)
	h.siftUp(len(h.entries) - 1)
}

func (h *Heap) removeAt(i int) {
	if i < 0 || i >= len(h.entries) {
		return
	}
	e := h.entries[i]
	if key := heapKey(e.Tin, e.Flow); key >= 0 && key < len(h.pos) {
		h.pos[key] = absent
	}
	last := len(h.entries) - 1
	if i != last {
		h.entries[i] = h.entries[last]
		moved := h.entries[i]
		if key := heapKey(moved.Tin, moved.Flow); key >= 0 && key < len(h.pos) {
			h.pos[key] = int32(i)
		}
	}
	h.entries = h.entries[:last]
	if i < len(h.entries) {
		h.fix(i)
	}
}

func (h *Heap) fix(i int) {
	i = h.siftUp(i)
	h.siftDown(i)
}

func (h *Heap) siftUp(i int) int {
	for i > 0 {
		p := (i - 1) / 2
		if h.backlog(h.entries[p]) >= h.backlog(h.entries[i]) {
			return i
		}
		h.swap(p, i)
		i = p
	}
	return i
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
		h.swap(i, largest)
		i = largest
	}
}

func (h *Heap) swap(i, j int) {
	h.entries[i], h.entries[j] = h.entries[j], h.entries[i]
	a, b := h.entries[i], h.entries[j]
	if key := heapKey(a.Tin, a.Flow); key >= 0 && key < len(h.pos) {
		h.pos[key] = int32(i)
	}
	if key := heapKey(b.Tin, b.Flow); key >= 0 && key < len(h.pos) {
		h.pos[key] = int32(j)
	}
}
