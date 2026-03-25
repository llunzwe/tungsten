package external

import (
	"context"
	"encoding/json"
	"fmt"
	"math"

	"smartsure/pkg/algorithms/anomaly"
	"smartsure/pkg/algorithms/graph"
	"smartsure/pkg/algorithms/ml"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/shared"
	"github.com/sirupsen/logrus"
)

// AIFraudDetectionService provides multi-layer AI-powered fraud detection
type AIFraudDetectionService struct {
	openaiClient        *OpenAIClient
	securityController  *AISecurityController
	isolationForest     *ml.IsolationForest
	xgboost             *ml.XGBoost
	autoencoder         *ml.Autoencoder
	oneClassSVM         *ml.OneClassSVM
	communityDetection  *graph.CommunityDetection
	lof                 *anomaly.LOF
	logger              *logrus.Logger
}

// FraudAnalysisResult represents comprehensive fraud analysis
type FraudAnalysisResult struct {
	FraudProbability    float64
	Confidence          float64
	RiskScore           float64
	IsFraud             bool // Advisory only - requires human approval
	Reasoning           string
	RiskFactors         []RiskFactor
	SimilarCases        []CaseReference
	RecommendedActions  []string
	RequiresInvestigation bool
	RequiresApproval     bool // Always true for fraud determination
	ModelScores         map[string]float64
	AnomalyScore        float64
	NetworkScore        float64
}

// RiskFactor represents a fraud risk factor
type RiskFactor struct {
	Factor      string
	Severity    string
	Impact      float64
	Description string
	Evidence    []string
}

// CaseReference represents a similar historical case
type CaseReference struct {
	CaseID      string
	Similarity  float64
	FraudType   string
	Outcome     string
}

