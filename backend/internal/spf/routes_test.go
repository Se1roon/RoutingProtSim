package spf

import (
	"slices"
	"testing"
)

func TestRoutingTableTextbookExample(t *testing.T) {
	tree := Compute(textbookGraph(t), 0) // from R1

	// Router and link indices are ID-1 (see newGraph).
	want := []Route{
		{Destination: 1, NextHop: 1, Link: 0, Cost: 7},  // R2 directly
		{Destination: 2, NextHop: 2, Link: 1, Cost: 9},  // R3 directly
		{Destination: 3, NextHop: 2, Link: 1, Cost: 20}, // R4 via R3
		{Destination: 4, NextHop: 2, Link: 1, Cost: 20}, // R5 via R3, R6
		{Destination: 5, NextHop: 2, Link: 1, Cost: 11}, // R6 via R3, not the direct link (14)
	}
	if got := tree.RoutingTable(); !slices.Equal(got, want) {
		t.Errorf("RoutingTable() =\n%v\nwant\n%v", got, want)
	}
}

func TestRoutingTableSkipsUnreachable(t *testing.T) {
	// R1 - R2 - R3   R4 (isolated)
	g := newGraph(t, 4, [3]int{1, 2, 1}, [3]int{2, 3, 1})
	got := Compute(g, 1).RoutingTable() // from R2

	want := []Route{
		{Destination: 0, NextHop: 0, Link: 0, Cost: 1},
		{Destination: 2, NextHop: 2, Link: 1, Cost: 1},
	}
	if !slices.Equal(got, want) {
		t.Errorf("RoutingTable() = %v, want %v", got, want)
	}
}

func TestRoutingTableSingleRouter(t *testing.T) {
	got := Compute(newGraph(t, 1), 0).RoutingTable()
	if got == nil || len(got) != 0 {
		t.Errorf("RoutingTable() = %#v, want empty non-nil slice", got)
	}
}

func TestPath(t *testing.T) {
	g := newGraph(t, 7,
		[3]int{1, 2, 7}, [3]int{1, 3, 9}, [3]int{1, 6, 14}, [3]int{2, 3, 10}, [3]int{2, 4, 15},
		[3]int{3, 4, 11}, [3]int{3, 6, 2}, [3]int{4, 5, 6}, [3]int{5, 6, 9},
	) // textbook graph plus an isolated R7
	tree := Compute(g, 0)

	tests := []struct {
		to   int
		want []int
	}{
		{0, []int{0}},          // the source itself
		{1, []int{0, 1}},       // R1 -> R2
		{4, []int{0, 2, 5, 4}}, // R1 -> R3 -> R6 -> R5
		{3, []int{0, 2, 3}},    // R1 -> R3 -> R4
		{6, nil},               // R7 is unreachable
	}
	for _, tt := range tests {
		if got := tree.Path(tt.to); !slices.Equal(got, tt.want) {
			t.Errorf("Path(%d) = %v, want %v", tt.to, got, tt.want)
		}
	}
}
