package graph

import (
	"math"
)

// CommunityDetection implements Louvain algorithm for community detection
type CommunityDetection struct {
	graph         *Graph
	communities   map[int]int // node -> community
	modularity    float64
	resolution    float64
}

// CommunityResult represents community detection result
type CommunityResult struct {
	Communities   map[int][]int // community -> nodes
	Modularity    float64
	NumCommunities int
	NodeCommunities map[int]int
}

// NewCommunityDetection creates a new community detection instance
func NewCommunityDetection(graph *Graph, resolution float64) *CommunityDetection {
	if resolution <= 0 {
		resolution = 1.0
	}
	return &CommunityDetection{
		graph:      graph,
		communities: make(map[int]int),
		resolution: resolution,
	}
}

// Louvain performs Louvain community detection algorithm
func (cd *CommunityDetection) Louvain() *CommunityResult {
	if cd.graph == nil || len(cd.graph.Nodes) == 0 {
		return &CommunityResult{
			Communities:     make(map[int][]int),
			NodeCommunities: make(map[int]int),
		}
	}

	// Initialize: each node in its own community
	nodes := cd.getAllNodes()
	for i, node := range nodes {
		cd.communities[node] = i
	}

	// Iterate until convergence
	maxIterations := 100
	for iter := 0; iter < maxIterations; iter++ {
		improved := false

		// Phase 1: Local moving
		for _, node := range nodes {
			bestCommunity := cd.findBestCommunity(node)
			if bestCommunity != cd.communities[node] {
				cd.communities[node] = bestCommunity
				improved = true
			}
		}

		if !improved {
			break
		}

		// Phase 2: Aggregation
		cd.aggregateCommunities()
	}

	// Calculate final modularity
	cd.modularity = cd.calculateModularity()

	// Build result
	return cd.buildResult()
}

// findBestCommunity finds the community that maximizes modularity gain
func (cd *CommunityDetection) findBestCommunity(node int) int {
	currentCommunity := cd.communities[node]
	bestCommunity := currentCommunity
	maxGain := 0.0

	// Try moving to each neighbor's community
	neighbors := cd.graph.Nodes[node]
	communitiesToTry := make(map[int]bool)
	communitiesToTry[currentCommunity] = true

	for _, edge := range neighbors {
		neighborCommunity := cd.communities[edge.To]
		communitiesToTry[neighborCommunity] = true
	}

	// Calculate gain for each community
	for community := range communitiesToTry {
		gain := cd.calculateModularityGain(node, currentCommunity, community)
		if gain > maxGain {
			maxGain = gain
			bestCommunity = community
		}
	}

	return bestCommunity
}

// calculateModularityGain calculates modularity gain from moving node
func (cd *CommunityDetection) calculateModularityGain(node, fromCommunity, toCommunity int) float64 {
	if fromCommunity == toCommunity {
		return 0.0
	}

	// Calculate degrees and edges
	ki := cd.getNodeDegree(node)
	kiIn := cd.getNodeDegreeInCommunity(node, toCommunity)
	sigmaTot := cd.getCommunityTotalDegree(toCommunity)
	m := cd.getTotalEdges()

	if m == 0 {
		return 0.0
	}

	// Modularity gain formula
	gain := (kiIn - ki*sigmaTot/(2*m)) - (cd.getNodeDegreeInCommunity(node, fromCommunity) - ki*cd.getCommunityTotalDegree(fromCommunity)/(2*m))

	return gain
}

// calculateModularity calculates overall modularity
func (cd *CommunityDetection) calculateModularity() float64 {
	m := cd.getTotalEdges()
	if m == 0 {
		return 0.0
	}

	modularity := 0.0
	communities := cd.getCommunities()

	for _, community := range communities {
		sigmaIn := cd.getCommunityInternalDegreeSet(community)
		sigmaTot := cd.getCommunityTotalDegreeSet(community)
		modularity += (sigmaIn/(2*m) - math.Pow(sigmaTot/(2*m), 2))
	}

	return modularity
}

