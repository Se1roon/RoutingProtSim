package spf

import (
	"slices"
	"testing"

	"routingprotsim/internal/topology"
)

// newGraph builds a graph with routers of IDs 1..routers and the given links {a, b, cost}.
// Link i gets ID i+1. Because indices follow ID order, router ID k has index k-1 and link ID k
// has index k-1 – the tests below rely on that.
func newGraph(t *testing.T, routers int, links ...[3]int) *topology.Graph {
	t.Helper()
	topo := topology.New("test")
	for id := 1; id <= routers; id++ {
		topo.Routers = append(topo.Routers, topology.Router{ID: topology.RouterID(id)})
	}
	for i, l := range links {
		topo.Links = append(topo.Links, topology.Link{
			ID:            topology.LinkID(i + 1),
			A:             topology.RouterID(l[0]),
			B:             topology.RouterID(l[1]),
			BandwidthKbps: 1000,
			Cost:          l[2],
		})
	}
	g, err := topology.NewGraph(topo)
	if err != nil {
		t.Fatalf("NewGraph() error: %v", err)
	}
	return g
}

// textbookGraph is the classic 6-router example:
//
//	     R2 ────15──── R4
//	    /  \          /  \
//	   7    10      11    6
//	  /      \      /      \
//	R1 ───9─── R3 ─┘        R5
//	  \          \          /
//	   14         2        9
//	    \          \      /
//	     └───────── R6 ──┘
func textbookGraph(t *testing.T) *topology.Graph {
	return newGraph(t, 6,
		[3]int{1, 2, 7},  // link 1 (index 0)
		[3]int{1, 3, 9},  // link 2 (index 1)
		[3]int{1, 6, 14}, // link 3 (index 2)
		[3]int{2, 3, 10}, // link 4 (index 3)
		[3]int{2, 4, 15}, // link 5 (index 4)
		[3]int{3, 4, 11}, // link 6 (index 5)
		[3]int{3, 6, 2},  // link 7 (index 6)
		[3]int{4, 5, 6},  // link 8 (index 7)
		[3]int{5, 6, 9},  // link 9 (index 8)
	)
}

func TestComputeTextbookExample(t *testing.T) {
	tree := Compute(textbookGraph(t), 0) // from R1

	// Slices are indexed by router index: [R1, R2, R3, R4, R5, R6].
	wantDist := []int64{0, 7, 9, 20, 20, 11}
	wantParent := []int{None, 0, 0, 2, 5, 2}     // R4 via R3 (9+11), R5 via R6 (11+9)
	wantParentLink := []int{None, 0, 1, 5, 8, 6} // links 1, 2, 6, 9, 7
	wantOrder := []int{0, 1, 2, 5, 3, 4}         // R4 and R5 tie at 20: lower index first

	if !slices.Equal(tree.Dist, wantDist) {
		t.Errorf("Dist = %v, want %v", tree.Dist, wantDist)
	}
	if !slices.Equal(tree.Parent, wantParent) {
		t.Errorf("Parent = %v, want %v", tree.Parent, wantParent)
	}
	if !slices.Equal(tree.ParentLink, wantParentLink) {
		t.Errorf("ParentLink = %v, want %v", tree.ParentLink, wantParentLink)
	}
	if !slices.Equal(tree.Order, wantOrder) {
		t.Errorf("Order = %v, want %v", tree.Order, wantOrder)
	}
	if tree.Source != 0 {
		t.Errorf("Source = %d, want 0", tree.Source)
	}
}

func TestComputeFromOtherSource(t *testing.T) {
	tree := Compute(textbookGraph(t), 4) // from R5

	wantDist := []int64{20, 21, 11, 6, 0, 9}
	if !slices.Equal(tree.Dist, wantDist) {
		t.Errorf("Dist = %v, want %v", tree.Dist, wantDist)
	}
}

