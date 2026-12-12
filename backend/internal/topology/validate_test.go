package topology

import (
	"errors"
	"math"
	"strings"
	"testing"
)

// triangle returns a valid topology: three routers connected in a triangle.
func triangle() *Topology {
	t := New("triangle")
	t.Routers = []Router{
		{ID: 1, Name: "R1", X: 0, Y: 0},
		{ID: 2, Name: "R2", X: 100, Y: 0},
		{ID: 3, Name: "R3", X: 50, Y: 80},
	}
	t.Links = []Link{
		{ID: 1, A: 1, B: 2, BandwidthKbps: 100_000, DelayUs: 1000, Cost: AutoCost},
		{ID: 2, A: 2, B: 3, BandwidthKbps: 10_000, DelayUs: 500, Cost: 5},
		{ID: 3, A: 3, B: 1, BandwidthKbps: 1_000_000, DelayUs: 0, Cost: AutoCost},
	}
	return t
}

func TestValidateAcceptsValidTopologies(t *testing.T) {
	disconnected := triangle()
	disconnected.Routers = append(disconnected.Routers, Router{ID: 4, Name: "isolated"})

	tests := map[string]*Topology{
		"triangle":     triangle(),
		"empty":        New("empty"),
		"disconnected": disconnected,
	}
	for name, topo := range tests {
		t.Run(name, func(t *testing.T) {
			if err := topo.Validate(); err != nil {
				t.Errorf("Validate() = %v, want nil", err)
			}
		})
	}
}

func TestValidateRejectsInvalidTopologies(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*Topology)
		// want is the single issue expected; Message is matched as a substring.
		want Issue
	}{
		{
			name:   "unsupported version",
			modify: func(t *Topology) { t.Version = 99 },
			want:   Issue{Message: "unsupported format version 99"},
		},
		{
			name:   "zero reference bandwidth",
			modify: func(t *Topology) { t.ReferenceBandwidthKbps = 0 },
			want:   Issue{Message: "reference bandwidth must be positive"},
		},
		{
			name:   "non-positive router ID",
			modify: func(t *Topology) { t.Routers = append(t.Routers, Router{ID: -1}) },
			want:   Issue{RouterID: -1, Message: "router ID must be positive"},
		},
		{
			name:   "duplicate router ID",
			modify: func(t *Topology) { t.Routers = append(t.Routers, Router{ID: 2, Name: "copy"}) },
			want:   Issue{RouterID: 2, Message: "duplicate router ID"},
		},
		{
			name:   "NaN position",
			modify: func(t *Topology) { t.Routers[0].X = math.NaN() },
			want:   Issue{RouterID: 1, Message: "position must be finite"},
		},
		{
			name:   "non-positive link ID",
			modify: func(t *Topology) { t.Links[0].ID = 0 },
			want:   Issue{LinkID: 0, Message: "link ID must be positive"},
		},
		{
			name: "duplicate link ID",
			modify: func(t *Topology) {
				t.Routers = append(t.Routers, Router{ID: 4})
				t.Links = append(t.Links, Link{ID: 1, A: 1, B: 4, BandwidthKbps: 1000})
			},
			want: Issue{LinkID: 1, Message: "duplicate link ID"},
		},
		{
			name:   "missing endpoint",
			modify: func(t *Topology) { t.Links[0].B = 42 },
			want:   Issue{LinkID: 1, Message: "endpoint router 42 does not exist"},
		},
		{
			name:   "self-loop",
			modify: func(t *Topology) { t.Links[0].B = 1 },
			want:   Issue{LinkID: 1, Message: "connects router 1 to itself"},
		},
		{
			name: "parallel link in reverse direction",
			modify: func(t *Topology) {
				t.Links = append(t.Links, Link{ID: 4, A: 2, B: 1, BandwidthKbps: 1000})
			},
			want: Issue{LinkID: 4, Message: "routers 1 and 2 are already connected by link 1"},
		},
		{
			name:   "zero bandwidth",
			modify: func(t *Topology) { t.Links[1].BandwidthKbps = 0 },
			want:   Issue{LinkID: 2, Message: "bandwidth must be positive"},
		},
		{
			name:   "negative delay",
			modify: func(t *Topology) { t.Links[1].DelayUs = -1 },
			want:   Issue{LinkID: 2, Message: "delay must not be negative"},
		},
		{
			name:   "negative cost",
			modify: func(t *Topology) { t.Links[1].Cost = -3 },
			want:   Issue{LinkID: 2, Message: "cost must be 0 (auto) or in range [1, 65535]"},
		},
		{
			name:   "cost above maximum",
			modify: func(t *Topology) { t.Links[1].Cost = MaxCost + 1 },
			want:   Issue{LinkID: 2, Message: "cost must be"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			topo := triangle()
			tt.modify(topo)

			issues := validationIssues(t, topo.Validate())
			if len(issues) != 1 {
				t.Fatalf("got %d issues, want 1: %v", len(issues), issues)
			}
			got := issues[0]
			if got.RouterID != tt.want.RouterID || got.LinkID != tt.want.LinkID ||
				!strings.Contains(got.Message, tt.want.Message) {
				t.Errorf("issue = %+v, want %+v (message as substring)", got, tt.want)
			}
		})
	}
}

func TestValidateReportsAllIssues(t *testing.T) {
	topo := triangle()
	topo.ReferenceBandwidthKbps = -1
	topo.Links[0].BandwidthKbps = 0
	topo.Links[2].DelayUs = -10

	issues := validationIssues(t, topo.Validate())
	if len(issues) != 3 {
		t.Fatalf("got %d issues, want 3: %v", len(issues), issues)
	}
}

func TestValidationErrorMessage(t *testing.T) {
	err := &ValidationError{Issues: []Issue{
		{Message: "global problem"},
		{RouterID: 3, Message: "router problem"},
		{LinkID: 7, Message: "link problem"},
	}}
	want := "invalid topology (3 problem(s)): global problem; router 3: router problem; link 7: link problem"
	if got := err.Error(); got != want {
		t.Errorf("Error() =\n%q\nwant\n%q", got, want)
	}
}

// validationIssues asserts that err is a *ValidationError and returns its issues.
func validationIssues(t *testing.T, err error) []Issue {
	t.Helper()
	var verr *ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("Validate() = %v, want *ValidationError", err)
	}
	return verr.Issues
}
