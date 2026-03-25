package algorithms

import (
	"errors"
	"math"
	"math/rand"
	"sort"
	"time"
)

// OptimizationAlgorithms provides various optimization algorithms
type OptimizationAlgorithms struct {
	rng *rand.Rand
}

// NewOptimizationAlgorithms creates a new optimization algorithms instance
func NewOptimizationAlgorithms() *OptimizationAlgorithms {
	return &OptimizationAlgorithms{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// ObjectiveFunction represents a function to be optimized
type ObjectiveFunction func([]float64) float64

// Constraint represents a constraint function
type Constraint func([]float64) bool

// OptimizationResult represents the result of an optimization
type OptimizationResult struct {
	Solution   []float64
	Value      float64
	Iterations int
	Converged  bool
	Error      error
}

// GeneticAlgorithm implements genetic algorithm optimization
func (opt *OptimizationAlgorithms) GeneticAlgorithm(
	objective ObjectiveFunction,
	dimensions int,
	bounds [][2]float64,
	populationSize int,
	generations int,
	mutationRate float64,
	crossoverRate float64,
) *OptimizationResult {

	if len(bounds) != dimensions {
		return &OptimizationResult{Error: errors.New("bounds length must match dimensions")}
	}

	// Initialize population
	population := make([][]float64, populationSize)
	fitness := make([]float64, populationSize)

	for i := 0; i < populationSize; i++ {
		individual := make([]float64, dimensions)
		for j := 0; j < dimensions; j++ {
			individual[j] = bounds[j][0] + opt.rng.Float64()*(bounds[j][1]-bounds[j][0])
		}
		population[i] = individual
		fitness[i] = objective(individual)
	}

	bestSolution := make([]float64, dimensions)
	bestFitness := math.Inf(-1)

	for generation := 0; generation < generations; generation++ {
		// Find best individual
		for i, fit := range fitness {
			if fit > bestFitness {
				bestFitness = fit
				copy(bestSolution, population[i])
			}
		}

		// Selection, crossover, and mutation
		newPopulation := make([][]float64, populationSize)

		for i := 0; i < populationSize; i += 2 {
			// Tournament selection
			parent1 := opt.tournamentSelection(population, fitness, 3)
			parent2 := opt.tournamentSelection(population, fitness, 3)

			// Crossover
			child1, child2 := opt.crossover(parent1, parent2, crossoverRate)

			// Mutation
			opt.mutate(child1, bounds, mutationRate)
			opt.mutate(child2, bounds, mutationRate)

			newPopulation[i] = child1
			if i+1 < populationSize {
				newPopulation[i+1] = child2
			}
		}

		population = newPopulation

		// Evaluate new population
		for i, individual := range population {
			fitness[i] = objective(individual)
		}
	}

	// Final best solution
	for i, fit := range fitness {
		if fit > bestFitness {
			bestFitness = fit
			copy(bestSolution, population[i])
		}
	}

	return &OptimizationResult{
		Solution:   bestSolution,
		Value:      bestFitness,
		Iterations: generations,
		Converged:  true,
	}
}

// ParticleSwarmOptimization implements PSO algorithm
func (opt *OptimizationAlgorithms) ParticleSwarmOptimization(
	objective ObjectiveFunction,
	dimensions int,
	bounds [][2]float64,
	numParticles int,
	maxIterations int,
	w, c1, c2 float64,
) *OptimizationResult {

	if len(bounds) != dimensions {
		return &OptimizationResult{Error: errors.New("bounds length must match dimensions")}
	}

	// Initialize particles
	particles := make([][]float64, numParticles)
	velocities := make([][]float64, numParticles)
	personalBest := make([][]float64, numParticles)
	personalBestFitness := make([]float64, numParticles)

	globalBest := make([]float64, dimensions)
	globalBestFitness := math.Inf(1) // Minimization

	// Initialize swarm
	for i := 0; i < numParticles; i++ {
		particles[i] = make([]float64, dimensions)
		velocities[i] = make([]float64, dimensions)
		personalBest[i] = make([]float64, dimensions)

		for j := 0; j < dimensions; j++ {
			particles[i][j] = bounds[j][0] + opt.rng.Float64()*(bounds[j][1]-bounds[j][0])
			velocities[i][j] = opt.rng.Float64()*2 - 1 // Random velocity between -1 and 1
		}

		copy(personalBest[i], particles[i])
		personalBestFitness[i] = objective(particles[i])

		if personalBestFitness[i] < globalBestFitness {
			globalBestFitness = personalBestFitness[i]
			copy(globalBest, particles[i])
		}
	}

	// PSO iterations
	for iter := 0; iter < maxIterations; iter++ {
		for i := 0; i < numParticles; i++ {
			// Update velocity and position
			for j := 0; j < dimensions; j++ {
				r1 := opt.rng.Float64()
				r2 := opt.rng.Float64()

				velocities[i][j] = w*velocities[i][j] +
					c1*r1*(personalBest[i][j]-particles[i][j]) +
					c2*r2*(globalBest[j]-particles[i][j])

				particles[i][j] += velocities[i][j]

				// Apply bounds
				if particles[i][j] < bounds[j][0] {
					particles[i][j] = bounds[j][0]
				}
				if particles[i][j] > bounds[j][1] {
					particles[i][j] = bounds[j][1]
				}
			}

			// Evaluate fitness
			fitness := objective(particles[i])

			// Update personal best
			if fitness < personalBestFitness[i] {
				personalBestFitness[i] = fitness
				copy(personalBest[i], particles[i])

				// Update global best
				if fitness < globalBestFitness {
					globalBestFitness = fitness
					copy(globalBest, particles[i])
				}
			}
		}
	}

	return &OptimizationResult{
		Solution:   globalBest,
		Value:      globalBestFitness,
		Iterations: maxIterations,
		Converged:  true,
	}
}

// SimulatedAnnealing implements simulated annealing optimization
func (opt *OptimizationAlgorithms) SimulatedAnnealing(
	objective ObjectiveFunction,
	initialSolution []float64,
	bounds [][2]float64,
	initialTemp float64,
	finalTemp float64,
	coolingRate float64,
	maxIterations int,
) *OptimizationResult {

	dimensions := len(initialSolution)
	currentSolution := make([]float64, dimensions)
	copy(currentSolution, initialSolution)

	bestSolution := make([]float64, dimensions)
	copy(bestSolution, initialSolution)

	currentEnergy := objective(currentSolution)
	bestEnergy := currentEnergy
	temperature := initialTemp

	for iter := 0; iter < maxIterations && temperature > finalTemp; iter++ {
		// Generate neighbor solution
		neighbor := make([]float64, dimensions)
		copy(neighbor, currentSolution)

		// Random perturbation
		dimension := opt.rng.Intn(dimensions)
		perturbation := opt.rng.NormFloat64() * 0.1 * (bounds[dimension][1] - bounds[dimension][0])
		neighbor[dimension] += perturbation

		// Apply bounds
		if neighbor[dimension] < bounds[dimension][0] {
			neighbor[dimension] = bounds[dimension][0]
		}
		if neighbor[dimension] > bounds[dimension][1] {
			neighbor[dimension] = bounds[dimension][1]
		}

		neighborEnergy := objective(neighbor)

		// Accept or reject the neighbor
		if neighborEnergy < currentEnergy || opt.rng.Float64() < math.Exp(-(neighborEnergy-currentEnergy)/temperature) {
			copy(currentSolution, neighbor)
			currentEnergy = neighborEnergy

			if currentEnergy < bestEnergy {
				copy(bestSolution, currentSolution)
				bestEnergy = currentEnergy
			}
		}

		// Cool down
		temperature *= coolingRate
	}

	return &OptimizationResult{
		Solution:   bestSolution,
		Value:      bestEnergy,
		Iterations: maxIterations,
		Converged:  temperature <= finalTemp,
	}
}

// GradientDescent implements gradient descent optimization
func (opt *OptimizationAlgorithms) GradientDescent(
	objective ObjectiveFunction,
	gradient func([]float64) []float64,
	initialSolution []float64,
	learningRate float64,
	maxIterations int,
	tolerance float64,
) *OptimizationResult {

	dimensions := len(initialSolution)
	currentSolution := make([]float64, dimensions)
	copy(currentSolution, initialSolution)

	for iter := 0; iter < maxIterations; iter++ {
		grad := gradient(currentSolution)

		// Check convergence
		gradNorm := 0.0
		for _, g := range grad {
			gradNorm += g * g
		}
		gradNorm = math.Sqrt(gradNorm)

		if gradNorm < tolerance {
			return &OptimizationResult{
				Solution:   currentSolution,
				Value:      objective(currentSolution),
				Iterations: iter,
				Converged:  true,
			}
		}

		// Update solution
		for i := 0; i < dimensions; i++ {
			currentSolution[i] -= learningRate * grad[i]
		}
	}

	return &OptimizationResult{
		Solution:   currentSolution,
		Value:      objective(currentSolution),
		Iterations: maxIterations,
		Converged:  false,
	}
}

// LinearProgramming solves linear programming problems using simplex method
func (opt *OptimizationAlgorithms) LinearProgramming(
	c []float64, // Objective function coefficients
	A [][]float64, // Constraint matrix
	b []float64, // Constraint bounds
	maximize bool, // True for maximization, false for minimization
) *OptimizationResult {

	m := len(A) // Number of constraints
	n := len(c) // Number of variables

	if m == 0 || n == 0 {
		return &OptimizationResult{Error: errors.New("invalid problem dimensions")}
	}

	// Convert to standard form (add slack variables)
	tableau := make([][]float64, m+1)
	for i := 0; i <= m; i++ {
		tableau[i] = make([]float64, n+m+1)
	}

	// Set up tableau
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			tableau[i][j] = A[i][j]
		}
		tableau[i][n+i] = 1    // Slack variable
		tableau[i][n+m] = b[i] // RHS
	}

	// Objective function row
	for j := 0; j < n; j++ {
		if maximize {
			tableau[m][j] = -c[j]
		} else {
			tableau[m][j] = c[j]
		}
	}

	// Simplex iterations
	maxIter := 1000
	for iter := 0; iter < maxIter; iter++ {
		// Find entering variable (most negative in objective row)
		enteringCol := -1
		minValue := 0.0

		for j := 0; j < n+m; j++ {
			if tableau[m][j] < minValue {
				minValue = tableau[m][j]
				enteringCol = j
			}
		}

		if enteringCol == -1 {
			// Optimal solution found
			break
		}

		// Find leaving variable (minimum ratio test)
		leavingRow := -1
		minRatio := math.Inf(1)

		for i := 0; i < m; i++ {
			if tableau[i][enteringCol] > 0 {
				ratio := tableau[i][n+m] / tableau[i][enteringCol]
				if ratio < minRatio {
					minRatio = ratio
					leavingRow = i
				}
			}
		}

		if leavingRow == -1 {
			return &OptimizationResult{Error: errors.New("unbounded solution")}
		}

		// Pivot operation
		pivot := tableau[leavingRow][enteringCol]

		// Scale pivot row
		for j := 0; j <= n+m; j++ {
			tableau[leavingRow][j] /= pivot
		}

		// Eliminate other rows
		for i := 0; i <= m; i++ {
			if i != leavingRow {
				factor := tableau[i][enteringCol]
				for j := 0; j <= n+m; j++ {
					tableau[i][j] -= factor * tableau[leavingRow][j]
				}
			}
		}
	}

	// Extract solution
	solution := make([]float64, n)
	for j := 0; j < n; j++ {
		// Find basic variable
		basicRow := -1
		for i := 0; i < m; i++ {
			if math.Abs(tableau[i][j]-1) < 1e-10 {
				isBasic := true
				for k := 0; k < m; k++ {
					if k != i && math.Abs(tableau[k][j]) > 1e-10 {
						isBasic = false
						break
					}
				}
				if isBasic {
					basicRow = i
					break
				}
			}
		}

		if basicRow != -1 {
			solution[j] = tableau[basicRow][n+m]
		}
	}

	objectiveValue := tableau[m][n+m]
	if maximize {
		objectiveValue = -objectiveValue
	}

	return &OptimizationResult{
		Solution:   solution,
		Value:      objectiveValue,
		Iterations: maxIter,
		Converged:  true,
	}
}

