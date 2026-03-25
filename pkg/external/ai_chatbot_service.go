package external

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"smartsure/pkg/algorithms/ml"
	"smartsure/pkg/algorithms/nlp"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/shared"
	"github.com/sirupsen/logrus"
)

// AIChatbotService provides intelligent chatbot capabilities
type AIChatbotService struct {
	openaiClient       *OpenAIClient
	securityController *AISecurityController
	transformer        *ml.Transformer
	lstm               *ml.LSTM
	fuzzyMatcher       *nlp.FuzzyMatching
	logger             *logrus.Logger
}

// ChatMessage represents a chat message
type ChatMessage struct {
	Role      string // "user", "assistant", "system"
	Content   string
	Timestamp int64
}

// ChatRequest represents a chat request
type ChatRequest struct {
	UserID      string
	SessionID   string
	Message     string
	Context     []ChatMessage
	UserContext map[string]interface{}
}

// ChatResponse represents a chat response
type ChatResponse struct {
	Message        string
	Intent         string
	Confidence     float64
	RequiresAction bool
	ActionType     string // "none", "redirect", "escalate", "block"
	ActionData     map[string]interface{}
	Suggestions    []string
	RequiresApproval bool // For sensitive operations
}

// ChatIntent represents detected intent
type ChatIntent struct {
	Intent     string
	Confidence float64
	Entities   []Entity
}

// Entity represents extracted entity
type Entity struct {
	Type      string
	Value     string
	Confidence float64
}

