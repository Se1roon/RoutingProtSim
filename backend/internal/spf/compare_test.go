package spf

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"routingprotsim/internal/topology"
)

// randomGraph builds a graph with n routers and m distinct random links with costs in
// [1, maxCost]. The graph does not have to be connected. Small maxCost produces many ties.
func randomGraph(tb testing.TB, rng *rand.Rand, n, m, maxCost int) *topology.Graph {
	tb.Helper()
	m = min(m, n*(n-1)/2)
	topo := topology.New("random")
	for id := 1; id <= n; id++ {
		topo.Routers = append(topo.Routers, topology.Router{ID: topology.RouterID(id)})
	}
	type pair struct{ a, b int }
	used := make(map[pair]bool, m)
	for len(topo.Links) < m {
		a, b := rng.IntN(n)+1, rng.IntN(n)+1
		if a == b {
			continue
		}
		p := pair{min(a, b), max(a, b)}
		if used[p] {
			continue
		}
		used[p] = true
		topo.Links = append(topo.Links, topology.Link{
			ID:            topology.LinkID(len(topo.Links) + 1),
			A:             topology.RouterID(a),
			B:             topology.RouterID(b),
			BandwidthKbps: 1000,
			Cost:          rng.IntN(maxCost) + 1,
		})
	}
	g, err := topology.NewGraph(topo)
	if err != nil {
		tb.Fatalf("NewGraph() error: %v", err)
	}
	return g
}

