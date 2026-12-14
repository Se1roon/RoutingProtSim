package topogen

import (
	"reflect"
	"strings"
	"testing"

	"routingprotsim/internal/topology"
)

func TestGenerateDispatchesToGenerators(t *testing.T) {
	opts := DefaultOptions()
	opts.Seed = 7
	direct := map[Kind]func() (*topology.Topology, error){
		KindRing:           func() (*topology.Topology, error) { return Ring(20, opts) },
		KindGrid:           func() (*topology.Topology, error) { return Grid(20, opts) },
		KindFullMesh:       func() (*topology.Topology, error) { return FullMesh(20, opts) },
		KindRandom:         func() (*topology.Topology, error) { return Random(20, 4, opts) },
		KindBarabasiAlbert: func() (*topology.Topology, error) { return BarabasiAlbert(20, 3, opts) },
		KindHierarchical:   func() (*topology.Topology, error) { return Hierarchical(20, opts) },
	}
	if len(direct) != len(Kinds) {
		t.Fatalf("test covers %d kinds, Kinds lists %d", len(direct), len(Kinds))
	}

	for _, kind := range Kinds {
		t.Run(string(kind), func(t *testing.T) {
			spec := Spec{Kind: kind, Routers: 20, AvgDegree: 4, M: 3, Options: opts}
			got, err := Generate(spec)
			if err != nil {
				t.Fatalf("Generate() error: %v", err)
			}
			want, err := direct[kind]()
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Error("Generate() differs from calling the generator directly")
			}
		})
	}
}

func TestGenerateErrors(t *testing.T) {
	tests := []struct {
		name string
		spec Spec
		want string
	}{
		{"unknown kind", Spec{Kind: "star", Routers: 10}, `unknown topology kind "star"`},
		{"missing kind", Spec{Routers: 10}, "unknown topology kind"},
		{"too many routers", Spec{Kind: KindRing, Routers: MaxRouters + 1}, "at most"},
		{"full mesh too large", Spec{Kind: KindFullMesh, Routers: MaxFullMeshRouters + 1}, "full mesh is limited"},
		{"generator error", Spec{Kind: KindRing, Routers: 2}, "at least 3 routers"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := tt.spec
			spec.Options = DefaultOptions()
			_, err := Generate(spec)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Generate() error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestGenerateAtLimits(t *testing.T) {
	specs := []Spec{
		{Kind: KindFullMesh, Routers: MaxFullMeshRouters},
		{Kind: KindBarabasiAlbert, Routers: MaxRouters, M: 2},
	}
	for _, spec := range specs {
		spec.Options = DefaultOptions()
		topo, err := Generate(spec)
		if err != nil {
			t.Fatalf("Generate(%s, %d) error: %v", spec.Kind, spec.Routers, err)
		}
		checkGenerated(t, topo, spec.Options, spec.Routers)
	}
}

func TestDefaultSpec(t *testing.T) {
	spec := DefaultSpec()
	if spec.Kind != "" || spec.Routers != 0 {
		t.Errorf("DefaultSpec() must leave Kind and Routers empty, got %q, %d", spec.Kind, spec.Routers)
	}
	if !reflect.DeepEqual(spec.Options, DefaultOptions()) {
		t.Error("DefaultSpec() must use DefaultOptions()")
	}
}
