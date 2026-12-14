package topogen

import (
	"fmt"

	"routingprotsim/internal/topology"
)

// Kind is a type of generated topology.
type Kind string

const (
	KindRing           Kind = "ring"
	KindGrid           Kind = "grid"
	KindFullMesh       Kind = "full-mesh"
	KindRandom         Kind = "random"
	KindBarabasiAlbert Kind = "barabasi-albert"
	KindHierarchical   Kind = "hierarchical"
)

// Kinds lists all supported topology kinds.
var Kinds = []Kind{KindRing, KindGrid, KindFullMesh, KindRandom, KindBarabasiAlbert, KindHierarchical}

const (
	// MaxRouters limits the size of any generated topology.
	MaxRouters = 10_000
	// MaxFullMeshRouters limits full meshes, whose link count grows as n²/2.
	MaxFullMeshRouters = 300
)

// Spec fully describes a topology to generate.
type Spec struct {
	Kind    Kind `json:"kind"`
	Routers int  `json:"routers"`
	// AvgDegree is the average number of links per router, used by KindRandom.
	AvgDegree float64 `json:"avgDegree"`
	// M is the number of links of each new router, used by KindBarabasiAlbert.
	M int `json:"m"`
	Options
}

// DefaultSpec returns a spec with default kind-specific parameters and options.
// Kind and Routers are left empty and must be set.
func DefaultSpec() Spec {
	return Spec{AvgDegree: 3, M: 2, Options: DefaultOptions()}
}

// Generate generates the topology described by spec.
func Generate(spec Spec) (*topology.Topology, error) {
	if spec.Routers > MaxRouters {
		return nil, fmt.Errorf("at most %d routers can be generated, got %d", MaxRouters, spec.Routers)
	}
	switch spec.Kind {
	case KindRing:
		return Ring(spec.Routers, spec.Options)
	case KindGrid:
		return Grid(spec.Routers, spec.Options)
	case KindFullMesh:
		if spec.Routers > MaxFullMeshRouters {
			return nil, fmt.Errorf("full mesh is limited to %d routers, got %d", MaxFullMeshRouters, spec.Routers)
		}
		return FullMesh(spec.Routers, spec.Options)
	case KindRandom:
		return Random(spec.Routers, spec.AvgDegree, spec.Options)
	case KindBarabasiAlbert:
		return BarabasiAlbert(spec.Routers, spec.M, spec.Options)
	case KindHierarchical:
		return Hierarchical(spec.Routers, spec.Options)
	default:
		return nil, fmt.Errorf("unknown topology kind %q, expected one of %v", spec.Kind, Kinds)
	}
}