// aggregateCommunities aggregates nodes in same community
func (cd *CommunityDetection) aggregateCommunities() {
	// Create new graph with communities as nodes
	communityGraph := NewGraph()
	communityEdges := make(map[int]map[int]float64)

	// Build community edges
	for node, edges := range cd.graph.Nodes {
		nodeCommunity := cd.communities[node]
		if communityEdges[nodeCommunity] == nil {
			communityEdges[nodeCommunity] = make(map[int]float64)
		}

		for _, edge := range edges {
			neighborCommunity := cd.communities[edge.To]
			if nodeCommunity != neighborCommunity {
				communityEdges[nodeCommunity][neighborCommunity] += edge.Weight
			}
		}
	}

	// Create new graph
	for fromComm, edges := range communityEdges {
		for toComm, weight := range edges {
			communityGraph.AddEdge(fromComm, toComm, weight)
		}
	}

	// Update graph and communities
	cd.graph = communityGraph
	newCommunities := make(map[int]int)
	for node, oldComm := range cd.communities {
		// Map to new community ID
		newCommunities[node] = oldComm
	}
	cd.communities = newCommunities
}

// Helper methods

func (cd *CommunityDetection) getAllNodes() []int {
	nodes := make(map[int]bool)
	for node := range cd.graph.Nodes {
		nodes[node] = true
	}

	result := make([]int, 0, len(nodes))
	for node := range nodes {
		result = append(result, node)
	}

	return result
}

func (cd *CommunityDetection) getNodeDegree(node int) float64 {
	degree := 0.0
	for _, edge := range cd.graph.Nodes[node] {
		degree += edge.Weight
	}
	return degree
}

func (cd *CommunityDetection) getNodeDegreeInCommunity(node, community int) float64 {
	degree := 0.0
	for _, edge := range cd.graph.Nodes[node] {
		if cd.communities[edge.To] == community {
			degree += edge.Weight
		}
	}
	return degree
}

func (cd *CommunityDetection) getCommunityTotalDegree(community int) float64 {
	degree := 0.0
	for node, comm := range cd.communities {
		if comm == community {
			degree += cd.getNodeDegree(node)
		}
	}
	return degree
}

func (cd *CommunityDetection) getCommunityTotalDegreeSet(community map[int]bool) float64 {
	degree := 0.0
	for node := range community {
		degree += cd.getNodeDegree(node)
	}
	return degree
}

func (cd *CommunityDetection) getCommunityInternalDegree(community int) float64 {
	internal := 0.0
	for node, comm := range cd.communities {
		if comm == community {
			for _, edge := range cd.graph.Nodes[node] {
				if cd.communities[edge.To] == community {
					internal += edge.Weight
				}
			}
		}
	}
	return internal / 2.0 // Each edge counted twice
}

func (cd *CommunityDetection) getCommunityInternalDegreeSet(community map[int]bool) float64 {
	internal := 0.0
	for node := range community {
		for _, edge := range cd.graph.Nodes[node] {
			if community[edge.To] {
				internal += edge.Weight
			}
		}
	}
	return internal / 2.0
}

func (cd *CommunityDetection) getTotalEdges() float64 {
	total := 0.0
	for _, edges := range cd.graph.Nodes {
		for _, edge := range edges {
			total += edge.Weight
		}
	}
	return total / 2.0 // Undirected graph
}

func (cd *CommunityDetection) getCommunities() []map[int]bool {
	communityMap := make(map[int]map[int]bool)
	for node, comm := range cd.communities {
		if communityMap[comm] == nil {
			communityMap[comm] = make(map[int]bool)
		}
		communityMap[comm][node] = true
	}

	communities := make([]map[int]bool, 0, len(communityMap))
	for _, comm := range communityMap {
		communities = append(communities, comm)
	}

	return communities
}

func (cd *CommunityDetection) buildResult() *CommunityResult {
	communityMap := make(map[int][]int)
	for node, comm := range cd.communities {
		communityMap[comm] = append(communityMap[comm], node)
	}

	return &CommunityResult{
		Communities:     communityMap,
		Modularity:      cd.modularity,
		NumCommunities:  len(communityMap),
		NodeCommunities: cd.communities,
	}
}

// Graph represents a weighted graph for community detection
type Graph struct {
	Nodes map[int][]Edge
}

// Edge represents an edge
type Edge struct {
	To     int
	Weight float64
}

// NewGraph creates a new graph
func NewGraph() *Graph {
	return &Graph{
		Nodes: make(map[int][]Edge),
	}
}

// AddEdge adds an edge
func (g *Graph) AddEdge(from, to int, weight float64) {
	if g.Nodes[from] == nil {
		g.Nodes[from] = make([]Edge, 0)
	}
	g.Nodes[from] = append(g.Nodes[from], Edge{To: to, Weight: weight})
}


