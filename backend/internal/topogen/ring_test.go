package topogen

import (
	"testing"

	"routingprotsim/internal/spf"
)

func TestRing(t *testing.T) {
	for _, n := range []int{3, 4, 10, 101} {
		opts := uniformOptions()
		topo, err := Ring(n, opts)
		if err != nil {
			t.Fatalf("Ring(%d) error: %v", n, err)
		}
		g := checkGenerated(t, topo, opts, n)

		if g.NumLinks() != n {
			t.Errorf("n=%d: %d links, want %d", n, g.NumLinks(), n)
		}
		for v := range n {
			if g.Degree(v) != 2 {
				t.Errorf("n=%d: router index %d has degree %d, want 2", n, v, g.Degree(v))
			}
		}
		// With equal costs the distance from R1 to Rk+1 is min(k, n-k).
		tree := spf.Compute(g, 0)
		for k := range n {
			if want := int64(min(k, n-k)); tree.Dist[k] != want {
				t.Errorf("n=%d: distance to index %d = %d, want %d", n, k, tree.Dist[k], want)
			}
		}
	}
}

func TestRingTooSmall(t *testing.T) {
	for _, n := range []int{-1, 0, 1, 2} {
		if _, err := Ring(n, DefaultOptions()); err == nil {
			t.Errorf("Ring(%d) succeeded, want error", n)
		}
	}
}
