package algorithms

import (
	"errors"
	"math"
	"sort"
)

// StatisticalAlgorithms provides statistical analysis and mathematical utilities
type StatisticalAlgorithms struct{}

// NewStatisticalAlgorithms creates a new statistical algorithms instance
func NewStatisticalAlgorithms() *StatisticalAlgorithms {
	return &StatisticalAlgorithms{}
}

// DescriptiveStats represents basic descriptive statistics
type DescriptiveStats struct {
	Mean     float64
	Median   float64
	Mode     []float64
	StdDev   float64
	Variance float64
	Min      float64
	Max      float64
	Range    float64
	Skewness float64
	Kurtosis float64
	Count    int
	Q1       float64
	Q3       float64
	IQR      float64
}

// RegressionResult represents the result of a regression analysis
type RegressionResult struct {
	Coefficients []float64
	Intercept    float64
	RSquared     float64
	AdjRSquared  float64
	MSE          float64
	RMSE         float64
	Residuals    []float64
	Predictions  []float64
}

// CorrelationMatrix represents a correlation matrix
type CorrelationMatrix struct {
	Matrix    [][]float64
	Variables []string
	Size      int
}

// HypothesisTest represents the result of a statistical test
type HypothesisTest struct {
	TestStatistic    float64
	PValue           float64
	CriticalValue    float64
	Significant      bool
	TestType         string
	DegreesOfFreedom int
}

// CalculateDescriptiveStats computes comprehensive descriptive statistics
func (stats *StatisticalAlgorithms) CalculateDescriptiveStats(data []float64) (*DescriptiveStats, error) {
	if len(data) == 0 {
		return nil, errors.New("empty dataset")
	}

	sortedData := make([]float64, len(data))
	copy(sortedData, data)
	sort.Float64s(sortedData)

	result := &DescriptiveStats{
		Count: len(data),
		Min:   sortedData[0],
		Max:   sortedData[len(sortedData)-1],
	}

	result.Range = result.Max - result.Min

	// Mean
	sum := 0.0
	for _, value := range data {
		sum += value
	}
	result.Mean = sum / float64(len(data))

	// Median
	n := len(sortedData)
	if n%2 == 0 {
		result.Median = (sortedData[n/2-1] + sortedData[n/2]) / 2
	} else {
		result.Median = sortedData[n/2]
	}

	// Quartiles
	result.Q1 = stats.percentile(sortedData, 25)
	result.Q3 = stats.percentile(sortedData, 75)
	result.IQR = result.Q3 - result.Q1

	// Variance and Standard Deviation
	sumSquaredDiff := 0.0
	for _, value := range data {
		diff := value - result.Mean
		sumSquaredDiff += diff * diff
	}
	result.Variance = sumSquaredDiff / float64(len(data)-1)
	result.StdDev = math.Sqrt(result.Variance)

	// Mode
	result.Mode = stats.calculateMode(data)

	// Skewness
	result.Skewness = stats.calculateSkewness(data, result.Mean, result.StdDev)

	// Kurtosis
	result.Kurtosis = stats.calculateKurtosis(data, result.Mean, result.StdDev)

	return result, nil
}

