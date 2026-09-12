package main

import "container/heap"

// MergeEntries merges per-source entry slices into one slice ordered by
// timestamp. Entries keep their per-source order and ties are broken by the
// position of the source on the command line.
func MergeEntries(groups [][]Entry) []Entry {
	total := 0
	for _, g := range groups {
		total += len(g)
	}
	h := &mergeHeap{groups: groups}
	for i, g := range groups {
		if len(g) > 0 {
			h.cursor = append(h.cursor, cursor{group: i})
		}
	}
	heap.Init(h)
	out := make([]Entry, 0, total)
	for h.Len() > 0 {
		top := h.cursor[0]
		out = append(out, h.groups[top.group][top.index])
		top.index++
		if top.index < len(h.groups[top.group]) {
			h.cursor[0] = top
			heap.Fix(h, 0)
			continue
		}
		heap.Pop(h)
	}
	return out
}

type cursor struct {
	group int
	index int
}

type mergeHeap struct {
	groups [][]Entry
	cursor []cursor
}

func (h *mergeHeap) Len() int { return len(h.cursor) }

func (h *mergeHeap) Less(i, j int) bool {
	a := h.groups[h.cursor[i].group][h.cursor[i].index]
	b := h.groups[h.cursor[j].group][h.cursor[j].index]
	if a.Time.Equal(b.Time) {
		return h.cursor[i].group < h.cursor[j].group
	}
	return a.Time.Before(b.Time)
}

func (h *mergeHeap) Swap(i, j int) { h.cursor[i], h.cursor[j] = h.cursor[j], h.cursor[i] }

func (h *mergeHeap) Push(x any) { h.cursor = append(h.cursor, x.(cursor)) }

func (h *mergeHeap) Pop() any {
	old := h.cursor
	n := len(old)
	item := old[n-1]
	h.cursor = old[:n-1]
	return item
}
