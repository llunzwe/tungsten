package device

import (
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
)

// DeviceGradingService provides device grading functionality
type DeviceGradingService struct {
	gradeThresholds  map[string]GradeThresholds
	conditionFactors map[string]float64
}

// GradeThresholds defines thresholds for different device grades
type GradeThresholds struct {
	Excellent float64 `json:"excellent"`
	Good      float64 `json:"good"`
	Fair      float64 `json:"fair"`
	Poor      float64 `json:"poor"`
}

// DeviceGrade represents a device grade assessment
type DeviceGrade struct {
	DeviceID        uuid.UUID `json:"device_id"`
	OverallGrade    string    `json:"overall_grade"`
	Score           float64   `json:"score"`
	PhysicalScore   float64   `json:"physical_score"`
	FunctionalScore float64   `json:"functional_score"`
	CosmeticScore   float64   `json:"cosmetic_score"`
	BatteryScore    float64   `json:"battery_score"`
	ScreenScore     float64   `json:"screen_score"`
	AssessmentDate  time.Time `json:"assessment_date"`
	AssessorID      uuid.UUID `json:"assessor_id"`
	Notes           string    `json:"notes"`
	Recommendations []string  `json:"recommendations"`
}

// GradingCriteria represents criteria for device grading
type GradingCriteria struct {
	PhysicalCondition string  `json:"physical_condition"` // excellent, good, fair, poor
	FunctionalStatus  string  `json:"functional_status"`  // working, minor_issues, major_issues, not_working
	CosmeticCondition string  `json:"cosmetic_condition"` // excellent, good, fair, poor
	BatteryHealth     float64 `json:"battery_health"`     // 0-100 percentage
	ScreenCondition   string  `json:"screen_condition"`   // excellent, good, fair, poor
	AgeMonths         int     `json:"age_months"`
	UsageHours        int     `json:"usage_hours"`
	PreviousRepairs   int     `json:"previous_repairs"`
}

// NewDeviceGradingService creates a new device grading service
func NewDeviceGradingService() *DeviceGradingService {
	return &DeviceGradingService{
		gradeThresholds: map[string]GradeThresholds{
			"smartphone": {
				Excellent: 90.0,
				Good:      75.0,
				Fair:      60.0,
				Poor:      40.0,
			},
			"tablet": {
				Excellent: 90.0,
				Good:      75.0,
				Fair:      60.0,
				Poor:      40.0,
			},
			"laptop": {
				Excellent: 85.0,
				Good:      70.0,
				Fair:      55.0,
				Poor:      35.0,
			},
			"smartwatch": {
				Excellent: 90.0,
				Good:      75.0,
				Fair:      60.0,
				Poor:      40.0,
			},
		},
		conditionFactors: map[string]float64{
			"excellent": 1.0,
			"good":      0.85,
			"fair":      0.65,
			"poor":      0.35,
		},
	}
}

// GradeDevice grades a device based on provided criteria
func (dgs *DeviceGradingService) GradeDevice(deviceID uuid.UUID, deviceType string, criteria *GradingCriteria, assessorID uuid.UUID) (*DeviceGrade, error) {
	// Validate input
	if err := dgs.validateCriteria(criteria); err != nil {
		return nil, err
	}

	// Calculate individual scores
	physicalScore := dgs.calculatePhysicalScore(criteria.PhysicalCondition)
	functionalScore := dgs.calculateFunctionalScore(criteria.FunctionalStatus)
	cosmeticScore := dgs.calculateCosmeticScore(criteria.CosmeticCondition)
	batteryScore := dgs.calculateBatteryScore(criteria.BatteryHealth)
	screenScore := dgs.calculateScreenScore(criteria.ScreenCondition)

	// Apply age and usage factors
	ageFactor := dgs.calculateAgeFactor(criteria.AgeMonths)
	usageFactor := dgs.calculateUsageFactor(criteria.UsageHours)
	repairFactor := dgs.calculateRepairFactor(criteria.PreviousRepairs)

	// Calculate weighted overall score
	overallScore := dgs.calculateOverallScore(
		physicalScore, functionalScore, cosmeticScore,
		batteryScore, screenScore, ageFactor, usageFactor, repairFactor,
	)

	// Determine grade
	overallGrade := dgs.determineGrade(overallScore, deviceType)

	// Generate recommendations
	recommendations := dgs.generateRecommendations(criteria, overallScore)

	// Create notes
	notes := dgs.generateNotes(criteria, overallScore)

	return &DeviceGrade{
		DeviceID:        deviceID,
		OverallGrade:    overallGrade,
		Score:           overallScore,
		PhysicalScore:   physicalScore,
		FunctionalScore: functionalScore,
		CosmeticScore:   cosmeticScore,
		BatteryScore:    batteryScore,
		ScreenScore:     screenScore,
		AssessmentDate:  time.Now(),
		AssessorID:      assessorID,
		Notes:           notes,
		Recommendations: recommendations,
	}, nil
}

