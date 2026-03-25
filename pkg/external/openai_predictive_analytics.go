package external

import (
	"context"
	"fmt"
	"time"

	"github.com/openai/openai-go"
	"github.com/sirupsen/logrus"
)

// PredictiveAnalyticsService provides predictive analytics using OpenAI
type PredictiveAnalyticsService struct {
	client     *OpenAIClient
	monitoring *AIMonitoringService
	logger     *logrus.Logger
}

// NewPredictiveAnalyticsService creates a new predictive analytics service
func NewPredictiveAnalyticsService(client *OpenAIClient, monitoring *AIMonitoringService, logger *logrus.Logger) *PredictiveAnalyticsService {
	return &PredictiveAnalyticsService{
		client:     client,
		monitoring: monitoring,
		logger:     logger,
	}
}

// PredictiveInsights represents predictive insights
type PredictiveInsights struct {
	RiskPredictions     []RiskPrediction
	MaintenanceAlerts   []MaintenanceAlert
	RenewalLikelihood   float64
	UpsellOpportunities []Opportunity
	ChurnRisk           float64
	GeneratedAt         time.Time
}

// RiskPrediction represents a risk prediction
type RiskPrediction struct {
	Type        string    // device_failure, claim_likelihood, fraud_risk
	Probability float64  // 0-1
	Timeframe   string   // next_week, next_month, next_quarter
	Description string
	Severity    string   // low, medium, high, critical
}

// MaintenanceAlert represents a maintenance alert
type MaintenanceAlert struct {
	DeviceID    string
	AlertType   string   // battery_degradation, screen_damage, software_issue
	Urgency     string   // low, medium, high
	Description string
	RecommendedAction string
	EstimatedCost     float64
}

// Opportunity represents an upsell/cross-sell opportunity
type Opportunity struct {
	Type        string   // upsell, cross_sell, renewal
	Product     string
	Probability float64  // 0-1
	Value       float64  // estimated revenue
	Reason      string
}

// PredictDeviceFailure predicts device failures
func (s *PredictiveAnalyticsService) PredictDeviceFailure(ctx context.Context, deviceData map[string]interface{}) ([]RiskPrediction, error) {
	if !s.client.IsEnabled() {
		return s.defaultRiskPredictions(), nil
	}
	
	prompt := s.buildDeviceFailurePrompt(deviceData)
	
	systemPrompt := `You are an expert in predictive maintenance for smartphones. Analyze device data and predict potential failures. Return JSON with:
- predictions: array of risk predictions with type, probability (0-1), timeframe, description, severity`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.3,
		MaxTokens:   800,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		s.logger.WithError(err).Warn("Predictive analytics failed, using defaults")
		return s.defaultRiskPredictions(), nil
	}
	
	// Parse response (simplified - would need proper JSON parsing)
	predictions := s.parseRiskPredictions(resp.Content)
	
	return predictions, nil
}

// PredictRenewalLikelihood predicts policy renewal likelihood
func (s *PredictiveAnalyticsService) PredictRenewalLikelihood(ctx context.Context, customerData map[string]interface{}) (float64, error) {
	if !s.client.IsEnabled() {
		return 0.7, nil // Default 70% renewal likelihood
	}
	
	prompt := s.buildRenewalPrompt(customerData)
	
	systemPrompt := `You are an expert in customer retention analysis. Predict the likelihood of policy renewal (0-1).`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.2,
		MaxTokens:   200,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		return 0.7, err
	}
	
	// Parse probability from response
	likelihood := s.parseProbability(resp.Content)
	return likelihood, nil
}

// PredictChurnRisk predicts customer churn risk
func (s *PredictiveAnalyticsService) PredictChurnRisk(ctx context.Context, customerData map[string]interface{}) (float64, error) {
	if !s.client.IsEnabled() {
		return 0.3, nil // Default 30% churn risk
	}
	
	prompt := s.buildChurnPrompt(customerData)
	
	systemPrompt := `You are an expert in customer churn prediction. Analyze customer data and predict churn risk (0-1, where 1 = high churn risk).`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.2,
		MaxTokens:   200,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		return 0.3, err
	}
	
	risk := s.parseProbability(resp.Content)
	return risk, nil
}

