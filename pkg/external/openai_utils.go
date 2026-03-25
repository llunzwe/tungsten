package external

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// SanitizeFeatures removes PII from features before sending to OpenAI API
func SanitizeFeatures(features map[string]interface{}) map[string]interface{} {
	sanitized := make(map[string]interface{})
	
	// Allowed non-PII fields
	allowedFields := []string{
		"claim_frequency",
		"device_age_days",
		"historical_risk_score",
		"claim_amount",
		"time_since_last_claim",
		"device_grade",
		"device_condition",
		"policy_type",
		"coverage_amount",
		"incident_type",
		"claim_pattern_score",
		"behavioral_anomaly_score",
		"network_risk_score",
		"device_value",
		"purchase_date_year", // Only year, not full date
		"account_age_months",
		"kyc_status",
		"credit_score_range", // Range like "600-700", not exact score
	}
	
	// Copy allowed fields
	for _, field := range allowedFields {
		if val, ok := features[field]; ok {
			sanitized[field] = val
		}
	}
	
	// Hash any IDs that might be present
	if deviceID, ok := features["device_id"].(string); ok {
		sanitized["device_id_hash"] = hashString(deviceID)
	}
	if userID, ok := features["user_id"].(string); ok {
		sanitized["user_id_hash"] = hashString(userID)
	}
	if claimID, ok := features["claim_id"].(string); ok {
		sanitized["claim_id_hash"] = hashString(claimID)
	}
	
	return sanitized
}

// SanitizeText removes PII from text content
func SanitizeText(text string) string {
	// Remove email addresses
	emailRegex := regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	text = emailRegex.ReplaceAllString(text, "[EMAIL_REDACTED]")
	
	// Remove phone numbers
	phoneRegex := regexp.MustCompile(`(\+?\d{1,3}[-.\s]?)?\(?\d{3}\)?[-.\s]?\d{3}[-.\s]?\d{4}`)
	text = phoneRegex.ReplaceAllString(text, "[PHONE_REDACTED]")
	
	// Remove credit card numbers (basic pattern)
	ccRegex := regexp.MustCompile(`\b\d{4}[\s-]?\d{4}[\s-]?\d{4}[\s-]?\d{4}\b`)
	text = ccRegex.ReplaceAllString(text, "[CARD_REDACTED]")
	
	// Remove SSN patterns
	ssnRegex := regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`)
	text = ssnRegex.ReplaceAllString(text, "[SSN_REDACTED]")
	
	return text
}

// hashString creates a SHA256 hash of a string
func hashString(s string) string {
	hash := sha256.Sum256([]byte(s))
	return hex.EncodeToString(hash[:16]) // Use first 16 bytes for shorter hash
}

// GenerateCacheKey creates a cache key from features
func GenerateCacheKey(prefix string, features map[string]interface{}) (string, error) {
	// Sort and serialize features for consistent hashing
	data, err := json.Marshal(features)
	if err != nil {
		return "", fmt.Errorf("failed to marshal features: %w", err)
	}
	
	hash := sha256.Sum256(data)
	hashStr := hex.EncodeToString(hash[:])
	
	return fmt.Sprintf("%s:%s", prefix, hashStr), nil
}

// MaskSensitiveData masks sensitive information in logs
func MaskSensitiveData(data interface{}) interface{} {
	switch v := data.(type) {
	case map[string]interface{}:
		masked := make(map[string]interface{})
		for k, val := range v {
			if isSensitiveKey(k) {
				masked[k] = "[REDACTED]"
			} else {
				masked[k] = MaskSensitiveData(val)
			}
		}
		return masked
	case []interface{}:
		masked := make([]interface{}, len(v))
		for i, val := range v {
			masked[i] = MaskSensitiveData(val)
		}
		return masked
	case string:
		if containsSensitivePattern(v) {
			return "[REDACTED]"
		}
		return v
	default:
		return v
	}
}

// isSensitiveKey checks if a key name indicates sensitive data
func isSensitiveKey(key string) bool {
	lowerKey := strings.ToLower(key)
	sensitiveKeys := []string{
		"email", "phone", "ssn", "credit", "card", "password",
		"token", "secret", "key", "api_key", "auth",
		"name", "address", "zip", "postal",
	}
	
	for _, sk := range sensitiveKeys {
		if strings.Contains(lowerKey, sk) {
			return true
		}
	}
	return false
}

// containsSensitivePattern checks if text contains sensitive patterns
func containsSensitivePattern(text string) bool {
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`), // Email
		regexp.MustCompile(`(\+?\d{1,3}[-.\s]?)?\(?\d{3}\)?[-.\s]?\d{3}[-.\s]?\d{4}`), // Phone
		regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`), // SSN
	}
	
	for _, pattern := range patterns {
		if pattern.MatchString(text) {
			return true
		}
	}
	return false
}

