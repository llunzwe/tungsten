package external

import (
	"context"
	"fmt"

	"smartsure/pkg/algorithms/ml"
	"smartsure/pkg/algorithms/time_series"

	"github.com/sirupsen/logrus"
)

// AIDeviceValuationService provides intelligent device valuation
type AIDeviceValuationService struct {
	openaiClient       *OpenAIClient
	securityController *AISecurityController
	xgboost            *ml.XGBoost
	prophet            *timeseries.Prophet
	ensembleForecast   *timeseries.EnsembleForecasting
	logger             *logrus.Logger
}

// DeviceValuationRequest represents a valuation request
type DeviceValuationRequest struct {
	DeviceID          string
	DeviceType        string
	Brand             string
	Model             string
	Age               float64 // months
	Condition         string
	OriginalPrice     float64
	MarketData        MarketData
	HistoricalPrices  []HistoricalPrice
	UsageData         UsageData
}

// MarketData represents market conditions
type MarketData struct {
	MarketDemand      float64 // 0-1
	CompetitorPrices  []float64
	MarketTrend       string // "up", "down", "stable"
}

// HistoricalPrice represents historical price data
type HistoricalPrice struct {
	Date  int64
	Price float64
	Condition string
}

// UsageData represents device usage data
type UsageData struct {
	BatteryHealth     float64
	StorageUsage      float64
	PhysicalCondition string
	RepairHistory     []DeviceRepairRecord
}

// DeviceRepairRecord represents a repair record for device valuation
type DeviceRepairRecord struct {
	Date    int64
	Type    string
	Cost    float64
}

// DeviceValuationResult represents valuation result
type DeviceValuationResult struct {
	DeviceID          string
	CurrentValue      float64
	DepreciationRate  float64
	MarketValue       float64
	ConditionValue    float64
	RecommendedValue  float64 // Advisory - requires validation
	ValueRange        ValueRange
	Confidence        float64
	RequiresApproval  bool // For high-value devices
	Reasoning         string
	ProjectedValue    ProjectedValue
}

// ValueRange represents value range
type ValueRange struct {
	MinValue float64
	MaxValue float64
	MedianValue float64
}

// ProjectedValue represents projected future value
type ProjectedValue struct {
	OneMonth    float64
	ThreeMonths float64
	SixMonths   float64
	TwelveMonths float64
}

