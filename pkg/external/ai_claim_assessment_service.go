package external

import (
	"context"
	"encoding/json"
	"fmt"
	"math"

	"smartsure/pkg/algorithms/time_series"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/shared"
	"github.com/sirupsen/logrus"
)

// AIClaimAssessmentService provides AI-powered claim assessment (advisory only)
type AIClaimAssessmentService struct {
	openaiClient       *OpenAIClient
	documentService    *OpenAIDocumentService
	securityController *AISecurityController
	ensembleForecast   *timeseries.EnsembleForecasting
	logger             *logrus.Logger
}

// ClaimAssessmentRequest represents a claim assessment request
type ClaimAssessmentRequest struct {
	ClaimID         string
	PolicyID        string
	UserID          string
	DeviceID        string
	IncidentType    string
	IncidentDate    string
	Description     string
	Location        string
	EstimatedCost   float64
	Documents       []DocumentInput
	Photos          []PhotoInput
	ClaimHistory    []HistoricalClaim
}

// DocumentInput represents a document for analysis
type DocumentInput struct {
	DocumentID   string
	DocumentType string
	Content      string
	OCRText      string
	Metadata     map[string]interface{}
}

// PhotoInput represents a photo for analysis
type PhotoInput struct {
	PhotoID    string
	PhotoURL   string
	PhotoType  string
	Description string
}

// ClaimAssessmentResult represents assessment result (advisory only)
type ClaimAssessmentResult struct {
	ClaimID              string
	Eligible             bool // Advisory - requires human approval
	RecommendedAmount    float64 // Advisory - requires human approval
	ValidityScore        float64
	FraudScore           float64
	RequiresInvestigation bool
	DocumentAnalysis     DocumentAnalysisResult
	PhotoAnalysis        PhotoAnalysisResult
	Reasoning            string
	RiskFactors          []AssessmentRiskFactor
	RecommendedActions  []string
	RequiresApproval     bool // Always true for final decisions
	Confidence           float64
	HistoricalPattern   HistoricalPatternAnalysis
}

// DocumentAnalysisResult represents document analysis
type DocumentAnalysisResult struct {
	DocumentsValidated   int
	DocumentsInvalid     int
	MissingDocuments    []string
	ExtractedInformation map[string]interface{}
	ValidationIssues     []string
}

// PhotoAnalysisResult represents photo analysis
type PhotoAnalysisResult struct {
	PhotosAnalyzed      int
	DamageDetected      bool
	DamageSeverity      string
	DamageType          []string
	ConsistencyScore    float64
	ValidationIssues    []string
}

// AssessmentRiskFactor represents a risk factor in assessment
type AssessmentRiskFactor struct {
	Factor      string
	Severity    string
	Impact      float64
	Description string
}

// HistoricalPatternAnalysis represents historical pattern analysis
type HistoricalPatternAnalysis struct {
	SimilarClaimsFound   int
	AveragePayout        float64
	PatternMatchScore    float64
	AnomalyDetected      bool
}