// NewAIChatbotService creates a new AI chatbot service
func NewAIChatbotService(
	openaiClient *OpenAIClient,
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AIChatbotService {
	return &AIChatbotService{
		openaiClient:       openaiClient,
		securityController: securityController,
		transformer:        ml.NewTransformer(512, 8, 8, 2048, 512),
		lstm:               ml.NewLSTM(128, 64, 64, 100, 0.01, nil),
		fuzzyMatcher:       nlp.NewFuzzyMatching(0.8),
		logger:             logger,
	}
}

// ProcessMessage processes a user message and returns a response
func (s *AIChatbotService) ProcessMessage(ctx context.Context, request *ChatRequest) (*ChatResponse, error) {
	// Security check - chatbot is allowed but monitored
	operation := &AIOperation{
		OperationID:      "chatbot_message",
		OperationType:    OperationAutomated,
		SecurityLevel:    SecurityLevelLow,
		Domain:           "customer_support",
		RequiresApproval: false,
		Context:          map[string]interface{}{"user_id": request.UserID, "session_id": request.SessionID},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("chatbot operation not authorized: %w", err)
	}

	// Step 1: Detect intent
	intent := s.detectIntent(ctx, request.Message, request.Context)

	// Step 2: Check for blocked operations
	if s.isBlockedOperation(intent) {
		return &ChatResponse{
			Message:        "I cannot help with that operation. Please contact support for assistance.",
			Intent:         intent.Intent,
			Confidence:     intent.Confidence,
			RequiresAction: true,
			ActionType:     "block",
			ActionData:     map[string]interface{}{"reason": "blocked_operation"},
			RequiresApproval: false,
		}, nil
	}

	// Step 3: Check for sensitive operations requiring approval
	if s.requiresApproval(intent) {
		return &ChatResponse{
			Message:        "I can provide information, but this operation requires approval. Please contact support.",
			Intent:         intent.Intent,
			Confidence:     intent.Confidence,
			RequiresAction: true,
			ActionType:     "escalate",
			ActionData:     map[string]interface{}{"reason": "requires_approval", "intent": intent.Intent},
			RequiresApproval: true,
		}, nil
	}

	// Step 4: Generate response using OpenAI
	response := s.generateResponse(ctx, request, intent)

	// Step 5: Generate suggestions
	suggestions := s.generateSuggestions(ctx, intent, request.UserContext)

	// Step 6: Check if escalation is needed
	requiresEscalation := s.shouldEscalate(intent, response)

	result := &ChatResponse{
		Message:        response,
		Intent:         intent.Intent,
		Confidence:     intent.Confidence,
		RequiresAction: requiresEscalation,
		ActionType:     s.getActionType(intent, requiresEscalation),
		ActionData:     s.getActionData(intent),
		Suggestions:    suggestions,
		RequiresApproval: false,
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, result); err != nil {
		return nil, fmt.Errorf("chatbot result validation failed: %w", err)
	}

	return result, nil
}

// detectIntent detects user intent from message
func (s *AIChatbotService) detectIntent(ctx context.Context, message string, context []ChatMessage) ChatIntent {
	// Use fuzzy matching for common intents
	commonIntents := map[string][]string{
		"claim_status":     {"claim", "status", "check", "where"},
		"policy_info":       {"policy", "coverage", "premium", "details"},
		"file_claim":       {"file", "claim", "submit", "report"},
		"payment":          {"payment", "pay", "bill", "invoice"},
		"device_info":      {"device", "phone", "smartphone", "repair"},
		"general_question": {"what", "how", "when", "why", "help"},
	}

	intentScores := make(map[string]float64)
	messageLower := strings.ToLower(message)

	for intent, keywords := range commonIntents {
		score := 0.0
		for _, keyword := range keywords {
			distance := s.fuzzyMatcher.Levenshtein(messageLower, keyword)
			maxLen := len(messageLower)
			if len(keyword) > maxLen {
				maxLen = len(keyword)
			}
			if maxLen > 0 {
				similarity := 1.0 - (float64(distance) / float64(maxLen))
				score += similarity
			}
		}
		intentScores[intent] = score / float64(len(keywords))
	}

	// Find best intent
	bestIntent := "general_question"
	bestScore := 0.0
	for intent, score := range intentScores {
		if score > bestScore {
			bestScore = score
			bestIntent = intent
		}
	}

	// Use OpenAI for more sophisticated intent detection if available
	if s.openaiClient != nil && s.openaiClient.IsEnabled() {
		enhancedIntent := s.detectIntentWithOpenAI(ctx, message, context)
		if enhancedIntent.Confidence > bestScore {
			return enhancedIntent
		}
	}

	// Extract entities using NER (simplified)
	entities := s.extractEntities(message)

	return ChatIntent{
		Intent:     bestIntent,
		Confidence: bestScore,
		Entities:   entities,
	}
}

// detectIntentWithOpenAI uses OpenAI for intent detection
func (s *AIChatbotService) detectIntentWithOpenAI(ctx context.Context, message string, context []ChatMessage) ChatIntent {
	systemPrompt := `You are an intent detection system for an insurance chatbot. Analyze the user message and detect:
1. Intent (claim_status, policy_info, file_claim, payment, device_info, general_question, blocked_operation)
2. Confidence (0-1)
3. Entities (claim_id, policy_number, device_id, amount, date, etc.)

Return JSON with: intent, confidence, entities (array of {type, value, confidence}).

IMPORTANT: If the message requests authentication, authorization, password reset, payment processing, or other security operations, mark as "blocked_operation".`

	contextStr := ""
	for _, msg := range context {
		contextStr += fmt.Sprintf("%s: %s\n", msg.Role, msg.Content)
	}

	prompt := fmt.Sprintf("User message: %s\n\nContext:\n%s\n\nDetect intent and entities.", message, contextStr)

	jsonObjectParam := shared.NewResponseFormatJSONObjectParam()
	responseFormat := openai.ChatCompletionNewParamsResponseFormatUnion{
		OfJSONObject: &jsonObjectParam,
	}

	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt:   systemPrompt,
		Temperature:    0.2,
		MaxTokens:      300,
		ResponseFormat: &responseFormat,
	}

	resp, err := s.openaiClient.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		s.logger.Warnf("OpenAI intent detection failed: %v", err)
		return ChatIntent{Intent: "general_question", Confidence: 0.5}
	}

	var intentData struct {
		Intent     string   `json:"intent"`
		Confidence float64  `json:"confidence"`
		Entities   []Entity `json:"entities"`
	}

	if err := json.Unmarshal([]byte(resp.Content), &intentData); err != nil {
		s.logger.Warnf("Failed to parse intent: %v", err)
		return ChatIntent{Intent: "general_question", Confidence: 0.5}
	}

	return ChatIntent{
		Intent:     intentData.Intent,
		Confidence: intentData.Confidence,
		Entities:   intentData.Entities,
	}
}

// extractEntities extracts entities from message
func (s *AIChatbotService) extractEntities(message string) []Entity {
	entities := make([]Entity, 0)

	// Simple entity extraction (in production, would use NER)
	// Look for patterns like claim numbers, policy numbers, etc.
	words := strings.Fields(strings.ToLower(message))

	for _, word := range words {
		// Claim number pattern (simplified)
		if strings.HasPrefix(word, "claim-") || strings.HasPrefix(word, "clm-") {
			entities = append(entities, Entity{
				Type:      "claim_id",
				Value:     word,
				Confidence: 0.8,
			})
		}
		// Policy number pattern
		if strings.HasPrefix(word, "pol-") || strings.HasPrefix(word, "policy-") {
			entities = append(entities, Entity{
				Type:      "policy_number",
				Value:     word,
				Confidence: 0.8,
			})
		}
	}

	return entities
}

// isBlockedOperation checks if intent is blocked
func (s *AIChatbotService) isBlockedOperation(intent ChatIntent) bool {
	blockedIntents := []string{
		"blocked_operation",
		"authentication",
		"authorization",
		"password_reset",
		"payment_processing",
		"admin_operation",
	}

	for _, blocked := range blockedIntents {
		if intent.Intent == blocked {
			return true
		}
	}

	return false
}

