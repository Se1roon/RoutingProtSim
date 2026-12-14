package topogen

import (
	"fmt"
	"math"

	"routingprotsim/internal/topology"
)

// Grid generates n routers in a 2D grid with ⌈√n⌉ columns, each connected to its right and lower
// neighbour. If n is not a multiple of the column count, the last row is partial. Requires n >= 2.
func Grid(n int, opts Options) (*topology.Topology, error) {
	if n < 2 {
		return nil, fmt.Errorf("grid needs at least 2 routers, got %d", n)
	}
	b, err := newBuilder(fmt.Sprintf("grid-%d", n), opts)
	if err != nil {
		return nil, err
	}

	cols := int(math.Ceil(math.Sqrt(float64(n))))
	ids := make([]topology.RouterID, n)
	for i := range n {
		row, col := i/cols, i%cols
		ids[i] = b.addRouter(margin+float64(col)*spacing, margin+float64(row)*spacing)
	}
	for i := range n {
		if right := i + 1; i%cols != cols-1 && right < n {
			b.addLink(ids[i], ids[right])
		}
		if down := i + cols; down < n {
			b.addLink(ids[i], ids[down])
		}
	}
	return b.topo, nil
}
