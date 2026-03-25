package timeseries

import (
	"fmt"
	"math"
)

// EnsembleForecasting implements ensemble forecasting methods
type EnsembleForecasting struct {
	models []ForecastModel
	weights []float64
	method  string // "simple_average", "weighted_average", "stacking"
}

// ForecastModel represents a forecasting model
type ForecastModel interface {
	Forecast(data []float64, periods int) ([]float64, error)
	GetName() string
}

// EnsembleResult represents ensemble forecast result
type EnsembleResult struct {
	Forecast      []float64
	LowerBound    []float64
	UpperBound    []float64
	ModelForecasts map[string][]float64
	Weights       map[string]float64
	RMSE          float64
	MAPE          float64
	Confidence    float64
}

// NewEnsembleForecasting creates a new ensemble forecaster
func NewEnsembleForecasting(method string) *EnsembleForecasting {
	return &EnsembleForecasting{
		models: make([]ForecastModel, 0),
		weights: make([]float64, 0),
		method:  method,
	}
}

// AddModel adds a model to the ensemble
func (ef *EnsembleForecasting) AddModel(model ForecastModel, weight float64) {
	ef.models = append(ef.models, model)
	ef.weights = append(ef.weights, weight)
}

// Forecast performs ensemble forecasting
func (ef *EnsembleForecasting) Forecast(data []float64, periods int) (*EnsembleResult, error) {
	if len(ef.models) == 0 {
		return nil, fmt.Errorf("no models in ensemble")
	}

	modelForecasts := make(map[string][]float64)
	allForecasts := make([][]float64, len(ef.models))

	// Get forecasts from each model
	for i, model := range ef.models {
		forecast, err := model.Forecast(data, periods)
		if err != nil {
			continue
		}
		modelForecasts[model.GetName()] = forecast
		allForecasts[i] = forecast
	}

	if len(allForecasts) == 0 {
		return nil, fmt.Errorf("no valid forecasts")
	}

	// Combine forecasts based on method
	var ensembleForecast []float64
	switch ef.method {
	case "simple_average":
		ensembleForecast = ef.simpleAverage(allForecasts)
	case "weighted_average":
		ensembleForecast = ef.weightedAverage(allForecasts)
	case "stacking":
		ensembleForecast = ef.stacking(data, allForecasts, periods)
	default:
		ensembleForecast = ef.simpleAverage(allForecasts)
	}

	// Calculate confidence intervals
	lowerBound, upperBound := ef.calculateConfidenceIntervals(allForecasts, ensembleForecast)

	// Calculate metrics
	rmse, mape := ef.calculateMetrics(data, ensembleForecast)

	// Normalize weights
	normalizedWeights := ef.normalizeWeights()

	return &EnsembleResult{
		Forecast:       ensembleForecast,
		LowerBound:     lowerBound,
		UpperBound:     upperBound,
		ModelForecasts: modelForecasts,
		Weights:        normalizedWeights,
		RMSE:           rmse,
		MAPE:           mape,
		Confidence:     ef.calculateConfidence(allForecasts),
	}, nil
}

// simpleAverage calculates simple average of forecasts
func (ef *EnsembleForecasting) simpleAverage(forecasts [][]float64) []float64 {
	if len(forecasts) == 0 {
		return nil
	}

	periods := len(forecasts[0])
	result := make([]float64, periods)

	for i := 0; i < periods; i++ {
		sum := 0.0
		count := 0
		for _, forecast := range forecasts {
			if i < len(forecast) {
				sum += forecast[i]
				count++
			}
		}
		if count > 0 {
			result[i] = sum / float64(count)
		}
	}

	return result
}

// weightedAverage calculates weighted average of forecasts
func (ef *EnsembleForecasting) weightedAverage(forecasts [][]float64) []float64 {
	if len(forecasts) == 0 {
		return nil
	}

	periods := len(forecasts[0])
	result := make([]float64, periods)

	// Normalize weights
	totalWeight := 0.0
	for _, w := range ef.weights {
		totalWeight += w
	}

	for i := 0; i < periods; i++ {
		sum := 0.0
		weightSum := 0.0
		for j, forecast := range forecasts {
			if i < len(forecast) && j < len(ef.weights) {
				weight := ef.weights[j] / totalWeight
				sum += forecast[i] * weight
				weightSum += weight
			}
		}
		if weightSum > 0 {
			result[i] = sum / weightSum
		}
	}

	return result
}

// stacking uses stacking method for ensemble
func (ef *EnsembleForecasting) stacking(data []float64, forecasts [][]float64, periods int) []float64 {
	// Simplified stacking: use linear combination with learned weights
	// In production, would train a meta-learner

	// Calculate model performance on historical data
	performances := make([]float64, len(forecasts))
	for i, forecast := range forecasts {
		// Calculate RMSE on last portion of data
		if len(data) > 0 && len(forecast) > 0 {
			rmse := ef.calculateModelRMSE(data, forecast)
			performances[i] = 1.0 / (1.0 + rmse) // Inverse RMSE as performance
		} else {
			performances[i] = 1.0 / float64(len(forecasts))
		}
	}

	// Normalize performances to weights
	totalPerf := 0.0
	for _, perf := range performances {
		totalPerf += perf
	}

	stackingWeights := make([]float64, len(performances))
	for i, perf := range performances {
		stackingWeights[i] = perf / totalPerf
	}

	// Weighted combination
	return ef.weightedAverageWithWeights(forecasts, stackingWeights)
}

