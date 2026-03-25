package monitoring

import (
	"fmt"
	"math"
)

// StatisticalProcessControl implements SPC for process monitoring
type StatisticalProcessControl struct {
	Mean        float64
	StdDev      float64
	UCL         float64 // Upper Control Limit
	LCL         float64 // Lower Control Limit
	CL          float64 // Center Line
	SampleSize  int
	DataPoints  []float64
	ControlType string // "xbar", "r", "s", "p", "c", "u"
}

// SPCResult represents SPC analysis result
type SPCResult struct {
	InControl      bool
	OutOfControl   []int // Indices of out-of-control points
	Violations     []SPCViolation
	Capability     ProcessCapability
	Trend          string
	Recommendation string
}

// SPCViolation represents a control chart violation
type SPCViolation struct {
	Type        string // "point_outside", "run", "trend", "cycle"
	PointIndex  int
	Description string
	Severity    string
}

// ProcessCapability represents process capability indices
type ProcessCapability struct {
	Cp      float64 // Process capability
	Cpk     float64 // Process capability index
	Cpm     float64 // Process capability index (centered)
	Pp      float64 // Process performance
	Ppk     float64 // Process performance index
	Sigma   float64 // Process sigma level
}

// NewSPC creates a new SPC instance
func NewSPC(controlType string, sampleSize int) *StatisticalProcessControl {
	return &StatisticalProcessControl{
		ControlType: controlType,
		SampleSize:  sampleSize,
		DataPoints:  make([]float64, 0),
	}
}

// CalculateControlLimits calculates control limits from historical data
func (spc *StatisticalProcessControl) CalculateControlLimits(data []float64, specification []float64) error {
	if len(data) == 0 {
		return nil
	}

	spc.DataPoints = data
	n := len(data)

	// Calculate mean
	sum := 0.0
	for _, val := range data {
		sum += val
	}
	spc.Mean = sum / float64(n)
	spc.CL = spc.Mean

	// Calculate standard deviation
	sumSq := 0.0
	for _, val := range data {
		diff := val - spc.Mean
		sumSq += diff * diff
	}
	spc.StdDev = math.Sqrt(sumSq / float64(n-1))

	// Calculate control limits based on type
	switch spc.ControlType {
	case "xbar":
		// X-bar chart: UCL = mean + 3*sigma, LCL = mean - 3*sigma
		spc.UCL = spc.Mean + 3*spc.StdDev
		spc.LCL = spc.Mean - 3*spc.StdDev

	case "r":
		// R chart (Range chart)
		ranges := spc.calculateRanges(data, spc.SampleSize)
		avgRange := spc.mean(ranges)
		d4 := spc.getD4Factor(spc.SampleSize)
		d3 := spc.getD3Factor(spc.SampleSize)
		spc.UCL = d4 * avgRange
		spc.LCL = d3 * avgRange
		spc.CL = avgRange

	case "s":
		// S chart (Standard deviation chart)
		stdDevs := spc.calculateStdDevs(data, spc.SampleSize)
		avgStdDev := spc.mean(stdDevs)
		b4 := spc.getB4Factor(spc.SampleSize)
		b3 := spc.getB3Factor(spc.SampleSize)
		spc.UCL = b4 * avgStdDev
		spc.LCL = b3 * avgStdDev
		spc.CL = avgStdDev

	case "p":
		// P chart (Proportion chart)
		proportions := data
		avgP := spc.mean(proportions)
		n := float64(spc.SampleSize)
		spc.CL = avgP
		spc.UCL = avgP + 3*math.Sqrt(avgP*(1-avgP)/n)
		spc.LCL = avgP - 3*math.Sqrt(avgP*(1-avgP)/n)
		if spc.LCL < 0 {
			spc.LCL = 0
		}

	case "c":
		// C chart (Count chart)
		avgC := spc.mean(data)
		spc.CL = avgC
		spc.UCL = avgC + 3*math.Sqrt(avgC)
		spc.LCL = avgC - 3*math.Sqrt(avgC)
		if spc.LCL < 0 {
			spc.LCL = 0
		}

	case "u":
		// U chart (Defects per unit)
		avgU := spc.mean(data)
		n := float64(spc.SampleSize)
		spc.CL = avgU
		spc.UCL = avgU + 3*math.Sqrt(avgU/n)
		spc.LCL = avgU - 3*math.Sqrt(avgU/n)
		if spc.LCL < 0 {
			spc.LCL = 0
		}

	default:
		// Default: X-bar chart
		spc.UCL = spc.Mean + 3*spc.StdDev
		spc.LCL = spc.Mean - 3*spc.StdDev
	}

	return nil
}