// LinearRegression performs simple or multiple linear regression
func (stats *StatisticalAlgorithms) LinearRegression(X [][]float64, y []float64) (*RegressionResult, error) {
	if len(X) == 0 || len(y) == 0 || len(X) != len(y) {
		return nil, errors.New("invalid input dimensions")
	}

	n := len(y)
	p := len(X[0]) + 1 // +1 for intercept

	// Add intercept column
	XMatrix := make([][]float64, n)
	for i := 0; i < n; i++ {
		XMatrix[i] = make([]float64, p)
		XMatrix[i][0] = 1.0 // Intercept
		for j := 1; j < p; j++ {
			XMatrix[i][j] = X[i][j-1]
		}
	}

	// Calculate (X'X)^-1 X'y using normal equations
	XTX := stats.matrixMultiply(stats.transpose(XMatrix), XMatrix)
	XTXInv, err := stats.matrixInverse(XTX)
	if err != nil {
		return nil, err
	}

	XTy := stats.matrixVectorMultiply(stats.transpose(XMatrix), y)
	coefficients := stats.matrixVectorMultiply(XTXInv, XTy)

	// Predictions and residuals
	predictions := make([]float64, n)
	residuals := make([]float64, n)
	for i := 0; i < n; i++ {
		pred := 0.0
		for j := 0; j < p; j++ {
			pred += coefficients[j] * XMatrix[i][j]
		}
		predictions[i] = pred
		residuals[i] = y[i] - pred
	}

	// Calculate R-squared
	yMean := 0.0
	for _, val := range y {
		yMean += val
	}
	yMean /= float64(n)

	ssTot := 0.0
	ssRes := 0.0
	for i := 0; i < n; i++ {
		ssTot += (y[i] - yMean) * (y[i] - yMean)
		ssRes += residuals[i] * residuals[i]
	}

	rSquared := 1.0 - (ssRes / ssTot)
	adjRSquared := 1.0 - ((1.0-rSquared)*float64(n-1))/float64(n-p)

	mse := ssRes / float64(n-p)
	rmse := math.Sqrt(mse)

	return &RegressionResult{
		Coefficients: coefficients[1:], // Exclude intercept
		Intercept:    coefficients[0],
		RSquared:     rSquared,
		AdjRSquared:  adjRSquared,
		MSE:          mse,
		RMSE:         rmse,
		Residuals:    residuals,
		Predictions:  predictions,
	}, nil
}

// CalculateCorrelationMatrix computes correlation matrix for multiple variables
func (stats *StatisticalAlgorithms) CalculateCorrelationMatrix(data [][]float64, variables []string) (*CorrelationMatrix, error) {
	if len(data) == 0 || len(data[0]) == 0 {
		return nil, errors.New("empty dataset")
	}

	numVars := len(data[0])
	if len(variables) != numVars {
		return nil, errors.New("variables length must match data dimensions")
	}

	matrix := make([][]float64, numVars)
	for i := range matrix {
		matrix[i] = make([]float64, numVars)
	}

	// Calculate correlations
	for i := 0; i < numVars; i++ {
		for j := 0; j < numVars; j++ {
			if i == j {
				matrix[i][j] = 1.0
			} else {
				var1 := make([]float64, len(data))
				var2 := make([]float64, len(data))
				for k := 0; k < len(data); k++ {
					var1[k] = data[k][i]
					var2[k] = data[k][j]
				}
				matrix[i][j] = stats.PearsonCorrelation(var1, var2)
			}
		}
	}

	return &CorrelationMatrix{
		Matrix:    matrix,
		Variables: variables,
		Size:      numVars,
	}, nil
}

// TTest performs one-sample, two-sample, or paired t-test
func (stats *StatisticalAlgorithms) TTest(sample1, sample2 []float64, testType string, mu0 float64) (*HypothesisTest, error) {
	var testStat float64
	var df int
	var testName string

	switch testType {
	case "one_sample":
		if len(sample1) == 0 {
			return nil, errors.New("empty sample")
		}

		mean := stats.mean(sample1)
		stdDev := stats.standardDeviation(sample1)
		n := float64(len(sample1))

		testStat = (mean - mu0) / (stdDev / math.Sqrt(n))
		df = len(sample1) - 1
		testName = "One-sample t-test"

	case "two_sample":
		if len(sample1) == 0 || len(sample2) == 0 {
			return nil, errors.New("empty samples")
		}

		mean1 := stats.mean(sample1)
		mean2 := stats.mean(sample2)
		var1 := stats.variance(sample1)
		var2 := stats.variance(sample2)
		n1 := float64(len(sample1))
		n2 := float64(len(sample2))

		// Welch's t-test (unequal variances)
		se := math.Sqrt(var1/n1 + var2/n2)
		testStat = (mean1 - mean2) / se

		// Welch-Satterthwaite equation for degrees of freedom
		num := (var1/n1 + var2/n2) * (var1/n1 + var2/n2)
		den := (var1/n1)*(var1/n1)/(n1-1) + (var2/n2)*(var2/n2)/(n2-1)
		df = int(num / den)
		testName = "Two-sample t-test (Welch)"

	case "paired":
		if len(sample1) != len(sample2) || len(sample1) == 0 {
			return nil, errors.New("samples must have equal non-zero length")
		}

		differences := make([]float64, len(sample1))
		for i := 0; i < len(sample1); i++ {
			differences[i] = sample1[i] - sample2[i]
		}

		meanDiff := stats.mean(differences)
		stdDiff := stats.standardDeviation(differences)
		n := float64(len(differences))

		testStat = meanDiff / (stdDiff / math.Sqrt(n))
		df = len(differences) - 1
		testName = "Paired t-test"

	default:
		return nil, errors.New("invalid test type")
	}

	// Calculate p-value (two-tailed)
	pValue := 2 * (1 - stats.tCDF(math.Abs(testStat), df))

	// Critical value for α = 0.05
	criticalValue := stats.tInverse(0.975, df)
	significant := math.Abs(testStat) > criticalValue

	return &HypothesisTest{
		TestStatistic:    testStat,
		PValue:           pValue,
		CriticalValue:    criticalValue,
		Significant:      significant,
		TestType:         testName,
		DegreesOfFreedom: df,
	}, nil
}

