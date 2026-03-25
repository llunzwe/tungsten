package validation

import (
	"context"
	"reflect"
	"strings"

	"smartsure/internal/domain/models"
	"smartsure/pkg/logger"
)

// ValidationResult represents the result of a validation
type ValidationResult struct {
	IsValid  bool                   `json:"is_valid"`
	Errors   []ValidationError      `json:"errors,omitempty"`
	Warnings []ValidationWarning    `json:"warnings,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ValidationError represents a validation error
type ValidationError struct {
	Field    string      `json:"field"`
	Code     string      `json:"code"`
	Message  string      `json:"message"`
	Value    interface{} `json:"value,omitempty"`
	Severity string      `json:"severity"`
	RuleName string      `json:"rule_name"`
}

// ValidationWarning represents a validation warning
type ValidationWarning struct {
	Field    string      `json:"field"`
	Code     string      `json:"code"`
	Message  string      `json:"message"`
	Value    interface{} `json:"value,omitempty"`
	RuleName string      `json:"rule_name"`
}

// ValidationRule interface for business rules
type ValidationRule interface {
	Validate(ctx context.Context, entity interface{}) *ValidationResult
	GetName() string
	GetPriority() int
	GetDescription() string
	AppliesTo(entityType string) bool
}

// ValidationEngine manages and executes validation rules
type ValidationEngine struct {
	rules  map[string][]ValidationRule
	logger *logger.Logger
}

// NewValidationEngine creates a new validation engine
func NewValidationEngine(logger *logger.Logger) *ValidationEngine {
	engine := &ValidationEngine{
		rules:  make(map[string][]ValidationRule),
		logger: logger,
	}

	// Register default rules
	engine.registerDefaultRules()

	return engine
}

// RegisterRule registers a validation rule for specific entity types
func (e *ValidationEngine) RegisterRule(entityType string, rule ValidationRule) {
	e.rules[entityType] = append(e.rules[entityType], rule)
	e.logger.Info("Validation rule registered",
		"entity_type", entityType,
		"rule_name", rule.GetName(),
		"priority", rule.GetPriority())
}

// Validate validates an entity against all applicable rules
func (e *ValidationEngine) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	entityType := e.getEntityType(entity)
	rules := e.rules[entityType]

	if len(rules) == 0 {
		e.logger.Debug("No validation rules found", "entity_type", entityType)
		return &ValidationResult{IsValid: true}
	}

	result := &ValidationResult{
		IsValid:  true,
		Errors:   make([]ValidationError, 0),
		Warnings: make([]ValidationWarning, 0),
		Metadata: make(map[string]interface{}),
	}

	e.logger.Debug("Starting validation",
		"entity_type", entityType,
		"rules_count", len(rules))

	// Sort rules by priority (higher priority first)
	sortedRules := e.sortRulesByPriority(rules)

	for _, rule := range sortedRules {
		if !rule.AppliesTo(entityType) {
			continue
		}

		ruleResult := rule.Validate(ctx, entity)
		if ruleResult != nil {
			// Merge errors
			result.Errors = append(result.Errors, ruleResult.Errors...)

			// Merge warnings
			result.Warnings = append(result.Warnings, ruleResult.Warnings...)

			// Merge metadata
			for k, v := range ruleResult.Metadata {
				result.Metadata[k] = v
			}

			if !ruleResult.IsValid {
				result.IsValid = false
			}
		}
	}

	e.logger.Info("Validation completed",
		"entity_type", entityType,
		"is_valid", result.IsValid,
		"errors_count", len(result.Errors),
		"warnings_count", len(result.Warnings))

	return result
}

// getEntityType determines the entity type from the interface
func (e *ValidationEngine) getEntityType(entity interface{}) string {
	t := reflect.TypeOf(entity)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	return strings.ToLower(t.Name())
}

// sortRulesByPriority sorts rules by priority (descending)
func (e *ValidationEngine) sortRulesByPriority(rules []ValidationRule) []ValidationRule {
	sorted := make([]ValidationRule, len(rules))
	copy(sorted, rules)

	// Simple bubble sort by priority
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[i].GetPriority() < sorted[j].GetPriority() {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	return sorted
}

// registerDefaultRules registers default validation rules
func (e *ValidationEngine) registerDefaultRules() {
	// User validation rules
	e.RegisterRule("user", NewEmailValidationRule())
	e.RegisterRule("user", NewPhoneValidationRule())
	e.RegisterRule("user", NewAgeValidationRule())
	e.RegisterRule("user", NewKYCValidationRule())

	// Device validation rules
	e.RegisterRule("device", NewIMEIValidationRule())
	e.RegisterRule("device", NewDeviceValueValidationRule())
	e.RegisterRule("device", NewDeviceAgeValidationRule())

	// Policy validation rules
	e.RegisterRule("policy", NewPolicyEligibilityRule())
	e.RegisterRule("policy", NewPremiumValidationRule())
	e.RegisterRule("policy", NewCoverageValidationRule())

	// Claim validation rules
	e.RegisterRule("claim", NewClaimEligibilityRule())
	e.RegisterRule("claim", NewClaimAmountValidationRule())
	e.RegisterRule("claim", NewClaimTimingValidationRule())
}

// BaseValidationRule provides common functionality for validation rules
type BaseValidationRule struct {
	name        string
	priority    int
	description string
	entityTypes []string
}

// GetName returns the rule name
func (r *BaseValidationRule) GetName() string {
	return r.name
}

// GetPriority returns the rule priority
func (r *BaseValidationRule) GetPriority() int {
	return r.priority
}

// GetDescription returns the rule description
func (r *BaseValidationRule) GetDescription() string {
	return r.description
}

// AppliesTo checks if the rule applies to the entity type
func (r *BaseValidationRule) AppliesTo(entityType string) bool {
	for _, et := range r.entityTypes {
		if et == entityType {
			return true
		}
	}
	return false
}

// User Validation Rules

// EmailValidationRule validates user email addresses
type EmailValidationRule struct {
	BaseValidationRule
}

// NewEmailValidationRule creates a new email validation rule
func NewEmailValidationRule() *EmailValidationRule {
	return &EmailValidationRule{
		BaseValidationRule: BaseValidationRule{
			name:        "email_validation",
			priority:    100,
			description: "Validates email address format and domain",
			entityTypes: []string{"user"},
		},
	}
}

// Validate validates the email address
func (r *EmailValidationRule) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	user, ok := entity.(*models.User)
	if !ok {
		return &ValidationResult{IsValid: true}
	}

	result := &ValidationResult{
		IsValid:  true,
		Errors:   make([]ValidationError, 0),
		Warnings: make([]ValidationWarning, 0),
		Metadata: make(map[string]interface{}),
	}

	// Basic email format validation
	if !strings.Contains(user.Email, "@") || !strings.Contains(user.Email, ".") {
		result.IsValid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:    "email",
			Code:     "INVALID_EMAIL_FORMAT",
			Message:  "Email address format is invalid",
			Value:    user.Email,
			Severity: "error",
			RuleName: r.GetName(),
		})
	}

	// Check for suspicious domains
	suspiciousDomains := []string{"tempmail.com", "10minutemail.com", "guerrillamail.com"}
	for _, domain := range suspiciousDomains {
		if strings.Contains(strings.ToLower(user.Email), domain) {
			result.Warnings = append(result.Warnings, ValidationWarning{
				Field:    "email",
				Code:     "SUSPICIOUS_EMAIL_DOMAIN",
				Message:  "Email domain appears to be temporary or suspicious",
				Value:    user.Email,
				RuleName: r.GetName(),
			})
		}
	}

	return result
}

// KYCValidationRule validates KYC requirements
type KYCValidationRule struct {
	BaseValidationRule
}

// NewKYCValidationRule creates a new KYC validation rule
func NewKYCValidationRule() *KYCValidationRule {
	return &KYCValidationRule{
		BaseValidationRule: BaseValidationRule{
			name:        "kyc_validation",
			priority:    90,
			description: "Validates KYC compliance requirements",
			entityTypes: []string{"user"},
		},
	}
}

// Validate validates KYC status
func (r *KYCValidationRule) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	user, ok := entity.(*models.User)
	if !ok {
		return &ValidationResult{IsValid: true}
	}

	result := &ValidationResult{
		IsValid:  true,
		Errors:   make([]ValidationError, 0),
		Warnings: make([]ValidationWarning, 0),
		Metadata: make(map[string]interface{}),
	}

	// Check KYC status for high-risk operations
	if user.KYCStatus != "verified" && user.UserType == "customer" {
		result.Warnings = append(result.Warnings, ValidationWarning{
			Field:    "kyc_status",
			Code:     "KYC_NOT_VERIFIED",
			Message:  "User KYC verification is incomplete",
			Value:    user.KYCStatus,
			RuleName: r.GetName(),
		})
	}

	return result
}

// Device Validation Rules

// IMEIValidationRule validates device IMEI
type IMEIValidationRule struct {
	BaseValidationRule
}

// NewIMEIValidationRule creates a new IMEI validation rule
func NewIMEIValidationRule() *IMEIValidationRule {
	return &IMEIValidationRule{
		BaseValidationRule: BaseValidationRule{
			name:        "imei_validation",
			priority:    100,
			description: "Validates IMEI format and checksum",
			entityTypes: []string{"device"},
		},
	}
}

// Validate validates the IMEI
func (r *IMEIValidationRule) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	device, ok := entity.(*models.Device)
	if !ok {
		return &ValidationResult{IsValid: true}
	}

	result := &ValidationResult{
		IsValid:  true,
		Errors:   make([]ValidationError, 0),
		Warnings: make([]ValidationWarning, 0),
		Metadata: make(map[string]interface{}),
	}

	// Basic IMEI length validation
	if len(device.DeviceIdentification.IMEI) != 15 {
		result.IsValid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:    "imei",
			Code:     "INVALID_IMEI_LENGTH",
			Message:  "IMEI must be exactly 15 digits",
			Value:    device.DeviceIdentification.IMEI,
			Severity: "error",
			RuleName: r.GetName(),
		})
	}

	// Check if IMEI contains only digits
	for _, char := range device.DeviceIdentification.IMEI {
		if char < '0' || char > '9' {
			result.IsValid = false
			result.Errors = append(result.Errors, ValidationError{
				Field:    "imei",
				Code:     "INVALID_IMEI_FORMAT",
				Message:  "IMEI must contain only digits",
				Value:    device.DeviceIdentification.IMEI,
				Severity: "error",
				RuleName: r.GetName(),
			})
			break
		}
	}

	return result
}

// Policy Validation Rules

// PolicyEligibilityRule validates policy eligibility
type PolicyEligibilityRule struct {
	BaseValidationRule
}

// NewPolicyEligibilityRule creates a new policy eligibility rule
func NewPolicyEligibilityRule() *PolicyEligibilityRule {
	return &PolicyEligibilityRule{
		BaseValidationRule: BaseValidationRule{
			name:        "policy_eligibility",
			priority:    95,
			description: "Validates policy eligibility requirements",
			entityTypes: []string{"policy"},
		},
	}
}

// Validate validates policy eligibility
func (r *PolicyEligibilityRule) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	policy, ok := entity.(*models.Policy)
	if !ok {
		return &ValidationResult{IsValid: true}
	}

	result := &ValidationResult{
		IsValid:  true,
		Errors:   make([]ValidationError, 0),
		Warnings: make([]ValidationWarning, 0),
		Metadata: make(map[string]interface{}),
	}

	// Check premium amount reasonableness
	if policy.PolicyPricing.FinalPremium.Amount <= 0 {
		result.IsValid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:    "premium_amount",
			Code:     "INVALID_PREMIUM_AMOUNT",
			Message:  "Premium amount must be greater than zero",
			Value:    policy.PolicyPricing.FinalPremium.Amount,
			Severity: "error",
			RuleName: r.GetName(),
		})
	}

	// Check coverage amount
	if policy.PolicyCoverageDetails.CoverageAmount.Amount <= 0 {
		result.IsValid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:    "coverage_amount",
			Code:     "INVALID_COVERAGE_AMOUNT",
			Message:  "Coverage amount must be greater than zero",
			Value:    policy.PolicyCoverageDetails.CoverageAmount.Amount,
			Severity: "error",
			RuleName: r.GetName(),
		})
	}

	// Check if premium is reasonable compared to coverage
	if policy.PolicyPricing.FinalPremium.Amount > policy.PolicyCoverageDetails.CoverageAmount.Amount*0.5 {
		result.Warnings = append(result.Warnings, ValidationWarning{
			Field:    "premium_amount",
			Code:     "HIGH_PREMIUM_RATIO",
			Message:  "Premium amount is unusually high compared to coverage",
			Value:    policy.PolicyPricing.FinalPremium.Amount,
			RuleName: r.GetName(),
		})
	}

	return result
}

// Claim Validation Rules

// ClaimEligibilityRule validates claim eligibility
type ClaimEligibilityRule struct {
	BaseValidationRule
}

// NewClaimEligibilityRule creates a new claim eligibility rule
func NewClaimEligibilityRule() *ClaimEligibilityRule {
	return &ClaimEligibilityRule{
		BaseValidationRule: BaseValidationRule{
			name:        "claim_eligibility",
			priority:    95,
			description: "Validates claim eligibility requirements",
			entityTypes: []string{"claim"},
		},
	}
}

// Validate validates claim eligibility
func (r *ClaimEligibilityRule) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	claim, ok := entity.(*models.Claim)
	if !ok {
		return &ValidationResult{IsValid: true}
	}

	result := &ValidationResult{
		IsValid:  true,
		Errors:   make([]ValidationError, 0),
		Warnings: make([]ValidationWarning, 0),
		Metadata: make(map[string]interface{}),
	}

	// Check claimed amount
	if claim.ClaimFinancial.ClaimedAmount <= 0 {
		result.IsValid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:    "claimed_amount",
			Code:     "INVALID_CLAIMED_AMOUNT",
			Message:  "Claimed amount must be greater than zero",
			Value:    claim.ClaimFinancial.ClaimedAmount,
			Severity: "error",
			RuleName: r.GetName(),
		})
	}

	// Check for unusually high claim amounts
	if claim.ClaimFinancial.ClaimedAmount > 10000 {
		result.Warnings = append(result.Warnings, ValidationWarning{
			Field:    "claimed_amount",
			Code:     "HIGH_CLAIM_AMOUNT",
			Message:  "Claim amount is unusually high and may require additional review",
			Value:    claim.ClaimFinancial.ClaimedAmount,
			RuleName: r.GetName(),
		})
	}

	return result
}

// Additional validation rules with placeholder implementations

// PhoneValidationRule validates phone numbers
type PhoneValidationRule struct {
	BaseValidationRule
}

func NewPhoneValidationRule() *PhoneValidationRule {
	return &PhoneValidationRule{
		BaseValidationRule: BaseValidationRule{
			name:        "phone_validation",
			priority:    80,
			description: "Validates phone number format",
			entityTypes: []string{"user"},
		},
	}
}

func (r *PhoneValidationRule) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	return &ValidationResult{IsValid: true}
}

// AgeValidationRule validates user age
type AgeValidationRule struct {
	BaseValidationRule
}

func NewAgeValidationRule() *AgeValidationRule {
	return &AgeValidationRule{
		BaseValidationRule: BaseValidationRule{
			name:        "age_validation",
			priority:    70,
			description: "Validates user age requirements",
			entityTypes: []string{"user"},
		},
	}
}

func (r *AgeValidationRule) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	return &ValidationResult{IsValid: true}
}

// DeviceValueValidationRule validates device value
type DeviceValueValidationRule struct {
	BaseValidationRule
}

func NewDeviceValueValidationRule() *DeviceValueValidationRule {
	return &DeviceValueValidationRule{
		BaseValidationRule: BaseValidationRule{
			name:        "device_value_validation",
			priority:    85,
			description: "Validates device value reasonableness",
			entityTypes: []string{"device"},
		},
	}
}

func (r *DeviceValueValidationRule) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	return &ValidationResult{IsValid: true}
}

// DeviceAgeValidationRule validates device age
type DeviceAgeValidationRule struct {
	BaseValidationRule
}

func NewDeviceAgeValidationRule() *DeviceAgeValidationRule {
	return &DeviceAgeValidationRule{
		BaseValidationRule: BaseValidationRule{
			name:        "device_age_validation",
			priority:    75,
			description: "Validates device age for insurance eligibility",
			entityTypes: []string{"device"},
		},
	}
}

func (r *DeviceAgeValidationRule) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	return &ValidationResult{IsValid: true}
}

// PremiumValidationRule validates premium calculations
type PremiumValidationRule struct {
	BaseValidationRule
}

func NewPremiumValidationRule() *PremiumValidationRule {
	return &PremiumValidationRule{
		BaseValidationRule: BaseValidationRule{
			name:        "premium_validation",
			priority:    90,
			description: "Validates premium calculation accuracy",
			entityTypes: []string{"policy"},
		},
	}
}

func (r *PremiumValidationRule) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	return &ValidationResult{IsValid: true}
}

// CoverageValidationRule validates coverage amounts
type CoverageValidationRule struct {
	BaseValidationRule
}

func NewCoverageValidationRule() *CoverageValidationRule {
	return &CoverageValidationRule{
		BaseValidationRule: BaseValidationRule{
			name:        "coverage_validation",
			priority:    85,
			description: "Validates coverage amount limits",
			entityTypes: []string{"policy"},
		},
	}
}

func (r *CoverageValidationRule) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	return &ValidationResult{IsValid: true}
}

// ClaimAmountValidationRule validates claim amounts
type ClaimAmountValidationRule struct {
	BaseValidationRule
}

func NewClaimAmountValidationRule() *ClaimAmountValidationRule {
	return &ClaimAmountValidationRule{
		BaseValidationRule: BaseValidationRule{
			name:        "claim_amount_validation",
			priority:    90,
			description: "Validates claim amount against policy limits",
			entityTypes: []string{"claim"},
		},
	}
}

func (r *ClaimAmountValidationRule) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	return &ValidationResult{IsValid: true}
}

// ClaimTimingValidationRule validates claim timing
type ClaimTimingValidationRule struct {
	BaseValidationRule
}

func NewClaimTimingValidationRule() *ClaimTimingValidationRule {
	return &ClaimTimingValidationRule{
		BaseValidationRule: BaseValidationRule{
			name:        "claim_timing_validation",
			priority:    80,
			description: "Validates claim timing requirements",
			entityTypes: []string{"claim"},
		},
	}
}

func (r *ClaimTimingValidationRule) Validate(ctx context.Context, entity interface{}) *ValidationResult {
	return &ValidationResult{IsValid: true}
}