// calculatePhysicalScore calculates physical condition score
func (dgs *DeviceGradingService) calculatePhysicalScore(condition string) float64 {
	factor, exists := dgs.conditionFactors[condition]
	if !exists {
		return 50.0 // Default score for unknown condition
	}
	return factor * 100.0
}

// calculateFunctionalScore calculates functional status score
func (dgs *DeviceGradingService) calculateFunctionalScore(status string) float64 {
	switch status {
	case "working":
		return 100.0
	case "minor_issues":
		return 75.0
	case "major_issues":
		return 40.0
	case "not_working":
		return 0.0
	default:
		return 50.0
	}
}

// calculateCosmeticScore calculates cosmetic condition score
func (dgs *DeviceGradingService) calculateCosmeticScore(condition string) float64 {
	factor, exists := dgs.conditionFactors[condition]
	if !exists {
		return 50.0
	}
	return factor * 100.0
}

// calculateBatteryScore calculates battery health score
func (dgs *DeviceGradingService) calculateBatteryScore(health float64) float64 {
	// Clamp health between 0 and 100
	health = math.Max(0, math.Min(100, health))
	return health
}

// calculateScreenScore calculates screen condition score
func (dgs *DeviceGradingService) calculateScreenScore(condition string) float64 {
	factor, exists := dgs.conditionFactors[condition]
	if !exists {
		return 50.0
	}
	return factor * 100.0
}

// calculateAgeFactor calculates age impact factor
func (dgs *DeviceGradingService) calculateAgeFactor(ageMonths int) float64 {
	if ageMonths <= 6 {
		return 1.0 // No penalty for new devices
	} else if ageMonths <= 12 {
		return 0.95 // 5% penalty
	} else if ageMonths <= 24 {
		return 0.85 // 15% penalty
	} else if ageMonths <= 36 {
		return 0.70 // 30% penalty
	} else {
		return 0.50 // 50% penalty for very old devices
	}
}

// calculateUsageFactor calculates usage impact factor
func (dgs *DeviceGradingService) calculateUsageFactor(usageHours int) float64 {
	if usageHours <= 1000 {
		return 1.0 // No penalty for light usage
	} else if usageHours <= 3000 {
		return 0.95 // 5% penalty
	} else if usageHours <= 6000 {
		return 0.85 // 15% penalty
	} else if usageHours <= 10000 {
		return 0.70 // 30% penalty
	} else {
		return 0.50 // 50% penalty for heavy usage
	}
}

// calculateRepairFactor calculates repair history impact factor
func (dgs *DeviceGradingService) calculateRepairFactor(repairs int) float64 {
	switch repairs {
	case 0:
		return 1.0 // No penalty
	case 1:
		return 0.95 // 5% penalty
	case 2:
		return 0.85 // 15% penalty
	case 3:
		return 0.70 // 30% penalty
	default:
		return 0.50 // 50% penalty for 4+ repairs
	}
}

// calculateOverallScore calculates the weighted overall score
func (dgs *DeviceGradingService) calculateOverallScore(
	physical, functional, cosmetic, battery, screen float64,
	ageFactor, usageFactor, repairFactor float64,
) float64 {
	// Weighted average of individual scores
	weightedScore := (physical*0.20 + functional*0.30 + cosmetic*0.15 +
		battery*0.20 + screen*0.15)

	// Apply factors
	finalScore := weightedScore * ageFactor * usageFactor * repairFactor

	// Ensure score is between 0 and 100
	return math.Max(0, math.Min(100, finalScore))
}

// determineGrade determines the overall grade based on score and device type
func (dgs *DeviceGradingService) determineGrade(score float64, deviceType string) string {
	thresholds, exists := dgs.gradeThresholds[deviceType]
	if !exists {
		thresholds = dgs.gradeThresholds["smartphone"] // Default to smartphone thresholds
	}

	switch {
	case score >= thresholds.Excellent:
		return "A+"
	case score >= thresholds.Good:
		return "A"
	case score >= thresholds.Fair:
		return "B"
	case score >= thresholds.Poor:
		return "C"
	default:
		return "D"
	}
}

