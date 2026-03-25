package external

import (
	"context"
	"fmt"

	"smartsure/pkg/algorithms/privacy"

	"github.com/sirupsen/logrus"
)

// AISecureMultipartyService provides secure multi-party computation capabilities
type AISecureMultipartyService struct {
	securityController *AISecurityController
	smpc               *privacy.SecureMultiPartyComputation
	logger             *logrus.Logger
}

// SMPCRequest represents a secure multi-party computation request
type SMPCRequest struct {
	OperationType  string // "sum", "average", "max", "min", "comparison"
	PartyData      []PartyData
	NumParties     int
	Threshold      int
	Context        string // "fraud", "claims", "analytics"
}

// PartyData represents data from a party
type PartyData struct {
	PartyID    int
	DataValue  float64
	Share      float64 // Secret share
}

// SMPCResult represents SMPC computation result
type SMPCResult struct {
	Result          float64
	Verified        bool
	ParticipatingParties []int
	Confidence      float64
	RequiresApproval bool // For sensitive computations
	Reasoning       string
}

// NewAISecureMultipartyService creates a new secure multi-party computation service
func NewAISecureMultipartyService(
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AISecureMultipartyService {
	return &AISecureMultipartyService{
		securityController: securityController,
		smpc:               privacy.NewSecureMultiPartyComputation(5, 3), // 5 parties, threshold 3
		logger:             logger,
	}
}

// Compute performs secure multi-party computation
func (s *AISecureMultipartyService) Compute(ctx context.Context, request *SMPCRequest) (*SMPCResult, error) {
	// Security check - SMPC is allowed but monitored
	operation := &AIOperation{
		OperationID:      "secure_multiparty_computation",
		OperationType:    OperationAutomated,
		SecurityLevel:    SecurityLevelHigh,
		Domain:           request.Context,
		RequiresApproval: false,
		Context:          map[string]interface{}{"operation": request.OperationType, "parties": request.NumParties},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("SMPC operation not authorized: %w", err)
	}

	// Step 1: Secret sharing
	shares := s.performSecretSharing(request)

	// Step 2: Secure computation
	result := s.performSecureComputation(request, shares)

	// Step 3: Verification
	verified := s.verifyComputation(request, shares, result)

	// Step 4: Generate reasoning
	reasoning := s.generateReasoning(request, result, verified)

	// Check if approval is required
	requiresApproval := s.requiresApproval(request, result)

	smpcResult := &SMPCResult{
		Result:              result,
		Verified:            verified,
		ParticipatingParties: s.getParticipatingParties(request),
		Confidence:          s.calculateConfidence(verified, request),
		RequiresApproval:    requiresApproval,
		Reasoning:           reasoning,
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, smpcResult); err != nil {
		return nil, fmt.Errorf("SMPC result validation failed: %w", err)
	}

	return smpcResult, nil
}

// performSecretSharing performs secret sharing
func (s *AISecureMultipartyService) performSecretSharing(request *SMPCRequest) [][]float64 {
	shares := make([][]float64, 0)

	// Create SMPC instance with correct parameters
	smpc := privacy.NewSecureMultiPartyComputation(request.NumParties, request.Threshold)

	// Share each party's data
	for _, party := range request.PartyData {
		partyShares := smpc.SecretShare(party.DataValue)
		shares = append(shares, partyShares)
	}

	return shares
}

// performSecureComputation performs secure computation
func (s *AISecureMultipartyService) performSecureComputation(request *SMPCRequest, shares [][]float64) float64 {
	// Create SMPC instance
	smpc := privacy.NewSecureMultiPartyComputation(request.NumParties, request.Threshold)

	switch request.OperationType {
	case "sum":
		// Extract values from party data
		values := make([]float64, 0)
		for _, party := range request.PartyData {
			values = append(values, party.DataValue)
		}
		return smpc.SecureSum(values)

	case "average":
		values := make([]float64, 0)
		for _, party := range request.PartyData {
			values = append(values, party.DataValue)
		}
		sum := smpc.SecureSum(values)
		return sum / float64(len(values))

	default:
		// Default to sum
		values := make([]float64, 0)
		for _, party := range request.PartyData {
			values = append(values, party.DataValue)
		}
		return smpc.SecureSum(values)
	}
}

// verifyComputation verifies computation result
func (s *AISecureMultipartyService) verifyComputation(
	request *SMPCRequest,
	shares [][]float64,
	result float64,
) bool {
	// Verify by reconstructing from shares
	if len(shares) < request.Threshold {
		return false
	}

	// Reconstruct from threshold shares
	smpc := privacy.NewSecureMultiPartyComputation(request.NumParties, request.Threshold)

	// Use first threshold shares
	partyIDs := make([]int, request.Threshold)
	for i := 0; i < request.Threshold; i++ {
		partyIDs[i] = i
	}

	// Reconstruct each party's value
	reconstructedValues := make([]float64, 0)
	for _, partyShares := range shares {
		if len(partyShares) >= request.Threshold {
			reconstructed := smpc.ReconstructSecret(partyShares[:request.Threshold], partyIDs)
			reconstructedValues = append(reconstructedValues, reconstructed)
		}
	}

	// Verify sum matches
	expectedSum := 0.0
	for _, val := range reconstructedValues {
		expectedSum += val
	}

	// Allow small floating point differences
	diff := expectedSum - result
	if diff < 0 {
		diff = -diff
	}

	return diff < 0.01
}

// getParticipatingParties gets participating party IDs
func (s *AISecureMultipartyService) getParticipatingParties(request *SMPCRequest) []int {
	parties := make([]int, 0)
	for _, party := range request.PartyData {
		parties = append(parties, party.PartyID)
	}
	return parties
}

// generateReasoning generates reasoning for SMPC computation
func (s *AISecureMultipartyService) generateReasoning(
	request *SMPCRequest,
	result float64,
	verified bool,
) string {
	reasoning := fmt.Sprintf("Secure multi-party %s computation performed across %d parties. ", request.OperationType, request.NumParties)
	reasoning += fmt.Sprintf("Result: %.2f. ", result)

	if verified {
		reasoning += "Computation verified successfully."
	} else {
		reasoning += "Computation verification failed - requires review."
	}

	return reasoning
}

// requiresApproval checks if approval is required
func (s *AISecureMultipartyService) requiresApproval(request *SMPCRequest, result float64) bool {
	// Sensitive contexts require approval
	if request.Context == "fraud" || request.Context == "claims" {
		return true
	}

	// Large results may require approval
	if result > 100000.0 {
		return true
	}

	return false
}

// calculateConfidence calculates confidence in SMPC result
func (s *AISecureMultipartyService) calculateConfidence(verified bool, request *SMPCRequest) float64 {
	confidence := 0.5

	// Verification increases confidence
	if verified {
		confidence += 0.3
	}

	// More parties = higher confidence
	if request.NumParties >= 5 {
		confidence += 0.1
	}

	// Threshold security
	if request.Threshold >= request.NumParties/2 {
		confidence += 0.1
	}

	if confidence > 1.0 {
		confidence = 1.0
	}

	return confidence
}