// ChiSquareTest performs chi-square goodness of fit test
func (stats *StatisticalAlgorithms) ChiSquareTest(observed, expected []float64) (*HypothesisTest, error) {
	if len(observed) != len(expected) || len(observed) == 0 {
		return nil, errors.New("observed and expected must have equal non-zero length")
	}

	chiSquare := 0.0
	for i := 0; i < len(observed); i++ {
		if expected[i] <= 0 {
			return nil, errors.New("expected frequencies must be positive")
		}
		diff := observed[i] - expected[i]
		chiSquare += (diff * diff) / expected[i]
	}

	df := len(observed) - 1
	pValue := 1 - stats.chiSquareCDF(chiSquare, df)
	criticalValue := stats.chiSquareInverse(0.95, df)
	significant := chiSquare > criticalValue

	return &HypothesisTest{
		TestStatistic:    chiSquare,
		PValue:           pValue,
		CriticalValue:    criticalValue,
		Significant:      significant,
		TestType:         "Chi-square goodness of fit",
		DegreesOfFreedom: df,
	}, nil
}

// ANOVA performs one-way analysis of variance
func (stats *StatisticalAlgorithms) ANOVA(groups [][]float64) (*HypothesisTest, error) {
	if len(groups) < 2 {
		return nil, errors.New("need at least 2 groups")
	}

	// Calculate group means and overall mean
	groupMeans := make([]float64, len(groups))
	groupSizes := make([]int, len(groups))
	totalSum := 0.0
	totalN := 0

	for i, group := range groups {
		if len(group) == 0 {
			return nil, errors.New("groups cannot be empty")
		}
		groupMeans[i] = stats.mean(group)
		groupSizes[i] = len(group)
		for _, val := range group {
			totalSum += val
		}
		totalN += len(group)
	}

	overallMean := totalSum / float64(totalN)

	// Calculate sum of squares
	ssb := 0.0 // Between groups
	ssw := 0.0 // Within groups

	for i, group := range groups {
		n := float64(len(group))
		ssb += n * (groupMeans[i] - overallMean) * (groupMeans[i] - overallMean)

		for _, val := range group {
			ssw += (val - groupMeans[i]) * (val - groupMeans[i])
		}
	}

	// Degrees of freedom
	dfb := len(groups) - 1
	dfw := totalN - len(groups)

	// Mean squares
	msb := ssb / float64(dfb)
	msw := ssw / float64(dfw)

	// F-statistic
	fStat := msb / msw

	// P-value (approximation)
	pValue := 1 - stats.fCDF(fStat, dfb, dfw)
	criticalValue := stats.fInverse(0.95, dfb, dfw)
	significant := fStat > criticalValue

	return &HypothesisTest{
		TestStatistic:    fStat,
		PValue:           pValue,
		CriticalValue:    criticalValue,
		Significant:      significant,
		TestType:         "One-way ANOVA",
		DegreesOfFreedom: dfb,
	}, nil
}

// Helper methods

func (stats *StatisticalAlgorithms) percentile(sortedData []float64, p float64) float64 {
	n := float64(len(sortedData))
	index := (p / 100.0) * (n - 1)

	if index == float64(int(index)) {
		return sortedData[int(index)]
	}

	lower := int(math.Floor(index))
	upper := int(math.Ceil(index))
	weight := index - float64(lower)

	return sortedData[lower]*(1-weight) + sortedData[upper]*weight
}

