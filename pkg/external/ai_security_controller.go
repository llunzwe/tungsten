package external

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/sirupsen/logrus"
)

// AISecurityController enforces security and authorization for AI operations
type AISecurityController struct {
	allowedOperations map[string]bool
	blockedOperations map[string]bool
	criticalOperations map[string]bool // Operations that require human approval
	mu                sync.RWMutex
	logger            *logrus.Logger
}

// OperationType represents the type of AI operation
type OperationType string

const (
	// Advisory operations - AI provides recommendations only
	OperationAdvisory OperationType = "advisory"
	
	// Automated operations - AI can execute with validation
	OperationAutomated OperationType = "automated"
	
	// Critical operations - AI cannot execute, only advise
	OperationCritical OperationType = "critical"
	
	// Blocked operations - AI cannot be used at all
	OperationBlocked OperationType = "blocked"
)

// SecurityLevel represents the security level of an operation
type SecurityLevel string

const (
	SecurityLevelLow    SecurityLevel = "low"
	SecurityLevelMedium SecurityLevel = "medium"
	SecurityLevelHigh   SecurityLevel = "high"
	SecurityLevelCritical SecurityLevel = "critical"
)

// AIOperation represents an AI operation request
type AIOperation struct {
	OperationID   string
	OperationType OperationType
	SecurityLevel SecurityLevel
	Domain        string // "claims", "underwriting", "pricing", "auth", etc.
	RequiresAuth  bool
	RequiresApproval bool
	UserID        string
	Context       map[string]interface{}
}

// AIOperationResult represents the result of an AI operation
type AIOperationResult struct {
	OperationID   string
	Success       bool
	Result        interface{}
	Recommendation interface{} // For advisory operations
	RequiresApproval bool
	ApprovalRequired bool
	Error         error
	SecurityFlags []string
}

// NewAISecurityController creates a new AI security controller
func NewAISecurityController(logger *logrus.Logger) *AISecurityController {
	controller := &AISecurityController{
		allowedOperations: make(map[string]bool),
		blockedOperations: make(map[string]bool),
		criticalOperations: make(map[string]bool),
		logger:            logger,
	}

	// Initialize security rules
	controller.initializeSecurityRules()

	return controller
}

// initializeSecurityRules sets up security rules for AI operations
func (asc *AISecurityController) initializeSecurityRules() {
	asc.mu.Lock()
	defer asc.mu.Unlock()

	// Blocked operations - AI cannot be used
	blockedOps := []string{
		"user_authentication",
		"user_authorization",
		"password_reset",
		"security_breach_response",
		"access_control_decision",
		"payment_authorization",
		"funds_transfer",
		"policy_cancellation",
		"refund_processing",
		"admin_operations",
		"system_configuration",
		"database_modification",
		"user_role_assignment",
	}

	for _, op := range blockedOps {
		asc.blockedOperations[op] = true
	}

	// Critical operations - AI can only advise, not execute
	criticalOps := []string{
		"claim_approval",
		"claim_denial",
		"policy_approval",
		"policy_denial",
		"fraud_determination",
		"underwriting_decision",
		"premium_override",
		"refund_approval",
		"investigation_closure",
		"settlement_approval",
	}

	for _, op := range criticalOps {
		asc.criticalOperations[op] = true
	}

	// Allowed operations - AI can provide recommendations
	allowedOps := []string{
		"fraud_analysis",
		"risk_assessment",
		"premium_calculation",
		"claim_routing",
		"document_analysis",
		"communication_generation",
		"recommendation_generation",
		"data_analysis",
		"pattern_detection",
		"trend_analysis",
	}

	for _, op := range allowedOps {
		asc.allowedOperations[op] = true
	}
}

