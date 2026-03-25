package graph

import (
	"sort"
)

// MinimumSpanningTree implements MST algorithms
type MinimumSpanningTree struct {
	Edges []MSTEdge
	Nodes int
}

// MSTEdge represents an edge for MST
type MSTEdge struct {
	From   int
	To     int
	Weight float64
}

// MSTResult represents MST result
type MSTResult struct {
	Edges      []MSTEdge
	TotalWeight float64
	Tree       map[int][]int // Adjacency list
}

// NewMinimumSpanningTree creates a new MST instance
func NewMinimumSpanningTree(nodes int) *MinimumSpanningTree {
	return &MinimumSpanningTree{
		Nodes: nodes,
		Edges: make([]MSTEdge, 0),
	}
}

// AddEdge adds an edge
func (mst *MinimumSpanningTree) AddEdge(from, to int, weight float64) {
	mst.Edges = append(mst.Edges, MSTEdge{
		From:   from,
		To:     to,
		Weight: weight,
	})
}

// Kruskal finds MST using Kruskal's algorithm
func (mst *MinimumSpanningTree) Kruskal() *MSTResult {
	// Sort edges by weight
	sortedEdges := make([]MSTEdge, len(mst.Edges))
	copy(sortedEdges, mst.Edges)
	sort.Slice(sortedEdges, func(i, j int) bool {
		return sortedEdges[i].Weight < sortedEdges[j].Weight
	})

	// Union-Find for cycle detection
	parent := make([]int, mst.Nodes)
	rank := make([]int, mst.Nodes)
	for i := range parent {
		parent[i] = i
	}

	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x]) // Path compression
		}
		return parent[x]
	}

	union := func(x, y int) bool {
		rootX := find(x)
		rootY := find(y)

		if rootX == rootY {
			return false // Cycle detected
		}

		// Union by rank
		if rank[rootX] < rank[rootY] {
			parent[rootX] = rootY
		} else if rank[rootX] > rank[rootY] {
			parent[rootY] = rootX
		} else {
			parent[rootY] = rootX
			rank[rootX]++
		}
		return true
	}

	// Build MST
	mstEdges := make([]MSTEdge, 0)
	totalWeight := 0.0

	for _, edge := range sortedEdges {
		if union(edge.From, edge.To) {
			mstEdges = append(mstEdges, edge)
			totalWeight += edge.Weight

			if len(mstEdges) == mst.Nodes-1 {
				break // MST complete
			}
		}
	}

	// Build adjacency list
	tree := make(map[int][]int)
	for _, edge := range mstEdges {
		tree[edge.From] = append(tree[edge.From], edge.To)
		tree[edge.To] = append(tree[edge.To], edge.From)
	}

	return &MSTResult{
		Edges:       mstEdges,
		TotalWeight: totalWeight,
		Tree:        tree,
	}
}

// Prim finds MST using Prim's algorithm
func (mst *MinimumSpanningTree) Prim(startNode int) *MSTResult {
	// Initialize
	inMST := make(map[int]bool)
	key := make([]float64, mst.Nodes)
	parent := make([]int, mst.Nodes)

	for i := range key {
		key[i] = 1e10 // Infinity
		parent[i] = -1
	}

	key[startNode] = 0.0

	// Build MST
	mstEdges := make([]MSTEdge, 0)
	totalWeight := 0.0

	for len(inMST) < mst.Nodes {
		// Find node with minimum key not in MST
		u := -1
		minKey := 1e10

		for v := 0; v < mst.Nodes; v++ {
			if !inMST[v] && key[v] < minKey {
				minKey = key[v]
				u = v
			}
		}

		if u == -1 {
			break
		}

		inMST[u] = true

		// Add edge to MST
		if parent[u] != -1 {
			edge := MSTEdge{
				From:   parent[u],
				To:     u,
				Weight: key[u],
			}
			mstEdges = append(mstEdges, edge)
			totalWeight += key[u]
		}

		// Update keys of adjacent nodes
		for _, edge := range mst.Edges {
			v := -1
			if edge.From == u {
				v = edge.To
			} else if edge.To == u {
				v = edge.From
			}

			if v != -1 && !inMST[v] && edge.Weight < key[v] {
				key[v] = edge.Weight
				parent[v] = u
			}
		}
	}

	// Build adjacency list
	tree := make(map[int][]int)
	for _, edge := range mstEdges {
		tree[edge.From] = append(tree[edge.From], edge.To)
		tree[edge.To] = append(tree[edge.To], edge.From)
	}

	return &MSTResult{
		Edges:       mstEdges,
		TotalWeight: totalWeight,
		Tree:        tree,
	}
}

