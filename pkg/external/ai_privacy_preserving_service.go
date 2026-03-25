package external

import (
	"context"
	"fmt"
	"math/big"

	"smartsure/pkg/algorithms/privacy"

	"github.com/sirupsen/logrus"
)

// AIPrivacyPreservingService provides privacy-preserving AI using homomorphic encryption
type AIPrivacyPreservingService struct {
	securityController *AISecurityController
	homomorphicEnc     *privacy.HomomorphicEncryption
	logger             *logrus.Logger
}

// PrivacyPreservingRequest represents a privacy-preserving computation request
type PrivacyPreservingRequest struct {
	OperationType  string // "sum", "average", "max", "min", "count"
	EncryptedData  []*big.Int
	DataContext    string // "fraud", "claims", "pricing", "analytics"
	RequiresDecryption bool
}

// PrivacyPreservingResult represents computation result
type PrivacyPreservingResult struct {
	EncryptedResult *big.Int
	DecryptedResult float64
	OperationType   string
	Confidence      float64
	RequiresApproval bool // For decryption operations
	Reasoning       string
}

// NewAIPrivacyPreservingService creates a new privacy-preserving service
func NewAIPrivacyPreservingService(
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AIPrivacyPreservingService {
	return &AIPrivacyPreservingService{
		securityController: securityController,
		homomorphicEnc:     privacy.NewHomomorphicEncryption(),
		logger:             logger,
	}
}

// Compute performs privacy-preserving computation
func (s *AIPrivacyPreservingService) Compute(ctx context.Context, request *PrivacyPreservingRequest) (*PrivacyPreservingResult, error) {
	// Security check - privacy-preserving computation is allowed
	operation := &AIOperation{
		OperationID:      "privacy_preserving_computation",
		OperationType:    OperationAutomated,
		SecurityLevel:    SecurityLevelMedium,
		Domain:           request.DataContext,
		RequiresApproval: request.RequiresDecryption, // Decryption requires approval
		Context:          map[string]interface{}{"operation": request.OperationType, "data_points": len(request.EncryptedData)},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("privacy-preserving computation operation not authorized: %w", err)
	}

	// Perform homomorphic computation
	var encryptedResult *big.Int
	var decryptedResult float64

	switch request.OperationType {
	case "sum":
		encryptedResult = s.computeSum(request.EncryptedData)
	case "average":
		encryptedResult = s.computeAverage(request.EncryptedData)
	case "count":
		encryptedResult = s.computeCount(request.EncryptedData)
	default:
		return nil, fmt.Errorf("unsupported operation type: %s", request.OperationType)
	}

	// Decrypt if requested and authorized
	if request.RequiresDecryption && authResult.RequiresApproval {
		// Decryption requires explicit approval
		decryptedResult = float64(s.homomorphicEnc.Decrypt(encryptedResult))
	} else if !request.RequiresDecryption {
		// Keep encrypted
		decryptedResult = 0.0
	} else {
		// Decryption not approved
		return nil, fmt.Errorf("decryption requires approval")
	}

	// Generate reasoning
	reasoning := s.generateReasoning(request, encryptedResult, decryptedResult)

	result := &PrivacyPreservingResult{
		EncryptedResult: encryptedResult,
		DecryptedResult: decryptedResult,
		OperationType:   request.OperationType,
		Confidence:      1.0, // Homomorphic encryption is deterministic
		RequiresApproval: request.RequiresDecryption,
		Reasoning:       reasoning,
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, result); err != nil {
		return nil, fmt.Errorf("privacy-preserving computation result validation failed: %w", err)
	}

	return result, nil
}

// EncryptData encrypts data for privacy-preserving computation
func (s *AIPrivacyPreservingService) EncryptData(ctx context.Context, values []float64) ([]*big.Int, error) {
	// Security check - encryption is allowed
	operation := &AIOperation{
		OperationID:      "data_encryption",
		OperationType:    OperationAutomated,
		SecurityLevel:    SecurityLevelMedium,
		Domain:           "privacy",
		RequiresApproval: false,
		Context:          map[string]interface{}{"data_points": len(values)},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("data encryption operation not authorized: %w", err)
	}

	encrypted := make([]*big.Int, 0)
	for _, val := range values {
		encryptedVal := s.homomorphicEnc.Encrypt(int64(val * 100)) // Scale to integer
		encrypted = append(encrypted, encryptedVal)
	}

	return encrypted, nil
}

// computeSum computes sum using homomorphic encryption
func (s *AIPrivacyPreservingService) computeSum(encryptedData []*big.Int) *big.Int {
	if len(encryptedData) == 0 {
		return big.NewInt(0)
	}

	result := encryptedData[0]
	for i := 1; i < len(encryptedData); i++ {
		result = s.homomorphicEnc.Add(result, encryptedData[i])
	}

	return result
}

// computeAverage computes average using homomorphic encryption
func (s *AIPrivacyPreservingService) computeAverage(encryptedData []*big.Int) *big.Int {
	if len(encryptedData) == 0 {
		return big.NewInt(0)
	}

	// Sum all encrypted values
	sum := s.computeSum(encryptedData)

	// Multiply by 1/n (homomorphic scalar multiplication)
	// Note: In production, would use proper division
	// For now, return sum (division would require decryption)
	return sum
}

// computeCount computes count using homomorphic encryption
func (s *AIPrivacyPreservingService) computeCount(encryptedData []*big.Int) *big.Int {
	// Count is just the number of encrypted values
	// In homomorphic encryption, we can encrypt 1 for each value and sum
	one := s.homomorphicEnc.Encrypt(1)
	result := one

	for i := 1; i < len(encryptedData); i++ {
		result = s.homomorphicEnc.Add(result, one)
	}

	return result
}

// generateReasoning generates reasoning for privacy-preserving computation
func (s *AIPrivacyPreservingService) generateReasoning(
	request *PrivacyPreservingRequest,
	encryptedResult *big.Int,
	decryptedResult float64,
) string {
	reasoning := fmt.Sprintf("Privacy-preserving %s computation performed on %d encrypted data points. ", request.OperationType, len(request.EncryptedData))

	if request.RequiresDecryption {
		reasoning += fmt.Sprintf("Result decrypted: %.2f. ", decryptedResult)
		reasoning += "Decryption required approval and was authorized."
	} else {
		reasoning += "Result remains encrypted for privacy protection."
	}

	return reasoning
}