// Analyze performs SPC analysis on data
func (spc *StatisticalProcessControl) Analyze(data []float64, specification []float64) (*SPCResult, error) {
	if err := spc.CalculateControlLimits(data, specification); err != nil {
		return nil, err
	}

	violations := make([]SPCViolation, 0)
	outOfControl := make([]int, 0)

	// Check for points outside control limits
	for i, val := range data {
		if val > spc.UCL || val < spc.LCL {
			outOfControl = append(outOfControl, i)
			violations = append(violations, SPCViolation{
				Type:        "point_outside",
				PointIndex:  i,
				Description: "Point outside control limits",
				Severity:    "high",
			})
		}
	}

	// Check for runs (7+ points on same side of center line)
	runs := spc.detectRuns(data)
	violations = append(violations, runs...)

	// Check for trends (7+ consecutive increasing/decreasing)
	trends := spc.detectTrends(data)
	violations = append(violations, trends...)

	// Check for cycles
	cycles := spc.detectCycles(data)
	violations = append(violations, cycles...)

	// Calculate process capability
	capability := spc.calculateCapability(data, specification)

	// Determine trend
	trend := spc.determineTrend(data)

	// Generate recommendation
	recommendation := spc.generateRecommendation(violations, capability)

	return &SPCResult{
		InControl:      len(outOfControl) == 0 && len(violations) == 0,
		OutOfControl:   outOfControl,
		Violations:     violations,
		Capability:     capability,
		Trend:          trend,
		Recommendation: recommendation,
	}, nil
}

// CUSUM implements Cumulative Sum control chart
func (spc *StatisticalProcessControl) CUSUM(data []float64, target float64, h, k float64) []float64 {
	cusum := make([]float64, len(data))
	sh := 0.0 // Upper CUSUM
	sl := 0.0 // Lower CUSUM

	for i, val := range data {
		diff := val - target
		sh = math.Max(0, sh+diff-k)
		sl = math.Min(0, sl+diff+k)
		cusum[i] = sh - sl
	}

	return cusum
}

// EWMA implements Exponentially Weighted Moving Average
func (spc *StatisticalProcessControl) EWMA(data []float64, lambda float64) []float64 {
	if len(data) == 0 {
		return nil
	}

	ewma := make([]float64, len(data))
	ewma[0] = data[0]

	for i := 1; i < len(data); i++ {
		ewma[i] = lambda*data[i] + (1-lambda)*ewma[i-1]
	}

	return ewma
}

// Helper methods

func (spc *StatisticalProcessControl) calculateRanges(data []float64, sampleSize int) []float64 {
	if len(data) < sampleSize {
		return []float64{spc.rangeOf(data)}
	}

	ranges := make([]float64, 0)
	for i := 0; i <= len(data)-sampleSize; i += sampleSize {
		sample := data[i : i+sampleSize]
		ranges = append(ranges, spc.rangeOf(sample))
	}

	return ranges
}

func (spc *StatisticalProcessControl) calculateStdDevs(data []float64, sampleSize int) []float64 {
	if len(data) < sampleSize {
		return []float64{spc.stdDev(data)}
	}

	stdDevs := make([]float64, 0)
	for i := 0; i <= len(data)-sampleSize; i += sampleSize {
		sample := data[i : i+sampleSize]
		stdDevs = append(stdDevs, spc.stdDev(sample))
	}

	return stdDevs
}