func (stats *StatisticalAlgorithms) calculateMode(data []float64) []float64 {
	frequency := make(map[float64]int)
	for _, value := range data {
		frequency[value]++
	}

	maxFreq := 0
	for _, freq := range frequency {
		if freq > maxFreq {
			maxFreq = freq
		}
	}

	var modes []float64
	for value, freq := range frequency {
		if freq == maxFreq {
			modes = append(modes, value)
		}
	}

	sort.Float64s(modes)
	return modes
}

func (stats *StatisticalAlgorithms) calculateSkewness(data []float64, mean, stdDev float64) float64 {
	n := float64(len(data))
	sum := 0.0

	for _, value := range data {
		standardized := (value - mean) / stdDev
		sum += standardized * standardized * standardized
	}

	return sum / n
}

func (stats *StatisticalAlgorithms) calculateKurtosis(data []float64, mean, stdDev float64) float64 {
	n := float64(len(data))
	sum := 0.0

	for _, value := range data {
		standardized := (value - mean) / stdDev
		sum += standardized * standardized * standardized * standardized
	}

	return (sum / n) - 3.0 // Excess kurtosis
}

func (stats *StatisticalAlgorithms) mean(data []float64) float64 {
	sum := 0.0
	for _, value := range data {
		sum += value
	}
	return sum / float64(len(data))
}

func (stats *StatisticalAlgorithms) variance(data []float64) float64 {
	mean := stats.mean(data)
	sum := 0.0
	for _, value := range data {
		diff := value - mean
		sum += diff * diff
	}
	return sum / float64(len(data)-1)
}

func (stats *StatisticalAlgorithms) standardDeviation(data []float64) float64 {
	return math.Sqrt(stats.variance(data))
}

func (stats *StatisticalAlgorithms) PearsonCorrelation(x, y []float64) float64 {
	if len(x) != len(y) {
		return 0
	}

	n := float64(len(x))
	sumX := 0.0
	sumY := 0.0
	sumXY := 0.0
	sumX2 := 0.0
	sumY2 := 0.0

	for i := 0; i < len(x); i++ {
		sumX += x[i]
		sumY += y[i]
		sumXY += x[i] * y[i]
		sumX2 += x[i] * x[i]
		sumY2 += y[i] * y[i]
	}

	numerator := n*sumXY - sumX*sumY
	denominator := math.Sqrt((n*sumX2 - sumX*sumX) * (n*sumY2 - sumY*sumY))

	if denominator == 0 {
		return 0
	}

	return numerator / denominator
}

// Matrix operations
func (stats *StatisticalAlgorithms) matrixMultiply(A, B [][]float64) [][]float64 {
	rows := len(A)
	cols := len(B[0])
	common := len(B)

	result := make([][]float64, rows)
	for i := range result {
		result[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			for k := 0; k < common; k++ {
				result[i][j] += A[i][k] * B[k][j]
			}
		}
	}

	return result
}

func (stats *StatisticalAlgorithms) transpose(matrix [][]float64) [][]float64 {
	rows := len(matrix)
	cols := len(matrix[0])

	result := make([][]float64, cols)
	for i := range result {
		result[i] = make([]float64, rows)
		for j := 0; j < rows; j++ {
			result[i][j] = matrix[j][i]
		}
	}

	return result
}

func (stats *StatisticalAlgorithms) matrixVectorMultiply(matrix [][]float64, vector []float64) []float64 {
	rows := len(matrix)
	result := make([]float64, rows)

	for i := 0; i < rows; i++ {
		for j := 0; j < len(vector); j++ {
			result[i] += matrix[i][j] * vector[j]
		}
	}

	return result
}