// Helper methods for genetic algorithm

func (opt *OptimizationAlgorithms) tournamentSelection(population [][]float64, fitness []float64, tournamentSize int) []float64 {
	best := -1
	bestFitness := math.Inf(-1)

	for i := 0; i < tournamentSize; i++ {
		candidate := opt.rng.Intn(len(population))
		if fitness[candidate] > bestFitness {
			bestFitness = fitness[candidate]
			best = candidate
		}
	}

	return population[best]
}

func (opt *OptimizationAlgorithms) crossover(parent1, parent2 []float64, crossoverRate float64) ([]float64, []float64) {
	dimensions := len(parent1)
	child1 := make([]float64, dimensions)
	child2 := make([]float64, dimensions)

	if opt.rng.Float64() < crossoverRate {
		// Single-point crossover
		crossoverPoint := opt.rng.Intn(dimensions)

		for i := 0; i < dimensions; i++ {
			if i < crossoverPoint {
				child1[i] = parent1[i]
				child2[i] = parent2[i]
			} else {
				child1[i] = parent2[i]
				child2[i] = parent1[i]
			}
		}
	} else {
		copy(child1, parent1)
		copy(child2, parent2)
	}

	return child1, child2
}

func (opt *OptimizationAlgorithms) mutate(individual []float64, bounds [][2]float64, mutationRate float64) {
	for i := 0; i < len(individual); i++ {
		if opt.rng.Float64() < mutationRate {
			// Gaussian mutation
			mutation := opt.rng.NormFloat64() * 0.1 * (bounds[i][1] - bounds[i][0])
			individual[i] += mutation

			// Apply bounds
			if individual[i] < bounds[i][0] {
				individual[i] = bounds[i][0]
			}
			if individual[i] > bounds[i][1] {
				individual[i] = bounds[i][1]
			}
		}
	}
}