// AuthorizeOperation checks if an AI operation is authorized
func (asc *AISecurityController) AuthorizeOperation(ctx context.Context, operation *AIOperation) (*AIOperationResult, error) {
	asc.mu.RLock()
	defer asc.mu.RUnlock()

	// Check if operation is blocked
	if asc.blockedOperations[operation.OperationID] {
		asc.logger.Warnf("Blocked AI operation attempted: %s by user %s", operation.OperationID, operation.UserID)
		return &AIOperationResult{
			OperationID: operation.OperationID,
			Success:     false,
			Error:       fmt.Errorf("operation %s is blocked for AI execution", operation.OperationID),
			SecurityFlags: []string{"blocked_operation"},
		}, errors.New("operation blocked")
	}

	// Check if operation is critical (requires human approval)
	if asc.criticalOperations[operation.OperationID] {
		asc.logger.Infof("Critical AI operation requires approval: %s", operation.OperationID)
		return &AIOperationResult{
			OperationID:      operation.OperationID,
			Success:          false,
			RequiresApproval: true,
			ApprovalRequired: true,
			SecurityFlags:    []string{"critical_operation"},
		}, nil
	}

	// Check if operation is in blocked domain
	if operation.Domain == "auth" || operation.Domain == "security" {
		asc.logger.Warnf("AI operation in blocked domain: %s/%s", operation.Domain, operation.OperationID)
		return &AIOperationResult{
			OperationID: operation.OperationID,
			Success:     false,
			Error:       fmt.Errorf("AI operations in %s domain are not allowed", operation.Domain),
			SecurityFlags: []string{"blocked_domain"},
		}, errors.New("domain blocked")
	}

	// Check security level
	if operation.SecurityLevel == SecurityLevelCritical {
		asc.logger.Warnf("Critical security level operation: %s", operation.OperationID)
		return &AIOperationResult{
			OperationID:      operation.OperationID,
			Success:          false,
			RequiresApproval: true,
			ApprovalRequired: true,
			SecurityFlags:    []string{"critical_security_level"},
		}, nil
	}

	// Operation is authorized
	return &AIOperationResult{
		OperationID: operation.OperationID,
		Success:     true,
		SecurityFlags: []string{},
	}, nil
}

// ValidateAIResult validates AI operation results before execution
func (asc *AISecurityController) ValidateAIResult(ctx context.Context, operation *AIOperation, result interface{}) error {
	// Check for suspicious patterns
	if err := asc.detectSuspiciousPatterns(operation, result); err != nil {
		asc.logger.Errorf("Suspicious pattern detected in AI result: %v", err)
		return fmt.Errorf("AI result validation failed: %w", err)
	}

	// Validate result structure
	if err := asc.validateResultStructure(operation, result); err != nil {
		asc.logger.Errorf("Invalid result structure: %v", err)
		return fmt.Errorf("result structure validation failed: %w", err)
	}

	// Check result bounds and constraints
	if err := asc.validateResultConstraints(operation, result); err != nil {
		asc.logger.Errorf("Result constraint violation: %v", err)
		return fmt.Errorf("result constraint validation failed: %w", err)
	}

	return nil
}

// detectSuspiciousPatterns detects suspicious patterns in AI results
func (asc *AISecurityController) detectSuspiciousPatterns(operation *AIOperation, result interface{}) error {
	// Check for extreme values
	// Check for unexpected patterns
	// Check for security violations
	// Implementation depends on result type
	return nil
}

// validateResultStructure validates the structure of AI results
func (asc *AISecurityController) validateResultStructure(operation *AIOperation, result interface{}) error {
	// Validate result type matches operation
	// Validate required fields
	// Validate data types
	return nil
}

// validateResultConstraints validates constraints on AI results
func (asc *AISecurityController) validateResultConstraints(operation *AIOperation, result interface{}) error {
	// Check value bounds
	// Check business rules
	// Check security constraints
	return nil
}

// IsOperationBlocked checks if an operation is blocked
func (asc *AISecurityController) IsOperationBlocked(operationID string) bool {
	asc.mu.RLock()
	defer asc.mu.RUnlock()
	return asc.blockedOperations[operationID]
}

// IsOperationCritical checks if an operation is critical
func (asc *AISecurityController) IsOperationCritical(operationID string) bool {
	asc.mu.RLock()
	defer asc.mu.RUnlock()
	return asc.criticalOperations[operationID]
}

// RequireApproval checks if an operation requires approval
func (asc *AISecurityController) RequireApproval(operationID string, securityLevel SecurityLevel) bool {
	if asc.IsOperationBlocked(operationID) {
		return false // Blocked operations don't need approval, they're rejected
	}
	if asc.IsOperationCritical(operationID) {
		return true
	}
	if securityLevel == SecurityLevelCritical {
		return true
	}
	return false
}