// bellmanFord computes shortest distances independently of Dijkstra, as the reference.
func bellmanFord(g *topology.Graph, source int) []int64 {
	n := g.NumRouters()
	dist := make([]int64, n)
	for v := range dist {
		dist[v] = Infinity
	}
	dist[source] = 0
	for range n - 1 {
		changed := false
		for u := range n {
			if dist[u] == Infinity {
				continue
			}
			for _, e := range g.Neighbors(u) {
				if alt := dist[u] + int64(e.Cost); alt < dist[e.To] {
					dist[e.To] = alt
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}
	return dist
}

// referenceParents applies the tie-breaking rule directly: the parent of v is the
// lowest-index neighbour u on some shortest path, i.e. with dist[u] + cost(u, v) == dist[v].
func referenceParents(g *topology.Graph, source int, dist []int64) (parent, parentLink []int) {
	n := g.NumRouters()
	parent = make([]int, n)
	parentLink = make([]int, n)
	for v := range n {
		parent[v], parentLink[v] = None, None
		if v == source || dist[v] == Infinity {
			continue
		}
		for _, e := range g.Neighbors(v) { // sorted by index, so the first match is the lowest
			if dist[e.To] != Infinity && dist[e.To]+int64(e.Cost) == dist[v] {
				parent[v], parentLink[v] = e.To, e.Link
				break
			}
		}
	}
	return parent, parentLink
}

// edgeBetween returns the edge from u to v.
func edgeBetween(g *topology.Graph, u, v int) (topology.Edge, bool) {
	for _, e := range g.Neighbors(u) {
		if e.To == v {
			return e, true
		}
	}
	return topology.Edge{}, false
}

// checkTree compares the result of Compute with the reference and checks the derived data.
func checkTree(t *testing.T, g *topology.Graph, source int) {
	t.Helper()
	tree := Compute(g, source)

	wantDist := bellmanFord(g, source)
	if !slices.Equal(tree.Dist, wantDist) {
		t.Fatalf("source %d: Dist = %v, Bellman-Ford = %v", source, tree.Dist, wantDist)
	}
	wantParent, wantParentLink := referenceParents(g, source, wantDist)
	if !slices.Equal(tree.Parent, wantParent) || !slices.Equal(tree.ParentLink, wantParentLink) {
		t.Fatalf("source %d: Parent = %v, ParentLink = %v, want %v, %v",
			source, tree.Parent, tree.ParentLink, wantParent, wantParentLink)
	}

	// Order: exactly the reachable routers, sorted by (distance, index).
	var wantOrder []int
	for v := range g.NumRouters() {
		if wantDist[v] != Infinity {
			wantOrder = append(wantOrder, v)
		}
	}
	slices.SortFunc(wantOrder, func(a, b int) int {
		return cmp.Or(cmp.Compare(wantDist[a], wantDist[b]), cmp.Compare(a, b))
	})
	if !slices.Equal(tree.Order, wantOrder) {
		t.Fatalf("source %d: Order = %v, want %v", source, tree.Order, wantOrder)
	}

	// Paths: consecutive routers are neighbours and the costs add up to the distance.
	for v := range g.NumRouters() {
		path := tree.Path(v)
		if wantDist[v] == Infinity {
			if path != nil {
				t.Fatalf("source %d: Path(%d) = %v for an unreachable router", source, v, path)
			}
			continue
		}
		var cost int64
		for i := 1; i < len(path); i++ {
			e, ok := edgeBetween(g, path[i-1], path[i])
			if !ok {
				t.Fatalf("source %d: Path(%d) = %v uses a missing link %d-%d", source, v, path, path[i-1], path[i])
			}
			cost += int64(e.Cost)
		}
		if path[0] != source || path[len(path)-1] != v || cost != wantDist[v] {
			t.Fatalf("source %d: Path(%d) = %v with cost %d, want cost %d", source, v, path, cost, wantDist[v])
		}
	}

	// Routing table: one route per reachable destination; the next hop is a neighbour of the
	// source on the shortest path, and going through it really costs the route's cost.
	routes := tree.RoutingTable()
	if len(routes) != len(wantOrder)-1 {
		t.Fatalf("source %d: %d routes, want %d", source, len(routes), len(wantOrder)-1)
	}
	for _, r := range routes {
		e, ok := edgeBetween(g, source, r.NextHop)
		if !ok || e.Link != r.Link {
			t.Fatalf("source %d: route %+v: next hop is not a neighbour via the given link", source, r)
		}
		if r.Cost != wantDist[r.Destination] || r.NextHop != tree.Path(r.Destination)[1] {
			t.Fatalf("source %d: route %+v inconsistent with distance %d and path %v",
				source, r, wantDist[r.Destination], tree.Path(r.Destination))
		}
		fromNextHop := bellmanFord(g, r.NextHop)
		if int64(e.Cost)+fromNextHop[r.Destination] != r.Cost {
			t.Fatalf("source %d: route %+v: link cost %d + distance from next hop %d != route cost",
				source, r, e.Cost, fromNextHop[r.Destination])
		}
	}

	// The step-by-step version must produce the same tree.
	if traced, _ := Trace(g, source); !reflect.DeepEqual(traced, tree) {
		t.Fatalf("source %d: Trace tree differs from Compute", source)
	}
}

func TestCompareWithBellmanFordOnRandomGraphs(t *testing.T) {
	rng := rand.New(rand.NewPCG(2026, 12))
	sizes := []int{1, 2, 3, 5, 10, 25, 60}
	densities := []float64{0.5, 1, 2, 4} // links per router
	maxCosts := []int{1, 3, 100}         // 1 = all ties, 100 = few ties

	graphs := 0
	for _, n := range sizes {
		for _, density := range densities {
			for _, maxCost := range maxCosts {
				for rep := range 3 {
					m := int(density * float64(n))
					g := randomGraph(t, rng, n, m, maxCost)
					name := fmt.Sprintf("n=%d/m=%d/maxCost=%d/rep=%d", n, m, maxCost, rep)
					t.Run(name, func(t *testing.T) {
						for source := range n {
							checkTree(t, g, source)
						}
					})
					graphs++
				}
			}
		}
	}
	t.Logf("checked %d random graphs", graphs)
}

func BenchmarkCompute(b *testing.B) {
	for _, n := range []int{100, 1000, 10_000} {
		b.Run(fmt.Sprintf("n=%d", n), func(b *testing.B) {
			g := randomGraph(b, rand.New(rand.NewPCG(1, 1)), n, 3*n, 100)
			b.ResetTimer()
			for i := range b.N {
				Compute(g, i%n)
			}
		})
	}
}

func BenchmarkTrace(b *testing.B) {
	g := randomGraph(b, rand.New(rand.NewPCG(1, 1)), 30, 60, 10)
	b.ResetTimer()
	for i := range b.N {
		Trace(g, i%30)
	}
}
