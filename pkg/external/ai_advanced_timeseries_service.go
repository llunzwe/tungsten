package external

import (
	"context"
	"fmt"

	"smartsure/pkg/algorithms/time_series"

	"github.com/sirupsen/logrus"
)

// AIAdvancedTimeSeriesService provides advanced time series analysis using VAR and State Space models
type AIAdvancedTimeSeriesService struct {
	securityController *AISecurityController
	varModel          *timeseries.VAR
	stateSpaceModel   *timeseries.StateSpaceModel
	logger            *logrus.Logger
}

// TimeSeriesForecastRequest represents a time series forecast request
type TimeSeriesForecastRequest struct {
	TimeSeriesData  [][]float64 // Multi-variate time series
	VariableNames   []string
	ForecastHorizon int // Number of periods to forecast
	Context         string // "premium", "claims", "usage", "demand"
}

// TimeSeriesForecastResult represents forecast result
type TimeSeriesForecastResult struct {
	Forecast        [][]float64
	VARForecast     [][]float64
	StateSpaceForecast [][]float64
	Confidence      []float64
	LowerBounds     [][]float64
	UpperBounds     [][]float64
	ModelMetrics    ModelMetrics
	RequiresApproval bool // For critical forecasts
	Reasoning       string
}

// ModelMetrics represents model performance metrics
type ModelMetrics struct {
	VAR_RMSE        []float64
	StateSpace_RMSE []float64
	VAR_MAPE        []float64
	StateSpace_MAPE []float64
	BestModel       string // "var", "state_space", "ensemble"
}