// Multi-objective optimization using NSGA-II
type MultiObjectiveResult struct {
	ParetoFront [][]float64
	Objectives  [][]float64
	Iterations  int
	Converged   bool
}

// NSGAII implements Non-dominated Sorting Genetic Algorithm II
func (opt *OptimizationAlgorithms) NSGAII(
	objectives []ObjectiveFunction,
	dimensions int,
	bounds [][2]float64,
	populationSize int,
	generations int,
	mutationRate float64,
	crossoverRate float64,
) *MultiObjectiveResult {

	// Initialize population
	population := make([][]float64, populationSize)
	for i := 0; i < populationSize; i++ {
		individual := make([]float64, dimensions)
		for j := 0; j < dimensions; j++ {
			individual[j] = bounds[j][0] + opt.rng.Float64()*(bounds[j][1]-bounds[j][0])
		}
		population[i] = individual
	}

	for generation := 0; generation < generations; generation++ {
		// Evaluate objectives
		objectiveValues := make([][]float64, populationSize)
		for i, individual := range population {
			objectiveValues[i] = make([]float64, len(objectives))
			for j, obj := range objectives {
				objectiveValues[i][j] = obj(individual)
			}
		}

		// Non-dominated sorting
		fronts := opt.nonDominatedSort(objectiveValues)

		// Create new population
		newPopulation := make([][]float64, 0, populationSize)
		newObjectives := make([][]float64, 0, populationSize)

		for _, front := range fronts {
			if len(newPopulation)+len(front) <= populationSize {
				// Add entire front
				for _, idx := range front {
					newPopulation = append(newPopulation, population[idx])
					newObjectives = append(newObjectives, objectiveValues[idx])
				}
			} else {
				// Calculate crowding distance and select best
				crowdingDistance := opt.calculateCrowdingDistance(front, objectiveValues)

				// Sort by crowding distance (descending)
				sort.Slice(front, func(i, j int) bool {
					return crowdingDistance[front[i]] > crowdingDistance[front[j]]
				})

				// Add remaining individuals
				remaining := populationSize - len(newPopulation)
				for i := 0; i < remaining; i++ {
					idx := front[i]
					newPopulation = append(newPopulation, population[idx])
					newObjectives = append(newObjectives, objectiveValues[idx])
				}
				break
			}
		}

		population = newPopulation

		// Generate offspring (simplified)
		for len(population) < populationSize {
			parent1 := population[opt.rng.Intn(len(population))]
			parent2 := population[opt.rng.Intn(len(population))]
			child1, _ := opt.crossover(parent1, parent2, crossoverRate)
			opt.mutate(child1, bounds, mutationRate)
			population = append(population, child1)
		}
	}

	// Final evaluation and Pareto front extraction
	finalObjectives := make([][]float64, len(population))
	for i, individual := range population {
		finalObjectives[i] = make([]float64, len(objectives))
		for j, obj := range objectives {
			finalObjectives[i][j] = obj(individual)
		}
	}

	fronts := opt.nonDominatedSort(finalObjectives)
	paretoFront := make([][]float64, len(fronts[0]))
	paretoObjectives := make([][]float64, len(fronts[0]))

	for i, idx := range fronts[0] {
		paretoFront[i] = population[idx]
		paretoObjectives[i] = finalObjectives[idx]
	}

	return &MultiObjectiveResult{
		ParetoFront: paretoFront,
		Objectives:  paretoObjectives,
		Iterations:  generations,
		Converged:   true,
	}
}

