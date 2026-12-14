package topogen

import (
	"fmt"

	"routingprotsim/internal/topology"
)

// Ring generates n routers connected in a cycle: R1-R2-...-Rn-R1. Requires n >= 3.
func Ring(n int, opts Options) (*topology.Topology, error) {
	if n < 3 {
		return nil, fmt.Errorf("ring needs at least 3 routers, got %d", n)
	}
	b, err := newBuilder(fmt.Sprintf("ring-%d", n), opts)
	if err != nil {
		return nil, err
	}

	radius := circleRadius(n)
	ids := make([]topology.RouterID, n)
	for i := range n {
		ids[i] = b.addRouter(onCircle(i, n, radius))
	}
	for i := range n {
		b.addLink(ids[i], ids[(i+1)%n])
	}
	return b.topo, nil
}