func TestComputeUnreachable(t *testing.T) {
	// R1 - R2   R3 (isolated)   R4 - R5
	g := newGraph(t, 5, [3]int{1, 2, 3}, [3]int{4, 5, 1})
	tree := Compute(g, 0)

	for _, v := range []int{2, 3, 4} {
		if tree.Reachable(v) || tree.Dist[v] != Infinity || tree.Parent[v] != None || tree.ParentLink[v] != None {
			t.Errorf("router index %d: Dist=%d Parent=%d ParentLink=%d, want unreachable",
				v, tree.Dist[v], tree.Parent[v], tree.ParentLink[v])
		}
	}
	if !tree.Reachable(1) || tree.Dist[1] != 3 {
		t.Errorf("router index 1: Dist = %d, want 3", tree.Dist[1])
	}
	if want := []int{0, 1}; !slices.Equal(tree.Order, want) {
		t.Errorf("Order = %v, want %v (only reachable routers)", tree.Order, want)
	}
}

func TestComputeSingleRouter(t *testing.T) {
	tree := Compute(newGraph(t, 1), 0)
	if !slices.Equal(tree.Dist, []int64{0}) || !slices.Equal(tree.Order, []int{0}) {
		t.Errorf("Dist = %v, Order = %v, want [0], [0]", tree.Dist, tree.Order)
	}
}

func TestComputeTieBreakLowestPredecessor(t *testing.T) {
	t.Run("equal paths found in ID order", func(t *testing.T) {
		// Square: R1-R2-R4 and R1-R3-R4, all costs 1. R4 must be reached via R2.
		g := newGraph(t, 4, [3]int{1, 2, 1}, [3]int{1, 3, 1}, [3]int{2, 4, 1}, [3]int{3, 4, 1})
		tree := Compute(g, 0)
		if tree.Parent[3] != 1 || tree.ParentLink[3] != 2 {
			t.Errorf("R4: Parent=%d ParentLink=%d, want 1 (R2), 2 (link 3)", tree.Parent[3], tree.ParentLink[3])
		}
	})

	t.Run("lower-ID predecessor found later", func(t *testing.T) {
		// R1-R3 (1), R3-R4 (2): R4 at distance 3 via R3, found first because R3 is closer.
		// R1-R2 (2), R2-R4 (1): R4 at distance 3 via R2, found later, but R2 has a lower ID
		// and must replace R3 as the parent.
		g := newGraph(t, 4, [3]int{1, 3, 1}, [3]int{3, 4, 2}, [3]int{1, 2, 2}, [3]int{2, 4, 1})
		tree := Compute(g, 0)
		if tree.Dist[3] != 3 {
			t.Fatalf("R4: Dist = %d, want 3", tree.Dist[3])
		}
		if tree.Parent[3] != 1 || tree.ParentLink[3] != 3 {
			t.Errorf("R4: Parent=%d ParentLink=%d, want 1 (R2), 3 (link 4)", tree.Parent[3], tree.ParentLink[3])
		}
	})
}

func TestComputeUsesEffectiveCost(t *testing.T) {
	// R1-R2 directly with auto cost (1 Mbps -> 100), or via R3 with manual costs 10 + 10.
	topo := topology.New("auto cost")
	topo.Routers = []topology.Router{{ID: 1}, {ID: 2}, {ID: 3}}
	topo.Links = []topology.Link{
		{ID: 1, A: 1, B: 2, BandwidthKbps: 1000, Cost: topology.AutoCost},
		{ID: 2, A: 1, B: 3, BandwidthKbps: 1000, Cost: 10},
		{ID: 3, A: 3, B: 2, BandwidthKbps: 1000, Cost: 10},
	}
	g, err := topology.NewGraph(topo)
	if err != nil {
		t.Fatal(err)
	}
	tree := Compute(g, 0)
	if tree.Dist[1] != 20 || tree.Parent[1] != 2 {
		t.Errorf("R2: Dist=%d Parent=%d, want 20 via R3", tree.Dist[1], tree.Parent[1])
	}
}

func TestComputePanicsOnInvalidSource(t *testing.T) {
	g := newGraph(t, 2, [3]int{1, 2, 1})
	for _, source := range []int{-1, 2} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Compute(source=%d) did not panic", source)
				}
			}()
			Compute(g, source)
		}()
	}
}