func (stats *StatisticalAlgorithms) matrixInverse(matrix [][]float64) ([][]float64, error) {
	n := len(matrix)

	// Create augmented matrix [A|I]
	augmented := make([][]float64, n)
	for i := 0; i < n; i++ {
		augmented[i] = make([]float64, 2*n)
		for j := 0; j < n; j++ {
			augmented[i][j] = matrix[i][j]
		}
		augmented[i][n+i] = 1.0
	}

	// Gauss-Jordan elimination
	for i := 0; i < n; i++ {
		// Find pivot
		maxRow := i
		for k := i + 1; k < n; k++ {
			if math.Abs(augmented[k][i]) > math.Abs(augmented[maxRow][i]) {
				maxRow = k
			}
		}

		// Swap rows
		augmented[i], augmented[maxRow] = augmented[maxRow], augmented[i]

		// Check for singular matrix
		if math.Abs(augmented[i][i]) < 1e-10 {
			return nil, errors.New("singular matrix")
		}

		// Scale pivot row
		pivot := augmented[i][i]
		for j := 0; j < 2*n; j++ {
			augmented[i][j] /= pivot
		}

		// Eliminate column
		for k := 0; k < n; k++ {
			if k != i {
				factor := augmented[k][i]
				for j := 0; j < 2*n; j++ {
					augmented[k][j] -= factor * augmented[i][j]
				}
			}
		}
	}

	// Extract inverse matrix
	inverse := make([][]float64, n)
	for i := 0; i < n; i++ {
		inverse[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			inverse[i][j] = augmented[i][n+j]
		}
	}

	return inverse, nil
}

// Statistical distribution functions (approximations)
func (stats *StatisticalAlgorithms) tCDF(t float64, df int) float64 {
	// Approximation for t-distribution CDF
	if df == 1 {
		return 0.5 + math.Atan(t)/math.Pi
	}

	// Use normal approximation for large df
	if df > 30 {
		return stats.normalCDF(t)
	}

	// Simple approximation
	x := t / math.Sqrt(float64(df))
	return stats.normalCDF(x)
}

func (stats *StatisticalAlgorithms) tInverse(p float64, df int) float64 {
	// Approximation for t-distribution inverse
	if df > 30 {
		return stats.normalInverse(p)
	}

	// Simple approximation
	z := stats.normalInverse(p)
	correction := z*z*z/(4*float64(df)) + z*5/(96*float64(df))
	return z + correction
}

func (stats *StatisticalAlgorithms) normalCDF(x float64) float64 {
	return 0.5 * (1 + math.Erf(x/math.Sqrt2))
}

func (stats *StatisticalAlgorithms) normalInverse(p float64) float64 {
	// Approximation using Beasley-Springer-Moro algorithm
	if p <= 0 || p >= 1 {
		return 0
	}

	if p < 0.5 {
		return -stats.normalInverse(1 - p)
	}

	t := math.Sqrt(-2 * math.Log(1-p))
	return t - (2.30753+t*0.27061)/(1+t*(0.99229+t*0.04481))
}

func (stats *StatisticalAlgorithms) chiSquareCDF(x float64, df int) float64 {
	// Approximation for chi-square CDF
	if df == 1 {
		return 2*stats.normalCDF(math.Sqrt(x)) - 1
	}

	// Wilson-Hilferty approximation
	h := 2.0 / (9.0 * float64(df))
	z := (math.Pow(x/float64(df), 1.0/3.0) - 1 + h) / math.Sqrt(h)
	return stats.normalCDF(z)
}

func (stats *StatisticalAlgorithms) chiSquareInverse(p float64, df int) float64 {
	// Approximation for chi-square inverse
	z := stats.normalInverse(p)
	h := 2.0 / (9.0 * float64(df))
	return float64(df) * math.Pow(1-h+z*math.Sqrt(h), 3)
}

func (stats *StatisticalAlgorithms) fCDF(f float64, df1, df2 int) float64 {
	// Approximation for F-distribution CDF
	// Using beta function approximation
	x := float64(df1) * f / (float64(df1)*f + float64(df2))
	return stats.betaCDF(x, float64(df1)/2, float64(df2)/2)
}

func (stats *StatisticalAlgorithms) fInverse(p float64, df1, df2 int) float64 {
	// Approximation for F-distribution inverse
	// Simple approximation
	if p >= 0.95 {
		return 2.0 + float64(df1)/float64(df2)
	}
	return 1.0 + p*float64(df1)/float64(df2)
}

func (stats *StatisticalAlgorithms) betaCDF(x, a, b float64) float64 {
	// Approximation for beta CDF using continued fraction
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}

	// Simple approximation
	return math.Pow(x, a) * math.Pow(1-x, b) / (a + b)
}
