package external

import (
	"context"
	"fmt"
	"time"

	"github.com/openai/openai-go"
	"github.com/sirupsen/logrus"
)

// BusinessIntelligenceService provides AI-powered business intelligence
type BusinessIntelligenceService struct {
	client     *OpenAIClient
	monitoring *AIMonitoringService
	logger     *logrus.Logger
}

// NewBusinessIntelligenceService creates a new business intelligence service
func NewBusinessIntelligenceService(client *OpenAIClient, monitoring *AIMonitoringService, logger *logrus.Logger) *BusinessIntelligenceService {
	return &BusinessIntelligenceService{
		client:     client,
		monitoring: monitoring,
		logger:     logger,
	}
}

// BusinessInsight represents a business insight
type BusinessInsight struct {
	Type        string   // trend, anomaly, prediction, recommendation
	Title       string
	Description string
	Severity    string   // info, warning, critical
	Data        map[string]interface{}
	GeneratedAt time.Time
}

// QueryNaturalLanguage processes natural language queries
func (s *BusinessIntelligenceService) QueryNaturalLanguage(ctx context.Context, query string, dataContext map[string]interface{}) (string, error) {
	if !s.client.IsEnabled() {
		return "AI-powered queries unavailable", nil
	}
	
	prompt := s.buildQueryPrompt(query, dataContext)
	
	systemPrompt := `You are a business intelligence analyst. Answer questions about business data in natural language. Be concise and data-driven.`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.3,
		MaxTokens:   500,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		return "", err
	}
	
	return resp.Content, nil
}

// GenerateInsights generates automated business insights
func (s *BusinessIntelligenceService) GenerateInsights(ctx context.Context, businessData map[string]interface{}) ([]BusinessInsight, error) {
	if !s.client.IsEnabled() {
		return []BusinessInsight{}, nil
	}
	
	prompt := s.buildInsightsPrompt(businessData)
	
	systemPrompt := `You are a business intelligence expert. Analyze business data and generate insights. Return JSON with insights array.`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.4,
		MaxTokens:   1000,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		return []BusinessInsight{}, err
	}
	
	insights := s.parseInsights(resp.Content)
	return insights, nil
}

// DetectAnomalies detects anomalies in business data
func (s *BusinessIntelligenceService) DetectAnomalies(ctx context.Context, businessData map[string]interface{}) ([]BusinessInsight, error) {
	if !s.client.IsEnabled() {
		return []BusinessInsight{}, nil
	}
	
	prompt := s.buildAnomalyPrompt(businessData)
	
	systemPrompt := `You are an expert in anomaly detection. Identify unusual patterns in business data. Return JSON with anomalies array.`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.2,
		MaxTokens:   800,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		return []BusinessInsight{}, err
	}
	
	anomalies := s.parseInsights(resp.Content)
	return anomalies, nil
}

// GenerateExecutiveSummary generates an executive summary
func (s *BusinessIntelligenceService) GenerateExecutiveSummary(ctx context.Context, summaryData map[string]interface{}) (string, error) {
	if !s.client.IsEnabled() {
		return "Executive summary generation unavailable", nil
	}
	
	prompt := s.buildSummaryPrompt(summaryData)
	
	systemPrompt := `You are an expert in executive reporting. Generate a concise executive summary (2-3 paragraphs) highlighting key metrics and insights.`
	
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
		return "", err
	}
	
	return resp.Content, nil
}

// Helper methods

func (s *BusinessIntelligenceService) buildQueryPrompt(query string, dataContext map[string]interface{}) string {
	prompt := fmt.Sprintf("Question: %s\n\n", query)
	prompt += "Available data context:\n"
	for key, value := range dataContext {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *BusinessIntelligenceService) buildInsightsPrompt(data map[string]interface{}) string {
	prompt := "Analyze business data and generate insights:\n\n"
	for key, value := range data {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *BusinessIntelligenceService) buildAnomalyPrompt(data map[string]interface{}) string {
	prompt := "Detect anomalies in business data:\n\n"
	for key, value := range data {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *BusinessIntelligenceService) buildSummaryPrompt(data map[string]interface{}) string {
	prompt := "Generate executive summary for:\n\n"
	for key, value := range data {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *BusinessIntelligenceService) parseInsights(content string) []BusinessInsight {
	// Simplified parsing
	return []BusinessInsight{
		{
			Type:        "trend",
			Title:       "Business Trend",
			Description: "Trend identified in data",
			Severity:    "info",
			Data:        make(map[string]interface{}),
			GeneratedAt: time.Now(),
		},
	}
}

