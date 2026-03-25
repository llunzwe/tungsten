package external

import (
	"context"
	"fmt"

	"github.com/sirupsen/logrus"
)

// MultiModelSelector provides intelligent model selection based on task complexity
type MultiModelSelector struct {
	models      map[string]ModelConfig
	defaultModel string
	logger      *logrus.Logger
}

// ModelConfig represents configuration for a model
type ModelConfig struct {
	Name            string
	MaxTokens       int
	CostPer1MTokens struct {
		Prompt     float64
		Completion float64
	}
	Capabilities    []string // fraud_detection, document_processing, etc.
	ComplexityLevel float64  // 0.0 (simple) to 1.0 (complex)
	MaxContext      int
}

// NewMultiModelSelector creates a new multi-model selector
func NewMultiModelSelector(logger *logrus.Logger) *MultiModelSelector {
	selector := &MultiModelSelector{
		models:       make(map[string]ModelConfig),
		defaultModel: "gpt-4o-mini",
		logger:       logger,
	}
	
	// Initialize with default models
	selector.initializeDefaultModels()
	
	return selector
}

// initializeDefaultModels sets up default model configurations
func (mms *MultiModelSelector) initializeDefaultModels() {
	// gpt-4o-mini: Cost-effective for most tasks
	mms.models["gpt-4o-mini"] = ModelConfig{
		Name:     "gpt-4o-mini",
		MaxTokens: 16384,
		CostPer1MTokens: struct {
			Prompt     float64
			Completion float64
		}{
			Prompt:     0.15,
			Completion: 0.60,
		},
		Capabilities:    []string{"fraud_detection", "document_processing", "communication", "underwriting", "analytics"},
		ComplexityLevel: 0.5,
		MaxContext:      128000,
	}
	
	// gpt-4o: Higher accuracy for complex tasks
	mms.models["gpt-4o"] = ModelConfig{
		Name:     "gpt-4o",
		MaxTokens: 16384,
		CostPer1MTokens: struct {
			Prompt     float64
			Completion float64
		}{
			Prompt:     2.50,
			Completion: 10.00,
		},
		Capabilities:    []string{"fraud_detection", "compliance", "complex_analytics", "reasoning"},
		ComplexityLevel: 0.9,
		MaxContext:      128000,
	}
	
	// o1-mini: For complex reasoning tasks
	mms.models["o1-mini"] = ModelConfig{
		Name:     "o1-mini",
		MaxTokens: 65536,
		CostPer1MTokens: struct {
			Prompt     float64
			Completion float64
		}{
			Prompt:     0.15,
			Completion: 0.60,
		},
		Capabilities:    []string{"complex_reasoning", "mathematical_analysis", "logical_deduction"},
		ComplexityLevel: 0.95,
		MaxContext:      200000,
	}
}

// SelectModel selects the best model for a given task
func (mms *MultiModelSelector) SelectModel(taskType string, complexity float64, estimatedTokens int, costSensitive bool) string {
	// Find models that support this task type
	candidateModels := make([]ModelConfig, 0)
	
	for _, model := range mms.models {
		if mms.supportsTask(model, taskType) {
			candidateModels = append(candidateModels, model)
		}
	}
	
	if len(candidateModels) == 0 {
		mms.logger.Warn("No models support task type, using default", "task_type", taskType)
		return mms.defaultModel
	}
	
	// Select based on complexity and cost sensitivity
	selectedModel := mms.selectOptimalModel(candidateModels, complexity, estimatedTokens, costSensitive)
	
	mms.logger.Debug("Model selected",
		"task_type", taskType,
		"complexity", complexity,
		"model", selectedModel,
		"cost_sensitive", costSensitive)
	
	return selectedModel
}

// supportsTask checks if a model supports a task type
func (mms *MultiModelSelector) supportsTask(model ModelConfig, taskType string) bool {
	for _, capability := range model.Capabilities {
		if capability == taskType {
			return true
		}
	}
	return false
}

// selectOptimalModel selects the optimal model from candidates
func (mms *MultiModelSelector) selectOptimalModel(candidates []ModelConfig, complexity float64, estimatedTokens int, costSensitive bool) string {
	bestModel := candidates[0]
	bestScore := mms.calculateModelScore(candidates[0], complexity, estimatedTokens, costSensitive)
	
	for _, candidate := range candidates[1:] {
		score := mms.calculateModelScore(candidate, complexity, estimatedTokens, costSensitive)
		if score > bestScore {
			bestScore = score
			bestModel = candidate
		}
	}
	
	return bestModel.Name
}

