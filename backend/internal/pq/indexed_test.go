package pq

import (
	"cmp"
	"math/rand/v2"
	"slices"
	"testing"
)

// popAll empties the heap and returns the keys in Pop order.
func popAll(h *IndexedMinHeap[int64]) []int {
	var keys []int
	for h.Len() > 0 {
		key, _ := h.Pop()
		keys = append(keys, key)
	}
	return keys
}

func TestPopOrderWithTieBreakByKey(t *testing.T) {
	h := NewIndexedMinHeap[int64](6)
	h.Push(4, 10)
	h.Push(1, 5)
	h.Push(5, 10)
	h.Push(0, 20)
	h.Push(3, 5)
	h.Push(2, 10)

	got := popAll(h)
	want := []int{1, 3, 2, 4, 5, 0} // priority 5: keys 1,3; priority 10: keys 2,4,5; then 0
	if !slices.Equal(got, want) {
		t.Errorf("pop order = %v, want %v", got, want)
	}
}

func TestPopReturnsPriority(t *testing.T) {
	h := NewIndexedMinHeap[int64](3)
	h.Push(2, 42)
	key, prio := h.Pop()
	if key != 2 || prio != 42 {
		t.Errorf("Pop() = (%d, %d), want (2, 42)", key, prio)
	}
}

func TestUpdate(t *testing.T) {
	h := NewIndexedMinHeap[int64](4)
	h.Push(0, 10)
	h.Push(1, 20)
	h.Push(2, 30)
	h.Push(3, 40)

	h.Update(3, 5) // decrease: 3 becomes the minimum
	if key, prio := h.Peek(); key != 3 || prio != 5 {
		t.Errorf("after decrease Peek() = (%d, %d), want (3, 5)", key, prio)
	}
	h.Update(3, 25) // increase: 3 moves back between 1 and 2
	if got, want := popAll(h), []int{0, 1, 3, 2}; !slices.Equal(got, want) {
		t.Errorf("after increase pop order = %v, want %v", got, want)
	}
}

func TestContainsAndPriority(t *testing.T) {
	h := NewIndexedMinHeap[int64](3)
	h.Push(1, 7)

	if !h.Contains(1) || h.Contains(0) || h.Contains(-1) || h.Contains(3) {
		t.Error("Contains reports wrong membership")
	}
	if p, ok := h.Priority(1); !ok || p != 7 {
		t.Errorf("Priority(1) = (%d, %v), want (7, true)", p, ok)
	}
	h.Pop()
	if h.Contains(1) {
		t.Error("popped key must not be contained")
	}
	if _, ok := h.Priority(1); ok {
		t.Error("Priority of popped key must report false")
	}
	h.Push(1, 3) // a popped key can be pushed again
	if p, _ := h.Priority(1); p != 3 {
		t.Errorf("Priority after re-push = %d, want 3", p)
	}
}

func TestItemsIsSortedSnapshot(t *testing.T) {
	h := NewIndexedMinHeap[int64](5)
	h.Push(4, 1)
	h.Push(0, 3)
	h.Push(2, 1)
	h.Push(3, 2)

	want := []Item[int64]{{2, 1}, {4, 1}, {3, 2}, {0, 3}}
	if got := h.Items(); !slices.Equal(got, want) {
		t.Errorf("Items() = %v, want %v", got, want)
	}
	if h.Len() != 4 {
		t.Errorf("Items() modified the heap: Len = %d, want 4", h.Len())
	}
}

func TestClear(t *testing.T) {
	h := NewIndexedMinHeap[int64](3)
	h.Push(0, 1)
	h.Push(2, 2)
	h.Clear()

	if h.Len() != 0 || h.Contains(0) || h.Contains(2) {
		t.Fatal("Clear did not empty the heap")
	}
	h.Push(0, 5) // keys are free to be pushed again
	if key, _ := h.Pop(); key != 0 {
		t.Errorf("Pop after Clear = %d, want 0", key)
	}
}

func TestPanics(t *testing.T) {
	tests := map[string]func(h *IndexedMinHeap[int64]){
		"push duplicate":    func(h *IndexedMinHeap[int64]) { h.Push(0, 1); h.Push(0, 2) },
		"push negative key": func(h *IndexedMinHeap[int64]) { h.Push(-1, 1) },
		"push key too big":  func(h *IndexedMinHeap[int64]) { h.Push(2, 1) },
		"update missing":    func(h *IndexedMinHeap[int64]) { h.Update(1, 1) },
		"pop empty":         func(h *IndexedMinHeap[int64]) { h.Pop() },
		"peek empty":        func(h *IndexedMinHeap[int64]) { h.Peek() },
	}
	for name, fn := range tests {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			fn(NewIndexedMinHeap[int64](2))
		})
	}
}

// TestRandomOperations runs a long random sequence of operations and compares the heap with
// a straightforward reference model (a map of key -> priority).
func TestRandomOperations(t *testing.T) {
	const n = 50
	rng := rand.New(rand.NewPCG(1, 2))
	h := NewIndexedMinHeap[int64](n)
	model := map[int]int64{}

	// modelMin returns the item the heap should pop next.
	modelMin := func() Item[int64] {
		best := Item[int64]{Key: -1}
		for k, p := range model {
			if best.Key == -1 || cmp.Or(cmp.Compare(p, best.Priority), cmp.Compare(k, best.Key)) < 0 {
				best = Item[int64]{Key: k, Priority: p}
			}
		}
		return best
	}

	for step := 0; step < 20_000; step++ {
		key := rng.IntN(n)
		prio := rng.Int64N(100)
		switch op := rng.IntN(3); {
		case op == 0 && !h.Contains(key):
			h.Push(key, prio)
			model[key] = prio
		case op == 1 && h.Contains(key):
			h.Update(key, prio)
			model[key] = prio
		case op == 2 && h.Len() > 0:
			want := modelMin()
			gotKey, gotPrio := h.Pop()
			if gotKey != want.Key || gotPrio != want.Priority {
				t.Fatalf("step %d: Pop() = (%d, %d), want (%d, %d)", step, gotKey, gotPrio, want.Key, want.Priority)
			}
			delete(model, gotKey)
		}
		if h.Len() != len(model) {
			t.Fatalf("step %d: Len() = %d, want %d", step, h.Len(), len(model))
		}
	}
}

func TestWorksWithOtherPriorityTypes(t *testing.T) {
	h := NewIndexedMinHeap[float64](3)
	h.Push(0, 2.5)
	h.Push(1, 0.25)
	h.Push(2, 1.0)
	if key, _ := h.Pop(); key != 1 {
		t.Errorf("Pop() key = %d, want 1", key)
	}
}

func BenchmarkPushPop(b *testing.B) {
	const n = 10_000
	rng := rand.New(rand.NewPCG(1, 2))
	priorities := make([]int64, n)
	for i := range priorities {
		priorities[i] = rng.Int64N(1_000_000)
	}
	h := NewIndexedMinHeap[int64](n)
	b.ResetTimer()
	for range b.N {
		for key, p := range priorities {
			h.Push(key, p)
		}
		for h.Len() > 0 {
			h.Pop()
		}
	}
}