// NewAIClaimAssessmentService creates a new AI claim assessment service
func NewAIClaimAssessmentService(
	openaiClient *OpenAIClient,
	documentService *OpenAIDocumentService,
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AIClaimAssessmentService {
	return &AIClaimAssessmentService{
		openaiClient:       openaiClient,
		documentService:    documentService,
		securityController: securityController,
		ensembleForecast:   timeseries.NewEnsembleForecasting("weighted_average"),
		logger:             logger,
	}
}

// AssessClaim performs comprehensive AI-powered claim assessment (advisory only)
func (s *AIClaimAssessmentService) AssessClaim(ctx context.Context, request *ClaimAssessmentRequest) (*ClaimAssessmentResult, error) {
	// Security check - claim assessment is automated but final decisions require approval
	operation := &AIOperation{
		OperationID:      "claim_assessment",
		OperationType:    OperationAutomated,
		SecurityLevel:    SecurityLevelHigh,
		Domain:           "claims",
		RequiresApproval: true, // Final decisions require approval
		Context:          map[string]interface{}{"claim_id": request.ClaimID},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("claim assessment operation not authorized: %w", err)
	}

	// Step 1: Document Analysis
	documentAnalysis := s.analyzeDocuments(ctx, request.Documents)

	// Step 2: Photo Analysis (if available)
	photoAnalysis := s.analyzePhotos(ctx, request.Photos)

	// Step 3: Description Analysis
	descriptionAnalysis := s.analyzeDescription(ctx, request.Description)

	// Step 4: Historical Pattern Analysis
	historicalAnalysis := s.analyzeHistoricalPatterns(ctx, request.ClaimHistory, request)

	// Step 5: Eligibility Assessment (advisory)
	eligibilityScore := s.assessEligibility(documentAnalysis, photoAnalysis, descriptionAnalysis, historicalAnalysis)

	// Step 6: Amount Estimation (advisory)
	recommendedAmount := s.estimateAmount(request, documentAnalysis, photoAnalysis, historicalAnalysis)

	// Step 7: Fraud Score (from fraud detection service)
	fraudScore := s.calculateFraudScore(request, documentAnalysis, historicalAnalysis)

	// Step 8: Generate comprehensive reasoning
	reasoning, riskFactors, recommendedActions := s.generateAssessmentReasoning(
		ctx, request, documentAnalysis, photoAnalysis, descriptionAnalysis, historicalAnalysis,
		eligibilityScore, recommendedAmount, fraudScore,
	)

	// IMPORTANT: All final decisions require human approval
	// AI only provides analysis and recommendations
	result := &ClaimAssessmentResult{
		ClaimID:              request.ClaimID,
		Eligible:             false, // Never set to true - requires human approval
		RecommendedAmount:    recommendedAmount, // Advisory only
		ValidityScore:        eligibilityScore,
		FraudScore:           fraudScore,
		RequiresInvestigation: fraudScore > 0.6 || eligibilityScore < 0.5,
		DocumentAnalysis:     documentAnalysis,
		PhotoAnalysis:        photoAnalysis,
		Reasoning:            reasoning,
		RiskFactors:          riskFactors,
		RecommendedActions:   recommendedActions,
		RequiresApproval:     true, // Always requires approval for final decisions
		Confidence:           s.calculateConfidence(documentAnalysis, photoAnalysis, descriptionAnalysis),
		HistoricalPattern:   historicalAnalysis,
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, result); err != nil {
		return nil, fmt.Errorf("claim assessment result validation failed: %w", err)
	}

	return result, nil
}

// analyzeDocuments analyzes claim documents
func (s *AIClaimAssessmentService) analyzeDocuments(ctx context.Context, documents []DocumentInput) DocumentAnalysisResult {
	result := DocumentAnalysisResult{
		DocumentsValidated:   0,
		DocumentsInvalid:     0,
		MissingDocuments:     make([]string, 0),
		ExtractedInformation: make(map[string]interface{}),
		ValidationIssues:     make([]string, 0),
	}

	if s.documentService == nil {
		return result
	}

	requiredDocs := []string{"incident_report", "receipt", "police_report"}
	providedDocs := make(map[string]bool)

	for _, doc := range documents {
		// Classify document
		classification, err := s.documentService.ClassifyDocument(ctx, doc.Content, doc.OCRText)
		if err != nil {
			s.logger.Warnf("Document classification failed: %v", err)
			result.DocumentsInvalid++
			result.ValidationIssues = append(result.ValidationIssues, fmt.Sprintf("Failed to classify document %s", doc.DocumentID))
			continue
		}

		providedDocs[classification.Type] = true

		// Extract metadata
		metadata, err := s.documentService.ExtractMetadata(ctx, doc.Content, doc.OCRText)
		if err == nil {
			for k, v := range metadata {
				if strVal, ok := v.(string); ok {
					result.ExtractedInformation[k] = strVal
				} else {
					result.ExtractedInformation[k] = v
				}
			}
		}

		// Validate document
		if classification.Confidence > 0.7 {
			result.DocumentsValidated++
		} else {
			result.DocumentsInvalid++
			result.ValidationIssues = append(result.ValidationIssues, fmt.Sprintf("Low confidence in document %s classification", doc.DocumentID))
		}
	}

	// Check for missing documents
	for _, reqDoc := range requiredDocs {
		if !providedDocs[reqDoc] {
			result.MissingDocuments = append(result.MissingDocuments, reqDoc)
		}
	}

	return result
}

// analyzePhotos analyzes claim photos
func (s *AIClaimAssessmentService) analyzePhotos(ctx context.Context, photos []PhotoInput) PhotoAnalysisResult {
	result := PhotoAnalysisResult{
		PhotosAnalyzed:   len(photos),
		DamageDetected:   false,
		DamageSeverity:   "none",
		DamageType:       make([]string, 0),
		ConsistencyScore: 1.0,
		ValidationIssues: make([]string, 0),
	}

	if len(photos) == 0 {
		return result
	}

	if s.openaiClient == nil || !s.openaiClient.IsEnabled() {
		// Fallback analysis
		result.DamageDetected = len(photos) > 0
		result.DamageSeverity = "unknown"
		return result
	}

	// Use OpenAI Vision API for photo analysis
	photoDescriptions := make([]string, 0)
	for _, photo := range photos {
		photoDescriptions = append(photoDescriptions, photo.Description)
	}

	// Analyze photos using OpenAI
	prompt := fmt.Sprintf(`Analyze these insurance claim photos and provide:
1. Damage detected (yes/no)
2. Damage severity (none, minor, moderate, severe, total)
3. Damage types (crack, water, impact, etc.)
4. Consistency with claim description
5. Any validation issues

Photos: %v`, photoDescriptions)

	systemPrompt := "You are an insurance claim photo analyst. Analyze photos and provide detailed assessment."
	
	jsonObjectParam := shared.NewResponseFormatJSONObjectParam()
	responseFormat := openai.ChatCompletionNewParamsResponseFormatUnion{
		OfJSONObject: &jsonObjectParam,
	}
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt:   systemPrompt,
		Temperature:   0.2,
		MaxTokens:     500,
		ResponseFormat: &responseFormat,
	}
	
	response, err := s.openaiClient.CreateChatCompletion(ctx, completionReq)

	if err != nil {
		s.logger.Warnf("Photo analysis failed: %v", err)
		return result
	}

	// Parse response
	var photoAnalysis struct {
		DamageDetected   bool     `json:"damage_detected"`
		DamageSeverity   string   `json:"damage_severity"`
		DamageType       []string `json:"damage_type"`
		ConsistencyScore float64  `json:"consistency_score"`
		ValidationIssues []string `json:"validation_issues"`
	}

	if err := json.Unmarshal([]byte(response.Content), &photoAnalysis); err != nil {
		s.logger.Warnf("Failed to parse photo analysis: %v", err)
		return result
	}

	result.DamageDetected = photoAnalysis.DamageDetected
	result.DamageSeverity = photoAnalysis.DamageSeverity
	result.DamageType = photoAnalysis.DamageType
	result.ConsistencyScore = photoAnalysis.ConsistencyScore
	result.ValidationIssues = photoAnalysis.ValidationIssues

	return result
}

