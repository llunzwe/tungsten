package external

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"smartsure/pkg/config"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/shared"
	"github.com/sirupsen/logrus"
)

// OpenAIDocumentService handles document processing using OpenAI
type OpenAIDocumentService struct {
	client *OpenAIClient
	logger *logrus.Logger
}

// NewOpenAIDocumentService creates a new OpenAI document service
func NewOpenAIDocumentService(client *OpenAIClient, logger *logrus.Logger) *OpenAIDocumentService {
	return &OpenAIDocumentService{
		client: client,
		logger: logger,
	}
}

// DocumentClassification represents a document classification result
type DocumentClassification struct {
	Type        string            `json:"type"`
	Category    string            `json:"category"`
	Confidence  float64           `json:"confidence"`
	Tags        []string          `json:"tags"`
	Metadata    map[string]string `json:"metadata"`
}

// ExtractTextFromOCR enhances OCR results with AI context understanding
func (s *OpenAIDocumentService) ExtractTextFromOCR(ctx context.Context, ocrText string, documentType string) (string, error) {
	if !s.client.IsEnabled() {
		return ocrText, nil // Return original OCR text if AI unavailable
	}
	
	// Sanitize text to remove PII
	sanitizedText := SanitizeText(ocrText)
	
	// Generate cache key
	cacheKey, _ := GenerateCacheKey("openai:ocr:enhance", map[string]interface{}{
		"text": sanitizedText,
		"type": documentType,
	})
	
	systemPrompt := `You are a document processing expert. Enhance OCR text by:
- Correcting common OCR errors
- Fixing spacing and formatting issues
- Preserving important numbers, dates, and technical terms
- Maintaining the original structure

Return only the corrected text, no explanations.`
	
	prompt := fmt.Sprintf("Enhance this OCR text from a %s document:\n\n%s", documentType, sanitizedText)
	
	cacheTTL := time.Duration(config.GetInt("ai.openai.cache.ttl_documents")) * time.Second
	if cacheTTL == 0 {
		cacheTTL = 24 * time.Hour
	}
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.1, // Very low for text correction
		MaxTokens:   2000,
		CacheKey:    cacheKey,
		CacheTTL:    cacheTTL,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		s.logger.WithError(err).Warn("OpenAI OCR enhancement failed, using original text")
		return ocrText, nil
	}
	
	return resp.Content, nil
}

// ClassifyDocument classifies a document type and category
func (s *OpenAIDocumentService) ClassifyDocument(ctx context.Context, ocrText string, fileName string) (*DocumentClassification, error) {
	if !s.client.IsEnabled() {
		// Return default classification
		return &DocumentClassification{
			Type:       "unknown",
			Category:   "general",
			Confidence: 0.5,
			Tags:       []string{},
			Metadata:   make(map[string]string),
		}, nil
	}
	
	// Sanitize text
	sanitizedText := SanitizeText(ocrText)
	if len(sanitizedText) > 2000 {
		sanitizedText = sanitizedText[:2000] // Limit text length
	}
	
	// Generate cache key
	cacheKey, _ := GenerateCacheKey("openai:doc:classify", map[string]interface{}{
		"text":     sanitizedText,
		"filename": fileName,
	})
	
	systemPrompt := `You are a document classification expert for insurance claims. Classify documents into types and categories.

Common document types: invoice, receipt, police_report, incident_report, photo, medical_report, repair_estimate, purchase_receipt, warranty, other

Common categories: claim_support, identity_verification, damage_assessment, financial, legal, medical, other

Return JSON with: type, category, confidence (0-1), tags (array of relevant tags), metadata (key-value pairs of extracted info).`
	
	prompt := fmt.Sprintf("Classify this document:\nFilename: %s\n\nText content:\n%s", fileName, sanitizedText)
	
	cacheTTL := time.Duration(config.GetInt("ai.openai.cache.ttl_documents")) * time.Second
	if cacheTTL == 0 {
		cacheTTL = 24 * time.Hour
	}
	
	jsonObjectParam := shared.NewResponseFormatJSONObjectParam()
	responseFormat := openai.ChatCompletionNewParamsResponseFormatUnion{
		OfJSONObject: &jsonObjectParam,
	}
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.3,
		MaxTokens:   500,
		ResponseFormat: &responseFormat,
		CacheKey: cacheKey,
		CacheTTL: cacheTTL,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		s.logger.WithError(err).Warn("OpenAI document classification failed")
		return &DocumentClassification{
			Type:       "unknown",
			Category:   "general",
			Confidence: 0.5,
		}, nil
	}
	
	// Parse response
	var classification DocumentClassification
	if err := json.Unmarshal([]byte(resp.Content), &classification); err != nil {
		s.logger.WithError(err).Warn("Failed to parse classification response")
		return &DocumentClassification{
			Type:       "unknown",
			Category:   "general",
			Confidence: 0.5,
		}, nil
	}
	
	// Ensure defaults
	if classification.Tags == nil {
		classification.Tags = []string{}
	}
	if classification.Metadata == nil {
		classification.Metadata = make(map[string]string)
	}
	
	return &classification, nil
}

// ExtractMetadata extracts structured metadata from document text
func (s *OpenAIDocumentService) ExtractMetadata(ctx context.Context, ocrText string, documentType string) (map[string]interface{}, error) {
	if !s.client.IsEnabled() {
		return make(map[string]interface{}), nil
	}
	
	// Sanitize text
	sanitizedText := SanitizeText(ocrText)
	if len(sanitizedText) > 2000 {
		sanitizedText = sanitizedText[:2000]
	}
	
	// Generate cache key
	cacheKey, _ := GenerateCacheKey("openai:doc:metadata", map[string]interface{}{
		"text": sanitizedText,
		"type": documentType,
	})
	
	systemPrompt := `You are a metadata extraction expert. Extract structured information from insurance claim documents.

Extract: dates, amounts, names (anonymized), locations, reference numbers, incident types, device information.

Return JSON object with extracted fields. Use null for missing values.`
	
	prompt := fmt.Sprintf("Extract metadata from this %s document:\n\n%s", documentType, sanitizedText)
	
	cacheTTL := time.Duration(config.GetInt("ai.openai.cache.ttl_documents")) * time.Second
	if cacheTTL == 0 {
		cacheTTL = 24 * time.Hour
	}
	
	jsonObjectParam := shared.NewResponseFormatJSONObjectParam()
	responseFormat := openai.ChatCompletionNewParamsResponseFormatUnion{
		OfJSONObject: &jsonObjectParam,
	}
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.2,
		MaxTokens:   1000,
		ResponseFormat: &responseFormat,
		CacheKey: cacheKey,
		CacheTTL: cacheTTL,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		s.logger.WithError(err).Warn("OpenAI metadata extraction failed")
		return make(map[string]interface{}), nil
	}
	
	// Parse response
	var metadata map[string]interface{}
	if err := json.Unmarshal([]byte(resp.Content), &metadata); err != nil {
		s.logger.WithError(err).Warn("Failed to parse metadata response")
		return make(map[string]interface{}), nil
	}
	
	return metadata, nil
}