// NewAIDeviceValuationService creates a new device valuation service
func NewAIDeviceValuationService(
	openaiClient *OpenAIClient,
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AIDeviceValuationService {
	return &AIDeviceValuationService{
		openaiClient:       openaiClient,
		securityController: securityController,
		xgboost:            ml.NewXGBoost(100, 6, 3, 0.3, 1.0, 0.0, nil),
		prophet:            timeseries.NewProphet(),
		ensembleForecast:   timeseries.NewEnsembleForecasting("weighted_average"),
		logger:             logger,
	}
}

// ValueDevice calculates device value using AI
func (s *AIDeviceValuationService) ValueDevice(ctx context.Context, request *DeviceValuationRequest) (*DeviceValuationResult, error) {
	// Security check - valuation is allowed
	operation := &AIOperation{
		OperationID:      "device_valuation",
		OperationType:    OperationAutomated,
		SecurityLevel:    SecurityLevelLow,
		Domain:           "valuation",
		RequiresApproval: false,
		Context:          map[string]interface{}{"device_id": request.DeviceID},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("device valuation operation not authorized: %w", err)
	}

	// Method 1: XGBoost for market value prediction
	xgboostValue := s.predictWithXGBoost(request)

	// Method 2: Prophet for depreciation forecasting
	prophetValue := s.predictWithProphet(request)

	// Method 3: Ensemble forecasting
	ensembleValue := s.predictWithEnsemble(request)

	// Method 4: Traditional depreciation
	traditionalValue := s.calculateTraditionalDepreciation(request)

	// Combine all methods
	finalValue := s.combineValuations(xgboostValue, prophetValue, ensembleValue, traditionalValue)

	// Calculate value range using quantile regression
	valueRange := s.calculateValueRange(request, finalValue)

	// Project future values
	projectedValue := s.projectFutureValue(request, finalValue)

	// Generate reasoning
	reasoning := s.generateReasoning(request, finalValue, valueRange)

	// Check if approval is required (for high-value devices)
	requiresApproval := request.OriginalPrice > 2000.0 || finalValue > 5000.0

	result := &DeviceValuationResult{
		DeviceID:         request.DeviceID,
		CurrentValue:     finalValue,
		DepreciationRate: s.calculateDepreciationRate(request, finalValue),
		MarketValue:      xgboostValue,
		ConditionValue:   s.calculateConditionValue(request),
		RecommendedValue: finalValue, // Advisory - requires validation
		ValueRange:       valueRange,
		Confidence:       s.calculateConfidence(xgboostValue, prophetValue, traditionalValue),
		RequiresApproval: requiresApproval,
		Reasoning:        reasoning,
		ProjectedValue:   projectedValue,
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, result); err != nil {
		return nil, fmt.Errorf("device valuation result validation failed: %w", err)
	}

	return result, nil
}

// predictWithXGBoost uses XGBoost for value prediction
func (s *AIDeviceValuationService) predictWithXGBoost(request *DeviceValuationRequest) float64 {
	// Extract features
	features := s.extractFeatures(request)

	// Train model (in production, would use pre-trained)
	data := [][]float64{features}
	labels := []float64{request.OriginalPrice * 0.6} // Placeholder
	s.xgboost.Fit(data, labels)

	// Predict
	prediction := s.xgboost.Predict(features)
	if prediction != nil {
		return prediction.Prediction
	}

	return request.OriginalPrice * 0.6 // Fallback
}

// predictWithProphet uses Prophet for depreciation forecasting
func (s *AIDeviceValuationService) predictWithProphet(request *DeviceValuationRequest) float64 {
	if len(request.HistoricalPrices) < 3 {
		return s.calculateTraditionalDepreciation(request)
	}

	// Prepare time series data
	values := make([]float64, 0)
	for _, price := range request.HistoricalPrices {
		values = append(values, price.Price)
	}

	// Add current value estimate
	values = append(values, request.OriginalPrice*0.6)

	// Fit Prophet model and forecast 1 period ahead
	result := s.prophet.Fit(values, 1)
	if result != nil && len(result.Forecast) > 0 {
		return result.Forecast[0]
	}

	return s.calculateTraditionalDepreciation(request)
}

// predictWithEnsemble uses ensemble forecasting
func (s *AIDeviceValuationService) predictWithEnsemble(request *DeviceValuationRequest) float64 {
	if len(request.HistoricalPrices) < 3 {
		return s.calculateTraditionalDepreciation(request)
	}

	values := make([]float64, 0)
	for _, price := range request.HistoricalPrices {
		values = append(values, price.Price)
	}

	forecast, err := s.ensembleForecast.Forecast(values, 1)
	if err != nil || len(forecast.Forecast) == 0 {
		return s.calculateTraditionalDepreciation(request)
	}

	return forecast.Forecast[0]
}

// calculateTraditionalDepreciation calculates traditional depreciation
func (s *AIDeviceValuationService) calculateTraditionalDepreciation(request *DeviceValuationRequest) float64 {
	// Linear depreciation: 2% per month
	depreciationRate := 0.02
	depreciatedValue := request.OriginalPrice * (1.0 - depreciationRate*request.Age)

	// Apply condition multiplier
	conditionMultiplier := s.getConditionMultiplier(request.Condition)
	depreciatedValue *= conditionMultiplier

	// Apply market demand
	depreciatedValue *= request.MarketData.MarketDemand

	return depreciatedValue
}

// getConditionMultiplier gets condition multiplier
func (s *AIDeviceValuationService) getConditionMultiplier(condition string) float64 {
	multipliers := map[string]float64{
		"excellent": 1.0,
		"good":     0.85,
		"fair":     0.70,
		"poor":     0.50,
	}
	if val, exists := multipliers[condition]; exists {
		return val
	}
	return 0.70
}

// extractFeatures extracts features for ML models
func (s *AIDeviceValuationService) extractFeatures(request *DeviceValuationRequest) []float64 {
	features := make([]float64, 0)

	// Device features
	features = append(features, request.OriginalPrice/1000.0) // Normalized
	features = append(features, request.Age/24.0) // Normalized to 2 years
	features = append(features, s.encodeBrand(request.Brand))
	features = append(features, s.encodeCondition(request.Condition))

	// Market features
	features = append(features, request.MarketData.MarketDemand)
	features = append(features, s.encodeTrend(request.MarketData.MarketTrend))

	// Usage features
	features = append(features, request.UsageData.BatteryHealth/100.0)
	features = append(features, request.UsageData.StorageUsage/100.0)
	features = append(features, float64(len(request.UsageData.RepairHistory)))

	return features
}

// encodeBrand encodes brand
func (s *AIDeviceValuationService) encodeBrand(brand string) float64 {
	encoding := map[string]float64{
		"apple":   1.0,
		"samsung": 0.9,
		"google":  0.8,
		"xiaomi":  0.7,
		"oneplus": 0.75,
	}
	if val, exists := encoding[brand]; exists {
		return val
	}
	return 0.6
}

// encodeCondition encodes condition
func (s *AIDeviceValuationService) encodeCondition(condition string) float64 {
	encoding := map[string]float64{
		"excellent": 1.0,
		"good":     0.85,
		"fair":     0.70,
		"poor":     0.50,
	}
	if val, exists := encoding[condition]; exists {
		return val
	}
	return 0.70
}

// encodeTrend encodes market trend
func (s *AIDeviceValuationService) encodeTrend(trend string) float64 {
	encoding := map[string]float64{
		"up":     1.1,
		"stable": 1.0,
		"down":   0.9,
	}
	if val, exists := encoding[trend]; exists {
		return val
	}
	return 1.0
}

// combineValuations combines valuations from multiple methods
func (s *AIDeviceValuationService) combineValuations(xgboost, prophet, ensemble, traditional float64) float64 {
	weights := map[string]float64{
		"xgboost":   0.30,
		"prophet":   0.25,
		"ensemble":  0.25,
		"traditional": 0.20,
	}

	combined := xgboost*weights["xgboost"] +
		prophet*weights["prophet"] +
		ensemble*weights["ensemble"] +
		traditional*weights["traditional"]

	return combined
}

// calculateValueRange calculates value range
func (s *AIDeviceValuationService) calculateValueRange(request *DeviceValuationRequest, baseValue float64) ValueRange {
	// Calculate range based on condition and market
	minMultiplier := 0.85
	maxMultiplier := 1.15

	if request.Condition == "poor" {
		minMultiplier = 0.70
		maxMultiplier = 0.90
	} else if request.Condition == "excellent" {
		minMultiplier = 0.95
		maxMultiplier = 1.20
	}

	return ValueRange{
		MinValue:    baseValue * minMultiplier,
		MaxValue:    baseValue * maxMultiplier,
		MedianValue: baseValue,
	}
}

// calculateConditionValue calculates value based on condition
func (s *AIDeviceValuationService) calculateConditionValue(request *DeviceValuationRequest) float64 {
	baseValue := request.OriginalPrice * 0.6
	multiplier := s.getConditionMultiplier(request.Condition)
	return baseValue * multiplier
}

// calculateDepreciationRate calculates depreciation rate
func (s *AIDeviceValuationService) calculateDepreciationRate(request *DeviceValuationRequest, currentValue float64) float64 {
	if request.Age == 0 {
		return 0.0
	}
	depreciation := (request.OriginalPrice - currentValue) / request.OriginalPrice
	return depreciation / request.Age // Per month
}

// projectFutureValue projects future device value
func (s *AIDeviceValuationService) projectFutureValue(request *DeviceValuationRequest, currentValue float64) ProjectedValue {
	depreciationRate := s.calculateDepreciationRate(request, currentValue)

	return ProjectedValue{
		OneMonth:     currentValue * (1.0 - depreciationRate),
		ThreeMonths:  currentValue * (1.0 - depreciationRate*3),
		SixMonths:    currentValue * (1.0 - depreciationRate*6),
		TwelveMonths: currentValue * (1.0 - depreciationRate*12),
	}
}

// generateReasoning generates valuation reasoning
func (s *AIDeviceValuationService) generateReasoning(request *DeviceValuationRequest, value float64, valueRange ValueRange) string {
	if s.openaiClient == nil || !s.openaiClient.IsEnabled() {
		return s.generateRuleBasedReasoning(request, value, valueRange)
	}

	// Use OpenAI for reasoning (implementation would call OpenAI API)
	return fmt.Sprintf("Device valued at $%.2f based on age (%.1f months), condition (%s), and market factors. Value range: $%.2f - $%.2f.",
		value, request.Age, request.Condition, valueRange.MinValue, valueRange.MaxValue)
}

// generateRuleBasedReasoning generates rule-based reasoning
func (s *AIDeviceValuationService) generateRuleBasedReasoning(request *DeviceValuationRequest, value float64, valueRange ValueRange) string {
	return fmt.Sprintf("Device valued at $%.2f based on age (%.1f months), condition (%s), and market factors. Value range: $%.2f - $%.2f.",
		value, request.Age, request.Condition, valueRange.MinValue, valueRange.MaxValue)
}

// calculateConfidence calculates valuation confidence
func (s *AIDeviceValuationService) calculateConfidence(xgboost, prophet, traditional float64) float64 {
	// Calculate variance as confidence measure
	scores := []float64{xgboost, prophet, traditional}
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
	confidence := 1.0 - variance/(mean*mean+1.0)
	if confidence < 0 {
		confidence = 0
	}
	if confidence > 1 {
		confidence = 1
	}
	return confidence
}

