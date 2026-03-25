package optimization

import (
	"math"
)

// ConstraintProgramming implements constraint satisfaction
type ConstraintProgramming struct {
	Variables   []Variable
	Constraints []Constraint
	Domain      map[string][]float64
}

// Variable represents a variable
type Variable struct {
	Name  string
	Value float64
}

// Constraint represents a constraint
type Constraint struct {
	Variables []string
	Check    func(map[string]float64) bool
	Type     string // "eq", "lt", "gt", "le", "ge"
}

// CPResult represents result
type CPResult struct {
	Solution   map[string]float64
	Feasible   bool
	Objective  float64
}

// NewConstraintProgramming creates a new CP instance
func NewConstraintProgramming() *ConstraintProgramming {
	return &ConstraintProgramming{
		Variables:   make([]Variable, 0),
		Constraints: make([]Constraint, 0),
		Domain:      make(map[string][]float64),
	}
}

// AddVariable adds a variable
func (cp *ConstraintProgramming) AddVariable(name string, domain []float64) {
	cp.Variables = append(cp.Variables, Variable{
		Name:  name,
		Value: 0.0,
	})
	cp.Domain[name] = domain
}

// AddConstraint adds a constraint
func (cp *ConstraintProgramming) AddConstraint(variables []string, check func(map[string]float64) bool, constraintType string) {
	cp.Constraints = append(cp.Constraints, Constraint{
		Variables: variables,
		Check:     check,
		Type:      constraintType,
	})
}

// Solve solves using backtracking search
func (cp *ConstraintProgramming) Solve(objective func(map[string]float64) float64) *CPResult {
	assignment := make(map[string]float64)
	
	// Initialize with first value in domain
	for _, variable := range cp.Variables {
		if len(cp.Domain[variable.Name]) > 0 {
			assignment[variable.Name] = cp.Domain[variable.Name][0]
		}
	}

	// Backtracking search
	solution := cp.backtrack(assignment, 0, objective)

	if solution == nil {
		return &CPResult{
			Solution: make(map[string]float64),
			Feasible: false,
		}
	}

	return &CPResult{
		Solution:  solution,
		Feasible:  true,
		Objective: objective(solution),
	}
}

// backtrack performs backtracking search
func (cp *ConstraintProgramming) backtrack(assignment map[string]float64, varIndex int, objective func(map[string]float64) float64) map[string]float64 {
	if varIndex >= len(cp.Variables) {
		// All variables assigned, check constraints
		if cp.isConsistent(assignment) {
			return assignment
		}
		return nil
	}

	variable := cp.Variables[varIndex]
	domain := cp.Domain[variable.Name]

	// Try each value in domain
	bestSolution := make(map[string]float64)
	bestObjective := math.Inf(1)

	for _, value := range domain {
		newAssignment := make(map[string]float64)
		for k, v := range assignment {
			newAssignment[k] = v
		}
		newAssignment[variable.Name] = value

		// Check consistency
		if cp.isConsistentPartial(newAssignment, varIndex) {
			solution := cp.backtrack(newAssignment, varIndex+1, objective)
			if solution != nil {
				obj := objective(solution)
				if obj < bestObjective {
					bestObjective = obj
					bestSolution = solution
				}
			}
		}
	}

	if bestObjective < math.Inf(1) {
		return bestSolution
	}

	return nil
}

// isConsistent checks if assignment satisfies all constraints
func (cp *ConstraintProgramming) isConsistent(assignment map[string]float64) bool {
	for _, constraint := range cp.Constraints {
		if !constraint.Check(assignment) {
			return false
		}
	}
	return true
}

// isConsistentPartial checks partial consistency
func (cp *ConstraintProgramming) isConsistentPartial(assignment map[string]float64, varIndex int) bool {
	for _, constraint := range cp.Constraints {
		// Check if all constraint variables are assigned
		allAssigned := true
		for _, varName := range constraint.Variables {
			if _, exists := assignment[varName]; !exists {
				allAssigned = false
				break
			}
		}

		if allAssigned && !constraint.Check(assignment) {
			return false
		}
	}
	return true
}

