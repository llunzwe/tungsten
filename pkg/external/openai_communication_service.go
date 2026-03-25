package external

import (
	"context"
	"fmt"
	"time"

	"smartsure/pkg/config"

	"github.com/openai/openai-go"
	"github.com/sirupsen/logrus"
)

// OpenAICommunicationService handles communication generation using OpenAI
type OpenAICommunicationService struct {
	client *OpenAIClient
	logger *logrus.Logger
}

// NewOpenAICommunicationService creates a new OpenAI communication service
func NewOpenAICommunicationService(client *OpenAIClient, logger *logrus.Logger) *OpenAICommunicationService {
	return &OpenAICommunicationService{
		client: client,
		logger: logger,
	}
}

// GeneratePersonalizedContent generates personalized content for communications
func (s *OpenAICommunicationService) GeneratePersonalizedContent(
	ctx context.Context,
	templateType string,
	variables map[string]interface{},
) (string, error) {
	if !s.client.IsEnabled() {
		return "", fmt.Errorf("openai client not available")
	}
	
	// Sanitize variables to remove PII
	sanitizedVars := make(map[string]interface{})
	for k, v := range variables {
		if k != "customer_name" && k != "customer_email" && k != "customer_phone" {
			if str, ok := v.(string); ok {
				sanitizedVars[k] = SanitizeText(str)
			} else {
				sanitizedVars[k] = v
			}
		}
	}
	
	// Generate cache key
	cacheKey, _ := GenerateCacheKey("openai:comm", map[string]interface{}{
		"type": templateType,
		"vars": sanitizedVars,
	})
	
	// Build system prompt based on template type
	systemPrompt := s.getSystemPromptForType(templateType)
	
	// Build user prompt
	prompt := s.buildPromptForType(templateType, sanitizedVars)
	
	cacheTTL := time.Duration(config.GetInt("ai.openai.cache.ttl_communications")) * time.Second
	if cacheTTL == 0 {
		cacheTTL = 1 * time.Hour
	}
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.7, // Higher temperature for more natural language
		MaxTokens:   500,
		CacheKey:    cacheKey,
		CacheTTL:    cacheTTL,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		s.logger.WithError(err).Warn("OpenAI communication generation failed")
		return "", err
	}
	
	return resp.Content, nil
}

// getSystemPromptForType returns appropriate system prompt for template type
func (s *OpenAICommunicationService) getSystemPromptForType(templateType string) string {
	switch templateType {
	case "claim_approval":
		return `You are a professional insurance communication specialist. Generate a friendly, clear claim approval message that:
- Congratulates the customer on claim approval
- Explains the approved amount and next steps
- Maintains a professional yet warm tone
- Is concise (2-3 paragraphs)`
		
	case "claim_denial":
		return `You are a professional insurance communication specialist. Generate a respectful, clear claim denial message that:
- Explains the denial reason clearly and professionally
- Provides helpful information about appeal process
- Maintains empathy and professionalism
- Is concise (2-3 paragraphs)`
		
	case "policy_explanation":
		return `You are a professional insurance communication specialist. Generate a clear policy explanation that:
- Explains policy terms in simple language
- Highlights key coverage details
- Answers common questions
- Is concise and easy to understand`
		
	case "claim_update":
		return `You are a professional insurance communication specialist. Generate a clear claim status update that:
- Provides current claim status
- Explains what happens next
- Sets appropriate expectations
- Is concise and informative`
		
	default:
		return `You are a professional insurance communication specialist. Generate clear, professional, and empathetic communications for insurance customers.`
	}
}

// buildPromptForType builds the user prompt based on template type and variables
func (s *OpenAICommunicationService) buildPromptForType(templateType string, variables map[string]interface{}) string {
	switch templateType {
	case "claim_approval":
		return fmt.Sprintf(`Generate a claim approval message with:
- Approved amount: %v
- Claim type: %v
- Next steps information`, variables["approved_amount"], variables["claim_type"])
		
	case "claim_denial":
		return fmt.Sprintf(`Generate a claim denial message with:
- Denial reason: %v
- Claim type: %v
- Appeal information`, variables["denial_reason"], variables["claim_type"])
		
	case "policy_explanation":
		return fmt.Sprintf(`Generate a policy explanation for:
- Policy type: %v
- Coverage amount: %v
- Key terms and conditions`, variables["policy_type"], variables["coverage_amount"])
		
	case "claim_update":
		return fmt.Sprintf(`Generate a claim status update:
- Current status: %v
- Progress information: %v`, variables["status"], variables["progress"])
		
	default:
		return fmt.Sprintf("Generate a professional communication message with these details: %v", variables)
	}
}

