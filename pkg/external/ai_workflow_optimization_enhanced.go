package external

import (
	"context"
	"fmt"

	"smartsure/pkg/algorithms/optimization"

	"github.com/sirupsen/logrus"
)

// AIWorkflowOptimizationEnhanced provides enhanced workflow optimization
type AIWorkflowOptimizationEnhanced struct {
	securityController      *AISecurityController
	constraintProgramming   *optimization.ConstraintProgramming
	minCostFlow            *optimization.MinCostFlow
	logger                 *logrus.Logger
}

// WorkflowOptimizationRequest represents a workflow optimization request
type WorkflowOptimizationRequest struct {
	WorkflowID      string
	WorkflowType    string
	CurrentState    string
	Tasks           []WorkflowTask
	Resources       []WorkflowResource
	Constraints     []WorkflowConstraint
	Objectives      []WorkflowObjective
}

// WorkflowTask represents a workflow task
type WorkflowTask struct {
	TaskID          string
	TaskType        string
	Duration        int // minutes
	Priority        string
	RequiredSkills  []string
	RequiredResources []string
	Dependencies    []string
	Deadline        int64 // timestamp
}

// WorkflowResource represents a workflow resource
type WorkflowResource struct {
	ResourceID      string
	ResourceType    string
	Capacity        int
	CurrentLoad     int
	Skills          []string
	Cost            float64
}

// WorkflowConstraint represents a workflow constraint
type WorkflowConstraint struct {
	Type        string // "deadline", "skill", "resource", "dependency"
	Description string
	Value       interface{}
}

// WorkflowObjective represents a workflow objective
type WorkflowObjective struct {
	Type        string // "minimize_time", "minimize_cost", "maximize_quality"
	Weight      float64
}

// WorkflowOptimizationResult represents optimization result
type WorkflowOptimizationResult struct {
	WorkflowID          string
	OptimizedSchedule   []ScheduledTask
	TotalTime           int // minutes
	TotalCost           float64
	QualityScore        float64
	Improvement         float64 // percentage improvement
	Confidence          float64
	RequiresApproval    bool // For major workflow changes
	Reasoning           string
}

// ScheduledTask represents a scheduled task
type ScheduledTask struct {
	TaskID          string
	StartTime       int64
	EndTime         int64
	AssignedResource string
	Priority        string
}

