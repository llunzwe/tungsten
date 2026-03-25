package external

import (
	"context"
	"fmt"
	"math"
	"time"

	"smartsure/pkg/algorithms/ml"

	"github.com/sirupsen/logrus"
)

// AIPredictiveMaintenanceService provides predictive maintenance capabilities
type AIPredictiveMaintenanceService struct {
	securityController *AISecurityController
	lstm               *ml.LSTM
	survivalAnalysis   *ml.SurvivalAnalysis
	logger             *logrus.Logger
}

// DeviceHealthData represents device health metrics
type DeviceHealthData struct {
	DeviceID          string
	BatteryHealth     float64 // 0-100
	StorageUsage      float64 // 0-100
	MemoryUsage       float64 // 0-100
	CPUUsage          float64 // 0-100
	Temperature       float64 // Celsius
	ChargingCycles    int
	Age               float64 // months
	LastMaintenance   time.Time
	ErrorCount        int
	CrashCount        int
	PerformanceScore  float64 // 0-100
	HistoricalData    []HistoricalHealthPoint
}

// HistoricalHealthPoint represents a historical health data point
type HistoricalHealthPoint struct {
	Timestamp        time.Time
	BatteryHealth    float64
	StorageUsage     float64
	MemoryUsage      float64
	PerformanceScore float64
	ErrorCount       int
}

// MaintenancePrediction represents maintenance prediction
type MaintenancePrediction struct {
	DeviceID              string
	FailureProbability    float64
	FailureTimeframe      string // "immediate", "1-3 months", "3-6 months", "6-12 months", "low_risk"
	RecommendedActions   []MaintenanceAction
	Urgency              string // "critical", "high", "medium", "low"
	Confidence           float64
	RequiresApproval     bool // For critical actions
	MaintenanceSchedule  []ScheduledMaintenance
}

// MaintenanceAction represents a recommended maintenance action
type MaintenanceAction struct {
	ActionType    string
	Description   string
	Priority      string
	EstimatedCost float64
	Timeframe     string
}

// ScheduledMaintenance represents scheduled maintenance
type ScheduledMaintenance struct {
	Date        time.Time
	ActionType  string
	Description string
	Priority    string
}

