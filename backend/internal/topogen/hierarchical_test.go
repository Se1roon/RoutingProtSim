package topogen

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"routingprotsim/internal/topology"
)

func TestHierarchySizes(t *testing.T) {
	tests := []struct{ n, core, dist, access int }{
		{3, 2, 1, 0},
		{6, 2, 4, 0},
		{10, 2, 4, 4},
		{30, 3, 9, 18},
		{100, 5, 25, 70},
		{1000, 10, 100, 890},
		{10000, 22, 484, 9494},
	}
	for _, tt := range tests {
		core, dist, access := hierarchySizes(tt.n)
		if core != tt.core || dist != tt.dist || access != tt.access {
			t.Errorf("hierarchySizes(%d) = %d, %d, %d, want %d, %d, %d",
				tt.n, core, dist, access, tt.core, tt.dist, tt.access)
		}
	}
}

func TestHierarchical(t *testing.T) {
	for _, n := range []int{3, 4, 5, 6, 10, 30, 100, 1000} {
		t.Run(fmt.Sprintf("n=%d", n), func(t *testing.T) {
			opts := DefaultOptions()
			topo, err := Hierarchical(n, opts)
			if err != nil {
				t.Fatalf("Hierarchical() error: %v", err)
			}
			g := checkGenerated(t, topo, opts, n)

			nCore, nDist, _ := hierarchySizes(n)
			isCore := func(v int) bool { return v < nCore }
			isDist := func(v int) bool { return v >= nCore && v < nCore+nDist }

			for v := range n {
				var coreNeighbours, distNeighbours int
				for _, e := range g.Neighbors(v) {
					switch {
					case isCore(e.To):
						coreNeighbours++
					case isDist(e.To):
						distNeighbours++
					}
				}
				switch {
				case isCore(v):
					if coreNeighbours != nCore-1 {
						t.Errorf("core index %d: %d core neighbours, want %d (full mesh)", v, coreNeighbours, nCore-1)
					}
				case isDist(v):
					if coreNeighbours != 2 {
						t.Errorf("distribution index %d: %d core uplinks, want 2", v, coreNeighbours)
					}
				default:
					if g.Degree(v) != distNeighbours || distNeighbours < 1 || distNeighbours > 2 {
						t.Errorf("access index %d: degree %d with %d distribution uplinks, want 1-2 uplinks only",
							v, g.Degree(v), distNeighbours)
					}
				}
			}
		})
	}
}

func TestHierarchicalSurvivesAnySingleLinkFailure(t *testing.T) {
	for _, n := range []int{30, 100} {
		topo, err := Hierarchical(n, DefaultOptions())
		if err != nil {
			t.Fatal(err)
		}
		for i := range topo.Links {
			failed := *topo
			failed.Links = slices.Delete(slices.Clone(topo.Links), i, i+1)
			g, err := topology.NewGraph(&failed)
			if err != nil {
				t.Fatal(err)
			}
			if !g.IsConnected() {
				t.Errorf("n=%d: failure of link %d disconnects the network", n, topo.Links[i].ID)
			}
		}
	}
}

func TestHierarchicalLayoutTiers(t *testing.T) {
	const n = 30
	topo, err := Hierarchical(n, DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	nCore, nDist, _ := hierarchySizes(n)

	// Access routers are evenly spaced on the outer circle, so their centroid is the centre.
	var cx, cy float64
	access := topo.Routers[nCore+nDist:]
	for _, r := range access {
		cx += r.X / float64(len(access))
		cy += r.Y / float64(len(access))
	}
	radius := func(r topology.Router) float64 { return math.Hypot(r.X-cx, r.Y-cy) }

	var maxCore, minDist, maxDist, minAccess float64 = 0, math.Inf(1), 0, math.Inf(1)
	for i, r := range topo.Routers {
		switch {
		case i < nCore:
			maxCore = max(maxCore, radius(r))
		case i < nCore+nDist:
			minDist, maxDist = min(minDist, radius(r)), max(maxDist, radius(r))
		default:
			minAccess = min(minAccess, radius(r))
		}
	}
	if !(maxCore < minDist && maxDist < minAccess) {
		t.Errorf("tiers are not nested: core up to %.0f, distribution %.0f-%.0f, access from %.0f",
			maxCore, minDist, maxDist, minAccess)
	}
}

func TestHierarchicalTooSmall(t *testing.T) {
	for _, n := range []int{0, 1, 2} {
		if _, err := Hierarchical(n, DefaultOptions()); err == nil {
			t.Errorf("Hierarchical(%d) succeeded, want error", n)
		}
	}
}