func (opt *OptimizationAlgorithms) nonDominatedSort(objectives [][]float64) [][]int {
	n := len(objectives)
	fronts := make([][]int, 0)
	dominationCount := make([]int, n)
	dominatedSolutions := make([][]int, n)

	// Calculate domination
	for i := 0; i < n; i++ {
		dominatedSolutions[i] = make([]int, 0)
		for j := 0; j < n; j++ {
			if i != j {
				if opt.dominates(objectives[i], objectives[j]) {
					dominatedSolutions[i] = append(dominatedSolutions[i], j)
				} else if opt.dominates(objectives[j], objectives[i]) {
					dominationCount[i]++
				}
			}
		}
	}

	// First front
	currentFront := make([]int, 0)
	for i := 0; i < n; i++ {
		if dominationCount[i] == 0 {
			currentFront = append(currentFront, i)
		}
	}
	fronts = append(fronts, currentFront)

	// Subsequent fronts
	for len(currentFront) > 0 {
		nextFront := make([]int, 0)
		for _, i := range currentFront {
			for _, j := range dominatedSolutions[i] {
				dominationCount[j]--
				if dominationCount[j] == 0 {
					nextFront = append(nextFront, j)
				}
			}
		}
		if len(nextFront) > 0 {
			fronts = append(fronts, nextFront)
		}
		currentFront = nextFront
	}

	return fronts
}

