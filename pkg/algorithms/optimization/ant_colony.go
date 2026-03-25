package optimization

import (
	"math"
	"math/rand"
)

// AntColonyOptimization implements ACO for optimization
type AntColonyOptimization struct {
	NumAnts       int
	NumIterations int
	Alpha         float64 // Pheromone importance
	Beta          float64 // Heuristic importance
	Rho           float64 // Evaporation rate
	Q             float64 // Pheromone deposit
	Graph         [][]float64 // Distance matrix
	Pheromone     [][]float64
	BestTour      []int
	BestLength    float64
	RandomState   *rand.Rand
}

// ACOResult represents ACO result
type ACOResult struct {
	BestTour      []int
	BestLength    float64
	Iterations    int
	Converged     bool
}

// NewAntColonyOptimization creates a new ACO instance
func NewAntColonyOptimization(numAnts, numIterations int, alpha, beta, rho, q float64, randomState *rand.Rand) *AntColonyOptimization {
	if randomState == nil {
		randomState = rand.New(rand.NewSource(42))
	}
	if alpha <= 0 {
		alpha = 1.0
	}
	if beta <= 0 {
		beta = 2.0
	}
	if rho <= 0 || rho >= 1 {
		rho = 0.1
	}
	if q <= 0 {
		q = 100.0
	}

	return &AntColonyOptimization{
		NumAnts:       numAnts,
		NumIterations: numIterations,
		Alpha:         alpha,
		Beta:          beta,
		Rho:           rho,
		Q:             q,
		RandomState:   randomState,
	}
}

// Solve solves TSP using ACO
func (aco *AntColonyOptimization) Solve(distanceMatrix [][]float64, startNode int) *ACOResult {
	aco.Graph = distanceMatrix
	numNodes := len(distanceMatrix)

	// Initialize pheromone
	aco.Pheromone = make([][]float64, numNodes)
	initialPheromone := 1.0
	for i := 0; i < numNodes; i++ {
		aco.Pheromone[i] = make([]float64, numNodes)
		for j := 0; j < numNodes; j++ {
			if i != j {
				aco.Pheromone[i][j] = initialPheromone
			}
		}
	}

	aco.BestLength = math.Inf(1)

	// Main loop
	for iter := 0; iter < aco.NumIterations; iter++ {
		// Each ant constructs a solution
		tours := make([][]int, aco.NumAnts)
		tourLengths := make([]float64, aco.NumAnts)

		for ant := 0; ant < aco.NumAnts; ant++ {
			tour := aco.constructTour(startNode)
			tours[ant] = tour
			tourLengths[ant] = aco.calculateTourLength(tour)

			// Update best
			if tourLengths[ant] < aco.BestLength {
				aco.BestLength = tourLengths[ant]
				aco.BestTour = make([]int, len(tour))
				copy(aco.BestTour, tour)
			}
		}

		// Update pheromone
		aco.updatePheromone(tours, tourLengths)
	}

	return &ACOResult{
		BestTour:   aco.BestTour,
		BestLength: aco.BestLength,
		Iterations: aco.NumIterations,
		Converged:  true,
	}
}

// constructTour constructs a tour for one ant
func (aco *AntColonyOptimization) constructTour(startNode int) []int {
	numNodes := len(aco.Graph)
	tour := make([]int, 0, numNodes)
	visited := make(map[int]bool)

	currentNode := startNode
	tour = append(tour, currentNode)
	visited[currentNode] = true

	for len(tour) < numNodes {
		nextNode := aco.selectNextNode(currentNode, visited)
		tour = append(tour, nextNode)
		visited[nextNode] = true
		currentNode = nextNode
	}

	return tour
}

// selectNextNode selects next node using probability
func (aco *AntColonyOptimization) selectNextNode(currentNode int, visited map[int]bool) int {
	numNodes := len(aco.Graph)
	probs := make([]float64, numNodes)
	totalProb := 0.0

	for node := 0; node < numNodes; node++ {
		if visited[node] || node == currentNode {
			probs[node] = 0.0
			continue
		}

		// Probability = (pheromone^alpha) * (heuristic^beta)
		pheromone := math.Pow(aco.Pheromone[currentNode][node], aco.Alpha)
		heuristic := 1.0 / aco.Graph[currentNode][node] // Inverse distance
		heuristic = math.Pow(heuristic, aco.Beta)

		probs[node] = pheromone * heuristic
		totalProb += probs[node]
	}

	// Sample
	if totalProb == 0 {
		// Random selection
		for node := 0; node < numNodes; node++ {
			if !visited[node] && node != currentNode {
				return node
			}
		}
		return currentNode
	}

	r := aco.RandomState.Float64() * totalProb
	cumSum := 0.0
	for node := 0; node < numNodes; node++ {
		cumSum += probs[node]
		if cumSum >= r {
			return node
		}
	}

	return currentNode
}

// calculateTourLength calculates total tour length
func (aco *AntColonyOptimization) calculateTourLength(tour []int) float64 {
	length := 0.0
	for i := 0; i < len(tour)-1; i++ {
		length += aco.Graph[tour[i]][tour[i+1]]
	}
	// Close tour
	if len(tour) > 0 {
		length += aco.Graph[tour[len(tour)-1]][tour[0]]
	}
	return length
}

// updatePheromone updates pheromone trails
func (aco *AntColonyOptimization) updatePheromone(tours [][]int, tourLengths []float64) {
	numNodes := len(aco.Graph)

	// Evaporation
	for i := 0; i < numNodes; i++ {
		for j := 0; j < numNodes; j++ {
			aco.Pheromone[i][j] *= (1.0 - aco.Rho)
		}
	}

	// Deposit pheromone
	for ant, tour := range tours {
		deltaPheromone := aco.Q / tourLengths[ant]

		for i := 0; i < len(tour)-1; i++ {
			aco.Pheromone[tour[i]][tour[i+1]] += deltaPheromone
			aco.Pheromone[tour[i+1]][tour[i]] += deltaPheromone // Undirected
		}

		// Close tour
		if len(tour) > 0 {
			aco.Pheromone[tour[len(tour)-1]][tour[0]] += deltaPheromone
			aco.Pheromone[tour[0]][tour[len(tour)-1]] += deltaPheromone
		}
	}
}

