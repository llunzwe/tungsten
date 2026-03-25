package external

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/openai/openai-go"
	"github.com/sirupsen/logrus"
)

// ABTestingService provides A/B testing framework for AI outputs
type ABTestingService struct {
	experiments map[string]*Experiment
	results     map[string][]ABTestResult
	mu          sync.RWMutex
	logger      *logrus.Logger
}

// Experiment represents an A/B test experiment
type Experiment struct {
	ID              string
	Name            string
	Description     string
	VariantA        VariantConfig
	VariantB        VariantConfig
	TrafficSplit    float64 // 0.0 to 1.0 (percentage to variant B)
	Status          string  // active, paused, completed
	StartDate       time.Time
	EndDate         *time.Time
	SuccessMetric   string  // accuracy, cost, user_satisfaction, etc.
	MinSampleSize   int
	CurrentSampleSize int
	CreatedAt       time.Time
}

// VariantConfig represents configuration for a test variant
type VariantConfig struct {
	Name        string
	Model       string
	Prompt      string
	Temperature float64
	MaxTokens   int
	Metadata    map[string]interface{}
}

// ABTestResult represents a single A/B test result
type ABTestResult struct {
	ExperimentID string
	Variant      string // A or B
	RequestID    string
	Input        interface{}
	Output       interface{}
	Metrics      TestMetrics
	HumanRating  *HumanRating
	Timestamp    time.Time
}

// TestMetrics represents metrics for a test result
type TestMetrics struct {
	Latency       time.Duration
	TokenUsage    int64
	Cost          float64
	Confidence    float64
	QualityScore  float64
	ErrorOccurred bool
	ErrorMessage  string
}

// HumanRating represents human evaluation of AI output
type HumanRating struct {
	RaterID      string
	Rating       float64 // 0.0 to 1.0
	Accuracy     float64 // 0.0 to 1.0
	Relevance    float64 // 0.0 to 1.0
	Completeness float64 // 0.0 to 1.0
	Comments     string
	RatedAt      time.Time
}

// NewABTestingService creates a new A/B testing service
func NewABTestingService(logger *logrus.Logger) *ABTestingService {
	return &ABTestingService{
		experiments: make(map[string]*Experiment),
		results:     make(map[string][]ABTestResult),
		logger:      logger,
	}
}

// CreateExperiment creates a new A/B test experiment
func (ab *ABTestingService) CreateExperiment(ctx context.Context, config ExperimentConfig) (*Experiment, error) {
	ab.mu.Lock()
	defer ab.mu.Unlock()
	
	experiment := &Experiment{
		ID:              uuid.New().String(),
		Name:            config.Name,
		Description:     config.Description,
		VariantA:        config.VariantA,
		VariantB:        config.VariantB,
		TrafficSplit:    config.TrafficSplit,
		Status:          "active",
		StartDate:       time.Now(),
		SuccessMetric:   config.SuccessMetric,
		MinSampleSize:   config.MinSampleSize,
		CurrentSampleSize: 0,
		CreatedAt:       time.Now(),
	}
	
	ab.experiments[experiment.ID] = experiment
	ab.results[experiment.ID] = make([]ABTestResult, 0)
	
	ab.logger.Info("A/B test experiment created",
		"experiment_id", experiment.ID,
		"name", experiment.Name)
	
	return experiment, nil
}

// ExperimentConfig represents configuration for creating an experiment
type ExperimentConfig struct {
	Name          string
	Description   string
	VariantA      VariantConfig
	VariantB      VariantConfig
	TrafficSplit  float64
	SuccessMetric string
	MinSampleSize int
}

