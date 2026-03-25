package external

import (
	"context"
	"fmt"
	"math"

	"smartsure/pkg/algorithms/ml"
	"smartsure/pkg/algorithms/optimization"

	"github.com/sirupsen/logrus"
)

// AIClaimRoutingService provides intelligent claim assignment
type AIClaimRoutingService struct {
	securityController  *AISecurityController
	collaborativeFilter  *ml.CollaborativeFiltering
	hungarianAlgorithm   *optimization.HungarianAlgorithm
	reinforcementLearning *ml.ReinforcementLearning
	logger               *logrus.Logger
}

// ClaimAssignmentRequest represents a claim assignment request
type ClaimAssignmentRequest struct {
	ClaimID      string
	ClaimType    string
	Priority     string
	Complexity   string
	EstimatedTime int // minutes
	RequiredSkills []string
	Location     string
	Adjusters    []Adjuster
}

// Adjuster represents an adjuster
type Adjuster struct {
	ID            string
	Name          string
	Skills        []string
	CurrentLoad   int
	MaxCapacity   int
	Specialization []string
	PerformanceScore float64
	Location      string
	Availability  string
}

// ClaimAssignmentResult represents assignment result
type ClaimAssignmentResult struct {
	ClaimID        string
	AssignedTo     string
	AssignmentScore float64
	Reasoning      string
	AlternativeAssignments []AlternativeAssignment
	RequiresApproval bool // For critical assignments
	Confidence     float64
}

// AlternativeAssignment represents an alternative assignment option
type AlternativeAssignment struct {
	AdjusterID    string
	Score         float64
	Reason        string
}