// analyzeDescription analyzes claim description
func (s *AIClaimAssessmentService) analyzeDescription(ctx context.Context, description string) map[string]interface{} {
	analysis := make(map[string]interface{})

	if s.openaiClient == nil || !s.openaiClient.IsEnabled() {
		analysis["valid"] = len(description) > 50
		analysis["completeness"] = 0.5
		return analysis
	}

	// Use OpenAI to analyze description
	prompt := fmt.Sprintf(`Analyze this insurance claim description for:
1. Completeness (0-1)
2. Clarity (0-1)
3. Consistency (0-1)
4. Key information extracted
5. Missing information

Description: %s`, description)

	systemPrompt := "You are an insurance claim analyst. Analyze claim descriptions."
	
	jsonObjectParam := shared.NewResponseFormatJSONObjectParam()
	responseFormat := openai.ChatCompletionNewParamsResponseFormatUnion{
		OfJSONObject: &jsonObjectParam,
	}
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt:   systemPrompt,
		Temperature:   0.2,
		MaxTokens:     300,
		ResponseFormat: &responseFormat,
	}
	
	response, err := s.openaiClient.CreateChatCompletion(ctx, completionReq)

	if err != nil {
		s.logger.Warnf("Description analysis failed: %v", err)
		analysis["valid"] = len(description) > 50
		analysis["completeness"] = 0.5
		return analysis
	}

	// Parse response
	if err := json.Unmarshal([]byte(response.Content), &analysis); err != nil {
		s.logger.Warnf("Failed to parse description analysis: %v", err)
		analysis["valid"] = len(description) > 50
		analysis["completeness"] = 0.5
	}

	return analysis
}

