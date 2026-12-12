package topology

import (
	"fmt"
	"math"
	"strings"
)

// Issue describes a single problem found in a topology. RouterID or LinkID points to the
// element that caused it (zero when the problem concerns the topology as a whole), so the
// editor can highlight it.
type Issue struct {
	RouterID RouterID `json:"routerId,omitempty"`
	LinkID   LinkID   `json:"linkId,omitempty"`
	Message  string   `json:"message"`
}

func (i Issue) String() string {
	switch {
	case i.LinkID != 0:
		return fmt.Sprintf("link %d: %s", i.LinkID, i.Message)
	case i.RouterID != 0:
		return fmt.Sprintf("router %d: %s", i.RouterID, i.Message)
	default:
		return i.Message
	}
}

// ValidationError is returned by Validate and lists every problem found.
type ValidationError struct {
	Issues []Issue
}

func (e *ValidationError) Error() string {
	parts := make([]string, len(e.Issues))
	for i, issue := range e.Issues {
		parts[i] = issue.String()
	}
	return fmt.Sprintf("invalid topology (%d problem(s)): %s", len(e.Issues), strings.Join(parts, "; "))
}

// Validate checks that the topology is well formed and can be used by the algorithms and the
// simulator. It returns nil or a *ValidationError listing all problems.
//
// An empty or disconnected topology is valid: the editor needs to represent networks under
// construction, and connectivity is a property of the network, not a format error.
func (t *Topology) Validate() error {
	var issues []Issue
	add := func(routerID RouterID, linkID LinkID, format string, args ...any) {
		issues = append(issues, Issue{RouterID: routerID, LinkID: linkID, Message: fmt.Sprintf(format, args...)})
	}

	if t.Version != FormatVersion {
		add(0, 0, "unsupported format version %d (expected %d)", t.Version, FormatVersion)
	}
	if t.ReferenceBandwidthKbps <= 0 {
		add(0, 0, "reference bandwidth must be positive, got %d kbps", t.ReferenceBandwidthKbps)
	}

	routers := make(map[RouterID]bool, len(t.Routers))
	for _, r := range t.Routers {
		if r.ID <= 0 {
			add(r.ID, 0, "router ID must be positive, got %d", r.ID)
		} else if routers[r.ID] {
			add(r.ID, 0, "duplicate router ID")
		}
		routers[r.ID] = true

		if !isFinite(r.X) || !isFinite(r.Y) {
			add(r.ID, 0, "position must be finite, got (%v, %v)", r.X, r.Y)
		}
	}

	// routerPair is an unordered pair of routers, used to detect parallel links.
	type routerPair struct{ lo, hi RouterID }
	links := make(map[LinkID]bool, len(t.Links))
	pairs := make(map[routerPair]LinkID, len(t.Links))
	for _, l := range t.Links {
		if l.ID <= 0 {
			add(0, l.ID, "link ID must be positive, got %d", l.ID)
		} else if links[l.ID] {
			add(0, l.ID, "duplicate link ID")
		}
		links[l.ID] = true

		for _, end := range []RouterID{l.A, l.B} {
			if !routers[end] {
				add(0, l.ID, "endpoint router %d does not exist", end)
			}
		}
		if l.A == l.B {
			add(0, l.ID, "link connects router %d to itself", l.A)
		} else {
			pair := routerPair{min(l.A, l.B), max(l.A, l.B)}
			if other, ok := pairs[pair]; ok {
				add(0, l.ID, "routers %d and %d are already connected by link %d", pair.lo, pair.hi, other)
			} else {
				pairs[pair] = l.ID
			}
		}

		if l.BandwidthKbps <= 0 {
			add(0, l.ID, "bandwidth must be positive, got %d kbps", l.BandwidthKbps)
		}
		if l.DelayUs < 0 {
			add(0, l.ID, "delay must not be negative, got %d us", l.DelayUs)
		}
		if l.Cost != AutoCost && (l.Cost < MinCost || l.Cost > MaxCost) {
			add(0, l.ID, "cost must be %d (auto) or in range [%d, %d], got %d", AutoCost, MinCost, MaxCost, l.Cost)
		}
	}

	if len(issues) > 0 {
		return &ValidationError{Issues: issues}
	}
	return nil
}

func isFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}
