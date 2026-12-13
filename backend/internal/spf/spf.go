// Package spf implements the shortest path first (SPF) computation – Dijkstra's algorithm – on
// a topology.Graph.
//
// All routers and links are addressed by graph indices (see topology.Graph).
package spf

import (
	"fmt"
	"math"

	"routingprotsim/internal/pq"
	"routingprotsim/internal/topology"
)

// Infinity is the distance to routers that cannot be reached from the source.
const Infinity int64 = math.MaxInt64

// None marks a missing router or link index, e.g. the parent of the source.
const None = -1

// Tree is the shortest-path tree rooted at Source: for every router the cost of the shortest
// path from the source and the previous hop on that path.
//
// Tie-breaking: if several shortest paths lead to a router, its parent is the predecessor with
// the lowest index (i.e. the lowest router ID). The tree is therefore uniquely defined by the
// graph and does not depend on the order in which the algorithm happens to find the paths.
type Tree struct {
	Source int
	// Dist[v] is the cost of the shortest path from Source to v, or Infinity if v is unreachable.
	Dist []int64
	// Parent[v] is the router preceding v on the shortest path; None for the source and for
	// unreachable routers.
	Parent []int
	// ParentLink[v] is the link between Parent[v] and v; None where Parent[v] is None.
	ParentLink []int
	// Order lists the reachable routers in the order the algorithm finalized them: the source
	// first, then by non-decreasing distance.
	Order []int
}

// Reachable reports whether router v can be reached from the source.
func (t *Tree) Reachable(v int) bool {
	return t.Dist[v] != Infinity
}

func newTree(n, source int) *Tree {
	t := &Tree{
		Source:     source,
		Dist:       make([]int64, n),
		Parent:     make([]int, n),
		ParentLink: make([]int, n),
		Order:      make([]int, 0, n),
	}
	for v := range n {
		t.Dist[v] = Infinity
		t.Parent[v] = None
		t.ParentLink[v] = None
	}
	t.Dist[source] = 0
	return t
}

// Compute runs Dijkstra's algorithm from the router with index source and returns the
// shortest-path tree. It panics if source is not a valid router index.
//
// Complexity: O((V + E) log V)
func Compute(g *topology.Graph, source int) *Tree {
	n := g.NumRouters()
	if source < 0 || source >= n {
		panic(fmt.Sprintf("spf: source %d out of range [0, %d)", source, n))
	}

	t := newTree(n, source)
	settled := make([]bool, n) // routers whose distance is final
	queue := pq.NewIndexedMinHeap[int64](n)
	queue.Push(source, 0)

	for queue.Len() > 0 {
		u, du := queue.Pop()
		settled[u] = true
		t.Order = append(t.Order, u)

		for _, e := range g.Neighbors(u) {
			v := e.To
			if settled[v] {
				continue
			}
			alt := du + int64(e.Cost)
			switch {
			case alt < t.Dist[v]:
				// Shorter path found: v is either discovered for the first time or its
				// tentative distance decreases (decrease-key).
				if t.Dist[v] == Infinity {
					queue.Push(v, alt)
				} else {
					queue.Update(v, alt)
				}
				t.Dist[v] = alt
				t.Parent[v] = u
				t.ParentLink[v] = e.Link
			case alt == t.Dist[v] && u < t.Parent[v]:
				// Equal-cost path through a predecessor with a lower ID: it wins the tie.
				t.Parent[v] = u
				t.ParentLink[v] = e.Link
			}
		}
	}
	return t
}