func (spc *StatisticalProcessControl) rangeOf(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	min := data[0]
	max := data[0]
	for _, val := range data {
		if val < min {
			min = val
		}
		if val > max {
			max = val
		}
	}
	return max - min
}

func (spc *StatisticalProcessControl) stdDev(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	mean := spc.mean(data)
	sumSq := 0.0
	for _, val := range data {
		diff := val - mean
		sumSq += diff * diff
	}
	return math.Sqrt(sumSq / float64(len(data)-1))
}

func (spc *StatisticalProcessControl) mean(data []float64) float64 {
	if len(data) == 0 {
		return 0
	}
	sum := 0.0
	for _, val := range data {
		sum += val
	}
	return sum / float64(len(data))
}

func (spc *StatisticalProcessControl) detectRuns(data []float64) []SPCViolation {
	violations := make([]SPCViolation, 0)
	runLength := 0
	side := 0 // -1 below, 1 above, 0 on center

	for i, val := range data {
		currentSide := 0
		if val > spc.CL {
			currentSide = 1
		} else if val < spc.CL {
			currentSide = -1
		}

		if currentSide == side && currentSide != 0 {
			runLength++
		} else {
			if runLength >= 7 {
				violations = append(violations, SPCViolation{
					Type:        "run",
					PointIndex:  i - runLength,
					Description: fmt.Sprintf("Run of %d points on same side of center line", runLength),
					Severity:    "medium",
				})
			}
			runLength = 1
			side = currentSide
		}
	}

	// Check final run
	if runLength >= 7 {
		violations = append(violations, SPCViolation{
			Type:        "run",
			PointIndex:  len(data) - runLength,
			Description: fmt.Sprintf("Run of %d points on same side of center line", runLength),
			Severity:    "medium",
		})
	}

	return violations
}

func (spc *StatisticalProcessControl) detectTrends(data []float64) []SPCViolation {
	violations := make([]SPCViolation, 0)
	trendLength := 1
	trendDirection := 0 // -1 decreasing, 1 increasing

	for i := 1; i < len(data); i++ {
		direction := 0
		if data[i] > data[i-1] {
			direction = 1
		} else if data[i] < data[i-1] {
			direction = -1
		}

		if direction == trendDirection && direction != 0 {
			trendLength++
		} else {
			if trendLength >= 7 {
				trendType := "increasing"
				if trendDirection == -1 {
					trendType = "decreasing"
				}
				violations = append(violations, SPCViolation{
					Type:        "trend",
					PointIndex:  i - trendLength,
					Description: fmt.Sprintf("Trend of %d %s points", trendLength, trendType),
					Severity:    "medium",
				})
			}
			trendLength = 1
			trendDirection = direction
		}
	}

	// Check final trend
	if trendLength >= 7 {
		trendType := "increasing"
		if trendDirection == -1 {
			trendType = "decreasing"
		}
		violations = append(violations, SPCViolation{
			Type:        "trend",
			PointIndex:  len(data) - trendLength,
			Description: fmt.Sprintf("Trend of %d %s points", trendLength, trendType),
			Severity:    "medium",
		})
	}

	return violations
}

func (spc *StatisticalProcessControl) detectCycles(data []float64) []SPCViolation {
	// Simplified cycle detection using autocorrelation
	violations := make([]SPCViolation, 0)

	if len(data) < 14 {
		return violations
	}

	// Check for periodic patterns
	for period := 2; period <= len(data)/2; period++ {
		autocorr := spc.calculateAutocorrelation(data, period)
		if math.Abs(autocorr) > 0.7 {
			violations = append(violations, SPCViolation{
				Type:        "cycle",
				PointIndex:  0,
				Description: fmt.Sprintf("Cyclic pattern detected with period %d", period),
				Severity:    "low",
			})
			break // Only report first significant cycle
		}
	}

	return violations
}

func (spc *StatisticalProcessControl) calculateAutocorrelation(data []float64, lag int) float64 {
	if len(data) < lag*2 {
		return 0
	}

	mean := spc.mean(data)
	numerator := 0.0
	denominator := 0.0

	for i := lag; i < len(data); i++ {
		numerator += (data[i] - mean) * (data[i-lag] - mean)
		denominator += (data[i] - mean) * (data[i] - mean)
	}

	if denominator == 0 {
		return 0
	}

	return numerator / denominator
}

