// Package topology defines the network model shared by the whole application:
// routers, the links between them and the link parameters.
//
// A Topology is the editable, serializable description of a network (what the user builds in
// the editor or what a generator produces). Algorithms and the simulator work on a compact,
// index-based Graph built from it.
package topology

// RouterID identifies a router within a topology. IDs are positive, unique and stable: they do
// not change when other routers are removed. They are also used for deterministic tie-breaking,
// e.g. between equal-cost paths the one through the lowest router ID wins.
type RouterID int

// LinkID identifies a link within a topology. IDs are positive and unique.
type LinkID int

// FormatVersion is the current version of the topology file format.
const FormatVersion = 1

const (
	// MinCost and MaxCost bound the cost of a single link. OSPF stores the interface cost
	// as a 16-bit value, so it is at most 65535, and a link always costs at least 1.
	MinCost = 1
	MaxCost = 65535

	// AutoCost used as Link.Cost means the cost is derived from the link bandwidth
	// (see CostFromBandwidth) instead of being set manually.
	AutoCost = 0

	// DefaultReferenceBandwidthKbps is the reference bandwidth used to derive link costs:
	// 100 Mbps, the Cisco IOS default for OSPF ("auto-cost reference-bandwidth 100").
	DefaultReferenceBandwidthKbps int64 = 100_000
)

// Router is a node of the network.
type Router struct {
	ID RouterID `json:"id"`
	// Name is a human-readable label, e.g. "R1". It does not have to be unique.
	Name string `json:"name"`
	// X and Y are the position of the router on the editor canvas. They do not affect routing.
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Link is a bidirectional point-to-point connection between routers A and B.
// All parameters apply to both directions.
type Link struct {
	ID LinkID   `json:"id"`
	A  RouterID `json:"a"`
	B  RouterID `json:"b"`
	// BandwidthKbps is the link capacity in kilobits per second. It determines the transmission
	// time of messages and, for AutoCost links, the routing cost.
	BandwidthKbps int64 `json:"bandwidthKbps"`
	// DelayUs is the one-way propagation delay in microseconds.
	DelayUs int64 `json:"delayUs"`
	// Cost is the routing metric of the link (OSPF interface cost). AutoCost (0) means it is
	// derived from the bandwidth; otherwise it must be in [MinCost, MaxCost].
	Cost int `json:"cost"`
}

// EffectiveCost returns the routing cost of the link: the manually set Cost, or the cost
// derived from the bandwidth if Cost is AutoCost.
func (l Link) EffectiveCost(referenceBandwidthKbps int64) int {
	if l.Cost != AutoCost {
		return l.Cost
	}
	return CostFromBandwidth(l.BandwidthKbps, referenceBandwidthKbps)
}

// Topology is a complete network description.
type Topology struct {
	// Version is the file format version (FormatVersion).
	Version int    `json:"version"`
	Name    string `json:"name,omitempty"`
	// ReferenceBandwidthKbps is used to derive the cost of AutoCost links.
	ReferenceBandwidthKbps int64    `json:"referenceBandwidthKbps"`
	Routers                []Router `json:"routers"`
	Links                  []Link   `json:"links"`
}

// New returns an empty topology with default settings.
func New(name string) *Topology {
	return &Topology{
		Version:                FormatVersion,
		Name:                   name,
		ReferenceBandwidthKbps: DefaultReferenceBandwidthKbps,
		Routers:                []Router{},
		Links:                  []Link{},
	}
}

// LinkCost returns the effective routing cost of l within this topology.
func (t *Topology) LinkCost(l Link) int {
	return l.EffectiveCost(t.ReferenceBandwidthKbps)
}

// CostFromBandwidth derives a link cost from its bandwidth with the OSPF formula
// cost = reference bandwidth / link bandwidth (integer division), clamped to [MinCost, MaxCost].
// Links faster than the reference bandwidth therefore all get cost 1.
func CostFromBandwidth(bandwidthKbps, referenceBandwidthKbps int64) int {
	if bandwidthKbps <= 0 {
		// Invalid bandwidth (rejected by validation); treat the link as the worst possible.
		return MaxCost
	}
	cost := referenceBandwidthKbps / bandwidthKbps
	switch {
	case cost < MinCost:
		return MinCost
	case cost > MaxCost:
		return MaxCost
	default:
		return int(cost)
	}
}
