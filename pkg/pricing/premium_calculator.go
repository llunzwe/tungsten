package pricing

import (
	"fmt"
	"math"

	"github.com/google/uuid"
)

// PremiumCalculator provides premium calculation functionality
type PremiumCalculator struct {
	baseRates     map[string]float64 // Base rates by device category
	riskFactors   map[string]float64 // Risk factors by user type
	coverageRates map[string]float64 // Coverage rates by policy type
}

// NewPremiumCalculator creates a new premium calculator
func NewPremiumCalculator() *PremiumCalculator {
	return &PremiumCalculator{
		baseRates: map[string]float64{
			"smartphone": 0.15, // 15% of device value per year
			"tablet":     0.12, // 12% of device value per year
			"laptop":     0.10, // 10% of device value per year
			"smartwatch": 0.20, // 20% of device value per year
			"other":      0.18, // 18% of device value per year
		},
		riskFactors: map[string]float64{
			"low_risk":    0.8, // 20% discount
			"medium_risk": 1.0, // Standard rate
			"high_risk":   1.5, // 50% premium
			"very_high":   2.0, // 100% premium
		},
		coverageRates: map[string]float64{
			"basic":         0.8, // 20% discount
			"standard":      1.0, // Standard rate
			"premium":       1.3, // 30% premium
			"comprehensive": 1.6, // 60% premium
		},
	}
}

// PremiumCalculationRequest represents a premium calculation request
type PremiumCalculationRequest struct {
	DeviceID       uuid.UUID `json:"device_id"`
	DeviceValue    float64   `json:"device_value"`
	DeviceCategory string    `json:"device_category"`
	PolicyType     string    `json:"policy_type"`
	CoverageType   string    `json:"coverage_type"`
	UserID         uuid.UUID `json:"user_id"`
	UserRiskLevel  string    `json:"user_risk_level"`
	Duration       int       `json:"duration_months"`
	Location       string    `json:"location"`
	PreviousClaims int       `json:"previous_claims"`
}

// PremiumCalculationResult represents the result of premium calculation
type PremiumCalculationResult struct {
	BasePremium        float64                `json:"base_premium"`
	RiskAdjustment     float64                `json:"risk_adjustment"`
	CoverageAdjustment float64                `json:"coverage_adjustment"`
	LocationAdjustment float64                `json:"location_adjustment"`
	ClaimsAdjustment   float64                `json:"claims_adjustment"`
	FinalPremium       float64                `json:"final_premium"`
	MonthlyPremium     float64                `json:"monthly_premium"`
	AnnualPremium      float64                `json:"annual_premium"`
	Breakdown          map[string]interface{} `json:"breakdown"`
}

// CalculatePremium calculates insurance premium for a device
func (pc *PremiumCalculator) CalculatePremium(req *PremiumCalculationRequest) (*PremiumCalculationResult, error) {
	// Validate input
	if err := pc.validateRequest(req); err != nil {
		return nil, err
	}

	// Calculate base premium
	baseRate, exists := pc.baseRates[req.DeviceCategory]
	if !exists {
		baseRate = pc.baseRates["other"]
	}

	basePremium := req.DeviceValue * baseRate

	// Apply risk factor
	riskFactor, exists := pc.riskFactors[req.UserRiskLevel]
	if !exists {
		riskFactor = pc.riskFactors["medium_risk"]
	}

	riskAdjustment := basePremium * (riskFactor - 1.0)

	// Apply coverage factor
	coverageFactor, exists := pc.coverageRates[req.CoverageType]
	if !exists {
		coverageFactor = pc.coverageRates["standard"]
	}

	coverageAdjustment := basePremium * (coverageFactor - 1.0)

	// Apply location factor
	locationAdjustment := pc.calculateLocationAdjustment(req.Location, basePremium)

	// Apply claims history factor
	claimsAdjustment := pc.calculateClaimsAdjustment(req.PreviousClaims, basePremium)

	// Calculate final premium
	finalPremium := basePremium + riskAdjustment + coverageAdjustment + locationAdjustment + claimsAdjustment

	// Ensure minimum premium
	finalPremium = math.Max(finalPremium, req.DeviceValue*0.05) // Minimum 5% of device value

	// Calculate monthly and annual premiums
	monthlyPremium := finalPremium / 12
	annualPremium := finalPremium

	// Create breakdown
	breakdown := map[string]interface{}{
		"device_value":    req.DeviceValue,
		"device_category": req.DeviceCategory,
		"base_rate":       baseRate,
		"risk_level":      req.UserRiskLevel,
		"risk_factor":     riskFactor,
		"coverage_type":   req.CoverageType,
		"coverage_factor": coverageFactor,
		"location":        req.Location,
		"previous_claims": req.PreviousClaims,
		"duration_months": req.Duration,
	}

	return &PremiumCalculationResult{
		BasePremium:        basePremium,
		RiskAdjustment:     riskAdjustment,
		CoverageAdjustment: coverageAdjustment,
		LocationAdjustment: locationAdjustment,
		ClaimsAdjustment:   claimsAdjustment,
		FinalPremium:       finalPremium,
		MonthlyPremium:     monthlyPremium,
		AnnualPremium:      annualPremium,
		Breakdown:          breakdown,
	}, nil
}