func (spc *StatisticalProcessControl) calculateCapability(data []float64, specification []float64) ProcessCapability {
	if len(specification) < 2 {
		return ProcessCapability{}
	}

	usl := specification[1] // Upper Specification Limit
	lsl := specification[0] // Lower Specification Limit

	mean := spc.mean(data)
	stdDev := spc.stdDev(data)

	// Cp (Process Capability)
	cp := (usl - lsl) / (6 * stdDev)

	// Cpk (Process Capability Index)
	cpkUpper := (usl - mean) / (3 * stdDev)
	cpkLower := (mean - lsl) / (3 * stdDev)
	cpk := math.Min(cpkUpper, cpkLower)

	// Cpm (Centered Process Capability)
	target := (usl + lsl) / 2.0
	cpm := (usl - lsl) / (6 * math.Sqrt(stdDev*stdDev+(mean-target)*(mean-target)))

	// Pp (Process Performance)
	pp := cp

	// Ppk (Process Performance Index)
	ppk := cpk

	// Sigma level
	sigma := cpk * 3

	return ProcessCapability{
		Cp:    cp,
		Cpk:   cpk,
		Cpm:   cpm,
		Pp:    pp,
		Ppk:   ppk,
		Sigma: sigma,
	}
}

func (spc *StatisticalProcessControl) determineTrend(data []float64) string {
	if len(data) < 2 {
		return "insufficient_data"
	}

	// Simple linear trend
	slope := 0.0
	for i := 1; i < len(data); i++ {
		slope += data[i] - data[i-1]
	}
	slope /= float64(len(data) - 1)

	if slope > 0.1 {
		return "increasing"
	} else if slope < -0.1 {
		return "decreasing"
	}

	return "stable"
}

func (spc *StatisticalProcessControl) generateRecommendation(violations []SPCViolation, capability ProcessCapability) string {
	if len(violations) == 0 && capability.Cpk > 1.33 {
		return "Process is in control and capable"
	}

	if len(violations) > 0 {
		return "Process is out of control - investigate special causes"
	}

	if capability.Cpk < 1.0 {
		return "Process capability is low - improve process or adjust specifications"
	}

	return "Process is in control but may need improvement"
}

// Control chart constants (D3, D4, B3, B4 factors)
func (spc *StatisticalProcessControl) getD3Factor(n int) float64 {
	factors := map[int]float64{
		2: 0.0, 3: 0.0, 4: 0.0, 5: 0.0, 6: 0.0, 7: 0.076, 8: 0.136, 9: 0.184, 10: 0.223,
	}
	if factor, found := factors[n]; found {
		return factor
	}
	return 0.0
}

func (spc *StatisticalProcessControl) getD4Factor(n int) float64 {
	factors := map[int]float64{
		2: 3.267, 3: 2.575, 4: 2.282, 5: 2.115, 6: 2.004, 7: 1.924, 8: 1.864, 9: 1.816, 10: 1.777,
	}
	if factor, found := factors[n]; found {
		return factor
	}
	return 3.0
}

func (spc *StatisticalProcessControl) getB3Factor(n int) float64 {
	factors := map[int]float64{
		2: 0.0, 3: 0.0, 4: 0.0, 5: 0.0, 6: 0.03, 7: 0.118, 8: 0.185, 9: 0.239, 10: 0.284,
	}
	if factor, found := factors[n]; found {
		return factor
	}
	return 0.0
}

func (spc *StatisticalProcessControl) getB4Factor(n int) float64 {
	factors := map[int]float64{
		2: 3.267, 3: 2.568, 4: 2.266, 5: 2.089, 6: 1.97, 7: 1.882, 8: 1.815, 9: 1.761, 10: 1.716,
	}
	if factor, found := factors[n]; found {
		return factor
	}
	return 3.0
}

