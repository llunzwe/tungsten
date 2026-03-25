package external

import (
	"context"
	"fmt"
	"time"

	"github.com/openai/openai-go"
	"github.com/sirupsen/logrus"
)

// AIOrchestrationService provides centralized AI service management
type AIOrchestrationService struct {
	openAIClient   *OpenAIClient
	localMLService LocalML
	cache          Cache
	monitoring     *AIMonitoringService
	costMonitor    *CostMonitor
	logger         *logrus.Logger
}

// NewAIOrchestrationService creates a new AI orchestration service
func NewAIOrchestrationService(
	openAIClient *OpenAIClient,
	localML LocalML,
	cache Cache,
	monitoring *AIMonitoringService,
	logger *logrus.Logger,
) *AIOrchestrationService {
	return &AIOrchestrationService{
		openAIClient:   openAIClient,
		localMLService: localML,
		cache:          cache,
		monitoring:      monitoring,
		costMonitor:    monitoring.costMonitor,
		logger:         logger,
	}
}

// RouteRequest intelligently routes requests to appropriate AI service
func (s *AIOrchestrationService) RouteRequest(ctx context.Context, requestType string, data interface{}) (interface{}, error) {
	startTime := time.Now()
	
	// Check cache first
	if s.cache != nil {
		cacheKey := fmt.Sprintf("ai:orchestration:%s:%v", requestType, data)
		var cachedResponse interface{}
		if err := s.cache.Get(ctx, cacheKey, &cachedResponse); err == nil {
			s.logger.Debug("Returning cached orchestration response", "type", requestType)
			
			// Record cache hit in monitoring
			if s.monitoring != nil {
				s.monitoring.MonitorRequest(ctx, requestType, &AIRequest{
					Type:    requestType,
					Service: "orchestration",
				}, &AIResponse{
					Latency:   time.Since(startTime),
					FromCache: true,
				})
			}
			
			return cachedResponse, nil
		}
	}
	
	// Check cost limits
	if s.costMonitor != nil && s.costMonitor.WouldExceedDailyLimit() {
		s.logger.Warn("Daily cost limit approaching, using local ML fallback", "type", requestType)
		
		// Try local ML
		if s.localMLService != nil && s.localMLService.IsAvailable() {
			result, err := s.localMLService.Process(ctx, data)
			if err == nil {
				return result, nil
			}
		}
		
		return nil, fmt.Errorf("cost limit exceeded and local ML unavailable")
	}
	
	// Route to appropriate AI service
	var result interface{}
	var err error
	
	switch requestType {
	case "fraud_detection":
		result, err = s.routeFraudDetection(ctx, data)
	case "document_processing":
		result, err = s.routeDocumentProcessing(ctx, data)
	case "communication":
		result, err = s.routeCommunication(ctx, data)
	case "underwriting":
		result, err = s.routeUnderwriting(ctx, data)
	case "claim_assessment":
		result, err = s.routeClaimAssessment(ctx, data)
	default:
		return nil, fmt.Errorf("unknown request type: %s", requestType)
	}
	
	latency := time.Since(startTime)
	
	// Monitor the request
	if s.monitoring != nil {
		aiResp := &AIResponse{
			Latency:   latency,
			FromCache: false,
			Error:     err,
		}
		
		// Extract token usage if available
		if resp, ok := result.(*ChatCompletionResponse); ok {
			aiResp.Tokens = int64(resp.TotalTokens)
			aiResp.PromptTokens = int64(resp.PromptTokens)
			aiResp.CompletionTokens = int64(resp.CompletionTokens)
		}
		
		s.monitoring.MonitorRequest(ctx, requestType, &AIRequest{
			Type:    requestType,
			Service: "orchestration",
		}, aiResp)
	}
	
	// Cache successful responses
	if err == nil && s.cache != nil {
		cacheKey := fmt.Sprintf("ai:orchestration:%s:%v", requestType, data)
		ttl := s.getCacheTTL(requestType)
		if err := s.cache.Set(ctx, cacheKey, result, ttl); err != nil {
			s.logger.Warn("Failed to cache orchestration response", "error", err)
		}
	}
	
	return result, err
}

// routeFraudDetection routes fraud detection requests
func (s *AIOrchestrationService) routeFraudDetection(ctx context.Context, data interface{}) (interface{}, error) {
	features, ok := data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid data type for fraud detection")
	}
	
	// Use OpenAI fraud service if available
	if s.openAIClient != nil && s.openAIClient.IsEnabled() {
		fraudService := NewOpenAIFraudService(s.openAIClient, s.logger)
		return fraudService.PredictFraud(ctx, features)
	}
	
	// Fallback to local ML
	if s.localMLService != nil && s.localMLService.IsAvailable() {
		return s.localMLService.Process(ctx, data)
	}
	
	return nil, fmt.Errorf("no fraud detection service available")
}

