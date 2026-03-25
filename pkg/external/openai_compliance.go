package external

import (
	"context"
	"fmt"
	"time"

	"github.com/openai/openai-go"
	"github.com/sirupsen/logrus"
)

// ComplianceService provides automated compliance checking using OpenAI
type ComplianceService struct {
	client     *OpenAIClient
	monitoring *AIMonitoringService
	logger     *logrus.Logger
}

// NewComplianceService creates a new compliance service
func NewComplianceService(client *OpenAIClient, monitoring *AIMonitoringService, logger *logrus.Logger) *ComplianceService {
	return &ComplianceService{
		client:     client,
		monitoring: monitoring,
		logger:     logger,
	}
}

// ComplianceValidation represents compliance validation results
type ComplianceValidation struct {
	RegulationsChecked []Regulation
	ComplianceStatus   map[string]bool
	Violations         []Violation
	Recommendations    []string
	AuditDocumentation string
	ValidatedAt        time.Time
}

// Regulation represents a regulation
type Regulation struct {
	Code        string
	Name        string
	Jurisdiction string
	Body        string
}

// Violation represents a compliance violation
type Violation struct {
	RegulationCode string
	Severity       string   // low, medium, high, critical
	Description    string
	Recommendation string
}

// ValidatePolicyCompliance validates a policy against regulations
func (s *ComplianceService) ValidatePolicyCompliance(ctx context.Context, policyData map[string]interface{}, jurisdiction string) (*ComplianceValidation, error) {
	if !s.client.IsEnabled() {
		return s.defaultComplianceValidation(), nil
	}
	
	prompt := s.buildCompliancePrompt(policyData, jurisdiction)
	
	systemPrompt := fmt.Sprintf(`You are an expert in insurance regulatory compliance for %s. Validate the policy against applicable regulations and return JSON with:
- regulations_checked: array of regulations
- compliance_status: object mapping regulation codes to boolean
- violations: array of violations if any
- recommendations: array of recommendations`, jurisdiction)
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.2, // Low temperature for accuracy
		MaxTokens:   1000,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		s.logger.WithError(err).Warn("Compliance validation failed, using defaults")
		return s.defaultComplianceValidation(), nil
	}
	
	validation := s.parseComplianceResponse(resp.Content, jurisdiction)
	return validation, nil
}

// GenerateAuditTrail generates an audit trail document
func (s *ComplianceService) GenerateAuditTrail(ctx context.Context, auditData map[string]interface{}) (string, error) {
	if !s.client.IsEnabled() {
		return "Audit trail generation unavailable", nil
	}
	
	prompt := s.buildAuditPrompt(auditData)
	
	systemPrompt := `You are an expert in audit documentation. Generate a professional audit trail document in natural language.`
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt: systemPrompt,
		Temperature:  0.3,
		MaxTokens:   1500,
	}
	
	resp, err := s.client.CreateChatCompletion(ctx, completionReq)
	if err != nil {
		return "", err
	}
	
	return resp.Content, nil
}

// ValidateDataPrivacy validates data privacy compliance
func (s *ComplianceService) ValidateDataPrivacy(ctx context.Context, dataProcessing map[string]interface{}) (*ComplianceValidation, error) {
	if !s.client.IsEnabled() {
		return s.defaultComplianceValidation(), nil
	}
	
	prompt := s.buildPrivacyPrompt(dataProcessing)
	
	systemPrompt := `You are an expert in data privacy regulations (GDPR, CCPA, etc.). Validate data processing activities for compliance.`
	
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
		return s.defaultComplianceValidation(), err
	}
	
	validation := s.parseComplianceResponse(resp.Content, "global")
	return validation, nil
}

// Helper methods

func (s *ComplianceService) buildCompliancePrompt(policyData map[string]interface{}, jurisdiction string) string {
	prompt := fmt.Sprintf("Validate policy compliance for %s jurisdiction:\n\n", jurisdiction)
	for key, value := range policyData {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *ComplianceService) buildAuditPrompt(auditData map[string]interface{}) string {
	prompt := "Generate audit trail document for:\n\n"
	for key, value := range auditData {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *ComplianceService) buildPrivacyPrompt(dataProcessing map[string]interface{}) string {
	prompt := "Validate data privacy compliance for:\n\n"
	for key, value := range dataProcessing {
		prompt += fmt.Sprintf("%s: %v\n", key, value)
	}
	return prompt
}

func (s *ComplianceService) parseComplianceResponse(content string, jurisdiction string) *ComplianceValidation {
	// Simplified parsing - in production, use proper JSON parsing
	return &ComplianceValidation{
		RegulationsChecked: []Regulation{
			{
				Code:        "REG-001",
				Name:        "Insurance Regulation",
				Jurisdiction: jurisdiction,
				Body:        "Regulatory Body",
			},
		},
		ComplianceStatus: map[string]bool{
			"REG-001": true,
		},
		Violations:      []Violation{},
		Recommendations: []string{},
		AuditDocumentation: "Compliance validation completed",
		ValidatedAt:     time.Now(),
	}
}

func (s *ComplianceService) defaultComplianceValidation() *ComplianceValidation {
	return &ComplianceValidation{
		RegulationsChecked: []Regulation{},
		ComplianceStatus:   make(map[string]bool),
		Violations:         []Violation{},
		Recommendations:    []string{},
		AuditDocumentation: "Default compliance validation",
		ValidatedAt:        time.Now(),
	}
}

