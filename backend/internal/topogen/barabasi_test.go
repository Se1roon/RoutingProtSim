package topogen

import (
	"fmt"
	"testing"

	"routingprotsim/internal/topology"
)

func TestBarabasiAlbert(t *testing.T) {
	tests := []struct{ n, m int }{
		{2, 1}, {10, 1}, {10, 2}, {5, 4}, {100, 3}, {1000, 2},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("n=%d/m=%d", tt.n, tt.m), func(t *testing.T) {
			opts := DefaultOptions()
			topo, err := BarabasiAlbert(tt.n, tt.m, opts)
			if err != nil {
				t.Fatalf("BarabasiAlbert() error: %v", err)
			}
			g := checkGenerated(t, topo, opts, tt.n)

			// Initial full mesh of m+1 routers plus m links for each further router.
			if want := tt.m*(tt.m+1)/2 + (tt.n-tt.m-1)*tt.m; g.NumLinks() != want {
				t.Errorf("%d links, want %d", g.NumLinks(), want)
			}
			for v := range tt.n {
				if g.Degree(v) < tt.m {
					t.Errorf("router index %d has degree %d, want at least m=%d", v, g.Degree(v), tt.m)
				}
			}
		})
	}
}

func maxDegree(g *topology.Graph) int {
	best := 0
	for v := range g.NumRouters() {
		best = max(best, g.Degree(v))
	}
	return best
}

func TestBarabasiAlbertHasHubs(t *testing.T) {
	// Preferential attachment must produce hubs far more connected than in a uniformly random
	// graph with the same number of routers and links (average degree 4).
	const n = 2000
	opts := DefaultOptions()

	ba, err := BarabasiAlbert(n, 2, opts)
	if err != nil {
		t.Fatal(err)
	}
	baGraph, _ := topology.NewGraph(ba)

	random, err := Random(n, 4, opts)
	if err != nil {
		t.Fatal(err)
	}
	randomGraph, _ := topology.NewGraph(random)

	baMax, randomMax := maxDegree(baGraph), maxDegree(randomGraph)
	t.Logf("max degree: Barabási–Albert %d, random %d", baMax, randomMax)
	if baMax < 3*randomMax {
		t.Errorf("max degree %d is not much larger than in a random graph (%d)", baMax, randomMax)
	}
}

func TestBarabasiAlbertInvalidParameters(t *testing.T) {
	tests := []struct{ n, m int }{
		{10, 0}, {10, -1}, {3, 3}, {2, 5},
	}
	for _, tt := range tests {
		if _, err := BarabasiAlbert(tt.n, tt.m, DefaultOptions()); err == nil {
			t.Errorf("BarabasiAlbert(%d, %d) succeeded, want error", tt.n, tt.m)
		}
	}
}
