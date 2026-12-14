package topogen

import (
	"testing"

	"routingprotsim/internal/spf"
)

func TestGrid(t *testing.T) {
	tests := []struct {
		n, cols, links int
	}{
		{2, 2, 1},   // one partial row: R1-R2
		{4, 2, 4},   // 2x2 square
		{10, 4, 13}, // 4+4+2: 7 horizontal + 6 vertical
		{16, 4, 24}, // 4x4: 2*4*3
		{30, 6, 49}, // 6x5: 5*5 horizontal + 6*4 vertical
	}
	for _, tt := range tests {
		opts := uniformOptions()
		topo, err := Grid(tt.n, opts)
		if err != nil {
			t.Fatalf("Grid(%d) error: %v", tt.n, err)
		}
		g := checkGenerated(t, topo, opts, tt.n)

		if g.NumLinks() != tt.links {
			t.Errorf("n=%d: %d links, want %d", tt.n, g.NumLinks(), tt.links)
		}
		// With equal costs the distance from the top-left corner is the Manhattan distance,
		// also to routers in a partial last row.
		tree := spf.Compute(g, 0)
		for i := range tt.n {
			row, col := i/tt.cols, i%tt.cols
			if want := int64(row + col); tree.Dist[i] != want {
				t.Errorf("n=%d: distance to index %d = %d, want %d", tt.n, i, tree.Dist[i], want)
			}
		}
	}
}

func TestGridLayout(t *testing.T) {
	topo, err := Grid(5, DefaultOptions()) // 3 columns: R1 R2 R3 / R4 R5
	if err != nil {
		t.Fatal(err)
	}
	r1, r3, r4 := topo.Routers[0], topo.Routers[2], topo.Routers[3]
	if r1.Y != r3.Y || r3.X <= r1.X {
		t.Errorf("R1 %v and R3 %v must be in one row, R3 to the right", r1, r3)
	}
	if r4.X != r1.X || r4.Y <= r1.Y {
		t.Errorf("R4 %v must be directly below R1 %v", r4, r1)
	}
}

func TestGridTooSmall(t *testing.T) {
	for _, n := range []int{0, 1} {
		if _, err := Grid(n, DefaultOptions()); err == nil {
			t.Errorf("Grid(%d) succeeded, want error", n)
		}
	}
}
