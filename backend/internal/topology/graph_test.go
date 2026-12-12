package topology

import (
	"errors"
	"slices"
	"testing"
)

func mustGraph(t *testing.T, topo *Topology) *Graph {
	t.Helper()
	g, err := NewGraph(topo)
	if err != nil {
		t.Fatalf("NewGraph() error: %v", err)
	}
	return g
}

// shuffledDiamond returns a valid topology whose routers and links are listed out of ID order:
//
//	   10
//	  /  \
//	30 -- 20     link IDs: 10-20 = 5, 10-30 = 2, 20-30 = 9, 20-40 = 1
//	       \
//	        40
func shuffledDiamond() *Topology {
	topo := New("diamond")
	topo.Routers = []Router{{ID: 30}, {ID: 10}, {ID: 40}, {ID: 20}}
	topo.Links = []Link{
		{ID: 9, A: 20, B: 30, BandwidthKbps: 10_000},           // auto cost 10
		{ID: 2, A: 30, B: 10, BandwidthKbps: 100_000, Cost: 7}, // manual cost 7
		{ID: 5, A: 10, B: 20, BandwidthKbps: 1_000_000},        // auto cost 1
		{ID: 1, A: 40, B: 20, BandwidthKbps: 50_000},           // auto cost 2
	}
	return topo
}

func TestGraphIndicesFollowIDOrder(t *testing.T) {
	g := mustGraph(t, shuffledDiamond())

	if g.NumRouters() != 4 || g.NumLinks() != 4 {
		t.Fatalf("NumRouters, NumLinks = %d, %d, want 4, 4", g.NumRouters(), g.NumLinks())
	}
	for i, wantID := range []RouterID{10, 20, 30, 40} {
		if got := g.Router(i).ID; got != wantID {
			t.Errorf("Router(%d).ID = %d, want %d", i, got, wantID)
		}
		if idx, ok := g.RouterIndex(wantID); !ok || idx != i {
			t.Errorf("RouterIndex(%d) = (%d, %v), want (%d, true)", wantID, idx, ok, i)
		}
	}
	for i, wantID := range []LinkID{1, 2, 5, 9} {
		if got := g.Link(i).ID; got != wantID {
			t.Errorf("Link(%d).ID = %d, want %d", i, got, wantID)
		}
		if idx, ok := g.LinkIndex(wantID); !ok || idx != i {
			t.Errorf("LinkIndex(%d) = (%d, %v), want (%d, true)", wantID, idx, ok, i)
		}
	}
	if _, ok := g.RouterIndex(99); ok {
		t.Error("RouterIndex of unknown ID must report false")
	}
	if _, ok := g.LinkIndex(99); ok {
		t.Error("LinkIndex of unknown ID must report false")
	}
}

func TestGraphNeighbors(t *testing.T) {
	g := mustGraph(t, shuffledDiamond())

	// Router indices: 10->0, 20->1, 30->2, 40->3. Link indices: 1->0, 2->1, 5->2, 9->3.
	want := map[int][]Edge{
		0: {{To: 1, Link: 2, Cost: 1}, {To: 2, Link: 1, Cost: 7}},
		1: {{To: 0, Link: 2, Cost: 1}, {To: 2, Link: 3, Cost: 10}, {To: 3, Link: 0, Cost: 2}},
		2: {{To: 0, Link: 1, Cost: 7}, {To: 1, Link: 3, Cost: 10}},
		3: {{To: 1, Link: 0, Cost: 2}},
	}
	for i, w := range want {
		if got := g.Neighbors(i); !slices.Equal(got, w) {
			t.Errorf("Neighbors(%d) = %v, want %v", i, got, w)
		}
		if g.Degree(i) != len(w) {
			t.Errorf("Degree(%d) = %d, want %d", i, g.Degree(i), len(w))
		}
	}
}

func TestGraphIsIndependentOfTopology(t *testing.T) {
	topo := shuffledDiamond()
	g := mustGraph(t, topo)

	topo.Routers[0].Name = "changed"
	topo.Links[0].Cost = 999

	for i := range g.NumRouters() {
		if g.Router(i).Name == "changed" {
			t.Error("graph router changed together with the topology")
		}
	}
	idx, _ := g.LinkIndex(9)
	if g.Link(idx).Cost == 999 {
		t.Error("graph link changed together with the topology")
	}
}

func TestNewGraphRejectsInvalidTopology(t *testing.T) {
	topo := shuffledDiamond()
	topo.Links[0].B = 77 // missing router

	_, err := NewGraph(topo)
	var verr *ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("NewGraph() error = %v, want *ValidationError", err)
	}
}

func TestIsConnected(t *testing.T) {
	withIsolated := shuffledDiamond()
	withIsolated.Routers = append(withIsolated.Routers, Router{ID: 50})

	twoComponents := New("two components")
	twoComponents.Routers = []Router{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}}
	twoComponents.Links = []Link{
		{ID: 1, A: 1, B: 2, BandwidthKbps: 1000},
		{ID: 2, A: 3, B: 4, BandwidthKbps: 1000},
	}

	single := New("single")
	single.Routers = []Router{{ID: 1}}

	tests := []struct {
		name string
		topo *Topology
		want bool
	}{
		{"diamond", shuffledDiamond(), true},
		{"triangle", triangle(), true},
		{"isolated router", withIsolated, false},
		{"two components", twoComponents, false},
		{"single router", single, true},
		{"empty", New("empty"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mustGraph(t, tt.topo).IsConnected(); got != tt.want {
				t.Errorf("IsConnected() = %v, want %v", got, tt.want)
			}
		})
	}
}
