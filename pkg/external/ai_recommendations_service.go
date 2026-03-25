package external

import (
	"context"
	"fmt"

	"smartsure/pkg/algorithms/ml"

	"github.com/sirupsen/logrus"
)

// AIRecommendationsService provides personalized recommendations
type AIRecommendationsService struct {
	openaiClient       *OpenAIClient
	securityController *AISecurityController
	collaborativeFilter *ml.CollaborativeFiltering
	xgboost            *ml.XGBoost
	reinforcementLearning *ml.ReinforcementLearning
	logger             *logrus.Logger
}

// RecommendationRequest represents a recommendation request
type RecommendationRequest struct {
	UserID         string
	DeviceID       string
	Context        string // "policy", "accessories", "repairs", "trade_in", "upgrade"
	UserHistory    UserRecommendationHistory
	DeviceInfo     DeviceRecommendationInfo
	Preferences    map[string]interface{}
}

// UserRecommendationHistory represents user history for recommendations
type UserRecommendationHistory struct {
	PreviousPolicies    []PolicyHistory
	PreviousPurchases   []PurchaseHistory
	PreviousClaims      []ClaimHistory
	Interests           []string
	Budget              float64
}

// PolicyHistory represents policy history
type PolicyHistory struct {
	PolicyType    string
	CoverageType  string
	Duration      int
	Satisfaction  float64
}

// PurchaseHistory represents purchase history
type PurchaseHistory struct {
	ItemType      string
	ItemCategory  string
	Price         float64
	Rating        float64
}

// ClaimHistory represents claim history
type ClaimHistory struct {
	ClaimType     string
	Amount        float64
	Outcome       string
}

// DeviceRecommendationInfo represents device information
type DeviceRecommendationInfo struct {
	DeviceType    string
	Brand         string
	Model         string
	Age           float64
	Condition     string
	Value         float64
}

// RecommendationResult represents recommendation result
type RecommendationResult struct {
	UserID            string
	Recommendations   []Recommendation
	Reasoning         string
	Confidence        float64
	RequiresApproval  bool // For high-value recommendations
}

// Recommendation represents a single recommendation
type Recommendation struct {
	Type            string // "policy", "accessory", "repair", "trade_in", "upgrade"
	ItemID          string
	Title           string
	Description     string
	Reason          string
	Score           float64
	EstimatedValue  float64
	Priority        string // "high", "medium", "low"
	ActionRequired  bool
}

