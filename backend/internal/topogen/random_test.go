package topogen

import (
	"fmt"
	"math"
	"reflect"
	"testing"

	"routingprotsim/internal/topology"
)

func TestRandom(t *testing.T) {
	tests := []struct {
		n         int
		avgDegree float64
		wantLinks int
	}{
		{2, 1, 1},
		{10, 0, 9},     // below a tree: still the n-1 tree links
		{10, 1.5, 9},   // ⌈7.5⌉ = 8 < 9: tree
		{10, 3, 15},    // sparse
		{20, 15, 150},  // dense path
		{20, 19, 190},  // complete graph
		{500, 4, 1000}, // typical simulator size
		{1000, 2.5, 1250},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("n=%d/deg=%v", tt.n, tt.avgDegree), func(t *testing.T) {
			opts := DefaultOptions()
			opts.Seed = uint64(tt.n)
			topo, err := Random(tt.n, tt.avgDegree, opts)
			if err != nil {
				t.Fatalf("Random() error: %v", err)
			}
			g := checkGenerated(t, topo, opts, tt.n)
			if g.NumLinks() != tt.wantLinks {
				t.Errorf("%d links, want %d", g.NumLinks(), tt.wantLinks)
			}
		})
	}
}

func TestRandomAlwaysConnected(t *testing.T) {
	// A tree-only graph is the easiest to break; check it for many seeds.
	for seed := range uint64(200) {
		opts := DefaultOptions()
		opts.Seed = seed
		topo, err := Random(30, 0, opts)
		if err != nil {
			t.Fatal(err)
		}
		checkGenerated(t, topo, opts, 30)
	}
}

func TestRandomSeedChangesStructure(t *testing.T) {
	opts := DefaultOptions()
	opts.Seed = 1
	a, _ := Random(30, 3, opts)
	opts.Seed = 2
	b, _ := Random(30, 3, opts)

	if reflect.DeepEqual(endpoints(a.Links), endpoints(b.Links)) {
		t.Error("different seeds produced the same set of links")
	}
}

// endpoints returns the router pairs connected by the links.
func endpoints(links []topology.Link) [][2]topology.RouterID {
	pairs := make([][2]topology.RouterID, len(links))
	for i, l := range links {
		pairs[i] = [2]topology.RouterID{l.A, l.B}
	}
	return pairs
}

func TestRandomInvalidParameters(t *testing.T) {
	tests := []struct {
		n         int
		avgDegree float64
	}{
		{1, 0},
		{10, -1},
		{10, 9.5},
		{10, math.NaN()},
	}
	for _, tt := range tests {
		if _, err := Random(tt.n, tt.avgDegree, DefaultOptions()); err == nil {
			t.Errorf("Random(%d, %v) succeeded, want error", tt.n, tt.avgDegree)
		}
	}
}
