package spf

// Route is one entry of the source router's routing table.
type Route struct {
	Destination int
	// NextHop is the neighbour of the source that packets for Destination are sent to.
	NextHop int
	// Link is the outgoing link (interface) of the source towards NextHop.
	Link int
	// Cost is the total cost of the path to Destination.
	Cost int64
}

// RoutingTable returns a route to every reachable router other than the source, sorted by
// destination index.
func (t *Tree) RoutingTable() []Route {
	n := len(t.Dist)
	nextHop := make([]int, n)
	firstLink := make([]int, n)

	// A parent is always finalized before its children, so walking in Order lets every router
	// inherit the first hop of its parent in a single pass.
	for _, v := range t.Order[1:] { // Order[0] is the source
		if p := t.Parent[v]; p == t.Source {
			nextHop[v], firstLink[v] = v, t.ParentLink[v]
		} else {
			nextHop[v], firstLink[v] = nextHop[p], firstLink[p]
		}
	}

	routes := make([]Route, 0, len(t.Order)-1)
	for v := range n {
		if v == t.Source || !t.Reachable(v) {
			continue
		}
		routes = append(routes, Route{Destination: v, NextHop: nextHop[v], Link: firstLink[v], Cost: t.Dist[v]})
	}
	return routes
}

// Path returns the routers on the shortest path from the source to v, both included,
// or nil if v is unreachable.
func (t *Tree) Path(v int) []int {
	if !t.Reachable(v) {
		return nil
	}
	var path []int
	for u := v; u != None; u = t.Parent[u] {
		path = append(path, u)
	}
	// The walk went from v back to the source; reverse it.
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}
