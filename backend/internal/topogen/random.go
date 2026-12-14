package topogen

import (
	"fmt"
	"math"

	"routingprotsim/internal/topology"
)

// Random generates a connected random graph of n routers with the given average degree
// (number of links per router), placed on a circle.
//
// It first builds a random spanning tree, which guarantees connectivity, then adds random links
// until there are ⌈avgDegree·n/2⌉ links. The result always has at least the n-1 tree links.
// Requires n >= 2 and 0 <= avgDegree <= n-1.
func Random(n int, avgDegree float64, opts Options) (*topology.Topology, error) {
	if n < 2 {
		return nil, fmt.Errorf("random graph needs at least 2 routers, got %d", n)
	}
	if math.IsNaN(avgDegree) || avgDegree < 0 || avgDegree > float64(n-1) {
		return nil, fmt.Errorf("average degree must be in [0, %d] for %d routers, got %v", n-1, n, avgDegree)
	}
	b, err := newBuilder(fmt.Sprintf("random-%d", n), opts)
	if err != nil {
		return nil, err
	}

	radius := circleRadius(n)
	ids := make([]topology.RouterID, n)
	for i := range n {
		ids[i] = b.addRouter(onCircle(i, n, radius))
	}

	// Spanning tree: routers join in random order, each linking to a random router that has
	// already joined.
	order := b.rng.Perm(n)
	for i := 1; i < n; i++ {
		b.addLink(ids[order[i]], ids[order[b.rng.IntN(i)]])
	}

	maxLinks := n * (n - 1) / 2
	target := min(maxLinks, max(n-1, int(math.Ceil(avgDegree*float64(n)/2))))
	if target > maxLinks/2 {
		// Dense graph: random pairs would mostly hit existing links, so pick from the free ones.
		var free [][2]topology.RouterID
		for i := range n {
			for j := i + 1; j < n; j++ {
				if !b.hasLink(ids[i], ids[j]) {
					free = append(free, [2]topology.RouterID{ids[i], ids[j]})
				}
			}
		}
		b.rng.Shuffle(len(free), func(i, j int) { free[i], free[j] = free[j], free[i] })
		for _, p := range free[:target-len(b.topo.Links)] {
			b.addLink(p[0], p[1])
		}
	} else {
		for len(b.topo.Links) < target {
			b.addLink(ids[b.rng.IntN(n)], ids[b.rng.IntN(n)])
		}
	}
	return b.topo, nil
}