// NewAIClaimRoutingService creates a new AI claim routing service
func NewAIClaimRoutingService(
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AIClaimRoutingService {
	return &AIClaimRoutingService{
		securityController:  securityController,
		collaborativeFilter: ml.NewCollaborativeFiltering("item_based"),
		hungarianAlgorithm:  optimization.NewHungarianAlgorithm(),
		reinforcementLearning: ml.NewReinforcementLearning(
			[]float64{1.0, 2.0, 3.0, 4.0, 5.0}, // Adjuster IDs as arms
			0.1, 0.1, 0.9, nil,
		),
		logger: logger,
	}
}

// RouteClaim intelligently routes a claim to the best adjuster
func (s *AIClaimRoutingService) RouteClaim(ctx context.Context, request *ClaimAssignmentRequest) (*ClaimAssignmentResult, error) {
	// Security check - claim routing is allowed but monitored
	operation := &AIOperation{
		OperationID:      "claim_routing",
		OperationType:    OperationAutomated,
		SecurityLevel:    SecurityLevelMedium,
		Domain:           "claims",
		RequiresApproval: false,
		Context:          map[string]interface{}{"claim_id": request.ClaimID},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("claim routing operation not authorized: %w", err)
	}

	// Method 1: Collaborative Filtering - Find similar claims and their adjusters
	collabScore := s.routeWithCollaborativeFiltering(request)

	// Method 2: Hungarian Algorithm - Optimal workload balancing
	hungarianScore := s.routeWithHungarianAlgorithm(request)

	// Method 3: Reinforcement Learning - Learn optimal assignments
	rlScore := s.routeWithReinforcementLearning(request)

	// Method 4: Skill Matching - Direct skill matching
	skillScore := s.routeWithSkillMatching(request)

	// Combine scores
	bestAssignment := s.combineAssignmentScores(request, collabScore, hungarianScore, rlScore, skillScore)

	// Generate reasoning
	reasoning := s.generateRoutingReasoning(request, bestAssignment)

	// Find alternatives
	alternatives := s.findAlternativeAssignments(request, bestAssignment)

	// Check if approval is required (for high-value or complex claims)
	requiresApproval := request.Priority == "high" || request.Complexity == "high"

	result := &ClaimAssignmentResult{
		ClaimID:              request.ClaimID,
		AssignedTo:           bestAssignment.AdjusterID,
		AssignmentScore:     bestAssignment.Score,
		Reasoning:            reasoning,
		AlternativeAssignments: alternatives,
		RequiresApproval:     requiresApproval,
		Confidence:           s.calculateConfidence(collabScore, hungarianScore, rlScore, skillScore),
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, result); err != nil {
		return nil, fmt.Errorf("claim routing result validation failed: %w", err)
	}

	return result, nil
}

// routeWithCollaborativeFiltering uses collaborative filtering for assignment
func (s *AIClaimRoutingService) routeWithCollaborativeFiltering(request *ClaimAssignmentRequest) map[string]float64 {
	scores := make(map[string]float64)

	// In production, would use historical claim-adjuster assignments
	// For now, use skill matching as proxy
	for _, adjuster := range request.Adjusters {
		score := 0.0
		
		// Skill match
		skillMatch := s.calculateSkillMatch(request.RequiredSkills, adjuster.Skills)
		score += skillMatch * 0.4

		// Specialization match
		specMatch := s.calculateSpecializationMatch(request.ClaimType, adjuster.Specialization)
		score += specMatch * 0.3

		// Performance score
		score += adjuster.PerformanceScore * 0.3

		scores[adjuster.ID] = score
	}

	return scores
}

// routeWithHungarianAlgorithm uses Hungarian algorithm for optimal assignment
func (s *AIClaimRoutingService) routeWithHungarianAlgorithm(request *ClaimAssignmentRequest) map[string]float64 {
	// Build cost matrix (lower cost = better assignment)
	n := len(request.Adjusters)
	costMatrix := make([][]float64, n)

	for i, adjuster := range request.Adjusters {
		costMatrix[i] = make([]float64, n)
		for j := range costMatrix[i] {
			// Cost = inverse of assignment quality
			quality := s.calculateAssignmentQuality(request, &adjuster)
			costMatrix[i][j] = 1.0 - quality
		}
	}

	// Solve assignment problem
	assignmentResult := s.hungarianAlgorithm.Solve(costMatrix)

	// Convert to scores
	scores := make(map[string]float64)
	for i, adjuster := range request.Adjusters {
		if assigned, exists := assignmentResult.Assignments[i]; exists {
			quality := 1.0 - costMatrix[i][assigned]
			scores[adjuster.ID] = quality
		} else {
			scores[adjuster.ID] = 0.0
		}
	}

	return scores
}

// routeWithReinforcementLearning uses RL for assignment optimization
func (s *AIClaimRoutingService) routeWithReinforcementLearning(request *ClaimAssignmentRequest) map[string]float64 {
	scores := make(map[string]float64)

	// Use UCB for exploration-exploitation
	result := s.reinforcementLearning.UCB()

	// Map to adjuster scores
	for i, adjuster := range request.Adjusters {
		if i == result.SelectedArm {
			scores[adjuster.ID] = result.ExpectedReward
		} else {
			scores[adjuster.ID] = 0.5 // Default score
		}
	}

	return scores
}

// routeWithSkillMatching uses direct skill matching
func (s *AIClaimRoutingService) routeWithSkillMatching(request *ClaimAssignmentRequest) map[string]float64 {
	scores := make(map[string]float64)

	for _, adjuster := range request.Adjusters {
		score := 0.0

		// Skill match
		skillMatch := s.calculateSkillMatch(request.RequiredSkills, adjuster.Skills)
		score += skillMatch * 0.5

		// Capacity check
		if adjuster.CurrentLoad < adjuster.MaxCapacity {
			capacityScore := 1.0 - (float64(adjuster.CurrentLoad) / float64(adjuster.MaxCapacity))
			score += capacityScore * 0.3
		}

		// Performance
		score += adjuster.PerformanceScore * 0.2

		scores[adjuster.ID] = score
	}

	return scores
}

// calculateSkillMatch calculates skill matching score
func (s *AIClaimRoutingService) calculateSkillMatch(required, available []string) float64 {
	if len(required) == 0 {
		return 1.0
	}

	matched := 0
	for _, req := range required {
		for _, avail := range available {
			if req == avail {
				matched++
				break
			}
		}
	}

	return float64(matched) / float64(len(required))
}

// calculateSpecializationMatch calculates specialization match
func (s *AIClaimRoutingService) calculateSpecializationMatch(claimType string, specializations []string) float64 {
	for _, spec := range specializations {
		if spec == claimType {
			return 1.0
		}
	}
	return 0.5 // Partial match
}

// calculateAssignmentQuality calculates overall assignment quality
func (s *AIClaimRoutingService) calculateAssignmentQuality(request *ClaimAssignmentRequest, adjuster *Adjuster) float64 {
	quality := 0.0

	// Skill match (40%)
	skillMatch := s.calculateSkillMatch(request.RequiredSkills, adjuster.Skills)
	quality += skillMatch * 0.4

	// Capacity (30%)
	if adjuster.CurrentLoad < adjuster.MaxCapacity {
		capacityScore := 1.0 - (float64(adjuster.CurrentLoad) / float64(adjuster.MaxCapacity))
		quality += capacityScore * 0.3
	}

	// Performance (20%)
	quality += adjuster.PerformanceScore * 0.2

	// Specialization (10%)
	specMatch := s.calculateSpecializationMatch(request.ClaimType, adjuster.Specialization)
	quality += specMatch * 0.1

	return quality
}

// combineAssignmentScores combines scores from multiple methods
func (s *AIClaimRoutingService) combineAssignmentScores(
	request *ClaimAssignmentRequest,
	collab, hungarian, rl, skill map[string]float64,
) *AssignmentScore {
	weights := map[string]float64{
		"collaborative": 0.25,
		"hungarian":     0.30,
		"reinforcement": 0.20,
		"skill":         0.25,
	}

	combinedScores := make(map[string]float64)

	for _, adjuster := range request.Adjusters {
		score := 0.0
		score += collab[adjuster.ID] * weights["collaborative"]
		score += hungarian[adjuster.ID] * weights["hungarian"]
		score += rl[adjuster.ID] * weights["reinforcement"]
		score += skill[adjuster.ID] * weights["skill"]
		combinedScores[adjuster.ID] = score
	}

	// Find best assignment
	bestID := ""
	bestScore := 0.0
	for id, score := range combinedScores {
		if score > bestScore {
			bestScore = score
			bestID = id
		}
	}

	return &AssignmentScore{
		AdjusterID: bestID,
		Score:      bestScore,
	}
}

// AssignmentScore represents an assignment score
type AssignmentScore struct {
	AdjusterID string
	Score      float64
}

// generateRoutingReasoning generates reasoning for assignment
func (s *AIClaimRoutingService) generateRoutingReasoning(request *ClaimAssignmentRequest, assignment *AssignmentScore) string {
	adjuster := s.findAdjuster(request.Adjusters, assignment.AdjusterID)
	if adjuster == nil {
		return "Assignment based on optimal workload balancing and skill matching."
	}

	reasoning := fmt.Sprintf("Assigned to %s based on: ", adjuster.Name)
	
	reasons := make([]string, 0)
	
	skillMatch := s.calculateSkillMatch(request.RequiredSkills, adjuster.Skills)
	if skillMatch > 0.8 {
		reasons = append(reasons, "excellent skill match")
	}
	
	if adjuster.CurrentLoad < int(float64(adjuster.MaxCapacity)*0.8) {
		reasons = append(reasons, "available capacity")
	}
	
	if adjuster.PerformanceScore > 0.8 {
		reasons = append(reasons, "high performance score")
	}

	if len(reasons) > 0 {
		reasoning += fmt.Sprintf("%s.", reasons[0])
		for i := 1; i < len(reasons); i++ {
			reasoning += fmt.Sprintf(", %s", reasons[i])
		}
	} else {
		reasoning += "optimal workload balancing."
	}

	return reasoning
}

// findAdjuster finds an adjuster by ID
func (s *AIClaimRoutingService) findAdjuster(adjusters []Adjuster, id string) *Adjuster {
	for i := range adjusters {
		if adjusters[i].ID == id {
			return &adjusters[i]
		}
	}
	return nil
}

// findAlternativeAssignments finds alternative assignment options
func (s *AIClaimRoutingService) findAlternativeAssignments(request *ClaimAssignmentRequest, best *AssignmentScore) []AlternativeAssignment {
	alternatives := make([]AlternativeAssignment, 0)

	// Calculate scores for all adjusters
	collab := s.routeWithCollaborativeFiltering(request)
	hungarian := s.routeWithHungarianAlgorithm(request)
	rl := s.routeWithReinforcementLearning(request)
	skill := s.routeWithSkillMatching(request)

	combined := make(map[string]float64)
	for _, adjuster := range request.Adjusters {
		score := 0.0
		score += collab[adjuster.ID] * 0.25
		score += hungarian[adjuster.ID] * 0.30
		score += rl[adjuster.ID] * 0.20
		score += skill[adjuster.ID] * 0.25
		combined[adjuster.ID] = score
	}

	// Get top 3 alternatives (excluding best)
	for _, adjuster := range request.Adjusters {
		if adjuster.ID != best.AdjusterID {
			alt := AlternativeAssignment{
				AdjusterID: adjuster.ID,
				Score:      combined[adjuster.ID],
				Reason:     s.generateAlternativeReason(request, &adjuster),
			}
			alternatives = append(alternatives, alt)
		}
	}

	// Sort by score and return top 3
	for i := 0; i < len(alternatives)-1; i++ {
		for j := i + 1; j < len(alternatives); j++ {
			if alternatives[i].Score < alternatives[j].Score {
				alternatives[i], alternatives[j] = alternatives[j], alternatives[i]
			}
		}
	}

	if len(alternatives) > 3 {
		alternatives = alternatives[:3]
	}

	return alternatives
}

// generateAlternativeReason generates reason for alternative assignment
func (s *AIClaimRoutingService) generateAlternativeReason(request *ClaimAssignmentRequest, adjuster *Adjuster) string {
	reasons := make([]string, 0)
	
	if s.calculateSkillMatch(request.RequiredSkills, adjuster.Skills) > 0.7 {
		reasons = append(reasons, "good skill match")
	}
	
	if adjuster.PerformanceScore > 0.7 {
		reasons = append(reasons, "strong performance")
	}

	if len(reasons) > 0 {
		return fmt.Sprintf("Alternative: %s", reasons[0])
	}
	return "Alternative assignment option"
}

// calculateConfidence calculates confidence in assignment
func (s *AIClaimRoutingService) calculateConfidence(scores ...map[string]float64) float64 {
	if len(scores) == 0 {
		return 0.5
	}

	// Calculate agreement between methods
	// Higher agreement = higher confidence
	agreement := 0.0
	pairs := 0

	for i := 0; i < len(scores)-1; i++ {
		for j := i + 1; j < len(scores); j++ {
			// Calculate correlation between score maps
			corr := s.calculateScoreCorrelation(scores[i], scores[j])
			agreement += corr
			pairs++
		}
	}

	if pairs > 0 {
		return agreement / float64(pairs)
	}

	return 0.5
}

// calculateScoreCorrelation calculates correlation between two score maps
func (s *AIClaimRoutingService) calculateScoreCorrelation(scores1, scores2 map[string]float64) float64 {
	// Simple correlation calculation
	mean1 := 0.0
	mean2 := 0.0
	count := 0

	for id := range scores1 {
		if _, exists := scores2[id]; exists {
			mean1 += scores1[id]
			mean2 += scores2[id]
			count++
		}
	}

	if count == 0 {
		return 0.5
	}

	mean1 /= float64(count)
	mean2 /= float64(count)

	covariance := 0.0
	variance1 := 0.0
	variance2 := 0.0

	for id := range scores1 {
		if score2, exists := scores2[id]; exists {
			diff1 := scores1[id] - mean1
			diff2 := score2 - mean2
			covariance += diff1 * diff2
			variance1 += diff1 * diff1
			variance2 += diff2 * diff2
		}
	}

	if variance1 == 0 || variance2 == 0 {
		return 0.5
	}

	correlation := covariance / (math.Sqrt(variance1) * math.Sqrt(variance2))
	return (correlation + 1.0) / 2.0 // Normalize to 0-1
}