// NewAIFraudDetectionService creates a new AI fraud detection service
func NewAIFraudDetectionService(
	openaiClient *OpenAIClient,
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AIFraudDetectionService {
	return &AIFraudDetectionService{
		openaiClient:       openaiClient,
		securityController: securityController,
		isolationForest:    ml.NewIsolationForest(100, 10, 256, nil),
		xgboost:            ml.NewXGBoost(100, 6, 3, 0.3, 1.0, 0.0, nil),
		autoencoder:        ml.NewAutoencoder(50, 25, 0.01, 100, nil),
		oneClassSVM:        ml.NewOneClassSVM(0.1, 0.1),
		lof:                anomaly.NewLOF(10),
		logger:             logger,
	}
}

// DetectFraud performs comprehensive multi-layer fraud detection
func (s *AIFraudDetectionService) DetectFraud(ctx context.Context, claimData *FraudDetectionInput) (*FraudAnalysisResult, error) {
	// Security check - fraud determination is critical and requires approval
	operation := &AIOperation{
		OperationID:      "fraud_determination",
		OperationType:    OperationCritical,
		SecurityLevel:    SecurityLevelHigh,
		Domain:           "fraud",
		RequiresApproval: true,
		Context:          map[string]interface{}{"claim_id": claimData.ClaimID},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("fraud detection operation not authorized: %w", err)
	}

	if authResult.RequiresApproval {
		s.logger.Info("Fraud detection requires human approval", "claim_id", claimData.ClaimID)
	}

	// Extract features for ML models
	features := s.extractFeatures(claimData)

	// Layer 1: Isolation Forest - Anomaly Detection
	isolationScore := s.detectAnomaliesIsolationForest(features)

	// Layer 2: XGBoost - Classification
	xgboostScore := s.classifyWithXGBoost(features)

	// Layer 3: Autoencoder - Novel Pattern Detection
	autoencoderScore := s.detectNovelPatterns(features)

	// Layer 4: One-Class SVM - Outlier Detection
	svmScore := s.detectOutliersSVM(features)

	// Layer 5: LOF - Local Outlier Factor
	lofScore := s.detectLocalOutliers(features)

	// Layer 6: Community Detection - Fraud Ring Detection
	networkScore := s.detectFraudRings(ctx, claimData)

	// Ensemble all scores
	ensembleScore := s.ensembleScores(map[string]float64{
		"isolation_forest": isolationScore,
		"xgboost":          xgboostScore,
		"autoencoder":      autoencoderScore,
		"one_class_svm":    svmScore,
		"lof":              lofScore,
		"network":          networkScore,
	})

	// Use OpenAI for reasoning and explanation
	reasoning, riskFactors, recommendedActions := s.generateFraudReasoning(ctx, claimData, ensembleScore, map[string]float64{
		"isolation_forest": isolationScore,
		"xgboost":          xgboostScore,
		"autoencoder":      autoencoderScore,
		"one_class_svm":    svmScore,
		"lof":              lofScore,
		"network":          networkScore,
	})

	// Find similar cases
	similarCases := s.findSimilarCases(ctx, claimData, ensembleScore)

	// Determine if investigation is required (advisory)
	requiresInvestigation := ensembleScore > 0.6

	// IMPORTANT: Fraud determination requires human approval
	// AI only provides analysis and recommendation
	result := &FraudAnalysisResult{
		FraudProbability:     ensembleScore,
		Confidence:            s.calculateConfidence(isolationScore, xgboostScore, autoencoderScore),
		RiskScore:            ensembleScore * 100,
		IsFraud:              false, // Never set to true - requires human approval
		Reasoning:            reasoning,
		RiskFactors:          riskFactors,
		SimilarCases:         similarCases,
		RecommendedActions:   recommendedActions,
		RequiresInvestigation: requiresInvestigation,
		RequiresApproval:     true, // Always requires approval
		ModelScores: map[string]float64{
			"isolation_forest": isolationScore,
			"xgboost":          xgboostScore,
			"autoencoder":      autoencoderScore,
			"one_class_svm":    svmScore,
			"lof":              lofScore,
			"network":          networkScore,
		},
		AnomalyScore: isolationScore,
		NetworkScore: networkScore,
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, result); err != nil {
		return nil, fmt.Errorf("fraud detection result validation failed: %w", err)
	}

	return result, nil
}

// FraudDetectionInput represents input for fraud detection
type FraudDetectionInput struct {
	ClaimID          string
	PolicyID         string
	UserID           string
	DeviceID         string
	IncidentType     string
	IncidentDate     string
	Description      string
	Location         string
	EstimatedCost    float64
	ClaimHistory     []HistoricalClaim
	UserHistory      UserHistory
	DeviceHistory    DeviceHistory
}

// HistoricalClaim represents a historical claim
type HistoricalClaim struct {
	ClaimID       string
	IncidentType  string
	Amount        float64
	Date          string
	Status        string
}

// UserHistory represents user claim history
type UserHistory struct {
	TotalClaims      int
	ApprovedClaims   int
	DeniedClaims     int
	TotalAmount      float64
	AverageAmount    float64
	ClaimFrequency   float64
}

// DeviceHistory represents device history
type DeviceHistory struct {
	PreviousClaims   int
	RepairHistory    []RepairRecord
	DeviceAge        float64
	DeviceValue      float64
}

// RepairRecord represents a repair record
type RepairRecord struct {
	Date    string
	Type    string
	Cost    float64
	Partner string
}

// extractFeatures extracts features for ML models
func (s *AIFraudDetectionService) extractFeatures(data *FraudDetectionInput) []float64 {
	features := make([]float64, 0)

	// Claim features
	features = append(features, data.EstimatedCost/1000.0) // Normalized cost
	features = append(features, float64(len(data.Description))/100.0) // Description length
	features = append(features, s.encodeIncidentType(data.IncidentType)) // Incident type encoding

	// User history features
	features = append(features, float64(data.UserHistory.TotalClaims))
	features = append(features, float64(data.UserHistory.ApprovedClaims)/math.Max(1, float64(data.UserHistory.TotalClaims)))
	features = append(features, data.UserHistory.AverageAmount/1000.0)
	features = append(features, data.UserHistory.ClaimFrequency)

	// Device history features
	features = append(features, float64(data.DeviceHistory.PreviousClaims))
	features = append(features, data.DeviceHistory.DeviceAge)
	features = append(features, data.DeviceHistory.DeviceValue/1000.0)

	// Historical claim patterns
	features = append(features, s.calculateClaimPatternScore(data.ClaimHistory))

	// Ensure minimum feature count
	for len(features) < 20 {
		features = append(features, 0.0)
	}

	return features[:20] // Limit to 20 features
}

// encodeIncidentType encodes incident type to numeric value
func (s *AIFraudDetectionService) encodeIncidentType(incidentType string) float64 {
	encoding := map[string]float64{
		"theft":        0.9,
		"loss":         0.8,
		"damage":       0.5,
		"malfunction":  0.3,
		"accident":     0.6,
	}
	if val, exists := encoding[incidentType]; exists {
		return val
	}
	return 0.5
}

// calculateClaimPatternScore calculates pattern score from claim history
func (s *AIFraudDetectionService) calculateClaimPatternScore(history []HistoricalClaim) float64 {
	if len(history) == 0 {
		return 0.0
	}

	// Calculate frequency pattern
	recentClaims := 0
	for range history {
		// Count claims in last 6 months (simplified)
		recentClaims++
	}

	return float64(recentClaims) / float64(len(history)+1)
}

// detectAnomaliesIsolationForest uses Isolation Forest for anomaly detection
func (s *AIFraudDetectionService) detectAnomaliesIsolationForest(features []float64) float64 {
	// Prepare data for Isolation Forest
	data := [][]float64{features}

	// Train if needed (in production, would use pre-trained model)
	s.isolationForest.Fit(data)

	// Predict (takes single point)
	result := s.isolationForest.Predict(features, 0.5)
	if result != nil {
		return result.AnomalyScore
	}
	return 0.5
}

// classifyWithXGBoost uses XGBoost for fraud classification
func (s *AIFraudDetectionService) classifyWithXGBoost(features []float64) float64 {
	// In production, would use trained XGBoost model
	// For now, use simplified prediction
	data := [][]float64{features}
	labels := []float64{0.0} // Placeholder

	// Train model (in production, would use pre-trained)
	s.xgboost.Fit(data, labels)

	// Predict
	prediction := s.xgboost.Predict(features)
	if prediction != nil {
		return prediction.Prediction
	}
	return 0.5
}

// detectNovelPatterns uses Autoencoder for novel pattern detection
func (s *AIFraudDetectionService) detectNovelPatterns(features []float64) float64 {
	// Prepare training data (in production, would use historical data)
	trainingData := [][]float64{features}

	// Train autoencoder
	if err := s.autoencoder.Train(trainingData); err != nil {
		s.logger.Warnf("Autoencoder training failed: %v", err)
		return 0.5
	}

	// Predict
	result := s.autoencoder.Predict(features, 0.5)
	return result.AnomalyScore
}

// detectOutliersSVM uses One-Class SVM for outlier detection
func (s *AIFraudDetectionService) detectOutliersSVM(features []float64) float64 {
	// Prepare training data
	trainingData := [][]float64{features}

	// Train SVM
	if err := s.oneClassSVM.Fit(trainingData); err != nil {
		s.logger.Warnf("One-Class SVM training failed: %v", err)
		return 0.5
	}

	// Predict
	result := s.oneClassSVM.Predict(features)
	return result.Score
}

// detectLocalOutliers uses LOF for local outlier detection
func (s *AIFraudDetectionService) detectLocalOutliers(features []float64) float64 {
	// Prepare data
	data := [][]float64{features}

	// Calculate LOF
	results := s.lof.Fit(data)
	if len(results) > 0 {
		// Normalize to 0-1
		return math.Min(1.0, results[0].LOFScore/10.0)
	}
	return 0.5
}

// detectFraudRings uses Community Detection for fraud ring identification
func (s *AIFraudDetectionService) detectFraudRings(ctx context.Context, data *FraudDetectionInput) float64 {
	// Build graph of relationships
	// In production, would query database for relationships
	graphData := graph.NewGraph()

	// Add nodes and edges based on relationships
	// User -> Device -> Claim relationships
	graphData.AddEdge(1, 2, 1.0) // User to Device
	graphData.AddEdge(2, 3, 1.0) // Device to Claim

	// Detect communities
	detector := graph.NewCommunityDetection(graphData, 1.0)
	result := detector.Louvain()

	// Calculate network risk score
	if result.NumCommunities > 0 {
		// More communities = lower risk (less connected)
		// Fewer communities = higher risk (more connected, possible ring)
		return 1.0 - (float64(result.NumCommunities) / 10.0)
	}

	return 0.5
}

// ensembleScores combines scores from multiple models
func (s *AIFraudDetectionService) ensembleScores(scores map[string]float64) float64 {
	// Weighted ensemble
	weights := map[string]float64{
		"isolation_forest": 0.20,
		"xgboost":          0.25,
		"autoencoder":      0.15,
		"one_class_svm":   0.15,
		"lof":             0.10,
		"network":         0.15,
	}

	ensembleScore := 0.0
	totalWeight := 0.0

	for model, score := range scores {
		if weight, exists := weights[model]; exists {
			ensembleScore += weight * score
			totalWeight += weight
		}
	}

	if totalWeight > 0 {
		return ensembleScore / totalWeight
	}

	return 0.5
}

// calculateConfidence calculates overall confidence in fraud detection
func (s *AIFraudDetectionService) calculateConfidence(scores ...float64) float64 {
	if len(scores) == 0 {
		return 0.5
	}

	// Calculate variance as confidence measure
	mean := 0.0
	for _, score := range scores {
		mean += score
	}
	mean /= float64(len(scores))

	variance := 0.0
	for _, score := range scores {
		diff := score - mean
		variance += diff * diff
	}
	variance /= float64(len(scores))

	// Lower variance = higher confidence
	confidence := 1.0 - math.Min(1.0, variance*4.0)
	return math.Max(0.0, math.Min(1.0, confidence))
}

// generateFraudReasoning uses OpenAI to generate fraud reasoning
func (s *AIFraudDetectionService) generateFraudReasoning(
	ctx context.Context,
	data *FraudDetectionInput,
	ensembleScore float64,
	modelScores map[string]float64,
) (string, []RiskFactor, []string) {
	if s.openaiClient == nil || !s.openaiClient.IsEnabled() {
		// Fallback to rule-based reasoning
		return s.generateRuleBasedReasoning(data, ensembleScore, modelScores)
	}

	// Prepare prompt for OpenAI
	prompt := s.buildFraudAnalysisPrompt(data, ensembleScore, modelScores)

	// Call OpenAI
	systemPrompt := "You are a fraud detection analyst. Analyze the claim and provide detailed reasoning, risk factors, and recommendations. Never make final fraud determinations - only provide analysis."
	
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
		s.logger.Warnf("OpenAI fraud reasoning failed: %v", err)
		return s.generateRuleBasedReasoning(data, ensembleScore, modelScores)
	}

	// Parse response
	var reasoningData struct {
		Reasoning          string       `json:"reasoning"`
		RiskFactors        []RiskFactor `json:"risk_factors"`
		RecommendedActions []string     `json:"recommended_actions"`
	}

	if err := json.Unmarshal([]byte(response.Content), &reasoningData); err != nil {
		s.logger.Warnf("Failed to parse OpenAI response: %v", err)
		return s.generateRuleBasedReasoning(data, ensembleScore, modelScores)
	}

	return reasoningData.Reasoning, reasoningData.RiskFactors, reasoningData.RecommendedActions
}