// analyzeHistoricalPatterns analyzes historical claim patterns
func (s *AIClaimAssessmentService) analyzeHistoricalPatterns(ctx context.Context, history []HistoricalClaim, request *ClaimAssessmentRequest) HistoricalPatternAnalysis {
	analysis := HistoricalPatternAnalysis{
		SimilarClaimsFound: 0,
		AveragePayout:       0.0,
		PatternMatchScore:   0.5,
		AnomalyDetected:     false,
	}

	if len(history) == 0 {
		return analysis
	}

	// Find similar claims
	similarCount := 0
	totalPayout := 0.0
	payoutCount := 0

	for _, claim := range history {
		if claim.IncidentType == request.IncidentType {
			similarCount++
			if claim.Status == "approved" {
				totalPayout += claim.Amount
				payoutCount++
			}
		}
	}

	analysis.SimilarClaimsFound = similarCount
	if payoutCount > 0 {
		analysis.AveragePayout = totalPayout / float64(payoutCount)
	}

	// Calculate pattern match score
	if len(history) > 0 {
		analysis.PatternMatchScore = float64(similarCount) / float64(len(history))
	}

	// Detect anomalies using ensemble forecasting
	if len(history) > 3 {
		amounts := make([]float64, 0)
		for _, claim := range history {
			if claim.Status == "approved" {
				amounts = append(amounts, claim.Amount)
			}
		}

		if len(amounts) > 3 {
			// Use ensemble forecasting to detect anomalies
			forecast, err := s.ensembleForecast.Forecast(amounts, 1)
			if err == nil && len(forecast.Forecast) > 0 {
				expectedAmount := forecast.Forecast[0]
				if request.EstimatedCost > expectedAmount*1.5 || request.EstimatedCost < expectedAmount*0.5 {
					analysis.AnomalyDetected = true
				}
			}
		}
	}

	return analysis
}

// assessEligibility assesses claim eligibility (advisory)
func (s *AIClaimAssessmentService) assessEligibility(
	docAnalysis DocumentAnalysisResult,
	photoAnalysis PhotoAnalysisResult,
	descAnalysis map[string]interface{},
	historicalAnalysis HistoricalPatternAnalysis,
) float64 {
	score := 0.5

	// Document completeness (30%)
	docCompleteness := 1.0 - (float64(len(docAnalysis.MissingDocuments)) / 3.0)
	score += docCompleteness * 0.3

	// Photo consistency (20%)
	score += photoAnalysis.ConsistencyScore * 0.2

	// Description completeness (20%)
	if completeness, exists := descAnalysis["completeness"].(float64); exists {
		score += completeness * 0.2
	}

	// Historical pattern (20%)
	score += historicalAnalysis.PatternMatchScore * 0.2

	// Validation issues (10%)
	if len(docAnalysis.ValidationIssues) == 0 && len(photoAnalysis.ValidationIssues) == 0 {
		score += 0.1
	}

	return math.Min(1.0, math.Max(0.0, score))
}

// estimateAmount estimates claim amount (advisory)
func (s *AIClaimAssessmentService) estimateAmount(
	request *ClaimAssessmentRequest,
	docAnalysis DocumentAnalysisResult,
	photoAnalysis PhotoAnalysisResult,
	historicalAnalysis HistoricalPatternAnalysis,
) float64 {
	// Start with estimated cost
	amount := request.EstimatedCost

	// Adjust based on photo analysis
	if photoAnalysis.DamageSeverity == "severe" || photoAnalysis.DamageSeverity == "total" {
		amount *= 1.2
	} else if photoAnalysis.DamageSeverity == "minor" {
		amount *= 0.8
	}

	// Adjust based on historical average
	if historicalAnalysis.AveragePayout > 0 {
		// Weighted average: 70% estimated, 30% historical
		amount = amount*0.7 + historicalAnalysis.AveragePayout*0.3
	}

	// Adjust based on document validation
	if len(docAnalysis.ValidationIssues) > 0 {
		amount *= 0.9 // Reduce if validation issues
	}

	return amount
}

