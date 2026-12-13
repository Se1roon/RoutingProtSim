package spf

import (
	"routingprotsim/internal/pq"
	"routingprotsim/internal/topology"
)

// StepKind is the type of a single step of the algorithm.
type StepKind string

const (
	// StepStart: the source gets distance 0 and enters the queue.
	StepStart StepKind = "start"
	// StepSelect: Router with the smallest distance leaves the queue; its distance is final.
	StepSelect StepKind = "select"
	// StepSkip: the edge leads to a router whose distance is already final.
	StepSkip StepKind = "skip"
	// StepDiscover: Neighbor is reached for the first time and enters the queue.
	StepDiscover StepKind = "discover"
	// StepDecrease: a shorter path to Neighbor is found; its priority in the queue decreases.
	StepDecrease StepKind = "decrease"
	// StepTieWin: an equal-cost path through a lower-ID predecessor; Router becomes the parent.
	StepTieWin StepKind = "tie-win"
	// StepTieLose: an equal-cost path through a higher-ID predecessor; nothing changes.
	StepTieLose StepKind = "tie-lose"
	// StepNoImprove: the path through Router is longer; nothing changes.
	StepNoImprove StepKind = "no-improve"
	// StepDone: the queue is empty and the algorithm ends.
	StepDone StepKind = "done"
)

// Step is one event of the algorithm, recorded for the step-by-step visualisation.
//
// Steps describe only what changed. The state after step k is obtained by replaying steps 0..k:
// StepSelect finalizes Router; StepDiscover, StepDecrease and StepTieWin set the distance of
// Neighbor to Distance and its parent to Router (via Link).
type Step struct {
	Kind StepKind
	// Router is the selected router, or the router whose edge is examined. None for StepDone.
	Router int
	// Neighbor and Link describe the examined edge; None for steps that are not about an edge.
	Neighbor int
	Link     int
	// Distance is the final distance of Router for StepSelect, or the distance of Neighbor
	// through Router for edge steps.
	Distance int64
	// PreviousDistance and PreviousParent are the state of Neighbor before an edge step.
	PreviousDistance int64
	PreviousParent   int
	// Queue is the contents of the priority queue after the step, in pop order.
	Queue []pq.Item[int64]
}

// Trace runs the same algorithm as Compute and additionally returns the list of its steps.
// It is meant for small networks: every step holds a copy of the queue.
func Trace(g *topology.Graph, source int) (*Tree, []Step) {
	tr := &tracer{}
	tree := run(g, source, tr)
	return tree, tr.steps
}

// tracer records steps. A nil *tracer records nothing, so the fast path pays only a nil check.
type tracer struct {
	queue *pq.IndexedMinHeap[int64]
	steps []Step
}

func (tr *tracer) attach(queue *pq.IndexedMinHeap[int64]) {
	if tr != nil {
		tr.queue = queue
	}
}

func (tr *tracer) record(s Step) {
	if tr == nil {
		return
	}
	s.Queue = tr.queue.Items()
	tr.steps = append(tr.steps, s)
}
