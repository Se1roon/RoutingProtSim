package topology

import (
	"cmp"
	"slices"
)

// Edge is one direction of a link as seen from a router: the neighbour it leads to, the link it
// belongs to and its routing cost. Every link appears as two edges, one in each direction.
type Edge struct {
	// To is the index of the neighbouring router.
	To int
	// Link is the index of the link.
	Link int
	// Cost is the effective routing cost of the link.
	Cost int
}

// Graph is a compact, read-only representation of a valid Topology used by the algorithms and
// the simulator.
//
// Routers and links are addressed by dense indices 0..n-1 instead of IDs, so per-router data can
// be kept in plain slices instead of maps. Router indices follow ascending RouterID order, which
// means "the lowest index" is the same as "the lowest router ID" when breaking ties. Neighbours of
// each router are sorted by index, so iterating over them is deterministic.
//
// The graph is built once and does not change; dynamic state such as failed links belongs to the
// component using it (e.g. the simulator).
type Graph struct {
	routers []Router // by router index, ascending ID
	links   []Link   // by link index, ascending ID

	routerIndex map[RouterID]int
	linkIndex   map[LinkID]int

	// Adjacency in compressed sparse row form: the edges of router i are
	// edges[offsets[i]:offsets[i+1]]. One contiguous array is much more cache- and GC-friendly
	// than a separate slice per router when the network has thousands of routers.
	offsets []int
	edges   []Edge
}

// NewGraph validates t and builds its graph. The graph holds its own copy of the data, so later
// changes to t do not affect it. If t is invalid, the error is a *ValidationError.
func NewGraph(t *Topology) (*Graph, error) {
	if err := t.Validate(); err != nil {
		return nil, err
	}

	g := &Graph{
		routers:     slices.Clone(t.Routers),
		links:       slices.Clone(t.Links),
		routerIndex: make(map[RouterID]int, len(t.Routers)),
		linkIndex:   make(map[LinkID]int, len(t.Links)),
	}
	slices.SortFunc(g.routers, func(a, b Router) int { return cmp.Compare(a.ID, b.ID) })
	slices.SortFunc(g.links, func(a, b Link) int { return cmp.Compare(a.ID, b.ID) })
	for i, r := range g.routers {
		g.routerIndex[r.ID] = i
	}
	for i, l := range g.links {
		g.linkIndex[l.ID] = i
	}

	// Count the degree of every router, turn the counts into offsets, then fill in the edges.
	n := len(g.routers)
	g.offsets = make([]int, n+1)
	for _, l := range g.links {
		g.offsets[g.routerIndex[l.A]+1]++
		g.offsets[g.routerIndex[l.B]+1]++
	}
	for i := 1; i <= n; i++ {
		g.offsets[i] += g.offsets[i-1]
	}
	g.edges = make([]Edge, 2*len(g.links))
	next := slices.Clone(g.offsets[:n]) // next free slot for each router
	for li, l := range g.links {
		a, b := g.routerIndex[l.A], g.routerIndex[l.B]
		cost := t.LinkCost(l)
		g.edges[next[a]] = Edge{To: b, Link: li, Cost: cost}
		next[a]++
		g.edges[next[b]] = Edge{To: a, Link: li, Cost: cost}
		next[b]++
	}
	for i := range n {
		slices.SortFunc(g.Neighbors(i), func(x, y Edge) int { return cmp.Compare(x.To, y.To) })
	}
	return g, nil
}

// NumRouters returns the number of routers.
func (g *Graph) NumRouters() int { return len(g.routers) }

// NumLinks returns the number of links.
func (g *Graph) NumLinks() int { return len(g.links) }

// Router returns the router with index i.
func (g *Graph) Router(i int) Router { return g.routers[i] }

// Link returns the link with index i.
func (g *Graph) Link(i int) Link { return g.links[i] }

// RouterIndex returns the index of the router with the given ID.
func (g *Graph) RouterIndex(id RouterID) (int, bool) {
	i, ok := g.routerIndex[id]
	return i, ok
}

// LinkIndex returns the index of the link with the given ID.
func (g *Graph) LinkIndex(id LinkID) (int, bool) {
	i, ok := g.linkIndex[id]
	return i, ok
}

// Neighbors returns the edges leaving router i, sorted by neighbour index.
// The returned slice is shared with the graph and must not be modified.
func (g *Graph) Neighbors(i int) []Edge {
	return g.edges[g.offsets[i]:g.offsets[i+1]]
}

// Degree returns the number of links of router i.
func (g *Graph) Degree(i int) int {
	return g.offsets[i+1] - g.offsets[i]
}

// IsConnected reports whether every router can reach every other router.
// Graphs with zero or one router are connected.
func (g *Graph) IsConnected() bool {
	n := g.NumRouters()
	if n <= 1 {
		return true
	}
	visited := make([]bool, n)
	visited[0] = true
	stack := []int{0}
	count := 1
	for len(stack) > 0 {
		u := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, e := range g.Neighbors(u) {
			if !visited[e.To] {
				visited[e.To] = true
				count++
				stack = append(stack, e.To)
			}
		}
	}
	return count == n
}