// requiresApproval checks if intent requires approval
func (s *AIChatbotService) requiresApproval(intent ChatIntent) bool {
	approvalIntents := []string{
		"file_claim",
		"cancel_policy",
		"modify_policy",
		"request_refund",
	}

	for _, approval := range approvalIntents {
		if intent.Intent == approval {
			return true
		}
	}

	return false
}

// generateResponse generates chatbot response
func (s *AIChatbotService) generateResponse(ctx context.Context, request *ChatRequest, intent ChatIntent) string {
	if s.openaiClient == nil || !s.openaiClient.IsEnabled() {
		return s.generateRuleBasedResponse(intent)
	}

	systemPrompt := `You are a helpful insurance chatbot assistant. Provide clear, accurate, and helpful responses.

IMPORTANT RULES:
- NEVER process payments, authenticate users, or perform security operations
- NEVER make policy changes, cancellations, or refunds without approval
- ALWAYS direct users to contact support for sensitive operations
- Provide accurate information based on the context
- Be concise and friendly
- If you don't know something, say so and suggest contacting support`

	contextStr := ""
	for _, msg := range request.Context {
		contextStr += fmt.Sprintf("%s: %s\n", msg.Role, msg.Content)
	}

	prompt := fmt.Sprintf(`User message: %s

Detected intent: %s (confidence: %.2f)

Context:
%s

User context: %v

Provide a helpful response. If this requires any action beyond providing information, direct the user to contact support.`,
		request.Message, intent.Intent, intent.Confidence, contextStr, request.UserContext)

	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.7,
		MaxTokens:    500,
	}

	resp, err := s.openaiClient.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		s.logger.Warnf("OpenAI response generation failed: %v", err)
		return s.generateRuleBasedResponse(intent)
	}

	return resp.Content
}

// generateRuleBasedResponse generates rule-based response
func (s *AIChatbotService) generateRuleBasedResponse(intent ChatIntent) string {
	responses := map[string]string{
		"claim_status":     "I can help you check your claim status. Please provide your claim number, or I can direct you to our claims portal.",
		"policy_info":      "I can provide information about your policy. What specific information would you like to know?",
		"file_claim":       "To file a claim, please contact our claims department or visit our online claims portal. I can guide you through the process.",
		"payment":          "For payment inquiries, please contact our billing department. I cannot process payments directly.",
		"device_info":      "I can help with device-related questions. What would you like to know about your device?",
		"general_question": "I'm here to help! How can I assist you today?",
	}

	if response, exists := responses[intent.Intent]; exists {
		return response
	}

	return "I'm here to help! How can I assist you today?"
}

// generateSuggestions generates response suggestions
func (s *AIChatbotService) generateSuggestions(ctx context.Context, intent ChatIntent, userContext map[string]interface{}) []string {
	suggestions := make([]string, 0)

	switch intent.Intent {
	case "claim_status":
		suggestions = append(suggestions, "Check claim status online")
		suggestions = append(suggestions, "Contact claims department")
	case "policy_info":
		suggestions = append(suggestions, "View policy details")
		suggestions = append(suggestions, "Update policy information")
	case "file_claim":
		suggestions = append(suggestions, "File claim online")
		suggestions = append(suggestions, "Contact claims department")
	case "payment":
		suggestions = append(suggestions, "View payment history")
		suggestions = append(suggestions, "Contact billing department")
	default:
		suggestions = append(suggestions, "View my policies")
		suggestions = append(suggestions, "Check claim status")
		suggestions = append(suggestions, "Contact support")
	}

	return suggestions
}

// shouldEscalate checks if conversation should be escalated
func (s *AIChatbotService) shouldEscalate(intent ChatIntent, response string) bool {
	// Escalate if intent requires approval
	if s.requiresApproval(intent) {
		return true
	}

	// Escalate if confidence is low
	if intent.Confidence < 0.5 {
		return true
	}

	// Escalate if response indicates uncertainty
	uncertaintyKeywords := []string{"don't know", "unable to", "cannot help", "contact support"}
	responseLower := strings.ToLower(response)
	for _, keyword := range uncertaintyKeywords {
		if strings.Contains(responseLower, keyword) {
			return true
		}
	}

	return false
}

// getActionType determines action type
func (s *AIChatbotService) getActionType(intent ChatIntent, requiresEscalation bool) string {
	if s.isBlockedOperation(intent) {
		return "block"
	}
	if requiresEscalation || s.requiresApproval(intent) {
		return "escalate"
	}
	return "none"
}

// getActionData gets action data
func (s *AIChatbotService) getActionData(intent ChatIntent) map[string]interface{} {
	data := make(map[string]interface{})
	data["intent"] = intent.Intent
	data["confidence"] = intent.Confidence
	if len(intent.Entities) > 0 {
		data["entities"] = intent.Entities
	}
	return data
}

