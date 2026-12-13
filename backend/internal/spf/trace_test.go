package spf

import (
	"reflect"
	"slices"
	"testing"

	"routingprotsim/internal/pq"
)

type queue = []pq.Item[int64]

func item(key int, priority int64) pq.Item[int64] {
	return pq.Item[int64]{Key: key, Priority: priority}
}

func TestTraceStepsTriangle(t *testing.T) {
	// R1-R2 (1), R1-R3 (4), R2-R3 (2). R3 is discovered via R1 at 4, then improved via R2 to 3.
	g := newGraph(t, 3, [3]int{1, 2, 1}, [3]int{1, 3, 4}, [3]int{2, 3, 2})
	_, steps := Trace(g, 0)

	inf := Infinity
	want := []Step{
		{Kind: StepStart, Router: 0, Neighbor: None, Link: None, Queue: queue{item(0, 0)}},
		{Kind: StepSelect, Router: 0, Neighbor: None, Link: None, Distance: 0, Queue: queue{}},
		{Kind: StepDiscover, Router: 0, Neighbor: 1, Link: 0, Distance: 1, PreviousDistance: inf, PreviousParent: None, Queue: queue{item(1, 1)}},
		{Kind: StepDiscover, Router: 0, Neighbor: 2, Link: 1, Distance: 4, PreviousDistance: inf, PreviousParent: None, Queue: queue{item(1, 1), item(2, 4)}},
		{Kind: StepSelect, Router: 1, Neighbor: None, Link: None, Distance: 1, Queue: queue{item(2, 4)}},
		{Kind: StepSkip, Router: 1, Neighbor: 0, Link: 0, Distance: 2, PreviousDistance: 0, PreviousParent: None, Queue: queue{item(2, 4)}},
		{Kind: StepDecrease, Router: 1, Neighbor: 2, Link: 2, Distance: 3, PreviousDistance: 4, PreviousParent: 0, Queue: queue{item(2, 3)}},
		{Kind: StepSelect, Router: 2, Neighbor: None, Link: None, Distance: 3, Queue: queue{}},
		{Kind: StepSkip, Router: 2, Neighbor: 0, Link: 1, Distance: 7, PreviousDistance: 0, PreviousParent: None, Queue: queue{}},
		{Kind: StepSkip, Router: 2, Neighbor: 1, Link: 2, Distance: 5, PreviousDistance: 1, PreviousParent: 0, Queue: queue{}},
		{Kind: StepDone, Router: None, Neighbor: None, Link: None, Queue: queue{}},
	}
	if len(steps) != len(want) {
		t.Fatalf("got %d steps, want %d:\n%+v", len(steps), len(want), steps)
	}
	for i := range want {
		if !reflect.DeepEqual(steps[i], want[i]) {
			t.Errorf("step %d:\n got  %+v\n want %+v", i, steps[i], want[i])
		}
	}
}

func TestTraceTieAndNoImproveSteps(t *testing.T) {
	findStep := func(steps []Step, kind StepKind) (Step, bool) {
		for _, s := range steps {
			if s.Kind == kind {
				return s, true
			}
		}
		return Step{}, false
	}

	t.Run("tie-win", func(t *testing.T) {
		// R4 is reached via R3 first (1+2), then via R2 (2+1) which has a lower ID.
		g := newGraph(t, 4, [3]int{1, 3, 1}, [3]int{3, 4, 2}, [3]int{1, 2, 2}, [3]int{2, 4, 1})
		_, steps := Trace(g, 0)
		s, ok := findStep(steps, StepTieWin)
		want := Step{Kind: StepTieWin, Router: 1, Neighbor: 3, Link: 3, Distance: 3, PreviousDistance: 3, PreviousParent: 2, Queue: queue{item(3, 3)}}
		if !ok || !reflect.DeepEqual(s, want) {
			t.Errorf("tie-win step = %+v (found %v), want %+v", s, ok, want)
		}
	})

	t.Run("tie-lose", func(t *testing.T) {
		// Square with unit costs: R4 via R2 first, then via R3 (higher ID) loses the tie.
		g := newGraph(t, 4, [3]int{1, 2, 1}, [3]int{1, 3, 1}, [3]int{2, 4, 1}, [3]int{3, 4, 1})
		_, steps := Trace(g, 0)
		s, ok := findStep(steps, StepTieLose)
		if !ok || s.Router != 2 || s.Neighbor != 3 || s.PreviousParent != 1 {
			t.Errorf("tie-lose step = %+v (found %v), want R3 -> R4 with parent R2 kept", s, ok)
		}
	})

	t.Run("no-improve", func(t *testing.T) {
		// Textbook graph: after R2 (7) is selected, R2 -> R3 gives 17 > 9.
		_, steps := Trace(textbookGraph(t), 0)
		s, ok := findStep(steps, StepNoImprove)
		if !ok || s.Router != 1 || s.Neighbor != 2 || s.Distance != 17 || s.PreviousDistance != 9 {
			t.Errorf("first no-improve step = %+v (found %v), want R2 -> R3: 17 vs 9", s, ok)
		}
	})
}

// replay rebuilds the algorithm state from the steps the way the visualisation will.
func replay(n int, steps []Step) (dist []int64, parent, parentLink, order []int) {
	dist = make([]int64, n)
	parent = make([]int, n)
	parentLink = make([]int, n)
	for v := range n {
		dist[v], parent[v], parentLink[v] = Infinity, None, None
	}
	for _, s := range steps {
		switch s.Kind {
		case StepStart:
			dist[s.Router] = 0
		case StepSelect:
			order = append(order, s.Router)
		case StepDiscover, StepDecrease, StepTieWin:
			dist[s.Neighbor] = s.Distance
			parent[s.Neighbor] = s.Router
			parentLink[s.Neighbor] = s.Link
		}
	}
	return dist, parent, parentLink, order
}

func TestTraceReplayMatchesCompute(t *testing.T) {
	g := textbookGraph(t)
	for source := range g.NumRouters() {
		want := Compute(g, source)
		tree, steps := Trace(g, source)

		if !reflect.DeepEqual(tree, want) {
			t.Errorf("source %d: Trace tree differs from Compute:\n got  %+v\n want %+v", source, tree, want)
		}
		dist, parent, parentLink, order := replay(g.NumRouters(), steps)
		if !slices.Equal(dist, want.Dist) || !slices.Equal(parent, want.Parent) ||
			!slices.Equal(parentLink, want.ParentLink) || !slices.Equal(order, want.Order) {
			t.Errorf("source %d: replayed state differs from Compute", source)
		}
		if last := steps[len(steps)-1]; last.Kind != StepDone || len(last.Queue) != 0 {
			t.Errorf("source %d: last step = %+v, want done with empty queue", source, last)
		}
	}
}

func TestTraceUnreachableRoutersNeverAppear(t *testing.T) {
	// R1 - R2   R3 - R4
	g := newGraph(t, 4, [3]int{1, 2, 1}, [3]int{3, 4, 1})
	_, steps := Trace(g, 0)
	for _, s := range steps {
		if s.Router >= 2 || s.Neighbor >= 2 {
			t.Errorf("step %+v involves a router outside the source's component", s)
		}
	}
}