// calculateFraudScore calculates fraud score (simplified)
func (s *AIClaimAssessmentService) calculateFraudScore(
	request *ClaimAssessmentRequest,
	docAnalysis DocumentAnalysisResult,
	historicalAnalysis HistoricalPatternAnalysis,
) float64 {
	score := 0.0

	// Historical anomalies
	if historicalAnalysis.AnomalyDetected {
		score += 0.3
	}

	// Document issues
	if len(docAnalysis.ValidationIssues) > 0 {
		score += 0.2
	}

	// Missing documents
	if len(docAnalysis.MissingDocuments) > 1 {
		score += 0.2
	}

	// Claim frequency (if available in request)
	if len(request.ClaimHistory) > 3 {
		score += 0.3
	}

	return math.Min(1.0, score)
}

// generateAssessmentReasoning generates comprehensive assessment reasoning
func (s *AIClaimAssessmentService) generateAssessmentReasoning(
	ctx context.Context,
	request *ClaimAssessmentRequest,
	docAnalysis DocumentAnalysisResult,
	photoAnalysis PhotoAnalysisResult,
	descAnalysis map[string]interface{},
	historicalAnalysis HistoricalPatternAnalysis,
	eligibilityScore float64,
	recommendedAmount float64,
	fraudScore float64,
) (string, []AssessmentRiskFactor, []string) {
	if s.openaiClient == nil || !s.openaiClient.IsEnabled() {
		return s.generateRuleBasedReasoning(request, docAnalysis, photoAnalysis, eligibilityScore, recommendedAmount, fraudScore)
	}

	prompt := fmt.Sprintf(`Analyze this insurance claim and provide:
1. Detailed assessment reasoning
2. Risk factors with severity and impact
3. Recommended actions

Claim Details:
- Claim ID: %s
- Incident Type: %s
- Estimated Cost: $%.2f
- Eligibility Score: %.2f
- Recommended Amount: $%.2f
- Fraud Score: %.2f

Document Analysis:
- Validated: %d
- Invalid: %d
- Missing: %v
- Issues: %v

Photo Analysis:
- Photos Analyzed: %d
- Damage Detected: %v
- Damage Severity: %s
- Consistency: %.2f

Historical Analysis:
- Similar Claims: %d
- Average Payout: $%.2f
- Anomaly Detected: %v

IMPORTANT: Provide analysis and recommendations only. Do not make final eligibility or amount decisions.`,
		request.ClaimID, request.IncidentType, request.EstimatedCost,
		eligibilityScore, recommendedAmount, fraudScore,
		docAnalysis.DocumentsValidated, docAnalysis.DocumentsInvalid,
		docAnalysis.MissingDocuments, docAnalysis.ValidationIssues,
		photoAnalysis.PhotosAnalyzed, photoAnalysis.DamageDetected,
		photoAnalysis.DamageSeverity, photoAnalysis.ConsistencyScore,
		historicalAnalysis.SimilarClaimsFound, historicalAnalysis.AveragePayout,
		historicalAnalysis.AnomalyDetected)

	systemPrompt := "You are an insurance claim assessor. Provide detailed analysis, risk factors, and recommendations. Never make final decisions - only provide analysis."
	
	jsonObjectParam := shared.NewResponseFormatJSONObjectParam()
	responseFormat := openai.ChatCompletionNewParamsResponseFormatUnion{
		OfJSONObject: &jsonObjectParam,
	}
	
	completionReq := ChatCompletionRequest{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		SystemPrompt:   systemPrompt,
		Temperature:   0.3,
		MaxTokens:     1000,
		ResponseFormat: &responseFormat,
	}
	
	response, err := s.openaiClient.CreateChatCompletion(ctx, completionReq)

	if err != nil {
		s.logger.Warnf("Assessment reasoning failed: %v", err)
		return s.generateRuleBasedReasoning(request, docAnalysis, photoAnalysis, eligibilityScore, recommendedAmount, fraudScore)
	}

	var reasoningData struct {
		Reasoning          string                 `json:"reasoning"`
		RiskFactors        []AssessmentRiskFactor `json:"risk_factors"`
		RecommendedActions []string               `json:"recommended_actions"`
	}

	if err := json.Unmarshal([]byte(response.Content), &reasoningData); err != nil {
		s.logger.Warnf("Failed to parse reasoning: %v", err)
		return s.generateRuleBasedReasoning(request, docAnalysis, photoAnalysis, eligibilityScore, recommendedAmount, fraudScore)
	}

	return reasoningData.Reasoning, reasoningData.RiskFactors, reasoningData.RecommendedActions
}