// weightedAverageWithWeights calculates weighted average with specific weights
func (ef *EnsembleForecasting) weightedAverageWithWeights(forecasts [][]float64, weights []float64) []float64 {
	if len(forecasts) == 0 {
		return nil
	}

	periods := len(forecasts[0])
	result := make([]float64, periods)

	for i := 0; i < periods; i++ {
		sum := 0.0
		weightSum := 0.0
		for j, forecast := range forecasts {
			if i < len(forecast) && j < len(weights) {
				sum += forecast[i] * weights[j]
				weightSum += weights[j]
			}
		}
		if weightSum > 0 {
			result[i] = sum / weightSum
		}
	}

	return result
}

// calculateConfidenceIntervals calculates prediction intervals
func (ef *EnsembleForecasting) calculateConfidenceIntervals(forecasts [][]float64, ensemble []float64) ([]float64, []float64) {
	if len(forecasts) == 0 || len(ensemble) == 0 {
		return nil, nil
	}

	periods := len(ensemble)
	lowerBound := make([]float64, periods)
	upperBound := make([]float64, periods)

	for i := 0; i < periods; i++ {
		// Calculate variance across models
		variance := 0.0
		mean := ensemble[i]
		count := 0

		for _, forecast := range forecasts {
			if i < len(forecast) {
				diff := forecast[i] - mean
				variance += diff * diff
				count++
			}
		}

		if count > 1 {
			variance /= float64(count - 1)
		}

		stdDev := math.Sqrt(variance)
		zScore := 1.96 // 95% confidence

		lowerBound[i] = ensemble[i] - zScore*stdDev
		upperBound[i] = ensemble[i] + zScore*stdDev
	}

	return lowerBound, upperBound
}

// calculateMetrics calculates forecast accuracy metrics
func (ef *EnsembleForecasting) calculateMetrics(actual []float64, forecast []float64) (float64, float64) {
	if len(actual) == 0 || len(forecast) == 0 {
		return 0.0, 0.0
	}

	minLen := len(actual)
	if len(forecast) < minLen {
		minLen = len(forecast)
	}

	// RMSE
	sumSq := 0.0
	for i := 0; i < minLen; i++ {
		diff := actual[i] - forecast[i]
		sumSq += diff * diff
	}
	rmse := math.Sqrt(sumSq / float64(minLen))

	// MAPE
	sumPct := 0.0
	count := 0
	for i := 0; i < minLen; i++ {
		if actual[i] != 0 {
			pct := math.Abs((actual[i] - forecast[i]) / actual[i])
			sumPct += pct
			count++
		}
	}
	mape := 0.0
	if count > 0 {
		mape = (sumPct / float64(count)) * 100.0
	}

	return rmse, mape
}

// calculateModelRMSE calculates RMSE for a model forecast
func (ef *EnsembleForecasting) calculateModelRMSE(actual []float64, forecast []float64) float64 {
	if len(actual) == 0 || len(forecast) == 0 {
		return math.Inf(1)
	}

	minLen := len(actual)
	if len(forecast) < minLen {
		minLen = len(forecast)
	}

	sumSq := 0.0
	for i := 0; i < minLen; i++ {
		diff := actual[i] - forecast[i]
		sumSq += diff * diff
	}

	return math.Sqrt(sumSq / float64(minLen))
}

// calculateConfidence calculates overall ensemble confidence
func (ef *EnsembleForecasting) calculateConfidence(forecasts [][]float64) float64 {
	if len(forecasts) == 0 {
		return 0.0
	}

	// Calculate agreement between models
	agreement := 0.0
	periods := len(forecasts[0])

	for i := 0; i < periods; i++ {
		values := make([]float64, 0)
		for _, forecast := range forecasts {
			if i < len(forecast) {
				values = append(values, forecast[i])
			}
		}

		if len(values) > 1 {
			// Calculate coefficient of variation (lower = more agreement)
			mean := 0.0
			for _, v := range values {
				mean += v
			}
			mean /= float64(len(values))

			stdDev := 0.0
			for _, v := range values {
				diff := v - mean
				stdDev += diff * diff
			}
			stdDev = math.Sqrt(stdDev / float64(len(values)))

			cv := 0.0
			if mean != 0 {
				cv = stdDev / mean
			}

			// Agreement = 1 - normalized CV
			agreement += 1.0 - math.Min(1.0, cv)
		}
	}

	if periods > 0 {
		return agreement / float64(periods)
	}

	return 0.0
}

// normalizeWeights normalizes weights to sum to 1
func (ef *EnsembleForecasting) normalizeWeights() map[string]float64 {
	normalized := make(map[string]float64)

	totalWeight := 0.0
	for _, w := range ef.weights {
		totalWeight += w
	}

	for i, model := range ef.models {
		if i < len(ef.weights) && totalWeight > 0 {
			normalized[model.GetName()] = ef.weights[i] / totalWeight
		} else {
			normalized[model.GetName()] = 1.0 / float64(len(ef.models))
		}
	}

	return normalized
}

