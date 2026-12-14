package topogen

import (
	"fmt"

	"routingprotsim/internal/topology"
)

// FullMesh generates n routers on a circle, each connected to every other one
// (n(n-1)/2 links). Requires n >= 2.
func FullMesh(n int, opts Options) (*topology.Topology, error) {
	if n < 2 {
		return nil, fmt.Errorf("full mesh needs at least 2 routers, got %d", n)
	}
	b, err := newBuilder(fmt.Sprintf("full-mesh-%d", n), opts)
	if err != nil {
		return nil, err
	}

	radius := circleRadius(n)
	ids := make([]topology.RouterID, n)
	for i := range n {
		ids[i] = b.addRouter(onCircle(i, n, radius))
	}
	for i := range n {
		for j := i + 1; j < n; j++ {
			b.addLink(ids[i], ids[j])
		}
	}
	return b.topo, nil
}
