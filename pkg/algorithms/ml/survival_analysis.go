package ml

import (
	"math"
	"sort"
)

// SurvivalAnalysis implements Cox Proportional Hazards model
type SurvivalAnalysis struct {
	Coefficients []float64
	BaselineHazard []float64
	BaselineTime  []float64
	IsTrained     bool
}

// SurvivalData represents survival data point
type SurvivalData struct {
	Time      float64
	Event     bool   // true = event occurred, false = censored
	Features  []float64
}

// SurvivalResult represents survival prediction result
type SurvivalResult struct {
	SurvivalProbability []float64
	HazardRate         []float64
	TimePoints         []float64
	MedianSurvival     float64
	RiskScore          float64
}

// NewSurvivalAnalysis creates a new survival analysis model
func NewSurvivalAnalysis() *SurvivalAnalysis {
	return &SurvivalAnalysis{
		IsTrained: false,
	}
}

// Fit trains the Cox model
func (sa *SurvivalAnalysis) Fit(data []SurvivalData) error {
	if len(data) == 0 {
		return nil
	}

	numFeatures := len(data[0].Features)

	// Initialize coefficients
	sa.Coefficients = make([]float64, numFeatures)

	// Sort by time
	sortedData := make([]SurvivalData, len(data))
	copy(sortedData, data)
	sort.Slice(sortedData, func(i, j int) bool {
		return sortedData[i].Time < sortedData[j].Time
	})

	// Partial likelihood maximization (simplified)
	sa.maximizePartialLikelihood(sortedData)

	// Estimate baseline hazard
	sa.estimateBaselineHazard(sortedData)

	sa.IsTrained = true
	return nil
}

// Helper function to avoid unused variable
func _() {
	_ = 0
}

// maximizePartialLikelihood maximizes partial likelihood
func (sa *SurvivalAnalysis) maximizePartialLikelihood(data []SurvivalData) {
	maxIterations := 100
	learningRate := 0.01

	for iter := 0; iter < maxIterations; iter++ {
		gradient := sa.calculateGradient(data)
		
		// Update coefficients
		for i := range sa.Coefficients {
			sa.Coefficients[i] -= learningRate * gradient[i]
		}

		// Check convergence
		gradNorm := 0.0
		for _, g := range gradient {
			gradNorm += g * g
		}
		if math.Sqrt(gradNorm) < 1e-6 {
			break
		}
	}
}

// calculateGradient calculates gradient of partial likelihood
func (sa *SurvivalAnalysis) calculateGradient(data []SurvivalData) []float64 {
	numFeatures := len(sa.Coefficients)
	gradient := make([]float64, numFeatures)

	for _, point := range data {
		if !point.Event {
			continue // Skip censored observations
		}

		// Calculate risk set (subjects at risk at time point.Time)
		riskSet := sa.getRiskSet(data, point.Time)

		// Calculate expected features in risk set
		expectedFeatures := sa.calculateExpectedFeatures(riskSet)

		// Gradient contribution
		for j := 0; j < numFeatures; j++ {
			gradient[j] += point.Features[j] - expectedFeatures[j]
		}
	}

	return gradient
}

// getRiskSet gets subjects at risk at time t
func (sa *SurvivalAnalysis) getRiskSet(data []SurvivalData, time float64) []SurvivalData {
	riskSet := make([]SurvivalData, 0)
	for _, point := range data {
		if point.Time >= time {
			riskSet = append(riskSet, point)
		}
	}
	return riskSet
}

// calculateExpectedFeatures calculates expected feature values in risk set
func (sa *SurvivalAnalysis) calculateExpectedFeatures(riskSet []SurvivalData) []float64 {
	if len(riskSet) == 0 {
		return make([]float64, len(sa.Coefficients))
	}

	numFeatures := len(riskSet[0].Features)
	expected := make([]float64, numFeatures)

	// Calculate risk scores
	riskScores := make([]float64, len(riskSet))
	totalRisk := 0.0

	for i, point := range riskSet {
		riskScore := sa.calculateRiskScore(point.Features)
		riskScores[i] = riskScore
		totalRisk += riskScore
	}

	// Weighted average
	for i, point := range riskSet {
		weight := riskScores[i] / totalRisk
		for j := 0; j < numFeatures; j++ {
			expected[j] += weight * point.Features[j]
		}
	}

	return expected
}