// NewAIRecommendationsService creates a new recommendations service
func NewAIRecommendationsService(
	openaiClient *OpenAIClient,
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AIRecommendationsService {
	return &AIRecommendationsService{
		openaiClient:       openaiClient,
		securityController: securityController,
		collaborativeFilter: ml.NewCollaborativeFiltering("user_based"),
		xgboost:            ml.NewXGBoost(100, 6, 3, 0.3, 1.0, 0.0, nil),
		reinforcementLearning: ml.NewReinforcementLearning(
			[]float64{1.0, 2.0, 3.0, 4.0, 5.0}, // Recommendation types
			0.1, 0.1, 0.9, nil,
		),
		logger: logger,
	}
}

// GetRecommendations generates personalized recommendations
func (s *AIRecommendationsService) GetRecommendations(ctx context.Context, request *RecommendationRequest) (*RecommendationResult, error) {
	// Security check - recommendations are allowed
	operation := &AIOperation{
		OperationID:      "recommendations",
		OperationType:    OperationAutomated,
		SecurityLevel:    SecurityLevelLow,
		Domain:           "recommendations",
		RequiresApproval: false,
		Context:          map[string]interface{}{"user_id": request.UserID, "context": request.Context},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("recommendations operation not authorized: %w", err)
	}

	// Method 1: Collaborative Filtering
	collabRecommendations := s.getCollaborativeRecommendations(request)

	// Method 2: XGBoost for conversion prediction
	xgboostRecommendations := s.getXGBoostRecommendations(request)

	// Method 3: Reinforcement Learning for optimization
	rlRecommendations := s.getRLRecommendations(request)

	// Method 4: Context-based recommendations
	contextRecommendations := s.getContextRecommendations(request)

	// Combine all recommendations
	allRecommendations := s.combineRecommendations(
		collabRecommendations,
		xgboostRecommendations,
		rlRecommendations,
		contextRecommendations,
	)

	// Sort by score
	sortedRecommendations := s.sortRecommendations(allRecommendations)

	// Generate reasoning
	reasoning := s.generateReasoning(request, sortedRecommendations)

	// Check if approval is required (for high-value recommendations)
	requiresApproval := s.requiresApproval(sortedRecommendations)

	result := &RecommendationResult{
		UserID:           request.UserID,
		Recommendations: sortedRecommendations,
		Reasoning:        reasoning,
		Confidence:       s.calculateConfidence(collabRecommendations, xgboostRecommendations),
		RequiresApproval: requiresApproval,
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, result); err != nil {
		return nil, fmt.Errorf("recommendations result validation failed: %w", err)
	}

	return result, nil
}

// getCollaborativeRecommendations uses collaborative filtering
func (s *AIRecommendationsService) getCollaborativeRecommendations(request *RecommendationRequest) []Recommendation {
	recommendations := make([]Recommendation, 0)

	// In production, would use historical user-item interactions
	// For now, use user history patterns
	for _, purchase := range request.UserHistory.PreviousPurchases {
		if purchase.Rating > 4.0 {
			recommendations = append(recommendations, Recommendation{
				Type:           request.Context,
				Title:          fmt.Sprintf("Similar %s", purchase.ItemCategory),
				Description:    fmt.Sprintf("Based on your previous purchase of %s", purchase.ItemCategory),
				Reason:         "Similar to highly-rated previous purchase",
				Score:          purchase.Rating / 5.0,
				EstimatedValue: purchase.Price,
				Priority:       "medium",
			})
		}
	}

	return recommendations
}

// getXGBoostRecommendations uses XGBoost for conversion prediction
func (s *AIRecommendationsService) getXGBoostRecommendations(request *RecommendationRequest) []Recommendation {
	recommendations := make([]Recommendation, 0)

	// Extract features
	features := s.extractFeatures(request)

	// Train model (in production, would use pre-trained)
	data := [][]float64{features}
	labels := []float64{0.8} // Placeholder - would be conversion probability
	s.xgboost.Fit(data, labels)

	// Predict for different recommendation types
	recommendationTypes := []string{"policy", "accessory", "repair", "trade_in", "upgrade"}
	for _, recType := range recommendationTypes {
		typeFeatures := append(features, s.encodeType(recType))
		prediction := s.xgboost.Predict(typeFeatures)
		if prediction != nil && prediction.Prediction > 0.5 {
			recommendations = append(recommendations, Recommendation{
				Type:           recType,
				Title:          fmt.Sprintf("Recommended %s", recType),
				Description:    fmt.Sprintf("High conversion probability for %s", recType),
				Reason:         "Predicted high conversion probability",
				Score:          prediction.Prediction,
				EstimatedValue: request.UserHistory.Budget * 0.3,
				Priority:       s.determinePriority(prediction.Prediction),
			})
		}
	}

	return recommendations
}

// getRLRecommendations uses reinforcement learning
func (s *AIRecommendationsService) getRLRecommendations(request *RecommendationRequest) []Recommendation {
	recommendations := make([]Recommendation, 0)

	// Use UCB for exploration-exploitation
	result := s.reinforcementLearning.UCB()

	recommendationTypes := []string{"policy", "accessory", "repair", "trade_in", "upgrade"}
	if result.SelectedArm < len(recommendationTypes) {
		recType := recommendationTypes[result.SelectedArm]
		recommendations = append(recommendations, Recommendation{
			Type:           recType,
			Title:          fmt.Sprintf("Optimized %s recommendation", recType),
			Description:    fmt.Sprintf("RL-optimized recommendation for %s", recType),
			Reason:         "Optimized through reinforcement learning",
			Score:          result.ExpectedReward,
			EstimatedValue: request.UserHistory.Budget * 0.25,
			Priority:       "medium",
		})
	}

	return recommendations
}

// getContextRecommendations generates context-based recommendations
func (s *AIRecommendationsService) getContextRecommendations(request *RecommendationRequest) []Recommendation {
	recommendations := make([]Recommendation, 0)

	switch request.Context {
	case "policy":
		recommendations = append(recommendations, Recommendation{
			Type:           "policy",
			Title:          "Enhanced Coverage Policy",
			Description:    "Based on your device and usage patterns",
			Reason:         "Context-based policy recommendation",
			Score:          0.75,
			EstimatedValue: request.DeviceInfo.Value * 0.1,
			Priority:       "high",
		})
	case "accessories":
		recommendations = append(recommendations, Recommendation{
			Type:           "accessory",
			Title:          "Device Protection Accessories",
			Description:    "Recommended accessories for your device",
			Reason:         "Device-specific accessory recommendations",
			Score:          0.70,
			EstimatedValue: 50.0,
			Priority:       "medium",
		})
	case "repairs":
		if request.DeviceInfo.Condition != "excellent" {
			recommendations = append(recommendations, Recommendation{
				Type:           "repair",
				Title:          "Device Maintenance Service",
				Description:    "Recommended maintenance for your device",
				Reason:         "Device condition indicates maintenance needed",
				Score:          0.80,
				EstimatedValue: 100.0,
				Priority:       "high",
			})
		}
	case "trade_in":
		if request.DeviceInfo.Age > 12 {
			recommendations = append(recommendations, Recommendation{
				Type:           "trade_in",
				Title:          "Trade-In Your Device",
				Description:    "Get value for your current device",
				Reason:         "Device age suggests trade-in opportunity",
				Score:          0.75,
				EstimatedValue: request.DeviceInfo.Value * 0.6,
				Priority:       "medium",
			})
		}
	}

	return recommendations
}

// extractFeatures extracts features for ML models
func (s *AIRecommendationsService) extractFeatures(request *RecommendationRequest) []float64 {
	features := make([]float64, 0)

	// User features
	features = append(features, float64(len(request.UserHistory.PreviousPolicies)))
	features = append(features, float64(len(request.UserHistory.PreviousPurchases)))
	features = append(features, request.UserHistory.Budget/1000.0) // Normalized

	// Device features
	features = append(features, request.DeviceInfo.Age/24.0) // Normalized to 2 years
	features = append(features, request.DeviceInfo.Value/1000.0) // Normalized

	// Context encoding
	features = append(features, s.encodeContext(request.Context))

	return features
}

// encodeType encodes recommendation type
func (s *AIRecommendationsService) encodeType(recType string) float64 {
	encoding := map[string]float64{
		"policy":    0.2,
		"accessory": 0.4,
		"repair":    0.6,
		"trade_in":  0.8,
		"upgrade":   1.0,
	}
	if val, exists := encoding[recType]; exists {
		return val
	}
	return 0.5
}

// encodeContext encodes context
func (s *AIRecommendationsService) encodeContext(context string) float64 {
	encoding := map[string]float64{
		"policy":     0.2,
		"accessories": 0.4,
		"repairs":    0.6,
		"trade_in":   0.8,
		"upgrade":    1.0,
	}
	if val, exists := encoding[context]; exists {
		return val
	}
	return 0.5
}

// combineRecommendations combines recommendations from multiple methods
func (s *AIRecommendationsService) combineRecommendations(
	collab, xgboost, rl, context []Recommendation,
) []Recommendation {
	// Create a map to combine similar recommendations
	recommendationMap := make(map[string]*Recommendation)

	// Add all recommendations
	allRecs := [][]Recommendation{collab, xgboost, rl, context}
	weights := []float64{0.25, 0.30, 0.20, 0.25}

	for i, recs := range allRecs {
		for _, rec := range recs {
			key := fmt.Sprintf("%s_%s", rec.Type, rec.Title)
			if existing, exists := recommendationMap[key]; exists {
				// Combine scores
				existing.Score = existing.Score*0.5 + rec.Score*weights[i]
			} else {
				rec.Score *= weights[i]
				recommendationMap[key] = &rec
			}
		}
	}

	// Convert map to slice
	combined := make([]Recommendation, 0)
	for _, rec := range recommendationMap {
		combined = append(combined, *rec)
	}

	return combined
}

// sortRecommendations sorts recommendations by score
func (s *AIRecommendationsService) sortRecommendations(recommendations []Recommendation) []Recommendation {
	// Simple bubble sort (in production, would use better algorithm)
	for i := 0; i < len(recommendations)-1; i++ {
		for j := i + 1; j < len(recommendations); j++ {
			if recommendations[i].Score < recommendations[j].Score {
				recommendations[i], recommendations[j] = recommendations[j], recommendations[i]
			}
		}
	}

	// Limit to top 10
	if len(recommendations) > 10 {
		recommendations = recommendations[:10]
	}

	return recommendations
}

// determinePriority determines recommendation priority
func (s *AIRecommendationsService) determinePriority(score float64) string {
	if score > 0.8 {
		return "high"
	} else if score > 0.6 {
		return "medium"
	}
	return "low"
}

// generateReasoning generates recommendation reasoning
func (s *AIRecommendationsService) generateReasoning(request *RecommendationRequest, recommendations []Recommendation) string {
	if s.openaiClient == nil || !s.openaiClient.IsEnabled() {
		return s.generateRuleBasedReasoning(request, recommendations)
	}

	// Use OpenAI for reasoning generation
	// Implementation would call OpenAI API
	return fmt.Sprintf("Generated %d personalized recommendations based on your history and preferences.", len(recommendations))
}

// generateRuleBasedReasoning generates rule-based reasoning
func (s *AIRecommendationsService) generateRuleBasedReasoning(request *RecommendationRequest, recommendations []Recommendation) string {
	return fmt.Sprintf("Generated %d recommendations based on your purchase history, device information, and preferences.", len(recommendations))
}

// requiresApproval checks if recommendations require approval
func (s *AIRecommendationsService) requiresApproval(recommendations []Recommendation) bool {
	// High-value recommendations require approval
	for _, rec := range recommendations {
		if rec.EstimatedValue > 1000.0 || rec.Priority == "high" {
			return true
		}
	}
	return false
}

// calculateConfidence calculates recommendation confidence
func (s *AIRecommendationsService) calculateConfidence(collab, xgboost []Recommendation) float64 {
	// Calculate agreement between methods
	if len(collab) == 0 || len(xgboost) == 0 {
		return 0.5
	}

	// Simple confidence based on number of recommendations
	totalRecs := len(collab) + len(xgboost)
	if totalRecs > 5 {
		return 0.8
	} else if totalRecs > 3 {
		return 0.6
	}
	return 0.4
}

