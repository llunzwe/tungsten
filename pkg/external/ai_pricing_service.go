package external

import (
	"context"
	"fmt"
	"math"

	"smartsure/pkg/algorithms/ml"

	"github.com/sirupsen/logrus"
)

// AIPricingService provides AI-powered dynamic pricing
type AIPricingService struct {
	securityController    *AISecurityController
	xgboost              *ml.XGBoost
	reinforcementLearning *ml.ReinforcementLearning
	quantileRegression   *ml.QuantileRegression
	logger               *logrus.Logger
}

// PricingRequest represents a pricing request
type PricingRequest struct {
	UserID         string
	DeviceID       string
	DeviceValue    float64
	DeviceAge      float64
	DeviceCategory string
	CoverageType   string
	CoverageAmount float64
	PolicyTerm     int // months
	UserRiskScore  float64
	Location       string
	PreviousClaims int
	PreviousAmount float64
	MarketFactors  map[string]float64
}

// PricingResult represents pricing result
type PricingResult struct {
	BasePremium        float64
	RiskAdjustedPremium float64
	FinalPremium       float64
	RecommendedPremium float64 // Advisory - requires validation
	Breakdown          PricingBreakdown
	Confidence         float64
	RequiresApproval   bool // For high-value or unusual cases
	Reasoning          string
}

// PricingBreakdown represents premium breakdown
type PricingBreakdown struct {
	BaseAmount          float64
	RiskAdjustment      float64
	CoverageAdjustment  float64
	LocationAdjustment  float64
	ClaimsAdjustment    float64
	MarketAdjustment    float64
	Discounts           float64
	Loadings            float64
	Tax                 float64
	Total               float64
}