// calculateRiskScore calculates risk score exp(beta' * features)
func (sa *SurvivalAnalysis) calculateRiskScore(features []float64) float64 {
	score := 0.0
	for i := 0; i < len(features) && i < len(sa.Coefficients); i++ {
		score += sa.Coefficients[i] * features[i]
	}
	return math.Exp(score)
}

// estimateBaselineHazard estimates baseline hazard function
func (sa *SurvivalAnalysis) estimateBaselineHazard(data []SurvivalData) {
	uniqueTimes := make([]float64, 0)
	timeSet := make(map[float64]bool)

	for _, point := range data {
		if point.Event && !timeSet[point.Time] {
			uniqueTimes = append(uniqueTimes, point.Time)
			timeSet[point.Time] = true
		}
	}

	sort.Float64s(uniqueTimes)

	sa.BaselineTime = uniqueTimes
	sa.BaselineHazard = make([]float64, len(uniqueTimes))

	for i, time := range uniqueTimes {
		// Count events at this time
		events := 0
		riskSet := sa.getRiskSet(data, time)

		for _, point := range data {
			if point.Time == time && point.Event {
				events++
			}
		}

		// Calculate hazard
		totalRisk := 0.0
		for _, point := range riskSet {
			totalRisk += sa.calculateRiskScore(point.Features)
		}

		if totalRisk > 0 {
			sa.BaselineHazard[i] = float64(events) / totalRisk
		}
	}
}

// Predict predicts survival probability
func (sa *SurvivalAnalysis) Predict(features []float64, timePoints []float64) *SurvivalResult {
	if !sa.IsTrained {
		return &SurvivalResult{}
	}

	riskScore := sa.calculateRiskScore(features)
	survivalProb := make([]float64, len(timePoints))
	hazardRate := make([]float64, len(timePoints))

	// Calculate cumulative baseline hazard
	cumulativeHazard := 0.0
	baselineIdx := 0

	for i, time := range timePoints {
		// Update cumulative hazard
		for baselineIdx < len(sa.BaselineTime) && sa.BaselineTime[baselineIdx] <= time {
			cumulativeHazard += sa.BaselineHazard[baselineIdx]
			baselineIdx++
		}

		// Hazard rate
		hazardRate[i] = sa.getHazardAtTime(time) * riskScore

		// Survival probability: S(t) = exp(-H(t) * riskScore)
		H := cumulativeHazard * riskScore
		survivalProb[i] = math.Exp(-H)
	}

	// Find median survival time
	medianSurvival := sa.findMedianSurvival(survivalProb, timePoints)

	return &SurvivalResult{
		SurvivalProbability: survivalProb,
		HazardRate:         hazardRate,
		TimePoints:         timePoints,
		MedianSurvival:     medianSurvival,
		RiskScore:          riskScore,
	}
}

// getHazardAtTime gets hazard at specific time
func (sa *SurvivalAnalysis) getHazardAtTime(time float64) float64 {
	for i, t := range sa.BaselineTime {
		if math.Abs(t-time) < 0.01 {
			return sa.BaselineHazard[i]
		}
	}
	return 0.0
}

// findMedianSurvival finds median survival time
func (sa *SurvivalAnalysis) findMedianSurvival(survivalProb []float64, timePoints []float64) float64 {
	for i, prob := range survivalProb {
		if prob <= 0.5 {
			return timePoints[i]
		}
	}
	if len(timePoints) > 0 {
		return timePoints[len(timePoints)-1]
	}
	return 0.0
}