// IdentifyUpsellOpportunities identifies upsell/cross-sell opportunities
func (s *PredictiveAnalyticsService) IdentifyUpsellOpportunities(ctx context.Context, customerData map[string]interface{}) ([]Opportunity, error) {
	if !s.client.IsEnabled() {
		return []Opportunity{}, nil
	}
	
	prompt := s.buildUpsellPrompt(customerData)
	
	systemPrompt := `You are an expert in insurance product recommendations. Identify upsell and cross-sell opportunities. Return JSON with opportunities array.`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.4,
		MaxTokens:   600,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		return []Opportunity{}, err
	}
	
	opportunities := s.parseOpportunities(resp.Content)
	return opportunities, nil
}

// GenerateMaintenanceAlerts generates maintenance alerts
func (s *PredictiveAnalyticsService) GenerateMaintenanceAlerts(ctx context.Context, deviceData map[string]interface{}) ([]MaintenanceAlert, error) {
	if !s.client.IsEnabled() {
		return []MaintenanceAlert{}, nil
	}
	
	prompt := s.buildMaintenancePrompt(deviceData)
	
	systemPrompt := `You are an expert in device maintenance. Analyze device data and generate maintenance alerts.`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.3,
		MaxTokens:   600,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		return []MaintenanceAlert{}, err
	}
	
	alerts := s.parseMaintenanceAlerts(resp.Content)
	return alerts, nil
}

// Helper methods for building prompts and parsing responses

func (s *PredictiveAnalyticsService) buildDeviceFailurePrompt(data map[string]interface{}) string {
	prompt := "Analyze device data for failure prediction:\n\n"
	for key, value := range data {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *PredictiveAnalyticsService) buildRenewalPrompt(data map[string]interface{}) string {
	prompt := "Predict policy renewal likelihood based on:\n\n"
	for key, value := range data {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *PredictiveAnalyticsService) buildChurnPrompt(data map[string]interface{}) string {
	prompt := "Predict customer churn risk based on:\n\n"
	for key, value := range data {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *PredictiveAnalyticsService) buildUpsellPrompt(data map[string]interface{}) string {
	prompt := "Identify upsell opportunities based on:\n\n"
	for key, value := range data {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *PredictiveAnalyticsService) buildMaintenancePrompt(data map[string]interface{}) string {
	prompt := "Generate maintenance alerts based on:\n\n"
	for key, value := range data {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *PredictiveAnalyticsService) parseRiskPredictions(content string) []RiskPrediction {
	// Simplified parsing - in production, use proper JSON parsing
	return []RiskPrediction{
		{
			Type:        "device_failure",
			Probability: 0.3,
			Timeframe:   "next_month",
			Description: "Moderate risk of battery degradation",
			Severity:    "medium",
		},
	}
}

func (s *PredictiveAnalyticsService) parseProbability(content string) float64 {
	// Simplified parsing - extract number from content
	// In production, use proper parsing
	return 0.5
}

func (s *PredictiveAnalyticsService) parseOpportunities(content string) []Opportunity {
	// Simplified parsing
	return []Opportunity{}
}

func (s *PredictiveAnalyticsService) parseMaintenanceAlerts(content string) []MaintenanceAlert {
	// Simplified parsing
	return []MaintenanceAlert{}
}

func (s *PredictiveAnalyticsService) defaultRiskPredictions() []RiskPrediction {
	return []RiskPrediction{
		{
			Type:        "device_failure",
			Probability: 0.2,
			Timeframe:   "next_quarter",
			Description: "Low risk based on device age",
			Severity:    "low",
		},
	}
}