func (opt *OptimizationAlgorithms) dominates(obj1, obj2 []float64) bool {
	betterInOne := false
	for i := 0; i < len(obj1); i++ {
		if obj1[i] > obj2[i] {
			return false
		}
		if obj1[i] < obj2[i] {
			betterInOne = true
		}
	}
	return betterInOne
}

func (opt *OptimizationAlgorithms) calculateCrowdingDistance(front []int, objectives [][]float64) map[int]float64 {
	distance := make(map[int]float64)
	numObjectives := len(objectives[0])

	// Initialize distances
	for _, idx := range front {
		distance[idx] = 0
	}

	// Calculate distance for each objective
	for m := 0; m < numObjectives; m++ {
		// Sort by objective m
		sort.Slice(front, func(i, j int) bool {
			return objectives[front[i]][m] < objectives[front[j]][m]
		})

		// Set boundary points to infinity
		distance[front[0]] = math.Inf(1)
		distance[front[len(front)-1]] = math.Inf(1)

		// Calculate crowding distance
		objRange := objectives[front[len(front)-1]][m] - objectives[front[0]][m]
		if objRange > 0 {
			for i := 1; i < len(front)-1; i++ {
				distance[front[i]] += (objectives[front[i+1]][m] - objectives[front[i-1]][m]) / objRange
			}
		}
	}

	return distance
}