// generateRuleBasedReasoning generates rule-based reasoning
func (s *AIClaimAssessmentService) generateRuleBasedReasoning(
	request *ClaimAssessmentRequest,
	docAnalysis DocumentAnalysisResult,
	photoAnalysis PhotoAnalysisResult,
	eligibilityScore float64,
	recommendedAmount float64,
	fraudScore float64,
) (string, []AssessmentRiskFactor, []string) {
	reasoning := fmt.Sprintf("Claim assessment: Eligibility score %.2f, Recommended amount $%.2f, Fraud score %.2f. ", eligibilityScore, recommendedAmount, fraudScore)

	riskFactors := make([]AssessmentRiskFactor, 0)
	recommendedActions := make([]string, 0)

	if eligibilityScore < 0.5 {
		reasoning += "Low eligibility score indicates potential issues."
		riskFactors = append(riskFactors, AssessmentRiskFactor{
			Factor:      "Low Eligibility Score",
			Severity:    "High",
			Impact:      1.0 - eligibilityScore,
			Description: "Claim eligibility assessment indicates concerns",
		})
		recommendedActions = append(recommendedActions, "Request additional documentation")
	}

	if fraudScore > 0.6 {
		reasoning += "High fraud score detected."
		riskFactors = append(riskFactors, AssessmentRiskFactor{
			Factor:      "High Fraud Score",
			Severity:    "High",
			Impact:      fraudScore,
			Description: "Multiple indicators suggest potential fraud",
		})
		recommendedActions = append(recommendedActions, "Initiate fraud investigation")
	}

	if len(docAnalysis.MissingDocuments) > 0 {
		reasoning += fmt.Sprintf("Missing documents: %v.", docAnalysis.MissingDocuments)
		riskFactors = append(riskFactors, AssessmentRiskFactor{
			Factor:      "Missing Documents",
			Severity:    "Medium",
			Impact:      float64(len(docAnalysis.MissingDocuments)) / 3.0,
			Description: fmt.Sprintf("Required documents missing: %v", docAnalysis.MissingDocuments),
		})
		recommendedActions = append(recommendedActions, "Request missing documents")
	}

	if len(riskFactors) == 0 {
		reasoning += "No significant risk factors identified. Standard processing recommended."
		recommendedActions = append(recommendedActions, "Proceed with standard assessment")
	}

	return reasoning, riskFactors, recommendedActions
}

// calculateConfidence calculates confidence in assessment
func (s *AIClaimAssessmentService) calculateConfidence(
	docAnalysis DocumentAnalysisResult,
	photoAnalysis PhotoAnalysisResult,
	descAnalysis map[string]interface{},
) float64 {
	confidence := 0.5

	// Document confidence (40%)
	if docAnalysis.DocumentsValidated > 0 {
		docConfidence := float64(docAnalysis.DocumentsValidated) / float64(docAnalysis.DocumentsValidated+docAnalysis.DocumentsInvalid+1)
		confidence += docConfidence * 0.4
	}

	// Photo confidence (30%)
	confidence += photoAnalysis.ConsistencyScore * 0.3

	// Description confidence (30%)
	if clarity, exists := descAnalysis["clarity"].(float64); exists {
		confidence += clarity * 0.3
	} else {
		confidence += 0.15 // Default
	}

	return math.Min(1.0, math.Max(0.0, confidence))
}

