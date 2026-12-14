package topogen

import (
	"fmt"
	"slices"

	"routingprotsim/internal/topology"
)

// BarabasiAlbert generates a scale-free graph of n routers with the Barabási–Albert preferential
// attachment model, placed on a circle. It starts with a full mesh of m+1 routers; every next
// router links to m distinct existing routers, each chosen with probability proportional to its
// degree. The result has a few highly connected hubs and many routers with few links.
// Requires m >= 1 and n > m.
func BarabasiAlbert(n, m int, opts Options) (*topology.Topology, error) {
	if m < 1 {
		return nil, fmt.Errorf("links per new router must be at least 1, got %d", m)
	}
	if n <= m {
		return nil, fmt.Errorf("Barabási–Albert graph with m=%d needs more than %d routers, got %d", m, m, n)
	}
	b, err := newBuilder(fmt.Sprintf("barabasi-albert-%d", n), opts)
	if err != nil {
		return nil, err
	}

	radius := circleRadius(n)
	ids := make([]topology.RouterID, n)
	for i := range n {
		ids[i] = b.addRouter(onCircle(i, n, radius))
	}

	// ends lists both endpoints of every link, so a router appears in it once per link.
	// Picking a uniformly random element is therefore picking proportionally to degree.
	ends := make([]topology.RouterID, 0, 2*(m*(m+1)/2+(n-m-1)*m))
	link := func(a, c topology.RouterID) {
		b.addLink(a, c)
		ends = append(ends, a, c)
	}

	for i := range m + 1 {
		for j := i + 1; j <= m; j++ {
			link(ids[i], ids[j])
		}
	}
	targets := make([]topology.RouterID, 0, m)
	for i := m + 1; i < n; i++ {
		targets = targets[:0]
		for len(targets) < m {
			if t := ends[b.rng.IntN(len(ends))]; !slices.Contains(targets, t) {
				targets = append(targets, t)
			}
		}
		for _, t := range targets {
			link(ids[i], t)
		}
	}
	return b.topo, nil
}