// NewAIPricingService creates a new AI pricing service
func NewAIPricingService(
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AIPricingService {
	return &AIPricingService{
		securityController:    securityController,
		xgboost:               ml.NewXGBoost(100, 6, 3, 0.3, 1.0, 0.0, nil),
		reinforcementLearning: ml.NewReinforcementLearning(
			[]float64{0.8, 0.9, 1.0, 1.1, 1.2}, // Price multipliers
			0.1, 0.1, 0.9, nil,
		),
		quantileRegression: ml.NewQuantileRegression(0.5),
		logger:              logger,
	}
}

// CalculatePremium calculates AI-powered premium (advisory)
func (s *AIPricingService) CalculatePremium(ctx context.Context, request *PricingRequest) (*PricingResult, error) {
	// Security check - pricing is automated but high-value requires approval
	operation := &AIOperation{
		OperationID:      "premium_calculation",
		OperationType:    OperationAutomated,
		SecurityLevel:    SecurityLevelMedium,
		Domain:           "pricing",
		RequiresApproval: request.CoverageAmount > 50000, // High-value requires approval
		Context:          map[string]interface{}{"user_id": request.UserID, "coverage": request.CoverageAmount},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("pricing operation not authorized: %w", err)
	}

	// Method 1: XGBoost for base premium prediction
	xgboostPremium := s.predictWithXGBoost(request)

	// Method 2: Quantile Regression for risk-based pricing
	quantilePremium := s.predictWithQuantileRegression(request)

	// Method 3: Reinforcement Learning for dynamic pricing
	rlMultiplier := s.getRLMultiplier(request)

	// Method 4: Traditional calculation as baseline
	traditionalPremium := s.calculateTraditional(request)

	// Ensemble all methods
	finalPremium := s.ensemblePricing(xgboostPremium, quantilePremium, rlMultiplier, traditionalPremium)

	// Calculate breakdown
	breakdown := s.calculateBreakdown(request, finalPremium)

	// Generate reasoning
	reasoning := s.generatePricingReasoning(request, finalPremium, breakdown)

	// Check if approval is required
	requiresApproval := request.CoverageAmount > 50000 || finalPremium > traditionalPremium*1.5 || finalPremium < traditionalPremium*0.5

	result := &PricingResult{
		BasePremium:         traditionalPremium,
		RiskAdjustedPremium: finalPremium,
		FinalPremium:        finalPremium,
		RecommendedPremium:  finalPremium, // Advisory - requires validation
		Breakdown:           breakdown,
		Confidence:          s.calculateConfidence(xgboostPremium, quantilePremium, traditionalPremium),
		RequiresApproval:    requiresApproval,
		Reasoning:           reasoning,
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, result); err != nil {
		return nil, fmt.Errorf("pricing result validation failed: %w", err)
	}

	return result, nil
}

// predictWithXGBoost uses XGBoost for premium prediction
func (s *AIPricingService) predictWithXGBoost(request *PricingRequest) float64 {
	// Extract features
	features := s.extractFeatures(request)

	// In production, would use trained XGBoost model
	// For now, use simplified prediction
	data := [][]float64{features}
	labels := []float64{request.CoverageAmount * 0.1} // Placeholder

	// Train model (in production, would use pre-trained)
	s.xgboost.Fit(data, labels)

	// Predict
	prediction := s.xgboost.Predict(features)
	if prediction != nil {
		return prediction.Prediction
	}
	return request.CoverageAmount * 0.1 // Fallback
}

// predictWithQuantileRegression uses quantile regression for risk-based pricing
func (s *AIPricingService) predictWithQuantileRegression(request *PricingRequest) float64 {
	// Extract features
	features := s.extractFeatures(request)

	// In production, would use trained quantile regression model
	// For now, use simplified prediction
	data := [][]float64{features}
	labels := []float64{request.CoverageAmount * 0.1} // Placeholder

	// Train model
	if err := s.quantileRegression.Fit(data, labels); err != nil {
		s.logger.Warnf("Quantile regression training failed: %v", err)
		return request.CoverageAmount * 0.1 // Fallback
	}

	// Predict
	result := s.quantileRegression.Predict(features)
	if result != nil {
		return result.Prediction
	}
	return request.CoverageAmount * 0.1 // Fallback
}

// getRLMultiplier gets reinforcement learning multiplier
func (s *AIPricingService) getRLMultiplier(request *PricingRequest) float64 {
	// Use UCB for exploration-exploitation
	result := s.reinforcementLearning.UCB()

	// Map to price multiplier
	multipliers := []float64{0.8, 0.9, 1.0, 1.1, 1.2}
	if result.SelectedArm < len(multipliers) {
		return multipliers[result.SelectedArm]
	}

	return 1.0 // Default
}

// calculateTraditional calculates traditional premium
func (s *AIPricingService) calculateTraditional(request *PricingRequest) float64 {
	// Base premium: 5% of coverage annually
	basePremium := request.CoverageAmount * 0.05

	// Risk adjustment
	riskMultiplier := 1.0
	if request.UserRiskScore > 70 {
		riskMultiplier = 1.5
	} else if request.UserRiskScore > 50 {
		riskMultiplier = 1.25
	} else if request.UserRiskScore < 30 {
		riskMultiplier = 0.9
	}

	// Device age adjustment
	ageMultiplier := 1.0
	if request.DeviceAge > 2 {
		ageMultiplier = 1.1
	}

	// Claims history adjustment
	claimsMultiplier := 1.0
	if request.PreviousClaims > 2 {
		claimsMultiplier = 1.2
	}

	// Calculate final
	finalPremium := basePremium * riskMultiplier * ageMultiplier * claimsMultiplier

	// Convert to monthly if needed
	if request.PolicyTerm > 0 {
		finalPremium = finalPremium / 12.0 * float64(request.PolicyTerm)
	}

	return finalPremium
}

// extractFeatures extracts features for ML models
func (s *AIPricingService) extractFeatures(request *PricingRequest) []float64 {
	features := make([]float64, 0)

	// Device features
	features = append(features, request.DeviceValue/10000.0) // Normalized
	features = append(features, request.DeviceAge)
	features = append(features, s.encodeCategory(request.DeviceCategory))

	// Coverage features
	features = append(features, request.CoverageAmount/10000.0) // Normalized
	features = append(features, s.encodeCoverageType(request.CoverageType))
	features = append(features, float64(request.PolicyTerm)/12.0)

	// User features
	features = append(features, request.UserRiskScore/100.0)
	features = append(features, float64(request.PreviousClaims))
	features = append(features, request.PreviousAmount/10000.0) // Normalized

	// Location features
	features = append(features, s.encodeLocation(request.Location))

	// Ensure minimum feature count
	for len(features) < 15 {
		features = append(features, 0.0)
	}

	return features[:15] // Limit to 15 features
}

// encodeCategory encodes device category
func (s *AIPricingService) encodeCategory(category string) float64 {
	encoding := map[string]float64{
		"smartphone": 0.5,
		"tablet":     0.6,
		"laptop":    0.7,
		"smartwatch": 0.4,
	}
	if val, exists := encoding[category]; exists {
		return val
	}
	return 0.5
}

// encodeCoverageType encodes coverage type
func (s *AIPricingService) encodeCoverageType(coverageType string) float64 {
	encoding := map[string]float64{
		"comprehensive": 1.0,
		"standard":      0.7,
		"basic":         0.5,
	}
	if val, exists := encoding[coverageType]; exists {
		return val
	}
	return 0.7
}

// encodeLocation encodes location
func (s *AIPricingService) encodeLocation(location string) float64 {
	// Simplified encoding - in production would use actual location data
	return 0.5
}

// ensemblePricing combines pricing from multiple methods
func (s *AIPricingService) ensemblePricing(xgboost, quantile, rlMultiplier, traditional float64) float64 {
	// Weighted ensemble
	weights := map[string]float64{
		"xgboost":    0.30,
		"quantile":   0.25,
		"reinforcement": 0.20,
		"traditional": 0.25,
	}

	ensemble := xgboost*weights["xgboost"] +
		quantile*weights["quantile"] +
		traditional*rlMultiplier*weights["reinforcement"] +
		traditional*weights["traditional"]

	return ensemble
}

// calculateBreakdown calculates premium breakdown
func (s *AIPricingService) calculateBreakdown(request *PricingRequest, finalPremium float64) PricingBreakdown {
	baseAmount := request.CoverageAmount * 0.05

	// Risk adjustment
	riskAdjustment := 0.0
	if request.UserRiskScore > 70 {
		riskAdjustment = baseAmount * 0.5
	} else if request.UserRiskScore > 50 {
		riskAdjustment = baseAmount * 0.25
	} else if request.UserRiskScore < 30 {
		riskAdjustment = -baseAmount * 0.1
	}

	// Coverage adjustment
	coverageAdjustment := 0.0
	if request.CoverageType == "comprehensive" {
		coverageAdjustment = baseAmount * 0.3
	}

	// Location adjustment
	locationAdjustment := 0.0 // Simplified

	// Claims adjustment
	claimsAdjustment := 0.0
	if request.PreviousClaims > 2 {
		claimsAdjustment = baseAmount * 0.2
	}

	// Market adjustment
	marketAdjustment := 0.0
	if marketFactor, exists := request.MarketFactors["premium_multiplier"]; exists {
		marketAdjustment = baseAmount * (marketFactor - 1.0)
	}

	// Discounts
	discounts := 0.0
	if request.UserRiskScore < 30 {
		discounts = baseAmount * 0.1
	}

	// Loadings
	loadings := 0.0
	if request.DeviceAge > 3 {
		loadings = baseAmount * 0.1
	}

	// Tax
	subtotal := baseAmount + riskAdjustment + coverageAdjustment + locationAdjustment +
		claimsAdjustment + marketAdjustment - discounts + loadings
	tax := subtotal * 0.08 // 8% tax

	total := subtotal + tax

	return PricingBreakdown{
		BaseAmount:         baseAmount,
		RiskAdjustment:     riskAdjustment,
		CoverageAdjustment: coverageAdjustment,
		LocationAdjustment: locationAdjustment,
		ClaimsAdjustment:   claimsAdjustment,
		MarketAdjustment:   marketAdjustment,
		Discounts:          discounts,
		Loadings:            loadings,
		Tax:                 tax,
		Total:               total,
	}
}

// generatePricingReasoning generates pricing reasoning
func (s *AIPricingService) generatePricingReasoning(request *PricingRequest, premium float64, breakdown PricingBreakdown) string {
	reasoning := fmt.Sprintf("Premium calculated: $%.2f. ", premium)
	reasoning += fmt.Sprintf("Base amount: $%.2f. ", breakdown.BaseAmount)

	if breakdown.RiskAdjustment != 0 {
		if breakdown.RiskAdjustment > 0 {
			reasoning += fmt.Sprintf("Risk adjustment: +$%.2f (high risk). ", breakdown.RiskAdjustment)
		} else {
			reasoning += fmt.Sprintf("Risk adjustment: $%.2f (low risk). ", breakdown.RiskAdjustment)
		}
	}

	if breakdown.CoverageAdjustment > 0 {
		reasoning += fmt.Sprintf("Coverage adjustment: +$%.2f (comprehensive). ", breakdown.CoverageAdjustment)
	}

	if breakdown.ClaimsAdjustment > 0 {
		reasoning += fmt.Sprintf("Claims history adjustment: +$%.2f. ", breakdown.ClaimsAdjustment)
	}

	if breakdown.Discounts > 0 {
		reasoning += fmt.Sprintf("Discounts applied: -$%.2f. ", breakdown.Discounts)
	}

	reasoning += fmt.Sprintf("Final premium: $%.2f.", premium)

	return reasoning
}

// calculateConfidence calculates confidence in pricing
func (s *AIPricingService) calculateConfidence(scores ...float64) float64 {
	if len(scores) == 0 {
		return 0.5
	}

	// Calculate variance as confidence measure
	mean := 0.0
	for _, score := range scores {
		mean += score
	}
	mean /= float64(len(scores))

	variance := 0.0
	for _, score := range scores {
		diff := score - mean
		variance += diff * diff
	}
	variance /= float64(len(scores))

	// Lower variance = higher confidence
	confidence := 1.0 - math.Min(1.0, variance/(mean*mean+1.0))
	return math.Max(0.0, math.Min(1.0, confidence))
}