// NewAIPredictiveMaintenanceService creates a new predictive maintenance service
func NewAIPredictiveMaintenanceService(
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AIPredictiveMaintenanceService {
	return &AIPredictiveMaintenanceService{
		securityController: securityController,
		lstm:               ml.NewLSTM(5, 64, 64, 100, 0.01, nil),
		survivalAnalysis:   ml.NewSurvivalAnalysis(),
		logger:             logger,
	}
}

// PredictMaintenance predicts maintenance needs for a device
func (s *AIPredictiveMaintenanceService) PredictMaintenance(ctx context.Context, healthData *DeviceHealthData) (*MaintenancePrediction, error) {
	// Security check - maintenance prediction is allowed
	operation := &AIOperation{
		OperationID:      "maintenance_prediction",
		OperationType:    OperationAutomated,
		SecurityLevel:    SecurityLevelLow,
		Domain:           "device_maintenance",
		RequiresApproval: false,
		Context:          map[string]interface{}{"device_id": healthData.DeviceID},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("maintenance prediction operation not authorized: %w", err)
	}

	// Method 1: LSTM for failure prediction
	failureProbability := s.predictFailureWithLSTM(healthData)

	// Method 2: Survival Analysis for device lifetime
	survivalPrediction := s.predictLifetimeWithSurvival(healthData)

	// Method 3: Rule-based health assessment
	healthScore := s.assessHealth(healthData)

	// Combine predictions
	combinedProbability := s.combinePredictions(failureProbability, survivalPrediction, healthScore)

	// Determine timeframe
	timeframe := s.determineTimeframe(combinedProbability, survivalPrediction)

	// Generate recommendations
	recommendations := s.generateRecommendations(healthData, combinedProbability, timeframe)

	// Determine urgency
	urgency := s.determineUrgency(combinedProbability, healthData)

	// Generate maintenance schedule
	schedule := s.generateMaintenanceSchedule(healthData, combinedProbability, timeframe)

	// Check if approval is required (for critical actions)
	requiresApproval := urgency == "critical" || combinedProbability > 0.8

	result := &MaintenancePrediction{
		DeviceID:             healthData.DeviceID,
		FailureProbability:   combinedProbability,
		FailureTimeframe:     timeframe,
		RecommendedActions:   recommendations,
		Urgency:              urgency,
		Confidence:           s.calculateConfidence(failureProbability, survivalPrediction, healthScore),
		RequiresApproval:     requiresApproval,
		MaintenanceSchedule:  schedule,
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, result); err != nil {
		return nil, fmt.Errorf("maintenance prediction result validation failed: %w", err)
	}

	return result, nil
}

// predictFailureWithLSTM uses LSTM for failure prediction
func (s *AIPredictiveMaintenanceService) predictFailureWithLSTM(healthData *DeviceHealthData) float64 {
	if len(healthData.HistoricalData) < 3 {
		// Not enough data for LSTM
		return 0.5
	}

	// Prepare sequence data
	sequence := make([][]float64, 0)
	for _, point := range healthData.HistoricalData {
		features := []float64{
			point.BatteryHealth / 100.0,
			point.StorageUsage / 100.0,
			point.MemoryUsage / 100.0,
			point.PerformanceScore / 100.0,
			float64(point.ErrorCount) / 10.0, // Normalized
		}
		sequence = append(sequence, features)
	}

	// Add current data point
	currentFeatures := []float64{
		healthData.BatteryHealth / 100.0,
		healthData.StorageUsage / 100.0,
		healthData.MemoryUsage / 100.0,
		healthData.PerformanceScore / 100.0,
		float64(healthData.ErrorCount) / 10.0,
	}
	sequence = append(sequence, currentFeatures)

	// Predict using LSTM
	predictions := s.lstm.Predict(sequence)
	if len(predictions) > 0 {
		// Use last prediction as failure probability
		return math.Min(1.0, math.Max(0.0, predictions[len(predictions)-1]))
	}

	return 0.5
}

// predictLifetimeWithSurvival uses survival analysis for lifetime prediction
func (s *AIPredictiveMaintenanceService) predictLifetimeWithSurvival(healthData *DeviceHealthData) float64 {
	// Prepare survival data
	survivalData := make([]ml.SurvivalData, 0)

	// Add historical data points
	for i, point := range healthData.HistoricalData {
		if i == 0 {
			continue
		}
		prevPoint := healthData.HistoricalData[i-1]
		timeDiff := point.Timestamp.Sub(prevPoint.Timestamp).Hours() / 24.0 // days

		// Event = significant degradation
		event := false
		if point.BatteryHealth < prevPoint.BatteryHealth-5 || point.PerformanceScore < prevPoint.PerformanceScore-10 {
			event = true
		}

		survivalData = append(survivalData, ml.SurvivalData{
			Time:  timeDiff,
			Event: event,
			Features: []float64{
				prevPoint.BatteryHealth / 100.0,
				prevPoint.StorageUsage / 100.0,
				prevPoint.MemoryUsage / 100.0,
				prevPoint.PerformanceScore / 100.0,
			},
		})
	}

	if len(survivalData) == 0 {
		return 0.5
	}

	// Fit survival model
	if err := s.survivalAnalysis.Fit(survivalData); err != nil {
		s.logger.Warnf("Survival analysis fit failed: %v", err)
		return 0.5
	}

	// Predict failure probability
	currentFeatures := []float64{
		healthData.BatteryHealth / 100.0,
		healthData.StorageUsage / 100.0,
		healthData.MemoryUsage / 100.0,
		healthData.PerformanceScore / 100.0,
	}

	timePoints := []float64{30, 90, 180, 365} // 1, 3, 6, 12 months
	result := s.survivalAnalysis.Predict(currentFeatures, timePoints)

	if result != nil && len(result.HazardRate) > 0 {
		// Use average hazard rate as failure probability
		avgHazard := 0.0
		for _, hazard := range result.HazardRate {
			avgHazard += hazard
		}
		avgHazard /= float64(len(result.HazardRate))
		return math.Min(1.0, avgHazard)
	}

	return 0.5
}

// assessHealth assesses current device health
func (s *AIPredictiveMaintenanceService) assessHealth(healthData *DeviceHealthData) float64 {
	// Calculate health score (0-1, where 1 = perfect health, 0 = critical)
	healthScore := 1.0

	// Battery health (30% weight)
	batteryScore := healthData.BatteryHealth / 100.0
	healthScore -= (1.0 - batteryScore) * 0.3

	// Performance score (25% weight)
	performanceScore := healthData.PerformanceScore / 100.0
	healthScore -= (1.0 - performanceScore) * 0.25

	// Storage usage (20% weight)
	storageScore := 1.0 - (healthData.StorageUsage / 100.0)
	healthScore -= (1.0 - storageScore) * 0.20

	// Memory usage (15% weight)
	memoryScore := 1.0 - (healthData.MemoryUsage / 100.0)
	healthScore -= (1.0 - memoryScore) * 0.15

	// Error count (10% weight)
	errorScore := 1.0 - math.Min(1.0, float64(healthData.ErrorCount)/10.0)
	healthScore -= (1.0 - errorScore) * 0.10

	// Failure probability is inverse of health
	failureProbability := 1.0 - healthScore

	return math.Min(1.0, math.Max(0.0, failureProbability))
}

// combinePredictions combines predictions from multiple methods
func (s *AIPredictiveMaintenanceService) combinePredictions(lstm, survival, health float64) float64 {
	// Weighted ensemble
	weights := map[string]float64{
		"lstm":     0.40,
		"survival": 0.35,
		"health":   0.25,
	}

	combined := lstm*weights["lstm"] + survival*weights["survival"] + health*weights["health"]
	return math.Min(1.0, math.Max(0.0, combined))
}

// determineTimeframe determines failure timeframe
func (s *AIPredictiveMaintenanceService) determineTimeframe(probability float64, survivalPrediction float64) string {
	if probability > 0.8 {
		return "immediate"
	} else if probability > 0.6 {
		return "1-3 months"
	} else if probability > 0.4 {
		return "3-6 months"
	} else if probability > 0.2 {
		return "6-12 months"
	}
	return "low_risk"
}

// generateRecommendations generates maintenance recommendations
func (s *AIPredictiveMaintenanceService) generateRecommendations(
	healthData *DeviceHealthData,
	probability float64,
	timeframe string,
) []MaintenanceAction {
	recommendations := make([]MaintenanceAction, 0)

	// Battery-related recommendations
	if healthData.BatteryHealth < 50 {
		recommendations = append(recommendations, MaintenanceAction{
			ActionType:    "battery_replacement",
			Description:   "Battery health is critically low. Consider battery replacement.",
			Priority:      "high",
			EstimatedCost: 100.0,
			Timeframe:     "immediate",
		})
	} else if healthData.BatteryHealth < 70 {
		recommendations = append(recommendations, MaintenanceAction{
			ActionType:    "battery_check",
			Description:   "Battery health is declining. Schedule battery check.",
			Priority:      "medium",
			EstimatedCost: 25.0,
			Timeframe:     "1-3 months",
		})
	}

	// Storage-related recommendations
	if healthData.StorageUsage > 90 {
		recommendations = append(recommendations, MaintenanceAction{
			ActionType:    "storage_cleanup",
			Description:   "Storage is nearly full. Clean up unnecessary files.",
			Priority:      "high",
			EstimatedCost: 0.0,
			Timeframe:     "immediate",
		})
	}

	// Performance-related recommendations
	if healthData.PerformanceScore < 50 {
		recommendations = append(recommendations, MaintenanceAction{
			ActionType:    "performance_optimization",
			Description:   "Device performance is poor. Consider optimization or repair.",
			Priority:      "high",
			EstimatedCost: 150.0,
			Timeframe:     timeframe,
		})
	}

	// Error-related recommendations
	if healthData.ErrorCount > 5 {
		recommendations = append(recommendations, MaintenanceAction{
			ActionType:    "diagnostic_check",
			Description:   "Multiple errors detected. Schedule diagnostic check.",
			Priority:      "medium",
			EstimatedCost: 50.0,
			Timeframe:     "1-3 months",
		})
	}

	// General maintenance
	if probability > 0.6 {
		recommendations = append(recommendations, MaintenanceAction{
			ActionType:    "preventive_maintenance",
			Description:   "High failure probability detected. Schedule preventive maintenance.",
			Priority:      "high",
			EstimatedCost: 200.0,
			Timeframe:     timeframe,
		})
	}

	return recommendations
}

// determineUrgency determines maintenance urgency
func (s *AIPredictiveMaintenanceService) determineUrgency(probability float64, healthData *DeviceHealthData) string {
	if probability > 0.8 || healthData.BatteryHealth < 30 || healthData.PerformanceScore < 30 {
		return "critical"
	} else if probability > 0.6 || healthData.BatteryHealth < 50 || healthData.PerformanceScore < 50 {
		return "high"
	} else if probability > 0.4 {
		return "medium"
	}
	return "low"
}

// generateMaintenanceSchedule generates maintenance schedule
func (s *AIPredictiveMaintenanceService) generateMaintenanceSchedule(
	healthData *DeviceHealthData,
	probability float64,
	timeframe string,
) []ScheduledMaintenance {
	schedule := make([]ScheduledMaintenance, 0)
	now := time.Now()

	// Immediate actions
	if probability > 0.8 {
		schedule = append(schedule, ScheduledMaintenance{
			Date:        now.Add(24 * time.Hour),
			ActionType:  "urgent_check",
			Description: "Urgent device check required",
			Priority:    "critical",
		})
	}

	// Short-term maintenance
	if probability > 0.6 {
		schedule = append(schedule, ScheduledMaintenance{
			Date:        now.AddDate(0, 1, 0), // 1 month
			ActionType:  "preventive_maintenance",
			Description: "Preventive maintenance check",
			Priority:    "high",
		})
	}

	// Medium-term maintenance
	if probability > 0.4 {
		schedule = append(schedule, ScheduledMaintenance{
			Date:        now.AddDate(0, 3, 0), // 3 months
			ActionType:  "routine_check",
			Description: "Routine device check",
			Priority:    "medium",
		})
	}

	// Long-term maintenance
	schedule = append(schedule, ScheduledMaintenance{
		Date:        now.AddDate(0, 6, 0), // 6 months
		ActionType:  "annual_maintenance",
		Description: "Annual device maintenance",
		Priority:    "low",
	})

	return schedule
}

// calculateConfidence calculates prediction confidence
func (s *AIPredictiveMaintenanceService) calculateConfidence(lstm, survival, health float64) float64 {
	// Calculate variance as confidence measure
	scores := []float64{lstm, survival, health}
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
	confidence := 1.0 - math.Min(1.0, variance*4.0)
	return math.Max(0.0, math.Min(1.0, confidence))
}

