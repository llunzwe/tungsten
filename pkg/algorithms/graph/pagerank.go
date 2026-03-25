package graph

import (
	"math"
)

// PageRank implements PageRank algorithm
type PageRank struct {
	Graph         map[int][]int // node -> neighbors
	DampingFactor float64
	MaxIterations int
	Tolerance     float64
}

// PageRankResult represents PageRank result
type PageRankResult struct {
	Scores      map[int]float64
	Iterations  int
	Converged   bool
}

// NewPageRank creates a new PageRank instance
func NewPageRank(dampingFactor float64, maxIterations int, tolerance float64) *PageRank {
	if dampingFactor <= 0 || dampingFactor >= 1 {
		dampingFactor = 0.85
	}
	if maxIterations <= 0 {
		maxIterations = 100
	}
	if tolerance <= 0 {
		tolerance = 1e-6
	}

	return &PageRank{
		DampingFactor: dampingFactor,
		MaxIterations: maxIterations,
		Tolerance:     tolerance,
	}
}

// Calculate calculates PageRank scores
func (pr *PageRank) Calculate(graph map[int][]int) *PageRankResult {
	pr.Graph = graph

	// Get all nodes
	nodes := make(map[int]bool)
	for node, neighbors := range graph {
		nodes[node] = true
		for _, neighbor := range neighbors {
			nodes[neighbor] = true
		}
	}

	numNodes := len(nodes)
	if numNodes == 0 {
		return &PageRankResult{Scores: make(map[int]float64)}
	}

	// Initialize scores uniformly
	scores := make(map[int]float64)
	initialScore := 1.0 / float64(numNodes)
	for node := range nodes {
		scores[node] = initialScore
	}

	// Calculate out-degrees
	outDegrees := make(map[int]int)
	for node, neighbors := range graph {
		outDegrees[node] = len(neighbors)
	}

	// Iterate until convergence
	for iter := 0; iter < pr.MaxIterations; iter++ {
		newScores := make(map[int]float64)
		for node := range nodes {
			newScores[node] = (1.0 - pr.DampingFactor) / float64(numNodes)
		}

		// Calculate contribution from incoming links
		for node, neighbors := range graph {
			if outDegrees[node] > 0 {
				contribution := scores[node] / float64(outDegrees[node])
				for _, neighbor := range neighbors {
					newScores[neighbor] += pr.DampingFactor * contribution
				}
			} else {
				// Dangling node: distribute to all nodes
				contribution := scores[node] / float64(numNodes)
				for targetNode := range nodes {
					newScores[targetNode] += pr.DampingFactor * contribution
				}
			}
		}

		// Check convergence
		maxDiff := 0.0
		for node := range nodes {
			diff := math.Abs(newScores[node] - scores[node])
			if diff > maxDiff {
				maxDiff = diff
			}
		}

		scores = newScores

		if maxDiff < pr.Tolerance {
			return &PageRankResult{
				Scores:     scores,
				Iterations: iter + 1,
				Converged:  true,
			}
		}
	}

	return &PageRankResult{
		Scores:     scores,
		Iterations: pr.MaxIterations,
		Converged:  false,
	}
}