// routeDocumentProcessing routes document processing requests
func (s *AIOrchestrationService) routeDocumentProcessing(ctx context.Context, data interface{}) (interface{}, error) {
	docData, ok := data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid data type for document processing")
	}
	
	// Use OpenAI document service if available
	if s.openAIClient != nil && s.openAIClient.IsEnabled() {
		docService := NewOpenAIDocumentService(s.openAIClient, s.logger)
		
		text, _ := docData["text"].(string)
		fileName, _ := docData["filename"].(string)
		
		// Classify document
		classification, err := docService.ClassifyDocument(ctx, text, fileName)
		if err != nil {
			return nil, err
		}
		
		// Extract metadata
		metadata, err := docService.ExtractMetadata(ctx, text, classification.Type)
		if err != nil {
			return nil, err
		}
		
		return map[string]interface{}{
			"classification": classification,
			"metadata":       metadata,
		}, nil
	}
	
	// Fallback to local ML
	if s.localMLService != nil && s.localMLService.IsAvailable() {
		return s.localMLService.Process(ctx, data)
	}
	
	return nil, fmt.Errorf("no document processing service available")
}

// routeCommunication routes communication generation requests
func (s *AIOrchestrationService) routeCommunication(ctx context.Context, data interface{}) (interface{}, error) {
	commData, ok := data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid data type for communication")
	}
	
	// Use OpenAI communication service if available
	if s.openAIClient != nil && s.openAIClient.IsEnabled() {
		commService := NewOpenAICommunicationService(s.openAIClient, s.logger)
		
		templateType, _ := commData["template_type"].(string)
		contextData, _ := commData["context"].(map[string]interface{})
		
		content, err := commService.GeneratePersonalizedContent(ctx, templateType, contextData)
		if err != nil {
			return nil, err
		}
		
		return map[string]interface{}{
			"content": content,
			"type":    templateType,
		}, nil
	}
	
	// Fallback to local ML
	if s.localMLService != nil && s.localMLService.IsAvailable() {
		return s.localMLService.Process(ctx, data)
	}
	
	return nil, fmt.Errorf("no communication service available")
}

// routeUnderwriting routes underwriting requests
func (s *AIOrchestrationService) routeUnderwriting(ctx context.Context, data interface{}) (interface{}, error) {
	// Use OpenAI for underwriting assessment
	if s.openAIClient != nil && s.openAIClient.IsEnabled() {
		underwritingData, ok := data.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("invalid data type for underwriting")
		}
		
		// Build prompt from underwriting data
		prompt := s.buildUnderwritingPrompt(underwritingData)
		
		systemPrompt := `You are an expert insurance underwriter. Generate professional underwriting assessment notes based on the provided information.`
		
		completionReq := ChatCompletionRequest{
			Messages: []openai.ChatCompletionMessageParamUnion{
				openai.UserMessage(prompt),
			},
			SystemPrompt: systemPrompt,
			Temperature:  0.5,
			MaxTokens:   500,
		}
		
		resp, err := s.openAIClient.CreateChatCompletion(ctx, completionReq)
		if err != nil {
			return nil, err
		}
		
		return map[string]interface{}{
			"assessment_notes": resp.Content,
		}, nil
	}
	
	// Fallback to local ML
	if s.localMLService != nil && s.localMLService.IsAvailable() {
		return s.localMLService.Process(ctx, data)
	}
	
	return nil, fmt.Errorf("no underwriting service available")
}

// routeClaimAssessment routes claim assessment requests
func (s *AIOrchestrationService) routeClaimAssessment(ctx context.Context, data interface{}) (interface{}, error) {
	// Similar to underwriting, but for claims
	return s.routeUnderwriting(ctx, data)
}

// buildUnderwritingPrompt builds a prompt from underwriting data
func (s *AIOrchestrationService) buildUnderwritingPrompt(data map[string]interface{}) string {
	prompt := "Generate underwriting assessment notes for:\n"
	
	for key, value := range data {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	
	return prompt
}

// getCacheTTL returns cache TTL for a request type
func (s *AIOrchestrationService) getCacheTTL(requestType string) time.Duration {
	switch requestType {
	case "fraud_detection":
		return 1 * time.Hour
	case "document_processing":
		return 24 * time.Hour
	case "communication":
		return 1 * time.Hour
	case "underwriting":
		return 6 * time.Hour
	default:
		return 1 * time.Hour
	}
}

// GetMetrics returns metrics for a service type
func (s *AIOrchestrationService) GetMetrics(serviceType string) *ServiceMetrics {
	if s.monitoring != nil {
		return s.monitoring.metricsCollector.GetMetrics(serviceType)
	}
	return nil
}

// GetCostSummary returns cost summary
func (s *AIOrchestrationService) GetCostSummary() map[string]interface{} {
	if s.costMonitor == nil {
		return nil
	}
	
	return map[string]interface{}{
		"daily_cost":        s.costMonitor.GetDailyCost(),
		"cost_by_service":   s.costMonitor.GetDailyCostByService(),
		"daily_limit":       s.costMonitor.dailyLimit,
		"monthly_limit":     s.costMonitor.monthlyLimit,
		"limit_warning":     s.costMonitor.WouldExceedDailyLimit(),
	}
}