// generateRecommendations generates recommendations based on assessment
func (dgs *DeviceGradingService) generateRecommendations(criteria *GradingCriteria, score float64) []string {
	var recommendations []string

	// Physical condition recommendations
	if criteria.PhysicalCondition == "poor" {
		recommendations = append(recommendations, "Consider professional repair for physical damage")
	}

	// Functional status recommendations
	if criteria.FunctionalStatus == "major_issues" {
		recommendations = append(recommendations, "Device requires immediate repair before use")
	} else if criteria.FunctionalStatus == "minor_issues" {
		recommendations = append(recommendations, "Minor repairs recommended for optimal performance")
	}

	// Battery recommendations
	if criteria.BatteryHealth < 50 {
		recommendations = append(recommendations, "Battery replacement recommended")
	} else if criteria.BatteryHealth < 80 {
		recommendations = append(recommendations, "Monitor battery health closely")
	}

	// Screen recommendations
	if criteria.ScreenCondition == "poor" {
		recommendations = append(recommendations, "Screen replacement recommended")
	} else if criteria.ScreenCondition == "fair" {
		recommendations = append(recommendations, "Consider screen repair or replacement")
	}

	// Age recommendations
	if criteria.AgeMonths > 36 {
		recommendations = append(recommendations, "Device is approaching end of typical lifespan")
	}

	// Repair history recommendations
	if criteria.PreviousRepairs > 2 {
		recommendations = append(recommendations, "Multiple repairs may indicate underlying issues")
	}

	// Overall score recommendations
	if score < 50 {
		recommendations = append(recommendations, "Consider device replacement due to poor overall condition")
	}

	return recommendations
}

// generateNotes generates assessment notes
func (dgs *DeviceGradingService) generateNotes(criteria *GradingCriteria, score float64) string {
	notes := fmt.Sprintf("Device assessment completed. Overall score: %.1f/100. ", score)

	notes += fmt.Sprintf("Physical: %s, Functional: %s, Cosmetic: %s. ",
		criteria.PhysicalCondition, criteria.FunctionalStatus, criteria.CosmeticCondition)

	notes += fmt.Sprintf("Battery health: %.1f%%, Screen: %s. ",
		criteria.BatteryHealth, criteria.ScreenCondition)

	notes += fmt.Sprintf("Age: %d months, Usage: %d hours, Previous repairs: %d.",
		criteria.AgeMonths, criteria.UsageHours, criteria.PreviousRepairs)

	return notes
}

// validateCriteria validates grading criteria
func (dgs *DeviceGradingService) validateCriteria(criteria *GradingCriteria) error {
	if criteria.PhysicalCondition == "" {
		return fmt.Errorf("physical condition is required")
	}

	if criteria.FunctionalStatus == "" {
		return fmt.Errorf("functional status is required")
	}

	if criteria.CosmeticCondition == "" {
		return fmt.Errorf("cosmetic condition is required")
	}

	if criteria.ScreenCondition == "" {
		return fmt.Errorf("screen condition is required")
	}

	if criteria.BatteryHealth < 0 || criteria.BatteryHealth > 100 {
		return fmt.Errorf("battery health must be between 0 and 100")
	}

	if criteria.AgeMonths < 0 {
		return fmt.Errorf("age in months must be non-negative")
	}

	if criteria.UsageHours < 0 {
		return fmt.Errorf("usage hours must be non-negative")
	}

	if criteria.PreviousRepairs < 0 {
		return fmt.Errorf("previous repairs must be non-negative")
	}

	return nil
}

// GetGradeThresholds returns grade thresholds for a device type
func (dgs *DeviceGradingService) GetGradeThresholds(deviceType string) (GradeThresholds, error) {
	thresholds, exists := dgs.gradeThresholds[deviceType]
	if !exists {
		return GradeThresholds{}, fmt.Errorf("unknown device type: %s", deviceType)
	}
	return thresholds, nil
}

// UpdateGradeThresholds updates grade thresholds for a device type
func (dgs *DeviceGradingService) UpdateGradeThresholds(deviceType string, thresholds GradeThresholds) error {
	if thresholds.Excellent < thresholds.Good ||
		thresholds.Good < thresholds.Fair ||
		thresholds.Fair < thresholds.Poor {
		return fmt.Errorf("grade thresholds must be in descending order")
	}

	dgs.gradeThresholds[deviceType] = thresholds
	return nil
}