// calculateModelScore calculates a score for model selection
func (mms *MultiModelSelector) calculateModelScore(model ModelConfig, complexity float64, estimatedTokens int, costSensitive bool) float64 {
	// Base score from complexity match
	complexityMatch := 1.0 - abs(model.ComplexityLevel-complexity)
	
	// Cost factor (lower is better, but only if cost sensitive)
	costFactor := 1.0
	if costSensitive {
		avgCost := (model.CostPer1MTokens.Prompt + model.CostPer1MTokens.Completion) / 2.0
		// Normalize cost (inverse, so lower cost = higher score)
		costFactor = 1.0 / (1.0 + avgCost)
	}
	
	// Token capacity factor
	capacityFactor := 1.0
	if estimatedTokens > 0 && model.MaxTokens > 0 {
		if estimatedTokens > model.MaxTokens {
			capacityFactor = 0.1 // Penalize if exceeds capacity
		} else {
			capacityFactor = float64(estimatedTokens) / float64(model.MaxTokens)
		}
	}
	
	// Weighted score
	score := (complexityMatch * 0.5) + (costFactor * 0.3) + (capacityFactor * 0.2)
	
	return score
}

// abs returns absolute value
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// GetModelConfig returns configuration for a model
func (mms *MultiModelSelector) GetModelConfig(modelName string) (ModelConfig, bool) {
	config, exists := mms.models[modelName]
	return config, exists
}

// RegisterModel registers a custom model configuration
func (mms *MultiModelSelector) RegisterModel(config ModelConfig) {
	mms.models[config.Name] = config
	mms.logger.Info("Custom model registered", "model", config.Name)
}

// EnhancedOpenAIClient extends OpenAIClient with multi-model support
type EnhancedOpenAIClient struct {
	*OpenAIClient
	modelSelector *MultiModelSelector
}

// NewEnhancedOpenAIClient creates an enhanced client with multi-model support
func NewEnhancedOpenAIClient(baseClient *OpenAIClient, logger *logrus.Logger) *EnhancedOpenAIClient {
	return &EnhancedOpenAIClient{
		OpenAIClient:  baseClient,
		modelSelector: NewMultiModelSelector(logger),
	}
}

// CreateChatCompletionWithSelection creates a chat completion with intelligent model selection
func (e *EnhancedOpenAIClient) CreateChatCompletionWithSelection(
	ctx context.Context,
	req ChatCompletionRequest,
	taskType string,
	complexity float64,
	costSensitive bool,
) (*ChatCompletionResponse, error) {
	// Estimate tokens (rough estimate)
	estimatedTokens := req.MaxTokens
	if estimatedTokens == 0 {
		estimatedTokens = 500 // Default
	}
	
	// Select optimal model
	selectedModel := e.modelSelector.SelectModel(taskType, complexity, int(estimatedTokens), costSensitive)
	
	// Override model in request
	originalModel := e.model
	e.model = selectedModel
	
	// Create completion with selected model
	response, err := e.CreateChatCompletion(ctx, req)
	
	// Restore original model
	e.model = originalModel
	
	if err != nil {
		return nil, fmt.Errorf("model %s failed: %w", selectedModel, err)
	}
	
	return response, nil
}

// AnalyzeTaskComplexity analyzes task complexity from request data
func (mms *MultiModelSelector) AnalyzeTaskComplexity(taskType string, data map[string]interface{}) float64 {
	// Base complexity by task type
	baseComplexity := map[string]float64{
		"fraud_detection":     0.7,
		"document_processing": 0.4,
		"communication":       0.3,
		"underwriting":        0.6,
		"compliance":          0.8,
		"analytics":           0.5,
		"complex_reasoning":   0.9,
	}
	
	complexity, exists := baseComplexity[taskType]
	if !exists {
		complexity = 0.5 // Default
	}
	
	// Adjust based on data size
	if dataSize, ok := data["data_size"].(int); ok {
		if dataSize > 1000 {
			complexity += 0.1
		}
		if dataSize > 5000 {
			complexity += 0.1
		}
	}
	
	// Adjust based on number of features
	if features, ok := data["feature_count"].(int); ok {
		if features > 20 {
			complexity += 0.1
		}
	}
	
	// Clamp to [0, 1]
	if complexity > 1.0 {
		complexity = 1.0
	}
	if complexity < 0.0 {
		complexity = 0.0
	}
	
	return complexity
}

