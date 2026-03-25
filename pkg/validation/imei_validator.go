package validation

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// IMEIValidator provides IMEI validation functionality
type IMEIValidator struct{}

// NewIMEIValidator creates a new IMEI validator
func NewIMEIValidator() *IMEIValidator {
	return &IMEIValidator{}
}

// ValidateIMEI validates an IMEI number using the Luhn algorithm
func (iv *IMEIValidator) ValidateIMEI(imei string) error {
	// Remove any non-digit characters
	imei = strings.ReplaceAll(imei, "-", "")
	imei = strings.ReplaceAll(imei, " ", "")

	// Check if IMEI is 15 digits
	if len(imei) != 15 {
		return fmt.Errorf("IMEI must be exactly 15 digits, got %d", len(imei))
	}

	// Check if all characters are digits
	if !regexp.MustCompile(`^\d{15}$`).MatchString(imei) {
		return fmt.Errorf("IMEI must contain only digits")
	}

	// Validate using Luhn algorithm
	if !iv.luhnCheck(imei) {
		return fmt.Errorf("IMEI checksum validation failed")
	}

	return nil
}

// luhnCheck implements the Luhn algorithm for IMEI validation
func (iv *IMEIValidator) luhnCheck(imei string) bool {
	sum := 0
	alternate := false

	// Process digits from right to left
	for i := len(imei) - 1; i >= 0; i-- {
		digit, _ := strconv.Atoi(string(imei[i]))

		if alternate {
			digit *= 2
			if digit > 9 {
				digit = digit/10 + digit%10
			}
		}

		sum += digit
		alternate = !alternate
	}

	return sum%10 == 0
}

// GetIMEICheckDigit calculates the check digit for a 14-digit IMEI
func (iv *IMEIValidator) GetIMEICheckDigit(imei14 string) (int, error) {
	if len(imei14) != 14 {
		return 0, fmt.Errorf("IMEI must be 14 digits for check digit calculation")
	}

	if !regexp.MustCompile(`^\d{14}$`).MatchString(imei14) {
		return 0, fmt.Errorf("IMEI must contain only digits")
	}

	sum := 0
	alternate := false

	// Process first 14 digits
	for i := len(imei14) - 1; i >= 0; i-- {
		digit, _ := strconv.Atoi(string(imei14[i]))

		if alternate {
			digit *= 2
			if digit > 9 {
				digit = digit/10 + digit%10
			}
		}

		sum += digit
		alternate = !alternate
	}

	// Calculate check digit
	checkDigit := (10 - (sum % 10)) % 10
	return checkDigit, nil
}

// FormatIMEI formats an IMEI with dashes for readability
func (iv *IMEIValidator) FormatIMEI(imei string) string {
	// Remove any existing formatting
	imei = strings.ReplaceAll(imei, "-", "")
	imei = strings.ReplaceAll(imei, " ", "")

	if len(imei) != 15 {
		return imei
	}

	// Format as XXXXX-XXXXX-XXXXX
	return fmt.Sprintf("%s-%s-%s", imei[:5], imei[5:10], imei[10:15])
}

// GetIMEITAC extracts the Type Allocation Code (TAC) from IMEI
func (iv *IMEIValidator) GetIMEITAC(imei string) (string, error) {
	if err := iv.ValidateIMEI(imei); err != nil {
		return "", err
	}

	// TAC is the first 8 digits
	return imei[:8], nil
}

// GetIMEISerialNumber extracts the serial number from IMEI
func (iv *IMEIValidator) GetIMEISerialNumber(imei string) (string, error) {
	if err := iv.ValidateIMEI(imei); err != nil {
		return "", err
	}

	// Serial number is digits 9-14 (6 digits)
	return imei[8:14], nil
}

// IsValidIMEIFormat checks if IMEI has valid format without checksum validation
func (iv *IMEIValidator) IsValidIMEIFormat(imei string) bool {
	// Remove any non-digit characters
	imei = strings.ReplaceAll(imei, "-", "")
	imei = strings.ReplaceAll(imei, " ", "")

	// Check if IMEI is 15 digits and contains only digits
	return len(imei) == 15 && regexp.MustCompile(`^\d{15}$`).MatchString(imei)
}
