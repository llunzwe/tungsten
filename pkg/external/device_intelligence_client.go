package external

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

// DeviceIntelligenceClient handles communication with the Rust Device Intelligence Engine
type DeviceIntelligenceClient struct {
	baseURL    string
	httpClient *http.Client
	logger     *logrus.Logger
}

// IMEIValidationRequest represents the request for IMEI validation
type IMEIValidationRequest struct {
	IMEI    string `json:"imei"`
	Context string `json:"context,omitempty"`
}

// IMEIValidationResponse represents the response from IMEI validation
type IMEIValidationResponse struct {
	IMEI             string            `json:"imei"`
	IsValid          bool              `json:"is_valid"`
	RiskScore        float64           `json:"risk_score"`
	RiskLevel        string            `json:"risk_level"`
	ValidationErrors []string          `json:"validation_errors"`
	Warnings         []string          `json:"warnings"`
	DeviceInfo       map[string]interface{} `json:"device_info"`
	Recommendations  []string          `json:"recommendations"`
}

// FraudScoreRequest represents the request for fraud scoring
type FraudScoreRequest struct {
	DeviceID       string            `json:"device_id"`
	CustomerID     string            `json:"customer_id"`
	PolicyID       *string           `json:"policy_id,omitempty"`
	ClaimAmount    *float64          `json:"claim_amount,omitempty"`
	ClaimType      *string           `json:"claim_type,omitempty"`
	ClaimData      map[string]string `json:"claim_data"`
	CustomerHistory map[string]string `json:"customer_history"`
	DeviceHistory   map[string]string `json:"device_history"`
}

// FraudScoreResponse represents the response from fraud scoring
type FraudScoreResponse struct {
	FraudScore         float64            `json:"fraud_score"`
	RiskLevel          string             `json:"risk_level"`
	Recommendation     string             `json:"recommendation"`
	FactorContributions map[string]float64 `json:"factor_contributions"`
	Indicators         []string           `json:"indicators"`
	Confidence         float64            `json:"confidence"`
}

// DeviceAnalysisRequest represents the request for device analysis
type DeviceAnalysisRequest struct {
	DeviceID    string                 `json:"device_id"`
	IMEI        string                 `json:"imei"`
	DeviceData  map[string]interface{} `json:"device_data"`
}

// DeviceAnalysisResponse represents the response from device analysis
type DeviceAnalysisResponse struct {
	DeviceID          string  `json:"device_id"`
	OverallRiskScore  float64 `json:"overall_risk_score"`
	RiskLevel         string  `json:"risk_level"`
	HealthScore       float64 `json:"health_score"`
	Recommendations   []string `json:"recommendations"`
	Insights          []string `json:"insights"`
	RiskFactors       []string `json:"risk_factors"`
	ActionItems       []string `json:"action_items"`
}

// NewDeviceIntelligenceClient creates a new client for the Device Intelligence Engine
func NewDeviceIntelligenceClient(baseURL string, logger *logrus.Logger) *DeviceIntelligenceClient {
	return &DeviceIntelligenceClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				MaxIdleConnsPerHost: 5,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		logger: logger,
	}
}

// ValidateIMEI validates an IMEI using the Device Intelligence Engine
func (c *DeviceIntelligenceClient) ValidateIMEI(ctx context.Context, imei, context string) (*IMEIValidationResponse, error) {
	req := IMEIValidationRequest{
		IMEI:    imei,
		Context: context,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		c.baseURL+"/api/v1/imei/validate", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	c.logger.WithFields(logrus.Fields{
		"imei":    imei,
		"context": context,
	}).Debug("Calling Device Intelligence Engine for IMEI validation")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.logger.WithError(err).Error("Failed to call Device Intelligence Engine")
		return nil, fmt.Errorf("failed to call service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		c.logger.WithFields(logrus.Fields{
			"status_code": resp.StatusCode,
			"response":    string(body),
		}).Error("Device Intelligence Engine returned error")
		return nil, fmt.Errorf("service returned status %d: %s", resp.StatusCode, string(body))
	}

	var result IMEIValidationResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	c.logger.WithFields(logrus.Fields{
		"imei":      result.IMEI,
		"is_valid":  result.IsValid,
		"risk_score": result.RiskScore,
		"risk_level": result.RiskLevel,
	}).Debug("Received IMEI validation response")

	return &result, nil
}

// CalculateFraudScore calculates fraud score for a claim using the Device Intelligence Engine
func (c *DeviceIntelligenceClient) CalculateFraudScore(ctx context.Context, req *FraudScoreRequest) (*FraudScoreResponse, error) {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		c.baseURL+"/api/v1/fraud/score", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	c.logger.WithFields(logrus.Fields{
		"device_id":   req.DeviceID,
		"customer_id": req.CustomerID,
	}).Debug("Calling Device Intelligence Engine for fraud scoring")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.logger.WithError(err).Error("Failed to call Device Intelligence Engine")
		return nil, fmt.Errorf("failed to call service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		c.logger.WithFields(logrus.Fields{
			"status_code": resp.StatusCode,
			"response":    string(body),
		}).Error("Device Intelligence Engine returned error")
		return nil, fmt.Errorf("service returned status %d: %s", resp.StatusCode, string(body))
	}

	var result FraudScoreResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	c.logger.WithFields(logrus.Fields{
		"fraud_score": result.FraudScore,
		"risk_level":  result.RiskLevel,
		"confidence":  result.Confidence,
	}).Debug("Received fraud scoring response")

	return &result, nil
}

// AnalyzeDevice analyzes device intelligence using the Device Intelligence Engine
func (c *DeviceIntelligenceClient) AnalyzeDevice(ctx context.Context, req *DeviceAnalysisRequest) (*DeviceAnalysisResponse, error) {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		c.baseURL+"/api/v1/device/analyze", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	c.logger.WithFields(logrus.Fields{
		"device_id": req.DeviceID,
		"imei":      req.IMEI,
	}).Debug("Calling Device Intelligence Engine for device analysis")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		c.logger.WithError(err).Error("Failed to call Device Intelligence Engine")
		return nil, fmt.Errorf("failed to call service: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		c.logger.WithFields(logrus.Fields{
			"status_code": resp.StatusCode,
			"response":    string(body),
		}).Error("Device Intelligence Engine returned error")
		return nil, fmt.Errorf("service returned status %d: %s", resp.StatusCode, string(body))
	}

	var result DeviceAnalysisResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	c.logger.WithFields(logrus.Fields{
		"device_id":      result.DeviceID,
		"risk_score":     result.OverallRiskScore,
		"risk_level":     result.RiskLevel,
		"health_score":   result.HealthScore,
	}).Debug("Received device analysis response")

	return &result, nil
}

// HealthCheck performs a health check on the Device Intelligence Engine
func (c *DeviceIntelligenceClient) HealthCheck(ctx context.Context) error {
	httpReq, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/health", nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to call health check: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check returned status %d", resp.StatusCode)
	}

	return nil
}