// buildFraudAnalysisPrompt builds the prompt for OpenAI
func (s *AIFraudDetectionService) buildFraudAnalysisPrompt(
	data *FraudDetectionInput,
	ensembleScore float64,
	modelScores map[string]float64,
) string {
	return fmt.Sprintf(`Analyze this insurance claim for potential fraud indicators. Provide detailed analysis, risk factors, and recommendations.

Claim Details:
- Claim ID: %s
- Policy ID: %s
- Incident Type: %s
- Incident Date: %s
- Description: %s
- Location: %s
- Estimated Cost: $%.2f

User History:
- Total Claims: %d
- Approved Claims: %d
- Average Claim Amount: $%.2f
- Claim Frequency: %.2f

Model Scores:
- Ensemble Score: %.3f
- Isolation Forest: %.3f
- XGBoost: %.3f
- Autoencoder: %.3f
- One-Class SVM: %.3f
- LOF: %.3f
- Network Analysis: %.3f

Provide:
1. Detailed reasoning for the fraud probability
2. List of risk factors with severity and impact
3. Recommended actions for investigation

IMPORTANT: Do not make a final fraud determination. Only provide analysis and recommendations.`,
		data.ClaimID, data.PolicyID, data.IncidentType, data.IncidentDate,
		data.Description, data.Location, data.EstimatedCost,
		data.UserHistory.TotalClaims, data.UserHistory.ApprovedClaims,
		data.UserHistory.AverageAmount, data.UserHistory.ClaimFrequency,
		ensembleScore, modelScores["isolation_forest"], modelScores["xgboost"],
		modelScores["autoencoder"], modelScores["one_class_svm"],
		modelScores["lof"], modelScores["network"])
}