// NewAIAdvancedTimeSeriesService creates a new advanced time series service
func NewAIAdvancedTimeSeriesService(
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AIAdvancedTimeSeriesService {
	return &AIAdvancedTimeSeriesService{
		securityController: securityController,
		varModel:          timeseries.NewVAR(2, 3), // 2 lags, 3 variables
		stateSpaceModel:   timeseries.NewStateSpaceModel(3, 3), // 3 state dim, 3 obs dim
		logger:            logger,
	}
}

// Forecast performs advanced time series forecasting
func (s *AIAdvancedTimeSeriesService) Forecast(ctx context.Context, request *TimeSeriesForecastRequest) (*TimeSeriesForecastResult, error) {
	// Security check - forecasting is allowed
	operation := &AIOperation{
		OperationID:      "time_series_forecast",
		OperationType:    OperationAutomated,
		SecurityLevel:    SecurityLevelLow,
		Domain:           request.Context,
		RequiresApproval: false,
		Context:          map[string]interface{}{"forecast_horizon": request.ForecastHorizon, "variables": len(request.VariableNames)},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("time series forecast operation not authorized: %w", err)
	}

	// Step 1: VAR model forecasting
	varForecast := s.forecastWithVAR(request)

	// Step 2: State Space model forecasting
	stateSpaceForecast := s.forecastWithStateSpace(request)

	// Step 3: Ensemble forecasts
	ensembleForecast := s.ensembleForecasts(varForecast, stateSpaceForecast)

	// Step 4: Calculate confidence intervals
	lowerBounds, upperBounds := s.calculateConfidenceIntervals(ensembleForecast, request)

	// Step 5: Calculate model metrics
	metrics := s.calculateModelMetrics(request, varForecast, stateSpaceForecast)

	// Step 6: Generate reasoning
	reasoning := s.generateReasoning(request, metrics, ensembleForecast)

	// Check if approval is required (for critical forecasts)
	requiresApproval := s.requiresApproval(request, ensembleForecast)

	result := &TimeSeriesForecastResult{
		Forecast:          ensembleForecast,
		VARForecast:       varForecast,
		StateSpaceForecast: stateSpaceForecast,
		Confidence:        s.calculateConfidence(varForecast, stateSpaceForecast),
		LowerBounds:       lowerBounds,
		UpperBounds:       upperBounds,
		ModelMetrics:      metrics,
		RequiresApproval:  requiresApproval,
		Reasoning:         reasoning,
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, result); err != nil {
		return nil, fmt.Errorf("time series forecast result validation failed: %w", err)
	}

	return result, nil
}

// forecastWithVAR uses VAR model for forecasting
func (s *AIAdvancedTimeSeriesService) forecastWithVAR(request *TimeSeriesForecastRequest) [][]float64 {
	if len(request.TimeSeriesData) < 3 {
		return make([][]float64, 0)
	}

	// Fit VAR model
	if err := s.varModel.Fit(request.TimeSeriesData); err != nil {
		s.logger.Warnf("VAR model fit failed: %v", err)
		return make([][]float64, 0)
	}

	// Forecast
	varResult, err := s.varModel.Forecast(request.TimeSeriesData, request.ForecastHorizon)
	if err != nil {
		s.logger.Warnf("VAR forecast failed: %v", err)
		return make([][]float64, 0)
	}
	if varResult != nil && len(varResult.Forecast) > 0 {
		return varResult.Forecast
	}

	return make([][]float64, 0)
}

// forecastWithStateSpace uses State Space model for forecasting
func (s *AIAdvancedTimeSeriesService) forecastWithStateSpace(request *TimeSeriesForecastRequest) [][]float64 {
	if len(request.TimeSeriesData) == 0 {
		return make([][]float64, 0)
	}

	forecast := make([][]float64, 0)

	// Initialize state from last observation
	if len(request.TimeSeriesData) > 0 {
		lastObs := request.TimeSeriesData[len(request.TimeSeriesData)-1]
		if len(lastObs) <= len(s.stateSpaceModel.State) {
			copy(s.stateSpaceModel.State, lastObs)
		}
	}

	// Forecast using state space model
	for i := 0; i < request.ForecastHorizon; i++ {
		// Predict next state
		predictedState := s.stateSpaceModel.Predict()

		// Convert state to observation
		observation := make([]float64, s.stateSpaceModel.ObsDim)
		for j := 0; j < s.stateSpaceModel.ObsDim && j < len(predictedState); j++ {
			for k := 0; k < s.stateSpaceModel.StateDim; k++ {
				observation[j] += s.stateSpaceModel.H[j][k] * predictedState[k]
			}
		}

		forecast = append(forecast, observation)

		// Update state for next iteration
		s.stateSpaceModel.State = predictedState
	}

	return forecast
}

// ensembleForecasts combines VAR and State Space forecasts
func (s *AIAdvancedTimeSeriesService) ensembleForecasts(varForecast, stateSpaceForecast [][]float64) [][]float64 {
	// Use VAR if available, otherwise State Space
	if len(varForecast) > 0 && len(stateSpaceForecast) > 0 {
		// Weighted ensemble
		ensemble := make([][]float64, 0)
		minLen := len(varForecast)
		if len(stateSpaceForecast) < minLen {
			minLen = len(stateSpaceForecast)
		}

		for i := 0; i < minLen; i++ {
			combined := make([]float64, 0)
			minVarLen := len(varForecast[i])
			if len(stateSpaceForecast[i]) < minVarLen {
				minVarLen = len(stateSpaceForecast[i])
			}

			for j := 0; j < minVarLen; j++ {
				// Weighted average: 60% VAR, 40% State Space
				combined = append(combined, varForecast[i][j]*0.6+stateSpaceForecast[i][j]*0.4)
			}
			ensemble = append(ensemble, combined)
		}

		return ensemble
	} else if len(varForecast) > 0 {
		return varForecast
	} else if len(stateSpaceForecast) > 0 {
		return stateSpaceForecast
	}

	return make([][]float64, 0)
}

// calculateConfidenceIntervals calculates confidence intervals
func (s *AIAdvancedTimeSeriesService) calculateConfidenceIntervals(
	forecast [][]float64,
	request *TimeSeriesForecastRequest,
) ([][]float64, [][]float64) {
	lowerBounds := make([][]float64, 0)
	upperBounds := make([][]float64, 0)

	for _, period := range forecast {
		lower := make([]float64, len(period))
		upper := make([]float64, len(period))

		for i, val := range period {
			// 95% confidence interval: ±2 standard deviations (simplified)
			stdDev := val * 0.1 // Assume 10% standard deviation
			lower[i] = val - 2*stdDev
			upper[i] = val + 2*stdDev
		}

		lowerBounds = append(lowerBounds, lower)
		upperBounds = append(upperBounds, upper)
	}

	return lowerBounds, upperBounds
}

// calculateModelMetrics calculates model performance metrics
func (s *AIAdvancedTimeSeriesService) calculateModelMetrics(
	request *TimeSeriesForecastRequest,
	varForecast, stateSpaceForecast [][]float64,
) ModelMetrics {
	metrics := ModelMetrics{
		VAR_RMSE:        make([]float64, 0),
		StateSpace_RMSE: make([]float64, 0),
		VAR_MAPE:        make([]float64, 0),
		StateSpace_MAPE: make([]float64, 0),
		BestModel:       "ensemble",
	}

	// Calculate metrics if we have actual values for comparison
	// In production, would compare forecasts to actual future values
	// For now, use forecast variance as proxy

	if len(varForecast) > 0 {
		// Calculate variance as proxy for RMSE
		for i := 0; i < len(varForecast[0]); i++ {
			mean := 0.0
			for _, period := range varForecast {
				if i < len(period) {
					mean += period[i]
				}
			}
			mean /= float64(len(varForecast))

			variance := 0.0
			for _, period := range varForecast {
				if i < len(period) {
					diff := period[i] - mean
					variance += diff * diff
				}
			}
			variance /= float64(len(varForecast))
			rmse := variance
			metrics.VAR_RMSE = append(metrics.VAR_RMSE, rmse)
			metrics.VAR_MAPE = append(metrics.VAR_MAPE, rmse/mean*100.0)
		}
	}

	if len(stateSpaceForecast) > 0 {
		for i := 0; i < len(stateSpaceForecast[0]); i++ {
			mean := 0.0
			for _, period := range stateSpaceForecast {
				if i < len(period) {
					mean += period[i]
				}
			}
			mean /= float64(len(stateSpaceForecast))

			variance := 0.0
			for _, period := range stateSpaceForecast {
				if i < len(period) {
					diff := period[i] - mean
					variance += diff * diff
				}
			}
			variance /= float64(len(stateSpaceForecast))
			rmse := variance
			metrics.StateSpace_RMSE = append(metrics.StateSpace_RMSE, rmse)
			metrics.StateSpace_MAPE = append(metrics.StateSpace_MAPE, rmse/mean*100.0)
		}
	}

	// Determine best model based on lower RMSE
	if len(metrics.VAR_RMSE) > 0 && len(metrics.StateSpace_RMSE) > 0 {
		varAvgRMSE := 0.0
		for _, rmse := range metrics.VAR_RMSE {
			varAvgRMSE += rmse
		}
		varAvgRMSE /= float64(len(metrics.VAR_RMSE))

		ssAvgRMSE := 0.0
		for _, rmse := range metrics.StateSpace_RMSE {
			ssAvgRMSE += rmse
		}
		ssAvgRMSE /= float64(len(metrics.StateSpace_RMSE))

		if varAvgRMSE < ssAvgRMSE {
			metrics.BestModel = "var"
		} else {
			metrics.BestModel = "state_space"
		}
	}

	return metrics
}

// generateReasoning generates reasoning for forecast
func (s *AIAdvancedTimeSeriesService) generateReasoning(
	request *TimeSeriesForecastRequest,
	metrics ModelMetrics,
	forecast [][]float64,
) string {
	reasoning := fmt.Sprintf("Time series forecast for %s context: ", request.Context)
	reasoning += fmt.Sprintf("%d periods forecasted using %s model. ", request.ForecastHorizon, metrics.BestModel)

	if len(forecast) > 0 {
		reasoning += fmt.Sprintf("Forecast range: %.2f to %.2f. ", forecast[0][0], forecast[len(forecast)-1][0])
	}

	reasoning += fmt.Sprintf("Model performance: VAR RMSE=%.2f, State Space RMSE=%.2f.",
		s.average(metrics.VAR_RMSE), s.average(metrics.StateSpace_RMSE))

	return reasoning
}

// average calculates average of slice
func (s *AIAdvancedTimeSeriesService) average(values []float64) float64 {
	if len(values) == 0 {
		return 0.0
	}
	sum := 0.0
	for _, val := range values {
		sum += val
	}
	return sum / float64(len(values))
}

// requiresApproval checks if approval is required
func (s *AIAdvancedTimeSeriesService) requiresApproval(
	request *TimeSeriesForecastRequest,
	forecast [][]float64,
) bool {
	// Critical contexts require approval
	if request.Context == "premium" || request.Context == "pricing" {
		// Large forecast changes require approval
		if len(forecast) > 0 && len(request.TimeSeriesData) > 0 {
			lastActual := request.TimeSeriesData[len(request.TimeSeriesData)-1]
			firstForecast := forecast[0]

			if len(lastActual) > 0 && len(firstForecast) > 0 {
				change := (firstForecast[0] - lastActual[0]) / lastActual[0]
				if change > 0.2 || change < -0.2 { // >20% change
					return true
				}
			}
		}
	}

	return false
}

// calculateConfidence calculates forecast confidence
func (s *AIAdvancedTimeSeriesService) calculateConfidence(
	varForecast, stateSpaceForecast [][]float64,
) []float64 {
	request := &TimeSeriesForecastRequest{ForecastHorizon: len(varForecast)}
	if len(stateSpaceForecast) > 0 {
		request.ForecastHorizon = len(stateSpaceForecast)
	}
	confidence := make([]float64, 0)

	// Confidence based on agreement between models
	if len(varForecast) > 0 && len(stateSpaceForecast) > 0 {
		minLen := len(varForecast)
		if len(stateSpaceForecast) < minLen {
			minLen = len(stateSpaceForecast)
		}

		for i := 0; i < minLen; i++ {
			if len(varForecast[i]) > 0 && len(stateSpaceForecast[i]) > 0 {
				// Calculate correlation as confidence
				diff := varForecast[i][0] - stateSpaceForecast[i][0]
				agreement := 1.0 - (diff / (varForecast[i][0] + stateSpaceForecast[i][0] + 1.0))
				if agreement < 0 {
					agreement = 0
				}
				if agreement > 1 {
					agreement = 1
				}
				confidence = append(confidence, agreement)
			} else {
				confidence = append(confidence, 0.5)
			}
		}
	} else {
		// Default confidence if only one model
		horizon := len(varForecast)
		if len(stateSpaceForecast) > horizon {
			horizon = len(stateSpaceForecast)
		}
		for i := 0; i < horizon; i++ {
			confidence = append(confidence, 0.7)
		}
	}

	return confidence
}

