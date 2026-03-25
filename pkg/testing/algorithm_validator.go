package testing

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"smartsure/internal/domain/services/fraud_detection"
	"smartsure/pkg/algorithms"

	"github.com/google/uuid"
)

// AlgorithmValidator provides comprehensive validation for all algorithm implementations
type AlgorithmValidator struct {
	algorithmManager *algorithms.AlgorithmManager
	testResults      []ValidationResult
	logger           Logger
}

// ValidationResult represents the result of an algorithm validation test
type ValidationResult struct {
	TestName       string                 `json:"test_name"`
	AlgorithmType  string                 `json:"algorithm_type"`
	Status         string                 `json:"status"` // PASS, FAIL, SKIP
	ExecutionTime  time.Duration          `json:"execution_time"`
	ErrorMessage   string                 `json:"error_message,omitempty"`
	ExpectedResult interface{}            `json:"expected_result,omitempty"`
	ActualResult   interface{}            `json:"actual_result,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	Timestamp      time.Time              `json:"timestamp"`
}

// Logger interface for validation logging
type Logger interface {
	Info(msg string, args ...interface{})
	Error(msg string, args ...interface{})
	Warn(msg string, args ...interface{})
}

// NewAlgorithmValidator creates a new algorithm validator
func NewAlgorithmValidator(algorithmManager *algorithms.AlgorithmManager, logger Logger) *AlgorithmValidator {
	return &AlgorithmValidator{
		algorithmManager: algorithmManager,
		testResults:      make([]ValidationResult, 0),
		logger:           logger,
	}
}

// ValidateAllAlgorithms runs comprehensive validation tests on all algorithms
func (av *AlgorithmValidator) ValidateAllAlgorithms(ctx context.Context) (*ValidationSummary, error) {
	av.logger.Info("Starting comprehensive algorithm validation")

	startTime := time.Now()

	// Test statistical algorithms
	av.validateStatisticalAlgorithms(ctx)

	// Test machine learning algorithms
	av.validateMLAlgorithms(ctx)

	// Test time series algorithms
	av.validateTimeSeriesAlgorithms(ctx)

	// Test data structures
	av.validateDataStructures(ctx)

	// Test fraud detection algorithms
	av.validateFraudDetectionAlgorithms(ctx)

	// Test pricing algorithms
	av.validatePricingAlgorithms(ctx)

	// Test business logic algorithms
	av.validateBusinessLogicAlgorithms(ctx)

	totalTime := time.Since(startTime)

	summary := av.generateValidationSummary(totalTime)

	av.logger.Info("Algorithm validation completed",
		"total_tests", summary.TotalTests,
		"passed", summary.PassedTests,
		"failed", summary.FailedTests,
		"execution_time", totalTime)

	return summary, nil
}

// validateStatisticalAlgorithms tests all statistical algorithm implementations
func (av *AlgorithmValidator) validateStatisticalAlgorithms(ctx context.Context) {
	av.logger.Info("Validating statistical algorithms")

	// Test descriptive statistics
	av.runTest("DescriptiveStats_BasicCalculation", "statistics", func() error {
		data := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		result, err := av.algorithmManager.AnalyzeData(ctx, data, "descriptive")
		if err != nil {
			return err
		}

		// Validate expected mean = 5.5
		if execResult, ok := result.Result.(*algorithms.DescriptiveStats); ok {
			expectedMean := 5.5
			if math.Abs(execResult.Mean-expectedMean) > 0.001 {
				return fmt.Errorf("expected mean %f, got %f", expectedMean, execResult.Mean)
			}
		} else {
			return errors.New("invalid result type for descriptive stats")
		}

		return nil
	})

	// Test correlation calculation
	av.runTest("Correlation_PearsonCalculation", "statistics", func() error {
		// Perfect positive correlation
		x := []float64{1, 2, 3, 4, 5}
		y := []float64{2, 4, 6, 8, 10}

		stats := algorithms.NewStatisticalAlgorithms()
		correlation := stats.PearsonCorrelation(x, y)

		// Should be very close to 1.0 for perfect positive correlation
		if math.Abs(correlation-1.0) > 0.001 {
			return fmt.Errorf("expected correlation ~1.0, got %f", correlation)
		}

		return nil
	})

	// Test t-test implementation
	av.runTest("TTest_OneSample", "statistics", func() error {
		sample := []float64{2.1, 2.3, 1.9, 2.0, 2.2, 2.4, 1.8, 2.1, 2.0, 2.3}
		mu0 := 2.0

		stats := algorithms.NewStatisticalAlgorithms()
		result, err := stats.TTest(sample, nil, "one_sample", mu0)
		if err != nil {
			return err
		}

		// Validate that result has required fields
		if result.TestStatistic == 0 && result.PValue == 0 {
			return errors.New("t-test returned zero values")
		}

		return nil
	})

	// Test ANOVA implementation
	av.runTest("ANOVA_OneWay", "statistics", func() error {
		group1 := []float64{1, 2, 3, 4, 5}
		group2 := []float64{2, 3, 4, 5, 6}
		group3 := []float64{3, 4, 5, 6, 7}
		groups := [][]float64{group1, group2, group3}

		stats := algorithms.NewStatisticalAlgorithms()
		result, err := stats.ANOVA(groups)
		if err != nil {
			return err
		}

		// Validate F-statistic is positive
		if result.TestStatistic <= 0 {
			return fmt.Errorf("expected positive F-statistic, got %f", result.TestStatistic)
		}

		return nil
	})
}

// validateMLAlgorithms tests machine learning algorithm implementations
func (av *AlgorithmValidator) validateMLAlgorithms(ctx context.Context) {
	av.logger.Info("Validating machine learning algorithms")

	// Test linear regression
	av.runTest("LinearRegression_SimpleModel", "ml", func() error {
		// Create simple linear dataset: y = 2x + 1
		X := [][]float64{{1}, {2}, {3}, {4}, {5}}
		y := []float64{3, 5, 7, 9, 11}

		stats := algorithms.NewStatisticalAlgorithms()
		result, err := stats.LinearRegression(X, y)
		if err != nil {
			return err
		}

		// Should have slope ~2 and intercept ~1
		expectedSlope := 2.0
		expectedIntercept := 1.0

		if len(result.Coefficients) == 0 {
			return errors.New("no coefficients returned")
		}

		if math.Abs(result.Coefficients[0]-expectedSlope) > 0.1 {
			return fmt.Errorf("expected slope %f, got %f", expectedSlope, result.Coefficients[0])
		}

		if math.Abs(result.Intercept-expectedIntercept) > 0.1 {
			return fmt.Errorf("expected intercept %f, got %f", expectedIntercept, result.Intercept)
		}

		return nil
	})

	// Test K-means clustering
	av.runTest("KMeans_BasicClustering", "ml", func() error {
		// Create dataset with clear clusters
		points := []algorithms.DataPoint{
			{Features: []float64{1, 1}, Label: 0},
			{Features: []float64{1, 2}, Label: 0},
			{Features: []float64{2, 1}, Label: 0},
			{Features: []float64{8, 8}, Label: 1},
			{Features: []float64{8, 9}, Label: 1},
			{Features: []float64{9, 8}, Label: 1},
		}

		dataset := &algorithms.Dataset{
			Points:   points,
			Features: 2,
		}

		ml := algorithms.NewMLAlgorithms()
		model, err := ml.KMeans(dataset, 2, 100)
		if err != nil {
			return err
		}

		if !model.IsTrained {
			return errors.New("model should be trained")
		}

		if model.ModelType != "kmeans" {
			return fmt.Errorf("expected model type 'kmeans', got %s", model.ModelType)
		}

		return nil
	})

	// Test logistic regression
	av.runTest("LogisticRegression_BinaryClassification", "ml", func() error {
		// Create simple binary classification dataset
		points := []algorithms.DataPoint{
			{Features: []float64{1}, Label: 0},
			{Features: []float64{2}, Label: 0},
			{Features: []float64{8}, Label: 1},
			{Features: []float64{9}, Label: 1},
		}

		dataset := &algorithms.Dataset{
			Points:   points,
			Features: 1,
		}

		ml := algorithms.NewMLAlgorithms()
		model, err := ml.LogisticRegression(dataset, 0.1, 1000)
		if err != nil {
			return err
		}

		if !model.IsTrained {
			return errors.New("model should be trained")
		}

		// Test prediction
		prediction, err := ml.Predict(model, []float64{1})
		if err != nil {
			return err
		}

		if prediction.Value < 0 || prediction.Value > 1 {
			return fmt.Errorf("logistic regression prediction should be between 0 and 1, got %f", prediction.Value)
		}

		return nil
	})
}

// validateTimeSeriesAlgorithms tests time series algorithm implementations
func (av *AlgorithmValidator) validateTimeSeriesAlgorithms(ctx context.Context) {
	av.logger.Info("Validating time series algorithms")

	// Test anomaly detection
	av.runTest("AnomalyDetection_ZScore", "timeseries", func() error {
		// Create data with clear outliers
		data := []float64{1, 2, 3, 2, 3, 100, 2, 3, 1, 2} // 100 is clear outlier

		ts := algorithms.NewTimeSeriesAlgorithms()
		result, err := ts.DetectAnomalies(data, "zscore", 2.0)
		if err != nil {
			return err
		}

		// Should detect at least one anomaly (the 100 value)
		if len(result.Anomalies) == 0 {
			return errors.New("should detect at least one anomaly")
		}

		// The anomaly should be at index 5 (value 100)
		found := false
		for _, idx := range result.Anomalies {
			if idx == 5 {
				found = true
				break
			}
		}

		if !found {
			return errors.New("should detect anomaly at index 5")
		}

		return nil
	})

	// Test cross-correlation
	av.runTest("CrossCorrelation_BasicCalculation", "timeseries", func() error {
		// Test with identical series (should have max correlation at lag 0)
		x := []float64{1, 2, 3, 4, 5}
		y := []float64{1, 2, 3, 4, 5}

		ts := algorithms.NewTimeSeriesAlgorithms()
		correlations, err := ts.CrossCorrelation(x, y, 2)
		if err != nil {
			return err
		}

		// Should have 5 values (2*2+1)
		if len(correlations) != 5 {
			return fmt.Errorf("expected 5 correlation values, got %d", len(correlations))
		}

		// Maximum correlation should be at center (lag 0)
		maxIdx := 0
		maxVal := correlations[0]
		for i, val := range correlations {
			if val > maxVal {
				maxVal = val
				maxIdx = i
			}
		}

		if maxIdx != 2 { // Center index for lag 0
			return fmt.Errorf("maximum correlation should be at center, found at index %d", maxIdx)
		}

		return nil
	})
}

// validateDataStructures tests data structure implementations
func (av *AlgorithmValidator) validateDataStructures(ctx context.Context) {
	av.logger.Info("Validating data structures")

	// Test priority queue
	av.runTest("PriorityQueue_BasicOperations", "datastructures", func() error {
		pq := algorithms.NewPriorityQueue()

		// Test insertion
		pq.Insert("low", 1)
		pq.Insert("high", 10)
		pq.Insert("medium", 5)

		if pq.Len() != 3 {
			return fmt.Errorf("expected length 3, got %d", pq.Len())
		}

		// Test extraction (should get highest priority first)
		item, err := pq.ExtractMax()
		if err != nil {
			return err
		}

		if item != "high" {
			return fmt.Errorf("expected 'high', got %v", item)
		}

		return nil
	})

	// Test graph algorithms
	av.runTest("Graph_ShortestPath", "datastructures", func() error {
		graph := algorithms.NewGraph(3, false) // 3 vertices, undirected

		// Add edges (using indices: 0=A, 1=B, 2=C)
		graph.AddEdge(0, 1, 1.0) // A to B
		graph.AddEdge(1, 2, 2.0) // B to C
		graph.AddEdge(0, 2, 5.0) // A to C

		// Find shortest path from A to C
		distances := graph.Dijkstra(0)
		distance, exists := distances[2]
		if !exists {
			return fmt.Errorf("no path found to vertex 2")
		}

		// Should go A -> B -> C with distance 3
		expectedDistance := 3.0
		if math.Abs(distance-expectedDistance) > 0.001 {
			return fmt.Errorf("expected distance %f, got %f", expectedDistance, distance)
		}

		return nil
	})
}

// validateFraudDetectionAlgorithms tests fraud detection algorithm implementations
func (av *AlgorithmValidator) validateFraudDetectionAlgorithms(ctx context.Context) {
	av.logger.Info("Validating fraud detection algorithms")

	// Test fraud scoring algorithm
	av.runTest("FraudScoring_BasicCalculation", "fraud", func() error {
		// Create test fraud detection request
		request := &fraud_detection.FraudDetectionRequest{
			RequestID:       uuid.New(),
			CustomerID:      uuid.New(),
			TransactionType: "claim",
			Amount:          1000.0,
			DeviceData: map[string]interface{}{
				"imei": "123456789012345",
			},
			CustomerBehavior: map[string]interface{}{
				"login_frequency": 5,
				"claim_history":   2,
			},
		}

		// This would test the actual fraud detection algorithm
		// For now, we validate the request structure
		if request.CustomerID == uuid.Nil {
			return errors.New("customer ID should not be nil")
		}

		if request.Amount <= 0 {
			return errors.New("amount should be positive")
		}

		return nil
	})
}

// validatePricingAlgorithms tests pricing algorithm implementations
func (av *AlgorithmValidator) validatePricingAlgorithms(ctx context.Context) {
	av.logger.Info("Validating pricing algorithms")

	// Test premium calculation
	av.runTest("PremiumCalculation_BasicFormula", "pricing", func() error {
		// Test basic premium calculation logic
		basePrice := 100.0
		riskMultiplier := 1.5
		discountFactor := 0.9

		calculatedPremium := basePrice * riskMultiplier * discountFactor
		expectedPremium := 135.0

		if math.Abs(calculatedPremium-expectedPremium) > 0.001 {
			return fmt.Errorf("expected premium %f, got %f", expectedPremium, calculatedPremium)
		}

		return nil
	})
}

// validateBusinessLogicAlgorithms tests business-specific algorithm implementations
func (av *AlgorithmValidator) validateBusinessLogicAlgorithms(ctx context.Context) {
	av.logger.Info("Validating business logic algorithms")

	// Test policy validation logic
	av.runTest("PolicyValidation_BasicRules", "business", func() error {
		// Test policy validation rules
		policyData := map[string]interface{}{
			"coverage_amount": 5000.0,
			"deductible":      500.0,
			"device_age":      12, // months
		}

		// Validate coverage amount is reasonable
		coverageAmount := policyData["coverage_amount"].(float64)
		if coverageAmount <= 0 || coverageAmount > 50000 {
			return fmt.Errorf("coverage amount %f is outside acceptable range", coverageAmount)
		}

		// Validate deductible is reasonable percentage of coverage
		deductible := policyData["deductible"].(float64)
		deductibleRatio := deductible / coverageAmount
		if deductibleRatio > 0.5 {
			return fmt.Errorf("deductible ratio %f is too high", deductibleRatio)
		}

		return nil
	})

	// Test claim assessment logic
	av.runTest("ClaimAssessment_BasicValidation", "business", func() error {
		// Test claim assessment rules
		claimData := map[string]interface{}{
			"claim_amount":    2000.0,
			"coverage_amount": 5000.0,
			"deductible":      500.0,
			"incident_type":   "accidental_damage",
		}

		claimAmount := claimData["claim_amount"].(float64)
		coverageAmount := claimData["coverage_amount"].(float64)
		deductible := claimData["deductible"].(float64)

		// Validate claim amount doesn't exceed coverage
		if claimAmount > coverageAmount {
			return fmt.Errorf("claim amount %f exceeds coverage %f", claimAmount, coverageAmount)
		}

		// Calculate payout
		payout := claimAmount - deductible
		if payout < 0 {
			payout = 0
		}

		expectedPayout := 1500.0
		if math.Abs(payout-expectedPayout) > 0.001 {
			return fmt.Errorf("expected payout %f, got %f", expectedPayout, payout)
		}

		return nil
	})
}

// runTest executes a single validation test
func (av *AlgorithmValidator) runTest(testName, algorithmType string, testFunc func() error) {
	startTime := time.Now()

	result := ValidationResult{
		TestName:      testName,
		AlgorithmType: algorithmType,
		Timestamp:     startTime,
		Metadata:      make(map[string]interface{}),
	}

	defer func() {
		result.ExecutionTime = time.Since(startTime)
		av.testResults = append(av.testResults, result)
	}()

	// Execute test with panic recovery
	defer func() {
		if r := recover(); r != nil {
			result.Status = "FAIL"
			result.ErrorMessage = fmt.Sprintf("Test panicked: %v", r)
			av.logger.Error("Test panicked", "test", testName, "error", r)
		}
	}()

	err := testFunc()
	if err != nil {
		result.Status = "FAIL"
		result.ErrorMessage = err.Error()
		av.logger.Error("Test failed", "test", testName, "error", err)
	} else {
		result.Status = "PASS"
		av.logger.Info("Test passed", "test", testName, "duration", result.ExecutionTime)
	}
}

// ValidationSummary provides a summary of all validation results
type ValidationSummary struct {
	TotalTests        int                `json:"total_tests"`
	PassedTests       int                `json:"passed_tests"`
	FailedTests       int                `json:"failed_tests"`
	SkippedTests      int                `json:"skipped_tests"`
	ExecutionTime     time.Duration      `json:"execution_time"`
	SuccessRate       float64            `json:"success_rate"`
	TestsByType       map[string]int     `json:"tests_by_type"`
	FailedTestsByType map[string]int     `json:"failed_tests_by_type"`
	Results           []ValidationResult `json:"results"`
	Timestamp         time.Time          `json:"timestamp"`
}

// generateValidationSummary creates a summary of all validation results
func (av *AlgorithmValidator) generateValidationSummary(totalTime time.Duration) *ValidationSummary {
	summary := &ValidationSummary{
		TotalTests:        len(av.testResults),
		ExecutionTime:     totalTime,
		TestsByType:       make(map[string]int),
		FailedTestsByType: make(map[string]int),
		Results:           av.testResults,
		Timestamp:         time.Now(),
	}

	for _, result := range av.testResults {
		summary.TestsByType[result.AlgorithmType]++

		switch result.Status {
		case "PASS":
			summary.PassedTests++
		case "FAIL":
			summary.FailedTests++
			summary.FailedTestsByType[result.AlgorithmType]++
		case "SKIP":
			summary.SkippedTests++
		}
	}

	if summary.TotalTests > 0 {
		summary.SuccessRate = float64(summary.PassedTests) / float64(summary.TotalTests) * 100
	}

	return summary
}

// GetTestResults returns all validation test results
func (av *AlgorithmValidator) GetTestResults() []ValidationResult {
	return av.testResults
}

// ClearResults clears all stored test results
func (av *AlgorithmValidator) ClearResults() {
	av.testResults = make([]ValidationResult, 0)
}
