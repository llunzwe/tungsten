package optimization

import (
	"math"
)

// MinCostFlow implements minimum cost flow algorithm
type MinCostFlow struct {
	NumNodes int
	Edges    []FlowEdge
}

// FlowEdge represents an edge in flow network
type FlowEdge struct {
	From     int
	To       int
	Capacity int
	Cost     float64
	Flow     int
}

// MinCostFlowResult represents result
type MinCostFlowResult struct {
	TotalFlow    int
	TotalCost    float64
	Flow         []FlowEdge
	Feasible     bool
}

// NewMinCostFlow creates a new min cost flow instance
func NewMinCostFlow(numNodes int) *MinCostFlow {
	return &MinCostFlow{
		NumNodes: numNodes,
		Edges:    make([]FlowEdge, 0),
	}
}

// AddEdge adds an edge to the network
func (mcf *MinCostFlow) AddEdge(from, to int, capacity int, cost float64) {
	mcf.Edges = append(mcf.Edges, FlowEdge{
		From:     from,
		To:       to,
		Capacity: capacity,
		Cost:     cost,
		Flow:     0,
	})
}

// Solve solves minimum cost flow problem
func (mcf *MinCostFlow) Solve(source, sink int, requiredFlow int) *MinCostFlowResult {
	// Use successive shortest path algorithm (simplified)
	// In production, would use more efficient algorithm

	totalFlow := 0
	totalCost := 0.0
	flow := make([]FlowEdge, len(mcf.Edges))
	copy(flow, mcf.Edges)

	for totalFlow < requiredFlow {
		// Find shortest path from source to sink
		path, pathCost := mcf.findShortestPath(flow, source, sink)
		if path == nil {
			break // No path found
		}

		// Find minimum residual capacity along path
		minCapacity := math.MaxInt
		for _, edgeIdx := range path {
			residual := flow[edgeIdx].Capacity - flow[edgeIdx].Flow
			if residual < minCapacity {
				minCapacity = residual
			}
		}

		// Send flow along path
		flowToSend := minCapacity
		if totalFlow+flowToSend > requiredFlow {
			flowToSend = requiredFlow - totalFlow
		}

		for _, edgeIdx := range path {
			flow[edgeIdx].Flow += flowToSend
		}

		totalFlow += flowToSend
		totalCost += pathCost * float64(flowToSend)
	}

	return &MinCostFlowResult{
		TotalFlow: totalFlow,
		TotalCost: totalCost,
		Flow:      flow,
		Feasible:  totalFlow == requiredFlow,
	}
}

// findShortestPath finds shortest path using Bellman-Ford
func (mcf *MinCostFlow) findShortestPath(flow []FlowEdge, source, sink int) ([]int, float64) {
	// Distance and predecessor arrays
	dist := make([]float64, mcf.NumNodes)
	pred := make([]int, mcf.NumNodes)
	edgeIdx := make([]int, mcf.NumNodes)

	for i := range dist {
		dist[i] = math.Inf(1)
		pred[i] = -1
	}
	dist[source] = 0.0

	// Relax edges
	for i := 0; i < mcf.NumNodes-1; i++ {
		for j, edge := range flow {
			if edge.Flow < edge.Capacity {
				// Forward edge
				if dist[edge.From] != math.Inf(1) {
					newDist := dist[edge.From] + edge.Cost
					if newDist < dist[edge.To] {
						dist[edge.To] = newDist
						pred[edge.To] = edge.From
						edgeIdx[edge.To] = j
					}
				}
			}
			if edge.Flow > 0 {
				// Backward edge (for residual graph)
				if dist[edge.To] != math.Inf(1) {
					newDist := dist[edge.To] - edge.Cost
					if newDist < dist[edge.From] {
						dist[edge.From] = newDist
						pred[edge.From] = edge.To
						edgeIdx[edge.From] = j
					}
				}
			}
		}
	}

	// Reconstruct path
	if dist[sink] == math.Inf(1) {
		return nil, 0.0
	}

	path := make([]int, 0)
	current := sink
	for current != source {
		if pred[current] == -1 {
			return nil, 0.0
		}
		path = append([]int{edgeIdx[current]}, path...)
		current = pred[current]
	}

	return path, dist[sink]
}