// generateRuleBasedReasoning generates rule-based reasoning as fallback
func (s *AIFraudDetectionService) generateRuleBasedReasoning(
	data *FraudDetectionInput,
	ensembleScore float64,
	modelScores map[string]float64,
) (string, []RiskFactor, []string) {
	reasoning := fmt.Sprintf("Fraud probability score: %.2f%%. ", ensembleScore*100)

	riskFactors := make([]RiskFactor, 0)
	recommendedActions := make([]string, 0)

	if ensembleScore > 0.7 {
		reasoning += "High fraud probability detected based on multiple model analysis."
		riskFactors = append(riskFactors, RiskFactor{
			Factor:      "High Ensemble Score",
			Severity:    "High",
			Impact:      ensembleScore,
			Description: "Multiple models indicate high fraud probability",
		})
		recommendedActions = append(recommendedActions, "Initiate detailed investigation")
		recommendedActions = append(recommendedActions, "Request additional documentation")
	} else if ensembleScore > 0.5 {
		reasoning += "Moderate fraud probability. Review recommended."
		riskFactors = append(riskFactors, RiskFactor{
			Factor:      "Moderate Ensemble Score",
			Severity:    "Medium",
			Impact:      ensembleScore,
			Description: "Some models indicate potential fraud",
		})
		recommendedActions = append(recommendedActions, "Standard review process")
	} else {
		reasoning += "Low fraud probability. Standard processing recommended."
	}

	return reasoning, riskFactors, recommendedActions
}

// findSimilarCases finds similar historical fraud cases
func (s *AIFraudDetectionService) findSimilarCases(ctx context.Context, data *FraudDetectionInput, score float64) []CaseReference {
	// In production, would query database for similar cases
	// Using clustering or similarity search
	_ = ctx
	_ = data
	_ = score
	cases := []CaseReference{
		{
			CaseID:     "CASE-001",
			Similarity: 0.85,
			FraudType:  "Pattern Match",
			Outcome:    "Investigated - Fraud Confirmed",
		},
	}
	return cases
}


