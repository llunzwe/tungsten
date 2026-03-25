package optimization

import (
	"math"
)

// HungarianAlgorithm implements the Hungarian algorithm for optimal assignment
type HungarianAlgorithm struct{}

// AssignmentResult represents the result of assignment
type AssignmentResult struct {
	Assignments map[int]int // worker -> task
	TotalCost   float64
	CostMatrix  [][]float64
}

// NewHungarianAlgorithm creates a new Hungarian algorithm instance
func NewHungarianAlgorithm() *HungarianAlgorithm {
	return &HungarianAlgorithm{}
}

// Solve finds optimal assignment for cost matrix
func (ha *HungarianAlgorithm) Solve(costMatrix [][]float64) *AssignmentResult {
	if len(costMatrix) == 0 {
		return &AssignmentResult{Assignments: make(map[int]int)}
	}

	// Make a copy and ensure square matrix
	n := len(costMatrix)
	m := len(costMatrix[0])
	maxSize := int(math.Max(float64(n), float64(m)))

	// Create square matrix
	matrix := make([][]float64, maxSize)
	for i := 0; i < maxSize; i++ {
		matrix[i] = make([]float64, maxSize)
		for j := 0; j < maxSize; j++ {
			if i < n && j < m {
				matrix[i][j] = costMatrix[i][j]
			} else {
				matrix[i][j] = 0 // Pad with zeros
			}
		}
	}

	// Step 1: Subtract row minimums
	for i := 0; i < maxSize; i++ {
		minVal := math.Inf(1)
		for j := 0; j < maxSize; j++ {
			if matrix[i][j] < minVal {
				minVal = matrix[i][j]
			}
		}
		for j := 0; j < maxSize; j++ {
			matrix[i][j] -= minVal
		}
	}

	// Step 2: Subtract column minimums
	for j := 0; j < maxSize; j++ {
		minVal := math.Inf(1)
		for i := 0; i < maxSize; i++ {
			if matrix[i][j] < minVal {
				minVal = matrix[i][j]
			}
		}
		for i := 0; i < maxSize; i++ {
			matrix[i][j] -= minVal
		}
	}

	// Step 3: Find initial assignment using greedy approach
	assignments := make(map[int]int)
	assignedCols := make(map[int]bool)

	for i := 0; i < maxSize; i++ {
		for j := 0; j < maxSize; j++ {
			if matrix[i][j] == 0 && !assignedCols[j] {
				assignments[i] = j
				assignedCols[j] = true
				break
			}
		}
	}

	// If not all assigned, use augmenting path
	if len(assignments) < maxSize {
		assignments = ha.augmentingPath(matrix, assignments, maxSize)
	}

	// Calculate total cost from original matrix
	totalCost := 0.0
	resultAssignments := make(map[int]int)
	for worker, task := range assignments {
		if worker < n && task < m {
			resultAssignments[worker] = task
			totalCost += costMatrix[worker][task]
		}
	}

	return &AssignmentResult{
		Assignments: resultAssignments,
		TotalCost:   totalCost,
		CostMatrix:  costMatrix,
	}
}

// augmentingPath finds augmenting path for unassigned workers
func (ha *HungarianAlgorithm) augmentingPath(matrix [][]float64, assignments map[int]int, n int) map[int]int {
	// Simplified augmenting path algorithm
	// In production, use proper DFS/BFS for augmenting paths

	for iter := 0; iter < n*n; iter++ {
		unassignedWorkers := make([]int, 0)
		assignedCols := make(map[int]bool)

		for _, task := range assignments {
			assignedCols[task] = true
		}

		for i := 0; i < n; i++ {
			if _, assigned := assignments[i]; !assigned {
				unassignedWorkers = append(unassignedWorkers, i)
			}
		}

		if len(unassignedWorkers) == 0 {
			break
		}

		// Try to assign unassigned workers
		for _, worker := range unassignedWorkers {
			for j := 0; j < n; j++ {
				if matrix[worker][j] == 0 && !assignedCols[j] {
					assignments[worker] = j
					assignedCols[j] = true
					break
				}
			}
		}

		// If still unassigned, adjust matrix
		if len(assignments) < n {
			ha.adjustMatrix(matrix, assignments, n)
		}
	}

	return assignments
}

// adjustMatrix adjusts the cost matrix
func (ha *HungarianAlgorithm) adjustMatrix(matrix [][]float64, assignments map[int]int, n int) {
	// Find minimum uncovered value
	minUncovered := math.Inf(1)
	coveredRows := make(map[int]bool)
	coveredCols := make(map[int]bool)

	for worker := range assignments {
		coveredRows[worker] = true
		coveredCols[assignments[worker]] = true
	}

	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if !coveredRows[i] && !coveredCols[j] {
				if matrix[i][j] < minUncovered {
					minUncovered = matrix[i][j]
				}
			}
		}
	}

	if math.IsInf(minUncovered, 1) {
		return
	}

	// Adjust matrix
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if !coveredRows[i] && !coveredCols[j] {
				matrix[i][j] -= minUncovered
			} else if coveredRows[i] && coveredCols[j] {
				matrix[i][j] += minUncovered
			}
		}
	}
}