// RunTest runs a single A/B test
func (ab *ABTestingService) RunTest(
	ctx context.Context,
	experimentID string,
	requestID string,
	input interface{},
	clientA *OpenAIClient,
	clientB *OpenAIClient,
) (*ABTestResult, error) {
	ab.mu.RLock()
	experiment, exists := ab.experiments[experimentID]
	ab.mu.RUnlock()
	
	if !exists {
		return nil, fmt.Errorf("experiment not found: %s", experimentID)
	}
	
	if experiment.Status != "active" {
		return nil, fmt.Errorf("experiment is not active: %s", experiment.Status)
	}
	
	// Determine variant based on traffic split
	variant := ab.selectVariant(experiment)
	
	// Execute test with selected variant
	var result *ABTestResult
	var err error
	
	if variant == "A" {
		result, err = ab.executeVariant(ctx, experiment.VariantA, requestID, input, clientA, "A")
	} else {
		result, err = ab.executeVariant(ctx, experiment.VariantB, requestID, input, clientB, "B")
	}
	
	if err != nil {
		return nil, err
	}
	
	result.ExperimentID = experimentID
	
	// Store result
	ab.mu.Lock()
	ab.results[experimentID] = append(ab.results[experimentID], *result)
	experiment.CurrentSampleSize++
	ab.mu.Unlock()
	
	return result, nil
}

// selectVariant selects which variant to use based on traffic split
func (ab *ABTestingService) selectVariant(experiment *Experiment) string {
	// Simple random selection based on traffic split
	// In production, use proper randomization
	randomValue := time.Now().UnixNano() % 100
	threshold := int(experiment.TrafficSplit * 100)
	
	if randomValue < int64(threshold) {
		return "B"
	}
	return "A"
}

// executeVariant executes a test with a specific variant
func (ab *ABTestingService) executeVariant(
	ctx context.Context,
	variant VariantConfig,
	requestID string,
	input interface{},
	client *OpenAIClient,
	variantName string,
) (*ABTestResult, error) {
	startTime := time.Now()
	
	// Build request from variant config
	req := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(variant.Prompt),
		},
		SystemPrompt: variant.Prompt,
		Temperature:  variant.Temperature,
		MaxTokens:    int64(variant.MaxTokens),
	}
	
	// Execute request
	response, err := client.CreateChatCompletion(ctx, req)
	
	latency := time.Since(startTime)
	
	// Calculate metrics
	metrics := TestMetrics{
		Latency:       latency,
		TokenUsage:    int64(response.TotalTokens),
		Cost:          0.0, // Calculate from token usage
		Confidence:    0.8, // Default, would be calculated
		QualityScore:  0.0, // Would be calculated
		ErrorOccurred: err != nil,
	}
	
	if err != nil {
		metrics.ErrorMessage = err.Error()
	}
	
	result := &ABTestResult{
		Variant:   variantName,
		RequestID: requestID,
		Input:     input,
		Output:    response,
		Metrics:   metrics,
		Timestamp: time.Now(),
	}
	
	return result, err
}

// RecordHumanRating records human evaluation of an AI output
func (ab *ABTestingService) RecordHumanRating(
	experimentID string,
	resultID string,
	rating HumanRating,
) error {
	ab.mu.Lock()
	defer ab.mu.Unlock()
	
	results, exists := ab.results[experimentID]
	if !exists {
		return fmt.Errorf("experiment not found: %s", experimentID)
	}
	
	// Find result and update
	for i := range results {
		if results[i].RequestID == resultID {
			results[i].HumanRating = &rating
			ab.results[experimentID] = results
			return nil
		}
	}
	
	return fmt.Errorf("result not found: %s", resultID)
}

// GetExperimentResults returns results for an experiment
func (ab *ABTestingService) GetExperimentResults(experimentID string) ([]ABTestResult, error) {
	ab.mu.RLock()
	defer ab.mu.RUnlock()
	
	results, exists := ab.results[experimentID]
	if !exists {
		return nil, fmt.Errorf("experiment not found: %s", experimentID)
	}
	
	return results, nil
}

