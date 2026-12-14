package topogen

import (
	"fmt"
	"math"

	"routingprotsim/internal/topology"
)

// hierarchySizes splits n routers into the core, distribution and access tiers. With the
// branching factor b ≈ ∛n the core has b routers, the distribution tier up to b² routers and the
// access tier the rest, e.g. 30 = 3 + 9 + 18.
func hierarchySizes(n int) (core, dist, access int) {
	b := max(2, int(math.Round(math.Cbrt(float64(n)))))
	core = min(b, n)
	dist = min(core*b, n-core)
	return core, dist, n - core - dist
}

// Hierarchical generates a three-tier network of n routers (see hierarchySizes):
//   - core routers are connected in a full mesh,
//   - distribution router j belongs to block j mod core and is dual-homed to core routers
//     j mod core and (j+1) mod core,
//   - access router k hangs off distribution router k mod dist and, if the block has another
//     distribution router, is dual-homed to it as well.
//
// No single link failure disconnects the network when every block has at least two
// distribution routers. Tiers are placed on concentric circles: core inside, access outside.
// Requires n >= 3.
func Hierarchical(n int, opts Options) (*topology.Topology, error) {
	if n < 3 {
		return nil, fmt.Errorf("hierarchical topology needs at least 3 routers, got %d", n)
	}
	b, err := newBuilder(fmt.Sprintf("hierarchical-%d", n), opts)
	if err != nil {
		return nil, err
	}
	nCore, nDist, nAccess := hierarchySizes(n)

	// Order routers around their circles block by block, so each core router sits next to its
	// distribution routers and each distribution router next to its access routers.
	var distOrder, accessOrder []int
	for c := range nCore {
		for j := c; j < nDist; j += nCore {
			distOrder = append(distOrder, j)
		}
	}
	for _, p := range distOrder {
		for k := p; k < nAccess; k += nDist {
			accessOrder = append(accessOrder, k)
		}
	}
	distFraction := make([]float64, nDist)
	for i, j := range distOrder {
		distFraction[j] = float64(i) / float64(nDist)
	}
	accessFraction := make([]float64, nAccess)
	for i, k := range accessOrder {
		accessFraction[k] = float64(i) / float64(nAccess)
	}

	const tierGap = 1.5 * spacing
	coreRadius := max(spacing, float64(nCore)*spacing/(2*math.Pi))
	distRadius := max(coreRadius+tierGap, float64(nDist)*spacing/(2*math.Pi))
	accessRadius := max(distRadius+tierGap, float64(nAccess)*spacing/(2*math.Pi))
	center := margin + accessRadius
	if nAccess == 0 {
		center = margin + distRadius
	}

	core := make([]topology.RouterID, nCore)
	for c := range nCore {
		fraction := float64(c) / float64(nCore)
		if nDist >= nCore { // every core router has a block
			// Middle of the core router's block of distribution routers.
			blockSize := (nDist - c + nCore - 1) / nCore
			fraction = distFraction[c] + float64(blockSize-1)/2/float64(nDist)
		}
		core[c] = b.addRouter(pointOnCircle(fraction, coreRadius, center))
	}
	dist := make([]topology.RouterID, nDist)
	for j := range nDist {
		dist[j] = b.addRouter(pointOnCircle(distFraction[j], distRadius, center))
	}
	access := make([]topology.RouterID, nAccess)
	for k := range nAccess {
		access[k] = b.addRouter(pointOnCircle(accessFraction[k], accessRadius, center))
	}

	for i := range nCore {
		for j := i + 1; j < nCore; j++ {
			b.addLink(core[i], core[j])
		}
	}
	for j := range nDist {
		b.addLink(dist[j], core[j%nCore])
		b.addLink(dist[j], core[(j+1)%nCore])
	}
	for k := range nAccess {
		p := k % nDist
		b.addLink(access[k], dist[p])
		// Next distribution router of the same block, wrapping to the block's first one.
		sibling := p + nCore
		if sibling >= nDist {
			sibling = p % nCore
		}
		b.addLink(access[k], dist[sibling]) // no-op if sibling == p
	}
	return b.topo, nil
}
