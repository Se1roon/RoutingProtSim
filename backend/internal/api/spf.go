package api

import (
	"encoding/json"
	"net/http"

	"routingprotsim/internal/spf"
	"routingprotsim/internal/topology"
)

// maxTraceRouters limits the network size for trace requests: every step holds a copy of the
// priority queue, so the response grows with routers × steps.
const maxTraceRouters = 100

// spfRequest is the body of POST /api/spf.
type spfRequest struct {
	Topology json.RawMessage   `json:"topology"`
	Source   topology.RouterID `json:"source"`
	// Trace requests the list of algorithm steps for the visualisation.
	Trace bool `json:"trace"`
}

// spfResponse is the result of POST /api/spf. Routers and links are identified by their IDs;
// null stands for "none" (no parent, no link) or "infinity" (unreachable).
type spfResponse struct {
	Source topology.RouterID `json:"source"`
	// Routers holds the result for every router, in ascending ID order.
	Routers []spfRouter `json:"routers"`
	// Order lists the reachable routers in the order the algorithm finalized them.
	Order  []topology.RouterID `json:"order"`
	Routes []spfRoute          `json:"routes"`
	Steps  []spfStep           `json:"steps,omitempty"`
}

type spfRouter struct {
	ID         topology.RouterID  `json:"id"`
	Distance   *int64             `json:"distance"`
	Parent     *topology.RouterID `json:"parent"`
	ParentLink *topology.LinkID   `json:"parentLink"`
}

type spfRoute struct {
	Destination topology.RouterID `json:"destination"`
	NextHop     topology.RouterID `json:"nextHop"`
	Link        topology.LinkID   `json:"link"`
	Cost        int64             `json:"cost"`
}

// spfStep mirrors spf.Step. Fields that do not apply to the step kind are null.
type spfStep struct {
	Kind             spf.StepKind       `json:"kind"`
	Router           *topology.RouterID `json:"router"`
	Neighbor         *topology.RouterID `json:"neighbor"`
	Link             *topology.LinkID   `json:"link"`
	Distance         *int64             `json:"distance"`
	PreviousDistance *int64             `json:"previousDistance"`
	PreviousParent   *topology.RouterID `json:"previousParent"`
	Queue            []spfQueueItem     `json:"queue"`
}

type spfQueueItem struct {
	Router   topology.RouterID `json:"router"`
	Distance int64             `json:"distance"`
}

// handleSPF computes the shortest-path tree and routing table of one router.
func handleSPF(w http.ResponseWriter, r *http.Request) {
	var req spfRequest
	if err := decodeBody(w, r, &req); err != nil {
		writeRequestError(w, err)
		return
	}
	topo, err := decodeTopology(req.Topology)
	if err != nil {
		writeRequestError(w, err)
		return
	}
	g, err := topology.NewGraph(topo)
	if err != nil {
		writeRequestError(w, err)
		return
	}
	source, ok := g.RouterIndex(req.Source)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "source router %d does not exist", req.Source)
		return
	}

	var tree *spf.Tree
	var steps []spf.Step
	if req.Trace {
		if g.NumRouters() > maxTraceRouters {
			writeError(w, http.StatusUnprocessableEntity,
				"trace is limited to %d routers, the topology has %d", maxTraceRouters, g.NumRouters())
			return
		}
		tree, steps = spf.Trace(g, source)
	} else {
		tree = spf.Compute(g, source)
	}
	writeJSON(w, http.StatusOK, newSPFResponse(g, tree, steps))
}

// newSPFResponse converts the result from graph indices to IDs.
func newSPFResponse(g *topology.Graph, tree *spf.Tree, steps []spf.Step) spfResponse {
	ids := idMapper{g}
	resp := spfResponse{
		Source:  g.Router(tree.Source).ID,
		Routers: make([]spfRouter, g.NumRouters()),
		Order:   make([]topology.RouterID, len(tree.Order)),
	}
	for v := range g.NumRouters() {
		resp.Routers[v] = spfRouter{
			ID:         g.Router(v).ID,
			Distance:   distance(tree.Dist[v]),
			Parent:     ids.router(tree.Parent[v]),
			ParentLink: ids.link(tree.ParentLink[v]),
		}
	}
	for i, v := range tree.Order {
		resp.Order[i] = g.Router(v).ID
	}

	routes := tree.RoutingTable()
	resp.Routes = make([]spfRoute, len(routes))
	for i, rt := range routes {
		resp.Routes[i] = spfRoute{
			Destination: g.Router(rt.Destination).ID,
			NextHop:     g.Router(rt.NextHop).ID,
			Link:        g.Link(rt.Link).ID,
			Cost:        rt.Cost,
		}
	}

	if steps != nil {
		resp.Steps = make([]spfStep, len(steps))
		for i, s := range steps {
			resp.Steps[i] = newSPFStep(ids, s)
		}
	}
	return resp
}

func newSPFStep(ids idMapper, s spf.Step) spfStep {
	step := spfStep{
		Kind:   s.Kind,
		Router: ids.router(s.Router),
		Queue:  make([]spfQueueItem, len(s.Queue)),
	}
	for i, item := range s.Queue {
		step.Queue[i] = spfQueueItem{Router: ids.g.Router(item.Key).ID, Distance: item.Priority}
	}

	switch {
	case s.Neighbor != spf.None: // a step about an edge
		step.Neighbor = ids.router(s.Neighbor)
		step.Link = ids.link(s.Link)
		step.Distance = distance(s.Distance)
		step.PreviousDistance = distance(s.PreviousDistance)
		step.PreviousParent = ids.router(s.PreviousParent)
	case s.Kind == spf.StepStart || s.Kind == spf.StepSelect:
		step.Distance = distance(s.Distance)
	}
	return step
}

// idMapper translates graph indices to IDs; spf.None becomes nil (JSON null).
type idMapper struct{ g *topology.Graph }

func (m idMapper) router(i int) *topology.RouterID {
	if i == spf.None {
		return nil
	}
	id := m.g.Router(i).ID
	return &id
}

func (m idMapper) link(i int) *topology.LinkID {
	if i == spf.None {
		return nil
	}
	id := m.g.Link(i).ID
	return &id
}

// distance returns nil (JSON null) for spf.Infinity, which JavaScript numbers cannot represent
// exactly.
func distance(d int64) *int64 {
	if d == spf.Infinity {
		return nil
	}
	return &d
}
