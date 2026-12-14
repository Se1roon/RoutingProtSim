// Package topogen generates network topologies of a given type and size.
//
// Generators are deterministic: the same parameters and seed always produce the same topology.
// Every generated topology is valid and connected; routers get IDs 1..n and names "R1".."Rn".
package topogen

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"

	"routingprotsim/internal/topology"
)

// LinkParams describes how parameters of generated links are chosen.
type LinkParams struct {
	// BandwidthsKbps lists the possible link bandwidths; each link gets one at random.
	BandwidthsKbps []int64 `json:"bandwidthsKbps"`
	// MinDelayUs and MaxDelayUs bound the propagation delay, chosen uniformly for each link.
	MinDelayUs int64 `json:"minDelayUs"`
	MaxDelayUs int64 `json:"maxDelayUs"`
}

// Options are the parameters shared by all generators.
type Options struct {
	Seed  uint64     `json:"seed"`
	Links LinkParams `json:"links"`
	// ReferenceBandwidthKbps is set in the generated topology to derive link costs.
	ReferenceBandwidthKbps int64 `json:"referenceBandwidthKbps"`
}

// DefaultOptions returns options with links of 100 Mbps, 1 Gbps or 10 Gbps, a delay of
// 0.1–1 ms and a reference bandwidth of 100 Gbps, so the three bandwidths get costs
// 1000, 100 and 10.
func DefaultOptions() Options {
	return Options{
		Links: LinkParams{
			BandwidthsKbps: []int64{100_000, 1_000_000, 10_000_000},
			MinDelayUs:     100,
			MaxDelayUs:     1000,
		},
		ReferenceBandwidthKbps: 100_000_000,
	}
}

func (o Options) validate() error {
	var errs []error
	if len(o.Links.BandwidthsKbps) == 0 {
		errs = append(errs, errors.New("at least one link bandwidth is required"))
	}
	for _, bw := range o.Links.BandwidthsKbps {
		if bw <= 0 {
			errs = append(errs, fmt.Errorf("link bandwidth must be positive, got %d kbps", bw))
		}
	}
	if o.Links.MinDelayUs < 0 || o.Links.MinDelayUs > o.Links.MaxDelayUs {
		errs = append(errs, fmt.Errorf("link delay range must satisfy 0 <= min <= max, got [%d, %d] us",
			o.Links.MinDelayUs, o.Links.MaxDelayUs))
	}
	if o.ReferenceBandwidthKbps <= 0 {
		errs = append(errs, fmt.Errorf("reference bandwidth must be positive, got %d kbps", o.ReferenceBandwidthKbps))
	}
	return errors.Join(errs...)
}

// builder accumulates a topology while a generator runs.
type builder struct {
	topo   *topology.Topology
	rng    *rand.Rand
	links  LinkParams
	linked map[[2]topology.RouterID]bool
}

func newBuilder(name string, opts Options) (*builder, error) {
	if err := opts.validate(); err != nil {
		return nil, fmt.Errorf("invalid options: %w", err)
	}
	topo := topology.New(name)
	topo.ReferenceBandwidthKbps = opts.ReferenceBandwidthKbps
	return &builder{
		topo:   topo,
		rng:    rand.New(rand.NewPCG(opts.Seed, 0x7090_6e6e)),
		links:  opts.Links,
		linked: make(map[[2]topology.RouterID]bool),
	}, nil
}

// addRouter adds a router at the given position, rounded to whole canvas units, and returns its
// ID (1, 2, 3, ...).
func (b *builder) addRouter(x, y float64) topology.RouterID {
	id := topology.RouterID(len(b.topo.Routers) + 1)
	b.topo.Routers = append(b.topo.Routers, topology.Router{
		ID: id, Name: fmt.Sprintf("R%d", id), X: math.Round(x), Y: math.Round(y),
	})
	return id
}

// hasLink reports whether routers a and c are already connected.
func (b *builder) hasLink(a, c topology.RouterID) bool {
	return b.linked[pairKey(a, c)]
}

// addLink connects routers a and c with random link parameters. It does nothing and returns
// false if a == c or the routers are already connected.
func (b *builder) addLink(a, c topology.RouterID) bool {
	if a == c || b.hasLink(a, c) {
		return false
	}
	b.linked[pairKey(a, c)] = true
	b.topo.Links = append(b.topo.Links, topology.Link{
		ID:            topology.LinkID(len(b.topo.Links) + 1),
		A:             a,
		B:             c,
		BandwidthKbps: b.links.BandwidthsKbps[b.rng.IntN(len(b.links.BandwidthsKbps))],
		DelayUs:       b.links.MinDelayUs + b.rng.Int64N(b.links.MaxDelayUs-b.links.MinDelayUs+1),
		Cost:          topology.AutoCost,
	})
	return true
}

func pairKey(a, c topology.RouterID) [2]topology.RouterID {
	return [2]topology.RouterID{min(a, c), max(a, c)}
}

// Layout constants, in editor canvas units.
const (
	spacing = 100.0 // distance between neighbouring routers
	margin  = 50.0  // free space around the topology
)

// circleRadius returns the radius of a circle holding n routers spaced by spacing.
func circleRadius(n int) float64 {
	return max(2*spacing, float64(n)*spacing/(2*math.Pi))
}

// onCircle returns the position of the i-th of n routers evenly spaced on a circle of the given
// radius, starting at the top and going clockwise, with the circle's bounding box at the margin.
func onCircle(i, n int, radius float64) (x, y float64) {
	return pointOnCircle(float64(i)/float64(n), radius, margin+radius)
}

// pointOnCircle returns the point at the given fraction of a full turn (0 = top, clockwise) on
// a circle centred at (center, center).
func pointOnCircle(fraction, radius, center float64) (x, y float64) {
	angle := 2*math.Pi*fraction - math.Pi/2
	return center + radius*math.Cos(angle), center + radius*math.Sin(angle)
}