// AnalyzeExperiment analyzes experiment results and provides insights
func (ab *ABTestingService) AnalyzeExperiment(experimentID string) (*ExperimentAnalysis, error) {
	results, err := ab.GetExperimentResults(experimentID)
	if err != nil {
		return nil, err
	}
	
	if len(results) == 0 {
		return nil, fmt.Errorf("no results available for experiment")
	}
	
	// Separate by variant
	variantAResults := make([]ABTestResult, 0)
	variantBResults := make([]ABTestResult, 0)
	
	for _, result := range results {
		if result.Variant == "A" {
			variantAResults = append(variantAResults, result)
		} else {
			variantBResults = append(variantBResults, result)
		}
	}
	
	// Calculate statistics
	analysis := &ExperimentAnalysis{
		ExperimentID:    experimentID,
		VariantAStats:   ab.calculateStats(variantAResults),
		VariantBStats:   ab.calculateStats(variantBResults),
		TotalSamples:    len(results),
		VariantASamples: len(variantAResults),
		VariantBSamples: len(variantBResults),
		AnalyzedAt:      time.Now(),
	}
	
	// Determine winner
	analysis.Winner = ab.determineWinner(analysis.VariantAStats, analysis.VariantBStats, experimentID)
	
	return analysis, nil
}

// VariantStats represents statistics for a variant
type VariantStats struct {
	AvgLatency      time.Duration
	AvgCost         float64
	AvgConfidence   float64
	AvgQualityScore float64
	ErrorRate       float64
	AvgHumanRating  float64
	SampleSize      int
}

// ExperimentAnalysis represents analysis of an experiment
type ExperimentAnalysis struct {
	ExperimentID    string
	VariantAStats   VariantStats
	VariantBStats   VariantStats
	TotalSamples    int
	VariantASamples int
	VariantBSamples int
	Winner          string // A, B, or "inconclusive"
	Confidence      float64
	AnalyzedAt      time.Time
}

// calculateStats calculates statistics for a set of results
func (ab *ABTestingService) calculateStats(results []ABTestResult) VariantStats {
	if len(results) == 0 {
		return VariantStats{}
	}
	
	stats := VariantStats{
		SampleSize: len(results),
	}
	
	var totalLatency time.Duration
	var totalCost float64
	var totalConfidence float64
	var totalQuality float64
	var errors int
	var totalHumanRating float64
	var humanRatings int
	
	for _, result := range results {
		totalLatency += result.Metrics.Latency
		totalCost += result.Metrics.Cost
		totalConfidence += result.Metrics.Confidence
		totalQuality += result.Metrics.QualityScore
		
		if result.Metrics.ErrorOccurred {
			errors++
		}
		
		if result.HumanRating != nil {
			totalHumanRating += result.HumanRating.Rating
			humanRatings++
		}
	}
	
	stats.AvgLatency = totalLatency / time.Duration(len(results))
	stats.AvgCost = totalCost / float64(len(results))
	stats.AvgConfidence = totalConfidence / float64(len(results))
	stats.AvgQualityScore = totalQuality / float64(len(results))
	stats.ErrorRate = float64(errors) / float64(len(results))
	
	if humanRatings > 0 {
		stats.AvgHumanRating = totalHumanRating / float64(humanRatings)
	}
	
	return stats
}

// determineWinner determines which variant won the experiment
func (ab *ABTestingService) determineWinner(statsA, statsB VariantStats, experimentID string) string {
	ab.mu.RLock()
	experiment, exists := ab.experiments[experimentID]
	ab.mu.RUnlock()
	
	if !exists {
		return "inconclusive"
	}
	
	// Determine winner based on success metric
	switch experiment.SuccessMetric {
	case "accuracy":
		if statsA.AvgQualityScore > statsB.AvgQualityScore {
			return "A"
		} else if statsB.AvgQualityScore > statsA.AvgQualityScore {
			return "B"
		}
	case "cost":
		if statsA.AvgCost < statsB.AvgCost {
			return "A"
		} else if statsB.AvgCost < statsA.AvgCost {
			return "B"
		}
	case "user_satisfaction":
		if statsA.AvgHumanRating > statsB.AvgHumanRating {
			return "A"
		} else if statsB.AvgHumanRating > statsA.AvgHumanRating {
			return "B"
		}
	case "latency":
		if statsA.AvgLatency < statsB.AvgLatency {
			return "A"
		} else if statsB.AvgLatency < statsA.AvgLatency {
			return "B"
		}
	}
	
	return "inconclusive"
}

