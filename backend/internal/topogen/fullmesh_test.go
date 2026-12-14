package topogen

import "testing"

func TestFullMesh(t *testing.T) {
	for _, n := range []int{2, 3, 7, 30} {
		opts := uniformOptions()
		topo, err := FullMesh(n, opts)
		if err != nil {
			t.Fatalf("FullMesh(%d) error: %v", n, err)
		}
		g := checkGenerated(t, topo, opts, n)

		if want := n * (n - 1) / 2; g.NumLinks() != want {
			t.Errorf("n=%d: %d links, want %d", n, g.NumLinks(), want)
		}
		for v := range n {
			if g.Degree(v) != n-1 {
				t.Errorf("n=%d: router index %d has degree %d, want %d", n, v, g.Degree(v), n-1)
			}
		}
	}
}

func TestFullMeshTooSmall(t *testing.T) {
	for _, n := range []int{0, 1} {
		if _, err := FullMesh(n, DefaultOptions()); err == nil {
			t.Errorf("FullMesh(%d) succeeded, want error", n)
		}
	}
}
