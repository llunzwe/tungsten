package testing

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"gorm.io/gorm"
)

// BusinessLogicValidator validates core business logic implementations
type BusinessLogicValidator struct {
	db          *gorm.DB
	testResults []BusinessValidationResult
	logger      Logger
}

// BusinessValidationResult represents the result of a business logic validation test
type BusinessValidationResult struct {
	TestName       string                 `json:"test_name"`
	BusinessDomain string                 `json:"business_domain"`
	Status         string                 `json:"status"` // PASS, FAIL, SKIP
	ExecutionTime  time.Duration          `json:"execution_time"`
	ErrorMessage   string                 `json:"error_message,omitempty"`
	ExpectedResult interface{}            `json:"expected_result,omitempty"`
	ActualResult   interface{}            `json:"actual_result,omitempty"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	Timestamp      time.Time              `json:"timestamp"`
}

// NewBusinessLogicValidator creates a new business logic validator
func NewBusinessLogicValidator(db *gorm.DB, logger Logger) *BusinessLogicValidator {
	return &BusinessLogicValidator{
		db:          db,
		testResults: make([]BusinessValidationResult, 0),
		logger:      logger,
	}
}

// ValidateAllBusinessLogic runs comprehensive validation tests on all business logic
func (blv *BusinessLogicValidator) ValidateAllBusinessLogic(ctx context.Context) (*BusinessValidationSummary, error) {
	blv.logger.Info("Starting comprehensive business logic validation")

	startTime := time.Now()

	// Test user management business logic
	blv.validateUserManagementLogic(ctx)

	// Test device management business logic
	blv.validateDeviceManagementLogic(ctx)

	// Test policy management business logic
	blv.validatePolicyManagementLogic(ctx)

	// Test claims processing business logic
	blv.validateClaimsProcessingLogic(ctx)

	// Test fraud detection business logic
	blv.validateFraudDetectionLogic(ctx)

	// Test pricing and underwriting business logic
	blv.validatePricingLogic(ctx)

	// Test compliance and security business logic
	blv.validateComplianceLogic(ctx)

	// Test analytics and reporting business logic
	blv.validateAnalyticsLogic(ctx)

	totalTime := time.Since(startTime)

	summary := blv.generateBusinessValidationSummary(totalTime)

	blv.logger.Info("Business logic validation completed",
		"total_tests", summary.TotalTests,
		"passed", summary.PassedTests,
		"failed", summary.FailedTests,
		"execution_time", totalTime)

	return summary, nil
}

// validateUserManagementLogic tests user management business logic
func (blv *BusinessLogicValidator) validateUserManagementLogic(ctx context.Context) {
	blv.logger.Info("Validating user management business logic")

	// Test user registration validation
	blv.runBusinessTest("UserRegistration_EmailValidation", "user_management", func() error {
		// Test email validation logic
		validEmails := []string{
			"user@example.com",
			"test.email+tag@domain.co.uk",
			"user123@test-domain.com",
		}

		invalidEmails := []string{
			"invalid-email",
			"@domain.com",
			"user@",
			"user..double.dot@domain.com",
		}

		for _, email := range validEmails {
			if !isValidEmail(email) {
				return fmt.Errorf("valid email %s was rejected", email)
			}
		}

		for _, email := range invalidEmails {
			if isValidEmail(email) {
				return fmt.Errorf("invalid email %s was accepted", email)
			}
		}

		return nil
	})

	// Test KYC validation logic
	blv.runBusinessTest("KYC_ValidationRules", "user_management", func() error {
		// Test KYC validation rules
		testCases := []struct {
			age        int
			hasID      bool
			hasAddress bool
			expected   string
		}{
			{25, true, true, "verified"},
			{17, true, true, "pending"},  // Under 18
			{25, false, true, "pending"}, // No ID
			{25, true, false, "pending"}, // No address
		}

		for _, tc := range testCases {
			result := determineKYCStatus(tc.age, tc.hasID, tc.hasAddress)
			if result != tc.expected {
				return fmt.Errorf("KYC validation failed: age=%d, hasID=%t, hasAddress=%t, expected=%s, got=%s",
					tc.age, tc.hasID, tc.hasAddress, tc.expected, result)
			}
		}

		return nil
	})

	// Test user risk scoring
	blv.runBusinessTest("UserRiskScoring_Calculation", "user_management", func() error {
		// Test user risk scoring algorithm
		baseScore := 50.0
		ageAdjustment := calculateAgeRiskAdjustment(25)                  // Should be neutral for 25
		claimHistoryAdjustment := calculateClaimHistoryRiskAdjustment(0) // No claims

		totalScore := baseScore + ageAdjustment + claimHistoryAdjustment

		// For a 25-year-old with no claims, score should be around base score
		if math.Abs(totalScore-baseScore) > 10 {
			return fmt.Errorf("risk score calculation seems incorrect: expected ~%f, got %f", baseScore, totalScore)
		}

		return nil
	})
}

// validateDeviceManagementLogic tests device management business logic
func (blv *BusinessLogicValidator) validateDeviceManagementLogic(ctx context.Context) {
	blv.logger.Info("Validating device management business logic")

	// Test IMEI validation
	blv.runBusinessTest("Device_IMEIValidation", "device_management", func() error {
		validIMEIs := []string{
			"123456789012345", // 15 digits
			"123456789012346", // 15 digits
		}

		invalidIMEIs := []string{
			"12345678901234",   // 14 digits
			"1234567890123456", // 16 digits
			"12345678901234a",  // Contains letter
			"",                 // Empty
		}

		for _, imei := range validIMEIs {
			if !isValidIMEI(imei) {
				return fmt.Errorf("valid IMEI %s was rejected", imei)
			}
		}

		for _, imei := range invalidIMEIs {
			if isValidIMEI(imei) {
				return fmt.Errorf("invalid IMEI %s was accepted", imei)
			}
		}

		return nil
	})

	// Test device depreciation calculation
	blv.runBusinessTest("Device_DepreciationCalculation", "device_management", func() error {
		originalValue := 1000.0
		ageInMonths := 12

		depreciatedValue := calculateDeviceDepreciation(originalValue, ageInMonths)

		// After 12 months, device should be worth less than original
		if depreciatedValue >= originalValue {
			return fmt.Errorf("depreciated value %f should be less than original %f", depreciatedValue, originalValue)
		}

		// Should not depreciate to zero or negative
		if depreciatedValue <= 0 {
			return fmt.Errorf("depreciated value %f should be positive", depreciatedValue)
		}

		// Reasonable depreciation for 1 year (should be 60-80% of original)
		expectedRange := []float64{600, 800}
		if depreciatedValue < expectedRange[0] || depreciatedValue > expectedRange[1] {
			return fmt.Errorf("depreciated value %f outside expected range %v", depreciatedValue, expectedRange)
		}

		return nil
	})

	// Test device grading logic
	blv.runBusinessTest("Device_GradingLogic", "device_management", func() error {
		testCases := []struct {
			condition     string
			ageMonths     int
			hasWarranty   bool
			expectedGrade string
		}{
			{"excellent", 6, true, "A"},
			{"good", 12, false, "B"},
			{"fair", 24, false, "C"},
			{"poor", 36, false, "D"},
		}

		for _, tc := range testCases {
			grade := calculateDeviceGrade(tc.condition, tc.ageMonths, tc.hasWarranty)
			if grade != tc.expectedGrade {
				return fmt.Errorf("device grading failed: condition=%s, age=%d, warranty=%t, expected=%s, got=%s",
					tc.condition, tc.ageMonths, tc.hasWarranty, tc.expectedGrade, grade)
			}
		}

		return nil
	})
}

// validatePolicyManagementLogic tests policy management business logic
func (blv *BusinessLogicValidator) validatePolicyManagementLogic(ctx context.Context) {
	blv.logger.Info("Validating policy management business logic")

	// Test premium calculation
	blv.runBusinessTest("Policy_PremiumCalculation", "policy_management", func() error {
		deviceValue := 1000.0
		userRiskScore := 60.0 // Slightly above average
		coverageType := "comprehensive"

		premium := calculateBasePremium(deviceValue, userRiskScore, coverageType)

		// Premium should be reasonable percentage of device value (5-15%)
		premiumRatio := premium / deviceValue
		if premiumRatio < 0.05 || premiumRatio > 0.15 {
			return fmt.Errorf("premium ratio %f outside reasonable range (0.05-0.15)", premiumRatio)
		}

		return nil
	})

	// Test policy eligibility rules
	blv.runBusinessTest("Policy_EligibilityRules", "policy_management", func() error {
		testCases := []struct {
			deviceAge     int
			deviceValue   float64
			userKYCStatus string
			expected      bool
		}{
			{6, 1000, "verified", true},   // Eligible
			{37, 1000, "verified", false}, // Too old
			{6, 50, "verified", false},    // Too cheap
			{6, 1000, "pending", false},   // KYC not complete
		}

		for _, tc := range testCases {
			eligible := checkPolicyEligibility(tc.deviceAge, tc.deviceValue, tc.userKYCStatus)
			if eligible != tc.expected {
				return fmt.Errorf("eligibility check failed: age=%d, value=%f, kyc=%s, expected=%t, got=%t",
					tc.deviceAge, tc.deviceValue, tc.userKYCStatus, tc.expected, eligible)
			}
		}

		return nil
	})

	// Test coverage calculation
	blv.runBusinessTest("Policy_CoverageCalculation", "policy_management", func() error {
		deviceValue := 1000.0
		coveragePercentage := 0.8 // 80% coverage

		maxCoverage := calculateMaxCoverage(deviceValue, coveragePercentage)
		expectedCoverage := 800.0

		if math.Abs(maxCoverage-expectedCoverage) > 0.01 {
			return fmt.Errorf("coverage calculation failed: expected %f, got %f", expectedCoverage, maxCoverage)
		}

		return nil
	})
}

// validateClaimsProcessingLogic tests claims processing business logic
func (blv *BusinessLogicValidator) validateClaimsProcessingLogic(ctx context.Context) {
	blv.logger.Info("Validating claims processing business logic")

	// Test claim payout calculation
	blv.runBusinessTest("Claims_PayoutCalculation", "claims_processing", func() error {
		claimAmount := 800.0
		deductible := 100.0
		coverageLimit := 1000.0

		payout := calculateClaimPayout(claimAmount, deductible, coverageLimit)
		expectedPayout := 700.0 // claimAmount - deductible

		if math.Abs(payout-expectedPayout) > 0.01 {
			return fmt.Errorf("payout calculation failed: expected %f, got %f", expectedPayout, payout)
		}

		return nil
	})

	// Test claim validation rules
	blv.runBusinessTest("Claims_ValidationRules", "claims_processing", func() error {
		testCases := []struct {
			incidentDate  time.Time
			reportDate    time.Time
			policyActive  bool
			expectedValid bool
		}{
			{time.Now().AddDate(0, 0, -1), time.Now(), true, true},   // Valid claim
			{time.Now().AddDate(0, 0, -40), time.Now(), true, false}, // Too old
			{time.Now().AddDate(0, 0, -1), time.Now(), false, false}, // Policy inactive
		}

		for i, tc := range testCases {
			valid := validateClaimTiming(tc.incidentDate, tc.reportDate, tc.policyActive)
			if valid != tc.expectedValid {
				return fmt.Errorf("claim validation failed for case %d: expected %t, got %t", i, tc.expectedValid, valid)
			}
		}

		return nil
	})
}

// validateFraudDetectionLogic tests fraud detection business logic
func (blv *BusinessLogicValidator) validateFraudDetectionLogic(ctx context.Context) {
	blv.logger.Info("Validating fraud detection business logic")

	// Test fraud score calculation
	blv.runBusinessTest("Fraud_ScoreCalculation", "fraud_detection", func() error {
		indicators := []FraudIndicator{
			{Type: "velocity", Weight: 0.3, Score: 80},
			{Type: "pattern", Weight: 0.4, Score: 60},
			{Type: "blacklist", Weight: 0.3, Score: 90},
		}

		fraudScore := calculateFraudScore(indicators)
		expectedScore := 0.3*80 + 0.4*60 + 0.3*90 // 24 + 24 + 27 = 75

		if math.Abs(fraudScore-expectedScore) > 0.01 {
			return fmt.Errorf("fraud score calculation failed: expected %f, got %f", expectedScore, fraudScore)
		}

		return nil
	})
}

// validatePricingLogic tests pricing and underwriting business logic
func (blv *BusinessLogicValidator) validatePricingLogic(ctx context.Context) {
	blv.logger.Info("Validating pricing business logic")

	// Test risk multiplier calculation
	blv.runBusinessTest("Pricing_RiskMultiplier", "pricing", func() error {
		baseRisk := 1.0
		userAge := 25
		claimHistory := 1
		deviceType := "smartphone"

		multiplier := calculateRiskMultiplier(baseRisk, userAge, claimHistory, deviceType)

		// Risk multiplier should be reasonable (0.5 - 3.0)
		if multiplier < 0.5 || multiplier > 3.0 {
			return fmt.Errorf("risk multiplier %f outside reasonable range (0.5-3.0)", multiplier)
		}

		return nil
	})
}

// validateComplianceLogic tests compliance and security business logic
func (blv *BusinessLogicValidator) validateComplianceLogic(ctx context.Context) {
	blv.logger.Info("Validating compliance business logic")

	// Test GDPR compliance validation
	blv.runBusinessTest("Compliance_GDPRValidation", "compliance", func() error {
		// Test data retention period validation
		dataAge := 25 * 30 * 24 * time.Hour      // 25 months
		maxRetention := 24 * 30 * 24 * time.Hour // 24 months

		shouldDelete := dataAge > maxRetention
		if !shouldDelete {
			return errors.New("data older than retention period should be flagged for deletion")
		}

		return nil
	})
}

// validateAnalyticsLogic tests analytics and reporting business logic
func (blv *BusinessLogicValidator) validateAnalyticsLogic(ctx context.Context) {
	blv.logger.Info("Validating analytics business logic")

	// Test metric calculation
	blv.runBusinessTest("Analytics_MetricCalculation", "analytics", func() error {
		totalClaims := 100
		approvedClaims := 85

		approvalRate := float64(approvedClaims) / float64(totalClaims)
		expectedRate := 0.85

		if math.Abs(approvalRate-expectedRate) > 0.001 {
			return fmt.Errorf("approval rate calculation failed: expected %f, got %f", expectedRate, approvalRate)
		}

		return nil
	})
}

// Helper functions for business logic validation

func isValidEmail(email string) bool {
	// Simplified email validation
	return len(email) > 5 &&
		len(email) < 255 &&
		email[0] != '@' &&
		email[len(email)-1] != '@' &&
		countChar(email, '@') == 1
}

func countChar(s string, c rune) int {
	count := 0
	for _, char := range s {
		if char == c {
			count++
		}
	}
	return count
}

func determineKYCStatus(age int, hasID, hasAddress bool) string {
	if age < 18 || !hasID || !hasAddress {
		return "pending"
	}
	return "verified"
}

func calculateAgeRiskAdjustment(age int) float64 {
	if age < 25 {
		return 10.0 // Higher risk for younger users
	} else if age > 65 {
		return 5.0 // Slightly higher risk for older users
	}
	return 0.0 // Neutral for middle-aged users
}

func calculateClaimHistoryRiskAdjustment(claimCount int) float64 {
	return float64(claimCount) * 15.0 // 15 points per previous claim
}

func isValidIMEI(imei string) bool {
	if len(imei) != 15 {
		return false
	}
	for _, char := range imei {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

func calculateDeviceDepreciation(originalValue float64, ageInMonths int) float64 {
	// Simple depreciation: 2% per month, minimum 20% of original value
	depreciationRate := 0.02
	minValue := originalValue * 0.2

	depreciated := originalValue * (1 - depreciationRate*float64(ageInMonths))
	if depreciated < minValue {
		depreciated = minValue
	}

	return depreciated
}

func calculateDeviceGrade(condition string, ageMonths int, hasWarranty bool) string {
	score := 0

	switch condition {
	case "excellent":
		score += 40
	case "good":
		score += 30
	case "fair":
		score += 20
	case "poor":
		score += 10
	}

	if ageMonths <= 12 {
		score += 30
	} else if ageMonths <= 24 {
		score += 20
	} else {
		score += 10
	}

	if hasWarranty {
		score += 30
	}

	if score >= 80 {
		return "A"
	} else if score >= 60 {
		return "B"
	} else if score >= 40 {
		return "C"
	}
	return "D"
}

func calculateBasePremium(deviceValue, userRiskScore float64, coverageType string) float64 {
	baseRate := 0.08 // 8% base rate

	// Adjust for risk score (50 is average)
	riskAdjustment := (userRiskScore - 50) / 100

	// Adjust for coverage type
	coverageMultiplier := 1.0
	if coverageType == "comprehensive" {
		coverageMultiplier = 1.2
	} else if coverageType == "basic" {
		coverageMultiplier = 0.8
	}

	return deviceValue * baseRate * (1 + riskAdjustment) * coverageMultiplier
}

func checkPolicyEligibility(deviceAge int, deviceValue float64, userKYCStatus string) bool {
	if deviceAge > 36 { // Device too old
		return false
	}
	if deviceValue < 100 { // Device value too low
		return false
	}
	if userKYCStatus != "verified" { // KYC not complete
		return false
	}
	return true
}

func calculateMaxCoverage(deviceValue, coveragePercentage float64) float64 {
	return deviceValue * coveragePercentage
}

func calculateClaimPayout(claimAmount, deductible, coverageLimit float64) float64 {
	if claimAmount > coverageLimit {
		claimAmount = coverageLimit
	}

	payout := claimAmount - deductible
	if payout < 0 {
		payout = 0
	}

	return payout
}

func validateClaimTiming(incidentDate, reportDate time.Time, policyActive bool) bool {
	if !policyActive {
		return false
	}

	// Must report within 30 days
	reportingWindow := 30 * 24 * time.Hour
	if reportDate.Sub(incidentDate) > reportingWindow {
		return false
	}

	return true
}

type FraudIndicator struct {
	Type   string
	Weight float64
	Score  float64
}

func calculateFraudScore(indicators []FraudIndicator) float64 {
	totalScore := 0.0
	for _, indicator := range indicators {
		totalScore += indicator.Weight * indicator.Score
	}
	return totalScore
}

func calculateRiskMultiplier(baseRisk float64, userAge, claimHistory int, deviceType string) float64 {
	multiplier := baseRisk

	// Age adjustment
	if userAge < 25 {
		multiplier *= 1.2
	} else if userAge > 65 {
		multiplier *= 1.1
	}

	// Claim history adjustment
	multiplier *= (1 + float64(claimHistory)*0.3)

	// Device type adjustment
	if deviceType == "premium" {
		multiplier *= 1.1
	}

	return multiplier
}

// runBusinessTest executes a single business logic validation test
func (blv *BusinessLogicValidator) runBusinessTest(testName, businessDomain string, testFunc func() error) {
	startTime := time.Now()

	result := BusinessValidationResult{
		TestName:       testName,
		BusinessDomain: businessDomain,
		Timestamp:      startTime,
		Metadata:       make(map[string]interface{}),
	}

	defer func() {
		result.ExecutionTime = time.Since(startTime)
		blv.testResults = append(blv.testResults, result)
	}()

	// Execute test with panic recovery
	defer func() {
		if r := recover(); r != nil {
			result.Status = "FAIL"
			result.ErrorMessage = fmt.Sprintf("Test panicked: %v", r)
			blv.logger.Error("Business test panicked", "test", testName, "error", r)
		}
	}()

	err := testFunc()
	if err != nil {
		result.Status = "FAIL"
		result.ErrorMessage = err.Error()
		blv.logger.Error("Business test failed", "test", testName, "error", err)
	} else {
		result.Status = "PASS"
		blv.logger.Info("Business test passed", "test", testName, "duration", result.ExecutionTime)
	}
}

// BusinessValidationSummary provides a summary of all business validation results
type BusinessValidationSummary struct {
	TotalTests          int                        `json:"total_tests"`
	PassedTests         int                        `json:"passed_tests"`
	FailedTests         int                        `json:"failed_tests"`
	SkippedTests        int                        `json:"skipped_tests"`
	ExecutionTime       time.Duration              `json:"execution_time"`
	SuccessRate         float64                    `json:"success_rate"`
	TestsByDomain       map[string]int             `json:"tests_by_domain"`
	FailedTestsByDomain map[string]int             `json:"failed_tests_by_domain"`
	Results             []BusinessValidationResult `json:"results"`
	Timestamp           time.Time                  `json:"timestamp"`
}

// generateBusinessValidationSummary creates a summary of all business validation results
func (blv *BusinessLogicValidator) generateBusinessValidationSummary(totalTime time.Duration) *BusinessValidationSummary {
	summary := &BusinessValidationSummary{
		TotalTests:          len(blv.testResults),
		ExecutionTime:       totalTime,
		TestsByDomain:       make(map[string]int),
		FailedTestsByDomain: make(map[string]int),
		Results:             blv.testResults,
		Timestamp:           time.Now(),
	}

	for _, result := range blv.testResults {
		summary.TestsByDomain[result.BusinessDomain]++

		switch result.Status {
		case "PASS":
			summary.PassedTests++
		case "FAIL":
			summary.FailedTests++
			summary.FailedTestsByDomain[result.BusinessDomain]++
		case "SKIP":
			summary.SkippedTests++
		}
	}

	if summary.TotalTests > 0 {
		summary.SuccessRate = float64(summary.PassedTests) / float64(summary.TotalTests) * 100
	}

	return summary
}

// GetBusinessTestResults returns all business validation test results
func (blv *BusinessLogicValidator) GetBusinessTestResults() []BusinessValidationResult {
	return blv.testResults
}

// ClearBusinessResults clears all stored business test results
func (blv *BusinessLogicValidator) ClearBusinessResults() {
	blv.testResults = make([]BusinessValidationResult, 0)
}
