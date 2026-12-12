// Package pq provides priority queues used by the routing algorithms and the simulator.
package pq

import (
	"cmp"
	"fmt"
	"slices"
)

// Item is a key together with its priority.
type Item[P cmp.Ordered] struct {
	Key      int
	Priority P
}

// IndexedMinHeap is a binary min-heap of keys from the range [0, n) – typically node indices
// of a graph. Each key is in the heap at most once and its priority can be changed in place
// (the "decrease-key" operation), which is what Dijkstra's algorithm does when it finds a
// shorter path to a node that is already waiting in the queue. Thanks to that the queue never
// holds stale duplicates, so its contents can be shown as-is in the algorithm visualisation.
//
// Ties between equal priorities are broken by the smaller key, which makes the Pop order
// fully deterministic.
//
// Complexity: Push, Pop and Update are O(log n); Contains, Priority, Peek and Len are O(1).
type IndexedMinHeap[P cmp.Ordered] struct {
	heap []int // heap-ordered keys
	pos  []int // pos[key] is the index of key in heap, or -1 if key is not in the heap
	prio []P   // prio[key] is the priority of key; meaningful only while key is in the heap
}

// NewIndexedMinHeap returns an empty heap for keys in [0, n).
func NewIndexedMinHeap[P cmp.Ordered](n int) *IndexedMinHeap[P] {
	h := &IndexedMinHeap[P]{
		heap: make([]int, 0, n),
		pos:  make([]int, n),
		prio: make([]P, n),
	}
	for i := range h.pos {
		h.pos[i] = -1
	}
	return h
}

// Len returns the number of keys in the heap.
func (h *IndexedMinHeap[P]) Len() int { return len(h.heap) }

// Contains reports whether key is in the heap.
func (h *IndexedMinHeap[P]) Contains(key int) bool {
	return key >= 0 && key < len(h.pos) && h.pos[key] >= 0
}

// Priority returns the priority of key and whether key is in the heap.
func (h *IndexedMinHeap[P]) Priority(key int) (P, bool) {
	if !h.Contains(key) {
		var zero P
		return zero, false
	}
	return h.prio[key], true
}

// Push inserts key with the given priority. It panics if key is out of range or already in
// the heap; use Update to change the priority of a key that is already queued.
func (h *IndexedMinHeap[P]) Push(key int, priority P) {
	if key < 0 || key >= len(h.pos) {
		panic(fmt.Sprintf("pq: key %d out of range [0, %d)", key, len(h.pos)))
	}
	if h.pos[key] >= 0 {
		panic(fmt.Sprintf("pq: key %d is already in the heap", key))
	}
	h.prio[key] = priority
	h.pos[key] = len(h.heap)
	h.heap = append(h.heap, key)
	h.up(len(h.heap) - 1)
}

// Update changes the priority of a key that is in the heap (decrease-key; increasing the
// priority works too). It panics if key is not in the heap.
func (h *IndexedMinHeap[P]) Update(key int, priority P) {
	if !h.Contains(key) {
		panic(fmt.Sprintf("pq: key %d is not in the heap", key))
	}
	old := h.prio[key]
	h.prio[key] = priority
	if priority < old {
		h.up(h.pos[key])
	} else {
		h.down(h.pos[key])
	}
}

// Peek returns the key with the smallest priority without removing it.
// It panics if the heap is empty.
func (h *IndexedMinHeap[P]) Peek() (key int, priority P) {
	if len(h.heap) == 0 {
		panic("pq: Peek on empty heap")
	}
	key = h.heap[0]
	return key, h.prio[key]
}

// Pop removes and returns the key with the smallest priority (the smallest key among equal
// priorities). It panics if the heap is empty.
func (h *IndexedMinHeap[P]) Pop() (key int, priority P) {
	if len(h.heap) == 0 {
		panic("pq: Pop on empty heap")
	}
	key = h.heap[0]
	last := len(h.heap) - 1
	h.swap(0, last)
	h.heap = h.heap[:last]
	h.pos[key] = -1
	if last > 0 {
		h.down(0)
	}
	return key, h.prio[key]
}

// Items returns a snapshot of the heap contents sorted in Pop order. The heap is not modified.
// Intended for visualisation, it costs O(n log n).
func (h *IndexedMinHeap[P]) Items() []Item[P] {
	items := make([]Item[P], len(h.heap))
	for i, key := range h.heap {
		items[i] = Item[P]{Key: key, Priority: h.prio[key]}
	}
	slices.SortFunc(items, func(a, b Item[P]) int {
		if c := cmp.Compare(a.Priority, b.Priority); c != 0 {
			return c
		}
		return cmp.Compare(a.Key, b.Key)
	})
	return items
}

// Clear removes all keys in O(Len) time, keeping the allocated memory. It lets the simulator
// reuse one heap for many shortest-path computations without allocating.
func (h *IndexedMinHeap[P]) Clear() {
	for _, key := range h.heap {
		h.pos[key] = -1
	}
	h.heap = h.heap[:0]
}

// less reports whether the element at heap index i must be popped before the one at j.
func (h *IndexedMinHeap[P]) less(i, j int) bool {
	a, b := h.heap[i], h.heap[j]
	if h.prio[a] != h.prio[b] {
		return h.prio[a] < h.prio[b]
	}
	return a < b
}

func (h *IndexedMinHeap[P]) swap(i, j int) {
	h.heap[i], h.heap[j] = h.heap[j], h.heap[i]
	h.pos[h.heap[i]] = i
	h.pos[h.heap[j]] = j
}

// up moves the element at index i towards the root until the heap property holds.
func (h *IndexedMinHeap[P]) up(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if !h.less(i, parent) {
			return
		}
		h.swap(i, parent)
		i = parent
	}
}

// down moves the element at index i towards the leaves until the heap property holds.
func (h *IndexedMinHeap[P]) down(i int) {
	n := len(h.heap)
	for {
		smallest := i
		if left := 2*i + 1; left < n && h.less(left, smallest) {
			smallest = left
		}
		if right := 2*i + 2; right < n && h.less(right, smallest) {
			smallest = right
		}
		if smallest == i {
			return
		}
		h.swap(i, smallest)
		i = smallest
	}
}