// calculateLocationAdjustment calculates adjustment based on location
func (pc *PremiumCalculator) calculateLocationAdjustment(location string, basePremium float64) float64 {
	// Location-based risk factors
	locationFactors := map[string]float64{
		"low_risk":    -0.1, // 10% discount
		"medium_risk": 0.0,  // No adjustment
		"high_risk":   0.2,  // 20% premium
		"very_high":   0.5,  // 50% premium
	}

	factor, exists := locationFactors[location]
	if !exists {
		factor = 0.0 // Default to no adjustment
	}

	return basePremium * factor
}

// calculateClaimsAdjustment calculates adjustment based on claims history
func (pc *PremiumCalculator) calculateClaimsAdjustment(previousClaims int, basePremium float64) float64 {
	// Claims history factors
	switch {
	case previousClaims == 0:
		return -basePremium * 0.05 // 5% discount for no claims
	case previousClaims == 1:
		return 0.0 // No adjustment
	case previousClaims == 2:
		return basePremium * 0.1 // 10% premium
	case previousClaims == 3:
		return basePremium * 0.25 // 25% premium
	default:
		return basePremium * 0.5 // 50% premium for 4+ claims
	}
}

// validateRequest validates the premium calculation request
func (pc *PremiumCalculator) validateRequest(req *PremiumCalculationRequest) error {
	if req.DeviceValue <= 0 {
		return fmt.Errorf("device value must be positive")
	}

	if req.Duration <= 0 {
		return fmt.Errorf("duration must be positive")
	}

	if req.DeviceCategory == "" {
		return fmt.Errorf("device category is required")
	}

	if req.PolicyType == "" {
		return fmt.Errorf("policy type is required")
	}

	if req.CoverageType == "" {
		return fmt.Errorf("coverage type is required")
	}

	return nil
}

// CalculateQuote calculates a quick quote for a device
func (pc *PremiumCalculator) CalculateQuote(deviceValue float64, deviceCategory string) (*PremiumCalculationResult, error) {
	req := &PremiumCalculationRequest{
		DeviceValue:    deviceValue,
		DeviceCategory: deviceCategory,
		PolicyType:     "standard",
		CoverageType:   "standard",
		UserRiskLevel:  "medium_risk",
		Duration:       12,
		Location:       "medium_risk",
		PreviousClaims: 0,
	}

	return pc.CalculatePremium(req)
}

// GetDeviceCategories returns available device categories
func (pc *PremiumCalculator) GetDeviceCategories() []string {
	categories := make([]string, 0, len(pc.baseRates))
	for category := range pc.baseRates {
		categories = append(categories, category)
	}
	return categories
}

// GetCoverageTypes returns available coverage types
func (pc *PremiumCalculator) GetCoverageTypes() []string {
	types := make([]string, 0, len(pc.coverageRates))
	for coverageType := range pc.coverageRates {
		types = append(types, coverageType)
	}
	return types
}

// GetRiskLevels returns available risk levels
func (pc *PremiumCalculator) GetRiskLevels() []string {
	levels := make([]string, 0, len(pc.riskFactors))
	for riskLevel := range pc.riskFactors {
		levels = append(levels, riskLevel)
	}
	return levels
}

// UpdateBaseRate updates the base rate for a device category
func (pc *PremiumCalculator) UpdateBaseRate(category string, rate float64) error {
	if rate <= 0 {
		return fmt.Errorf("base rate must be positive")
	}

	pc.baseRates[category] = rate
	return nil
}

// UpdateRiskFactor updates the risk factor for a risk level
func (pc *PremiumCalculator) UpdateRiskFactor(riskLevel string, factor float64) error {
	if factor <= 0 {
		return fmt.Errorf("risk factor must be positive")
	}

	pc.riskFactors[riskLevel] = factor
	return nil
}

// UpdateCoverageRate updates the coverage rate for a coverage type
func (pc *PremiumCalculator) UpdateCoverageRate(coverageType string, rate float64) error {
	if rate <= 0 {
		return fmt.Errorf("coverage rate must be positive")
	}

	pc.coverageRates[coverageType] = rate
	return nil
}
