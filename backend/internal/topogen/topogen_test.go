package topogen

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"routingprotsim/internal/topology"
)

// uniformOptions returns options with a single bandwidth, so every link costs the same (1).
func uniformOptions() Options {
	opts := DefaultOptions()
	opts.Links.BandwidthsKbps = []int64{1_000_000}
	opts.ReferenceBandwidthKbps = 1_000_000
	return opts
}

// checkGenerated verifies the properties every generated topology must have and returns its graph.
func checkGenerated(t *testing.T, topo *topology.Topology, opts Options, wantRouters int) *topology.Graph {
	t.Helper()
	g, err := topology.NewGraph(topo)
	if err != nil {
		t.Fatalf("generated topology is invalid: %v", err)
	}
	if g.NumRouters() != wantRouters {
		t.Fatalf("got %d routers, want %d", g.NumRouters(), wantRouters)
	}
	if !g.IsConnected() {
		t.Fatal("generated topology is not connected")
	}
	if topo.ReferenceBandwidthKbps != opts.ReferenceBandwidthKbps {
		t.Errorf("ReferenceBandwidthKbps = %d, want %d", topo.ReferenceBandwidthKbps, opts.ReferenceBandwidthKbps)
	}

	positions := make(map[[2]float64]bool)
	for i, r := range topo.Routers {
		if r.ID != topology.RouterID(i+1) || r.Name != fmt.Sprintf("R%d", i+1) {
			t.Errorf("router %d: ID %d, name %q, want %d, R%d", i, r.ID, r.Name, i+1, i+1)
		}
		if r.X < 0 || r.Y < 0 {
			t.Errorf("router %d: negative position (%v, %v)", r.ID, r.X, r.Y)
		}
		pos := [2]float64{r.X, r.Y}
		if positions[pos] {
			t.Errorf("router %d: position (%v, %v) is used by another router", r.ID, r.X, r.Y)
		}
		positions[pos] = true
	}
	for _, l := range topo.Links {
		if !slices.Contains(opts.Links.BandwidthsKbps, l.BandwidthKbps) {
			t.Errorf("link %d: bandwidth %d not in %v", l.ID, l.BandwidthKbps, opts.Links.BandwidthsKbps)
		}
		if l.DelayUs < opts.Links.MinDelayUs || l.DelayUs > opts.Links.MaxDelayUs {
			t.Errorf("link %d: delay %d outside [%d, %d]", l.ID, l.DelayUs, opts.Links.MinDelayUs, opts.Links.MaxDelayUs)
		}
		if l.Cost != topology.AutoCost {
			t.Errorf("link %d: cost %d, want auto", l.ID, l.Cost)
		}
	}
	return g
}

func TestDefaultOptionsCosts(t *testing.T) {
	opts := DefaultOptions()
	var costs []int
	for _, bw := range opts.Links.BandwidthsKbps {
		costs = append(costs, topology.CostFromBandwidth(bw, opts.ReferenceBandwidthKbps))
	}
	if want := []int{1000, 100, 10}; !slices.Equal(costs, want) {
		t.Errorf("default bandwidth costs = %v, want %v", costs, want)
	}
}

func TestInvalidOptions(t *testing.T) {
	tests := map[string]func(*Options){
		"no bandwidths":       func(o *Options) { o.Links.BandwidthsKbps = nil },
		"zero bandwidth":      func(o *Options) { o.Links.BandwidthsKbps = []int64{1000, 0} },
		"negative delay":      func(o *Options) { o.Links.MinDelayUs = -1 },
		"min delay above max": func(o *Options) { o.Links.MinDelayUs, o.Links.MaxDelayUs = 10, 5 },
		"zero reference":      func(o *Options) { o.ReferenceBandwidthKbps = 0 },
	}
	for name, modify := range tests {
		t.Run(name, func(t *testing.T) {
			opts := DefaultOptions()
			modify(&opts)
			if _, err := Ring(5, opts); err == nil || !strings.Contains(err.Error(), "invalid options") {
				t.Errorf("Ring() error = %v, want invalid options", err)
			}
		})
	}
}

func TestDeterminism(t *testing.T) {
	opts := DefaultOptions()
	opts.Seed = 42

	a, _ := Ring(20, opts)
	b, _ := Ring(20, opts)
	if !reflect.DeepEqual(a, b) {
		t.Error("the same seed produced different topologies")
	}

	opts.Seed = 43
	c, _ := Ring(20, opts)
	if reflect.DeepEqual(a.Links, c.Links) {
		t.Error("different seeds produced identical link parameters")
	}
}

func TestFixedDelay(t *testing.T) {
	opts := DefaultOptions()
	opts.Links.MinDelayUs, opts.Links.MaxDelayUs = 250, 250
	topo, err := Ring(5, opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range topo.Links {
		if l.DelayUs != 250 {
			t.Errorf("link %d: delay %d, want 250", l.ID, l.DelayUs)
		}
	}
}
