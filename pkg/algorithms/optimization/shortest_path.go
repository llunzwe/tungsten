package optimization

import (
	"container/heap"
	"math"
)

// Graph represents a weighted graph
type Graph struct {
	Nodes map[int][]Edge
}

// Edge represents an edge in the graph
type Edge struct {
	To     int
	Weight float64
}

// PathResult represents shortest path result
type PathResult struct {
	Path      []int
	Distance  float64
	Found     bool
	Distances map[int]float64
}

// NewGraph creates a new graph
func NewGraph() *Graph {
	return &Graph{
		Nodes: make(map[int][]Edge),
	}
}

// AddEdge adds a directed edge to the graph
func (g *Graph) AddEdge(from, to int, weight float64) {
	if g.Nodes[from] == nil {
		g.Nodes[from] = make([]Edge, 0)
	}
	g.Nodes[from] = append(g.Nodes[from], Edge{To: to, Weight: weight})
}

// AddBidirectionalEdge adds a bidirectional edge
func (g *Graph) AddBidirectionalEdge(from, to int, weight float64) {
	g.AddEdge(from, to, weight)
	g.AddEdge(to, from, weight)
}

// Dijkstra implements Dijkstra's shortest path algorithm
func (g *Graph) Dijkstra(start, end int) *PathResult {
	if g.Nodes[start] == nil {
		return &PathResult{Found: false}
	}

	distances := make(map[int]float64)
	previous := make(map[int]int)
	visited := make(map[int]bool)
	pq := make(PriorityQueue, 0)

	// Initialize distances
	for node := range g.Nodes {
		distances[node] = math.Inf(1)
	}
	distances[start] = 0

	heap.Push(&pq, &Item{Value: start, Priority: 0})

	for pq.Len() > 0 {
		item := heap.Pop(&pq).(*Item)
		current := item.Value.(int)

		if visited[current] {
			continue
		}
		visited[current] = true

		if current == end {
			// Reconstruct path
			path := make([]int, 0)
			for node := end; node != start; node = previous[node] {
				path = append([]int{node}, path...)
			}
			path = append([]int{start}, path...)

			return &PathResult{
				Path:      path,
				Distance:  distances[end],
				Found:     true,
				Distances: distances,
			}
		}

		// Explore neighbors
		for _, edge := range g.Nodes[current] {
			if !visited[edge.To] {
				newDist := distances[current] + edge.Weight
				if newDist < distances[edge.To] {
					distances[edge.To] = newDist
					previous[edge.To] = current
					heap.Push(&pq, &Item{Value: edge.To, Priority: newDist})
				}
			}
		}
	}

	return &PathResult{Found: false, Distances: distances}
}

// AStar implements A* algorithm with heuristic
type Heuristic func(int, int) float64

// AStar finds shortest path using A* algorithm
func (g *Graph) AStar(start, end int, heuristic Heuristic) *PathResult {
	if g.Nodes[start] == nil {
		return &PathResult{Found: false}
	}

	distances := make(map[int]float64)
	gScores := make(map[int]float64)
	previous := make(map[int]int)
	visited := make(map[int]bool)
	pq := make(PriorityQueue, 0)

	// Initialize
	for node := range g.Nodes {
		distances[node] = math.Inf(1)
		gScores[node] = math.Inf(1)
	}
	distances[start] = 0
	gScores[start] = 0

	heap.Push(&pq, &Item{Value: start, Priority: heuristic(start, end)})

	for pq.Len() > 0 {
		item := heap.Pop(&pq).(*Item)
		current := item.Value.(int)

		if visited[current] {
			continue
		}
		visited[current] = true

		if current == end {
			// Reconstruct path
			path := make([]int, 0)
			for node := end; node != start; node = previous[node] {
				path = append([]int{node}, path...)
			}
			path = append([]int{start}, path...)

			return &PathResult{
				Path:      path,
				Distance:  gScores[end],
				Found:     true,
				Distances: distances,
			}
		}

		// Explore neighbors
		for _, edge := range g.Nodes[current] {
			if !visited[edge.To] {
				tentativeGScore := gScores[current] + edge.Weight
				if tentativeGScore < gScores[edge.To] {
					previous[edge.To] = current
					gScores[edge.To] = tentativeGScore
					fScore := tentativeGScore + heuristic(edge.To, end)
					distances[edge.To] = fScore
					heap.Push(&pq, &Item{Value: edge.To, Priority: fScore})
				}
			}
		}
	}

	return &PathResult{Found: false, Distances: distances}
}

// PriorityQueue for Dijkstra/A*
type PriorityQueue []*Item

type Item struct {
	Value    interface{}
	Priority float64
	Index    int
}

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].Priority < pq[j].Priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].Index = i
	pq[j].Index = j
}

func (pq *PriorityQueue) Push(x interface{}) {
	n := len(*pq)
	item := x.(*Item)
	item.Index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.Index = -1
	*pq = old[0 : n-1]
	return item
}