// NewAIWorkflowOptimizationEnhanced creates enhanced workflow optimization service
func NewAIWorkflowOptimizationEnhanced(
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AIWorkflowOptimizationEnhanced {
	return &AIWorkflowOptimizationEnhanced{
		securityController:    securityController,
		constraintProgramming: optimization.NewConstraintProgramming(),
		minCostFlow:           nil, // Will be created per request
		logger:                logger,
	}
}

// OptimizeWorkflow optimizes workflow execution
func (s *AIWorkflowOptimizationEnhanced) OptimizeWorkflow(ctx context.Context, request *WorkflowOptimizationRequest) (*WorkflowOptimizationResult, error) {
	// Security check - workflow optimization is allowed
	operation := &AIOperation{
		OperationID:      "workflow_optimization",
		OperationType:    OperationAutomated,
		SecurityLevel:    SecurityLevelMedium,
		Domain:           "workflow",
		RequiresApproval: false,
		Context:          map[string]interface{}{"workflow_id": request.WorkflowID},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("workflow optimization operation not authorized: %w", err)
	}

	// Method 1: Constraint Programming for optimal task scheduling
	constraintSchedule := s.optimizeWithConstraintProgramming(request)

	// Method 2: Minimum Cost Flow for resource allocation
	costFlowSchedule := s.optimizeWithMinCostFlow(request)

	// Method 3: Rule-based optimization
	ruleBasedSchedule := s.optimizeWithRules(request)

	// Combine schedules
	bestSchedule := s.combineSchedules(constraintSchedule, costFlowSchedule, ruleBasedSchedule, request)

	// Calculate metrics
	totalTime := s.calculateTotalTime(bestSchedule)
	totalCost := s.calculateTotalCost(bestSchedule, request.Resources)
	qualityScore := s.calculateQualityScore(bestSchedule, request)

	// Calculate improvement
	baselineTime := s.calculateBaselineTime(request)
	improvement := ((float64(baselineTime) - float64(totalTime)) / float64(baselineTime)) * 100.0

	// Generate reasoning
	reasoning := s.generateReasoning(request, bestSchedule, totalTime, totalCost, improvement)

	// Check if approval is required (for major changes)
	requiresApproval := improvement > 30.0 || totalCost > 10000.0

	result := &WorkflowOptimizationResult{
		WorkflowID:        request.WorkflowID,
		OptimizedSchedule: bestSchedule,
		TotalTime:         totalTime,
		TotalCost:         totalCost,
		QualityScore:      qualityScore,
		Improvement:       improvement,
		Confidence:        s.calculateConfidence(constraintSchedule, costFlowSchedule, ruleBasedSchedule),
		RequiresApproval:  requiresApproval,
		Reasoning:         reasoning,
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, result); err != nil {
		return nil, fmt.Errorf("workflow optimization result validation failed: %w", err)
	}

	return result, nil
}

// optimizeWithConstraintProgramming uses constraint programming
func (s *AIWorkflowOptimizationEnhanced) optimizeWithConstraintProgramming(request *WorkflowOptimizationRequest) []ScheduledTask {
	// Build constraint programming problem
	// Create variables for each task
	for _, task := range request.Tasks {
		// Domain: possible start times
		domain := make([]float64, 0)
		for i := 0; i < 10080; i += 60 { // Weekly schedule in minutes
			domain = append(domain, float64(i))
		}
		s.constraintProgramming.AddVariable(task.TaskID, domain)
	}

	// Add variables to CP
	for _, task := range request.Tasks {
		domain := make([]float64, 0)
		for i := 0; i < 10080; i += 60 {
			domain = append(domain, float64(i))
		}
		s.constraintProgramming.AddVariable(task.TaskID, domain)
	}

	// Add dependency constraints
	for _, task := range request.Tasks {
		for _, dep := range task.Dependencies {
			depDuration := float64(s.getTaskDuration(request.Tasks, dep))
			s.constraintProgramming.AddConstraint(
				[]string{dep, task.TaskID},
				func(vars map[string]float64) bool {
					depTime := vars[dep]
					taskTime := vars[task.TaskID]
					return taskTime >= depTime+depDuration
				},
				"ge",
			)
		}
	}

	// Solve with objective: minimize total time
	objective := func(vars map[string]float64) float64 {
		maxTime := 0.0
		for _, task := range request.Tasks {
			if time, exists := vars[task.TaskID]; exists {
				endTime := time + float64(task.Duration)
				if endTime > maxTime {
					maxTime = endTime
				}
			}
		}
		return maxTime
	}
	result := s.constraintProgramming.Solve(objective)
	solution := result.Solution

	// Convert to schedule
	schedule := make([]ScheduledTask, 0)
	for _, task := range request.Tasks {
		if startTime, exists := solution[task.TaskID]; exists {
			start := int(startTime)
			schedule = append(schedule, ScheduledTask{
				TaskID:          task.TaskID,
				StartTime:       int64(start),
				EndTime:         int64(start + task.Duration),
				AssignedResource: s.assignResource(task, request.Resources),
				Priority:        task.Priority,
			})
		}
	}

	return schedule
}

// optimizeWithMinCostFlow uses minimum cost flow
func (s *AIWorkflowOptimizationEnhanced) optimizeWithMinCostFlow(request *WorkflowOptimizationRequest) []ScheduledTask {
	// Build flow network
	// Source -> Tasks -> Resources -> Sink
	numNodes := 1 + len(request.Tasks) + len(request.Resources) + 1 // source + tasks + resources + sink
	source := 0
	sink := numNodes - 1

	mcf := optimization.NewMinCostFlow(numNodes)

	// Source to tasks
	for i := range request.Tasks {
		taskNode := 1 + i
		mcf.AddEdge(source, taskNode, 1, 0)
	}

	// Tasks to resources
	for i, task := range request.Tasks {
		taskNode := 1 + i
		for j, resource := range request.Resources {
			resourceNode := 1 + len(request.Tasks) + j
			if s.canAssign(task, resource) {
				cost := s.calculateAssignmentCost(task, resource)
				mcf.AddEdge(taskNode, resourceNode, 1, cost)
			}
		}
	}

	// Resources to sink
	for j := range request.Resources {
		resourceNode := 1 + len(request.Tasks) + j
		mcf.AddEdge(resourceNode, sink, request.Resources[j].Capacity, 0)
	}

	// Solve min cost flow
	flowResult := mcf.Solve(source, sink, len(request.Tasks))
	flow := make(map[int]map[int]int)
	if flowResult != nil {
		for _, edge := range flowResult.Flow {
			if flow[edge.From] == nil {
				flow[edge.From] = make(map[int]int)
			}
			flow[edge.From][edge.To] = edge.Flow
		}
	}

	// Convert to schedule
	schedule := make([]ScheduledTask, 0)
	currentTime := int64(0)
	for i, task := range request.Tasks {
		taskNode := 1 + i
		for j, resource := range request.Resources {
			resourceNode := 1 + len(request.Tasks) + j
			if flow[taskNode][resourceNode] > 0 {
				schedule = append(schedule, ScheduledTask{
					TaskID:          task.TaskID,
					StartTime:       currentTime,
					EndTime:         currentTime + int64(task.Duration),
					AssignedResource: resource.ResourceID,
					Priority:        task.Priority,
				})
				currentTime += int64(task.Duration)
				break
			}
		}
	}

	return schedule
}

// optimizeWithRules uses rule-based optimization
func (s *AIWorkflowOptimizationEnhanced) optimizeWithRules(request *WorkflowOptimizationRequest) []ScheduledTask {
	schedule := make([]ScheduledTask, 0)
	currentTime := int64(0)

	// Sort tasks by priority
	sortedTasks := s.sortTasksByPriority(request.Tasks)

	// Assign tasks in priority order
	for _, task := range sortedTasks {
		resource := s.assignResource(task, request.Resources)
		schedule = append(schedule, ScheduledTask{
			TaskID:          task.TaskID,
			StartTime:       currentTime,
			EndTime:         currentTime + int64(task.Duration),
			AssignedResource: resource,
			Priority:        task.Priority,
		})
		currentTime += int64(task.Duration)
	}

	return schedule
}

// combineSchedules combines schedules from multiple methods
func (s *AIWorkflowOptimizationEnhanced) combineSchedules(
	constraint, costFlow, ruleBased []ScheduledTask,
	request *WorkflowOptimizationRequest,
) []ScheduledTask {
	// Evaluate each schedule
	constraintScore := s.evaluateSchedule(constraint, request)
	costFlowScore := s.evaluateSchedule(costFlow, request)
	ruleBasedScore := s.evaluateSchedule(ruleBased, request)

	// Return best schedule
	if constraintScore >= costFlowScore && constraintScore >= ruleBasedScore {
		return constraint
	} else if costFlowScore >= ruleBasedScore {
		return costFlow
	}
	return ruleBased
}

// Helper methods
func (s *AIWorkflowOptimizationEnhanced) getTaskDuration(tasks []WorkflowTask, taskID string) int {
	for _, task := range tasks {
		if task.TaskID == taskID {
			return task.Duration
		}
	}
	return 0
}

func (s *AIWorkflowOptimizationEnhanced) assignResource(task WorkflowTask, resources []WorkflowResource) string {
	for _, resource := range resources {
		if s.canAssign(task, resource) && resource.CurrentLoad < resource.Capacity {
			return resource.ResourceID
		}
	}
	return "" // No available resource
}

func (s *AIWorkflowOptimizationEnhanced) canAssign(task WorkflowTask, resource WorkflowResource) bool {
	// Check skills
	for _, requiredSkill := range task.RequiredSkills {
		found := false
		for _, skill := range resource.Skills {
			if skill == requiredSkill {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return resource.CurrentLoad < resource.Capacity
}

func (s *AIWorkflowOptimizationEnhanced) calculateAssignmentCost(task WorkflowTask, resource WorkflowResource) float64 {
	return resource.Cost * float64(task.Duration)
}

func (s *AIWorkflowOptimizationEnhanced) sortTasksByPriority(tasks []WorkflowTask) []WorkflowTask {
	sorted := make([]WorkflowTask, len(tasks))
	copy(sorted, tasks)

	priorityOrder := map[string]int{"critical": 0, "high": 1, "medium": 2, "low": 3}

	for i := 0; i < len(sorted)-1; i++ {
		for j := i + 1; j < len(sorted); j++ {
			if priorityOrder[sorted[i].Priority] > priorityOrder[sorted[j].Priority] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	return sorted
}

func (s *AIWorkflowOptimizationEnhanced) evaluateSchedule(schedule []ScheduledTask, request *WorkflowOptimizationRequest) float64 {
	// Score based on time, cost, and quality
	timeScore := 1.0 / float64(s.calculateTotalTime(schedule))
	costScore := 1.0 / s.calculateTotalCost(schedule, request.Resources)
	qualityScore := s.calculateQualityScore(schedule, request)

	return timeScore*0.4 + costScore*0.3 + qualityScore*0.3
}

func (s *AIWorkflowOptimizationEnhanced) calculateTotalTime(schedule []ScheduledTask) int {
	if len(schedule) == 0 {
		return 0
	}
	maxEndTime := schedule[0].EndTime
	for _, task := range schedule {
		if task.EndTime > maxEndTime {
			maxEndTime = task.EndTime
		}
	}
	return int(maxEndTime)
}

func (s *AIWorkflowOptimizationEnhanced) calculateTotalCost(schedule []ScheduledTask, resources []WorkflowResource) float64 {
	totalCost := 0.0
	for _, task := range schedule {
		for _, resource := range resources {
			if resource.ResourceID == task.AssignedResource {
				duration := float64(task.EndTime - task.StartTime)
				totalCost += resource.Cost * duration / 60.0 // Convert to hours
				break
			}
		}
	}
	return totalCost
}

func (s *AIWorkflowOptimizationEnhanced) calculateQualityScore(schedule []ScheduledTask, request *WorkflowOptimizationRequest) float64 {
	// Quality based on priority handling and resource matching
	score := 0.5

	priorityWeights := map[string]float64{"critical": 1.0, "high": 0.8, "medium": 0.6, "low": 0.4}
	for _, task := range schedule {
		if weight, exists := priorityWeights[task.Priority]; exists {
			score += weight * 0.1
		}
	}

	return score / float64(len(schedule)+1)
}

func (s *AIWorkflowOptimizationEnhanced) calculateBaselineTime(request *WorkflowOptimizationRequest) int {
	totalTime := 0
	for _, task := range request.Tasks {
		totalTime += task.Duration
	}
	return totalTime
}

func (s *AIWorkflowOptimizationEnhanced) generateReasoning(
	request *WorkflowOptimizationRequest,
	schedule []ScheduledTask,
	totalTime int,
	totalCost float64,
	improvement float64,
) string {
	return fmt.Sprintf("Optimized workflow: %d tasks scheduled in %d minutes with cost $%.2f. Improvement: %.1f%%.",
		len(schedule), totalTime, totalCost, improvement)
}

func (s *AIWorkflowOptimizationEnhanced) calculateConfidence(schedules ...[]ScheduledTask) float64 {
	if len(schedules) < 2 {
		return 0.5
	}

	// Calculate agreement between schedules
	agreement := 0.0
	pairs := 0

	for i := 0; i < len(schedules)-1; i++ {
		for j := i + 1; j < len(schedules); j++ {
			similarity := s.calculateScheduleSimilarity(schedules[i], schedules[j])
			agreement += similarity
			pairs++
		}
	}

	if pairs > 0 {
		return agreement / float64(pairs)
	}

	return 0.5
}

func (s *AIWorkflowOptimizationEnhanced) calculateScheduleSimilarity(schedule1, schedule2 []ScheduledTask) float64 {
	// Calculate similarity based on task assignments
	matches := 0
	total := len(schedule1)
	if len(schedule2) < total {
		total = len(schedule2)
	}

	for i := 0; i < total; i++ {
		if schedule1[i].TaskID == schedule2[i].TaskID &&
			schedule1[i].AssignedResource == schedule2[i].AssignedResource {
			matches++
		}
	}

	if total > 0 {
		return float64(matches) / float64(total)
	}

	return 0.0
}

