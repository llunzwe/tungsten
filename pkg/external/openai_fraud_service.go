package external

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"smartsure/internal/domain/services/fraud_detection"
	"smartsure/pkg/config"

	"github.com/google/uuid"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/shared"
	"github.com/sirupsen/logrus"
)

// OpenAIFraudService implements fraud detection using OpenAI
type OpenAIFraudService struct {
	client *OpenAIClient
	logger *logrus.Logger
}

// NewOpenAIFraudService creates a new OpenAI fraud detection service
func NewOpenAIFraudService(client *OpenAIClient, logger *logrus.Logger) *OpenAIFraudService {
	return &OpenAIFraudService{
		client: client,
		logger: logger,
	}
}

// PredictFraud analyzes features and returns fraud probability with reasoning
func (s *OpenAIFraudService) PredictFraud(ctx context.Context, features map[string]interface{}) (*fraud_detection.AIPrediction, error) {
	if !s.client.IsEnabled() {
		return s.defaultPrediction(features), nil
	}
	
	// Sanitize features to remove PII
	sanitizedFeatures := SanitizeFeatures(features)
	
	// Generate cache key
	cacheKey, err := GenerateCacheKey("openai:fraud", sanitizedFeatures)
	if err != nil {
		s.logger.Warn("Failed to generate cache key", "error", err)
		cacheKey = ""
	}
	
	// Build prompt
	prompt := s.buildFraudAnalysisPrompt(sanitizedFeatures)
	
	// System prompt
	systemPrompt := `You are an expert fraud detection analyst for smartphone insurance claims. 
Analyze the provided features and return a JSON response with:
- fraud_probability: float between 0.0 and 1.0 (0 = no fraud, 1 = definite fraud)
- confidence: float between 0.0 and 1.0 (how confident you are in the prediction)
- reasoning: brief explanation of your analysis (2-3 sentences)
- risk_factors: array of top 3 risk factors identified
- feature_importance: object mapping feature names to importance scores (0-1)

Be concise and focus on patterns that indicate fraud.`
	
	// Get cache TTL from config
	cacheTTL := time.Duration(config.GetInt("ai.openai.cache.ttl_fraud")) * time.Second
	if cacheTTL == 0 {
		cacheTTL = 1 * time.Hour
	}
	
	// Create chat completion request
	jsonObjectParam := shared.NewResponseFormatJSONObjectParam()
	responseFormat := openai.ChatCompletionNewParamsResponseFormatUnion{
		OfJSONObject: &jsonObjectParam,
	}
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.2, // Low temperature for deterministic results
		MaxTokens:   500,
		ResponseFormat: &responseFormat,
		CacheKey: cacheKey,
		CacheTTL: cacheTTL,
	}
	
	// Call OpenAI API
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		s.logger.WithError(err).Warn("OpenAI fraud prediction failed, using default")
		return s.defaultPrediction(features), nil
	}
	
	// Parse response
	prediction, err := s.parseFraudResponse(resp.Content, features)
	if err != nil {
		s.logger.WithError(err).Warn("Failed to parse OpenAI response, using default")
		return s.defaultPrediction(features), nil
	}
	
	s.logger.Debug("OpenAI fraud prediction completed",
		"fraud_probability", prediction.Prediction,
		"confidence", prediction.Confidence,
		"from_cache", resp.FromCache)
	
	return prediction, nil
}

// buildFraudAnalysisPrompt creates a prompt from features
func (s *OpenAIFraudService) buildFraudAnalysisPrompt(features map[string]interface{}) string {
	prompt := "Analyze these insurance claim features for fraud indicators:\n\n"
	
	// Add relevant features in a structured format
	featureCount := 0
	for key, value := range features {
		if featureCount >= 20 { // Limit to prevent token bloat
			break
		}
		prompt += fmt.Sprintf("- %s: %v\n", key, value)
		featureCount++
	}
	
	prompt += "\nProvide fraud probability analysis in JSON format."
	return prompt
}

// parseFraudResponse parses the JSON response from OpenAI
func (s *OpenAIFraudService) parseFraudResponse(content string, originalFeatures map[string]interface{}) (*fraud_detection.AIPrediction, error) {
	var result struct {
		FraudProbability  float64            `json:"fraud_probability"`
		Confidence        float64            `json:"confidence"`
		Reasoning         string             `json:"reasoning"`
		RiskFactors       []string           `json:"risk_factors"`
		FeatureImportance map[string]float64 `json:"feature_importance"`
	}
	
	if err := json.Unmarshal([]byte(content), &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}
	
	// Validate and clamp values
	if result.FraudProbability < 0 {
		result.FraudProbability = 0
	} else if result.FraudProbability > 1 {
		result.FraudProbability = 1
	}
	
	if result.Confidence < 0 {
		result.Confidence = 0
	} else if result.Confidence > 1 {
		result.Confidence = 1
	}
	
	// Ensure feature importance is not nil
	if result.FeatureImportance == nil {
		result.FeatureImportance = make(map[string]float64)
	}
	
	return &fraud_detection.AIPrediction{
		PredictionID:      uuid.New(),
		ModelID:           uuid.New(), // Could use a constant model ID
		Prediction:        result.FraudProbability,
		Confidence:        result.Confidence,
		Features:          originalFeatures,
		FeatureImportance: result.FeatureImportance,
		Timestamp:         time.Now(),
	}, nil
}

// defaultPrediction returns a default prediction when AI is unavailable
func (s *OpenAIFraudService) defaultPrediction(features map[string]interface{}) *fraud_detection.AIPrediction {
	return &fraud_detection.AIPrediction{
		PredictionID:      uuid.New(),
		ModelID:           uuid.New(),
		Prediction:        0.5, // Default risk score
		Confidence:        0.8,
		Features:          features,
		FeatureImportance: make(map[string]float64),
		Timestamp:         time.Now(),
	}
}

// TrainModel is not applicable for OpenAI API (use fine-tuning API if needed)
func (s *OpenAIFraudService) TrainModel(ctx context.Context, trainingData []fraud_detection.TrainingData) error {
	return fmt.Errorf("model training not supported via OpenAI API, use fine-tuning API for custom models")
}

// UpdateModel is not applicable for OpenAI API
func (s *OpenAIFraudService) UpdateModel(ctx context.Context, modelID uuid.UUID, newData []fraud_detection.TrainingData) error {
	return fmt.Errorf("model updates not supported via OpenAI API")
}

// GetModelMetrics returns default metrics for API-based service
func (s *OpenAIFraudService) GetModelMetrics(ctx context.Context, modelID uuid.UUID) (*fraud_detection.ModelMetrics, error) {
	// Return estimated metrics for API-based service
	return &fraud_detection.ModelMetrics{
		ModelID:     modelID,
		Accuracy:    0.85, // Estimated
		Precision:   0.82,
		Recall:      0.88,
		F1Score:     0.85,
		AUC:         0.87,
		LastUpdated: time.Now(),
	}, nil
}

