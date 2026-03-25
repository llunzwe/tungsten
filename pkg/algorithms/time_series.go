package algorithms

import (
	"errors"
	"math"
	"sort"
)

// TimeSeriesAlgorithms provides time series analysis and forecasting
type TimeSeriesAlgorithms struct{}

// NewTimeSeriesAlgorithms creates a new time series algorithms instance
func NewTimeSeriesAlgorithms() *TimeSeriesAlgorithms {
	return &TimeSeriesAlgorithms{}
}

// TimeSeriesData represents time series data point
type TimeSeriesData struct {
	Timestamp int64
	Value     float64
}

// ForecastResult represents forecasting results
type ForecastResult struct {
	Predictions     []float64
	ConfidenceUpper []float64
	ConfidenceLower []float64
	Method          string
	MAE             float64
	RMSE            float64
	MAPE            float64
}

// SeasonalDecomposition represents seasonal decomposition results
type SeasonalDecomposition struct {
	Trend    []float64
	Seasonal []float64
	Residual []float64
	Period   int
}

// AnomalyDetectionResult represents anomaly detection results
type AnomalyDetectionResult struct {
	Anomalies []int     // Indices of anomalous points
	Scores    []float64 // Anomaly scores
	Threshold float64   // Detection threshold
	Method    string
}

// MovingAverage calculates simple moving average
func (ts *TimeSeriesAlgorithms) MovingAverage(data []float64, window int) ([]float64, error) {
	if window <= 0 || window > len(data) {
		return nil, errors.New("invalid window size")
	}

	result := make([]float64, len(data)-window+1)

	for i := 0; i <= len(data)-window; i++ {
		sum := 0.0
		for j := i; j < i+window; j++ {
			sum += data[j]
		}
		result[i] = sum / float64(window)
	}

	return result, nil
}

// ExponentialSmoothing performs exponential smoothing
func (ts *TimeSeriesAlgorithms) ExponentialSmoothing(data []float64, alpha float64) ([]float64, error) {
	if alpha <= 0 || alpha > 1 {
		return nil, errors.New("alpha must be between 0 and 1")
	}

	if len(data) == 0 {
		return nil, errors.New("empty data")
	}

	result := make([]float64, len(data))
	result[0] = data[0]

	for i := 1; i < len(data); i++ {
		result[i] = alpha*data[i] + (1-alpha)*result[i-1]
	}

	return result, nil
}

// HoltWinters performs Holt-Winters exponential smoothing
func (ts *TimeSeriesAlgorithms) HoltWinters(data []float64, alpha, beta, gamma float64, period int, forecast int) (*ForecastResult, error) {
	if len(data) < 2*period {
		return nil, errors.New("insufficient data for seasonal analysis")
	}

	n := len(data)
	level := make([]float64, n)
	trend := make([]float64, n)
	seasonal := make([]float64, n+forecast)

	// Initialize seasonal factors
	for i := 0; i < period; i++ {
		sum := 0.0
		count := 0
		for j := i; j < n; j += period {
			sum += data[j]
			count++
		}
		if count > 0 {
			seasonal[i] = sum / float64(count)
		}
	}

	// Normalize seasonal factors
	seasonalSum := 0.0
	for i := 0; i < period; i++ {
		seasonalSum += seasonal[i]
	}
	seasonalMean := seasonalSum / float64(period)
	for i := 0; i < period; i++ {
		seasonal[i] /= seasonalMean
	}

	// Initialize level and trend
	level[0] = data[0] / seasonal[0]
	if n > 1 {
		trend[0] = (data[1]/seasonal[1] - level[0])
	}

	// Holt-Winters equations
	for i := 1; i < n; i++ {
		prevLevel := level[i-1]
		prevTrend := trend[i-1]

		level[i] = alpha*(data[i]/seasonal[i]) + (1-alpha)*(prevLevel+prevTrend)
		trend[i] = beta*(level[i]-prevLevel) + (1-beta)*prevTrend
		seasonal[i] = gamma*(data[i]/level[i]) + (1-gamma)*seasonal[i-period]
	}

	// Extend seasonal pattern for forecasting
	for i := n; i < n+forecast; i++ {
		seasonal[i] = seasonal[i-period]
	}

	// Generate forecasts
	predictions := make([]float64, forecast)
	for i := 0; i < forecast; i++ {
		predictions[i] = (level[n-1] + float64(i+1)*trend[n-1]) * seasonal[n+i]
	}

	// Calculate confidence intervals (simplified)
	residuals := make([]float64, n)
	for i := 0; i < n; i++ {
		fitted := level[i] * seasonal[i]
		residuals[i] = data[i] - fitted
	}

	residualStd := ts.standardDeviation(residuals)
	confidenceUpper := make([]float64, forecast)
	confidenceLower := make([]float64, forecast)

	for i := 0; i < forecast; i++ {
		margin := 1.96 * residualStd * math.Sqrt(float64(i+1))
		confidenceUpper[i] = predictions[i] + margin
		confidenceLower[i] = predictions[i] - margin
	}

	return &ForecastResult{
		Predictions:     predictions,
		ConfidenceUpper: confidenceUpper,
		ConfidenceLower: confidenceLower,
		Method:          "Holt-Winters",
		RMSE:            residualStd,
	}, nil
}

// ARIMA performs ARIMA modeling (simplified implementation)
func (ts *TimeSeriesAlgorithms) ARIMA(data []float64, p, d, q int, forecast int) (*ForecastResult, error) {
	if len(data) < p+d+q+1 {
		return nil, errors.New("insufficient data for ARIMA model")
	}

	// Differencing
	diffData := make([]float64, len(data))
	copy(diffData, data)

	for diff := 0; diff < d; diff++ {
		newData := make([]float64, len(diffData)-1)
		for i := 1; i < len(diffData); i++ {
			newData[i-1] = diffData[i] - diffData[i-1]
		}
		diffData = newData
	}

	// Simplified AR model estimation
	n := len(diffData)
	if n < p+1 {
		return nil, errors.New("insufficient data after differencing")
	}

	// Estimate AR coefficients using least squares
	X := make([][]float64, n-p)
	y := make([]float64, n-p)

	for i := p; i < n; i++ {
		X[i-p] = make([]float64, p)
		for j := 0; j < p; j++ {
			X[i-p][j] = diffData[i-j-1]
		}
		y[i-p] = diffData[i]
	}

	// Simple least squares solution
	coeffs := ts.leastSquares(X, y)

	// Generate forecasts
	predictions := make([]float64, forecast)
	lastValues := make([]float64, p)

	// Initialize with last p values
	for i := 0; i < p && i < len(diffData); i++ {
		lastValues[i] = diffData[len(diffData)-1-i]
	}

	for i := 0; i < forecast; i++ {
		pred := 0.0
		for j := 0; j < p && j < len(coeffs); j++ {
			pred += coeffs[j] * lastValues[j]
		}
		predictions[i] = pred

		// Update last values
		for j := p - 1; j > 0; j-- {
			lastValues[j] = lastValues[j-1]
		}
		lastValues[0] = pred
	}

	// Integrate back if differencing was applied
	if d > 0 {
		// Simple integration (add back the trend)
		lastOriginal := data[len(data)-1]
		for i := 0; i < forecast; i++ {
			predictions[i] += lastOriginal
			lastOriginal = predictions[i]
		}
	}

	// Calculate residuals and error metrics
	residuals := make([]float64, len(y))
	for i := 0; i < len(y); i++ {
		pred := 0.0
		for j := 0; j < p && j < len(coeffs); j++ {
			if i-j >= 0 {
				pred += coeffs[j] * diffData[i-j]
			}
		}
		residuals[i] = y[i] - pred
	}

	rmse := ts.rootMeanSquareError(residuals)

	return &ForecastResult{
		Predictions: predictions,
		Method:      "ARIMA",
		RMSE:        rmse,
	}, nil
}

// SeasonalDecompose performs seasonal decomposition
func (ts *TimeSeriesAlgorithms) SeasonalDecompose(data []float64, period int) (*SeasonalDecomposition, error) {
	if period <= 1 || len(data) < 2*period {
		return nil, errors.New("invalid period or insufficient data")
	}

	n := len(data)
	trend := make([]float64, n)
	seasonal := make([]float64, n)
	residual := make([]float64, n)

	// Calculate trend using centered moving average
	halfPeriod := period / 2
	for i := halfPeriod; i < n-halfPeriod; i++ {
		sum := 0.0
		for j := i - halfPeriod; j <= i+halfPeriod; j++ {
			sum += data[j]
		}
		trend[i] = sum / float64(period)
	}

	// Extrapolate trend to edges
	for i := 0; i < halfPeriod; i++ {
		trend[i] = trend[halfPeriod]
	}
	for i := n - halfPeriod; i < n; i++ {
		trend[i] = trend[n-halfPeriod-1]
	}

	// Calculate seasonal component
	seasonalSums := make([]float64, period)
	seasonalCounts := make([]int, period)

	for i := 0; i < n; i++ {
		if trend[i] != 0 {
			detrended := data[i] - trend[i]
			seasonIndex := i % period
			seasonalSums[seasonIndex] += detrended
			seasonalCounts[seasonIndex]++
		}
	}

	// Average seasonal components
	avgSeasonal := make([]float64, period)
	for i := 0; i < period; i++ {
		if seasonalCounts[i] > 0 {
			avgSeasonal[i] = seasonalSums[i] / float64(seasonalCounts[i])
		}
	}

	// Apply seasonal pattern
	for i := 0; i < n; i++ {
		seasonal[i] = avgSeasonal[i%period]
		residual[i] = data[i] - trend[i] - seasonal[i]
	}

	return &SeasonalDecomposition{
		Trend:    trend,
		Seasonal: seasonal,
		Residual: residual,
		Period:   period,
	}, nil
}

// DetectAnomalies detects anomalies in time series data
func (ts *TimeSeriesAlgorithms) DetectAnomalies(data []float64, method string, threshold float64) (*AnomalyDetectionResult, error) {
	if len(data) == 0 {
		return nil, errors.New("empty data")
	}

	var anomalies []int
	var scores []float64

	switch method {
	case "zscore":
		mean := ts.mean(data)
		std := ts.standardDeviation(data)

		scores = make([]float64, len(data))
		for i, value := range data {
			scores[i] = math.Abs((value - mean) / std)
			if scores[i] > threshold {
				anomalies = append(anomalies, i)
			}
		}

	case "iqr":
		sortedData := make([]float64, len(data))
		copy(sortedData, data)
		sort.Float64s(sortedData)

		q1 := ts.percentile(sortedData, 25)
		q3 := ts.percentile(sortedData, 75)
		iqr := q3 - q1

		lowerBound := q1 - 1.5*iqr
		upperBound := q3 + 1.5*iqr

		scores = make([]float64, len(data))
		for i, value := range data {
			if value < lowerBound {
				scores[i] = (lowerBound - value) / iqr
			} else if value > upperBound {
				scores[i] = (value - upperBound) / iqr
			} else {
				scores[i] = 0
			}

			if scores[i] > threshold {
				anomalies = append(anomalies, i)
			}
		}

	case "isolation":
		// Simplified isolation forest
		scores = ts.isolationForestScores(data)
		for i, score := range scores {
			if score > threshold {
				anomalies = append(anomalies, i)
			}
		}

	default:
		return nil, errors.New("unsupported anomaly detection method")
	}

	return &AnomalyDetectionResult{
		Anomalies: anomalies,
		Scores:    scores,
		Threshold: threshold,
		Method:    method,
	}, nil
}

// ChangePointDetection detects change points in time series
func (ts *TimeSeriesAlgorithms) ChangePointDetection(data []float64, minSegmentLength int) ([]int, error) {
	if len(data) < 2*minSegmentLength {
		return nil, errors.New("insufficient data for change point detection")
	}

	var changePoints []int

	// Simple variance-based change point detection
	for i := minSegmentLength; i < len(data)-minSegmentLength; i++ {
		leftSegment := data[i-minSegmentLength : i]
		rightSegment := data[i : i+minSegmentLength]

		leftVar := ts.variance(leftSegment)
		rightVar := ts.variance(rightSegment)

		// Test for significant difference in variance
		ratio := math.Max(leftVar, rightVar) / math.Min(leftVar, rightVar)
		if ratio > 2.0 { // Threshold for change detection
			changePoints = append(changePoints, i)
		}
	}

	return changePoints, nil
}

// CrossCorrelation calculates cross-correlation between two time series
func (ts *TimeSeriesAlgorithms) CrossCorrelation(x, y []float64, maxLag int) ([]float64, error) {
	if len(x) != len(y) {
		return nil, errors.New("time series must have equal length")
	}

	n := len(x)
	if maxLag >= n {
		maxLag = n - 1
	}

	correlations := make([]float64, 2*maxLag+1)

	// Calculate mean and standard deviation
	meanX := ts.mean(x)
	meanY := ts.mean(y)
	stdX := ts.standardDeviation(x)
	stdY := ts.standardDeviation(y)

	for lag := -maxLag; lag <= maxLag; lag++ {
		sum := 0.0
		count := 0

		for i := 0; i < n; i++ {
			j := i + lag
			if j >= 0 && j < n {
				sum += (x[i] - meanX) * (y[j] - meanY)
				count++
			}
		}

		if count > 0 && stdX > 0 && stdY > 0 {
			correlations[lag+maxLag] = sum / (float64(count) * stdX * stdY)
		}
	}

	return correlations, nil
}

// Helper methods

func (ts *TimeSeriesAlgorithms) mean(data []float64) float64 {
	sum := 0.0
	for _, value := range data {
		sum += value
	}
	return sum / float64(len(data))
}

func (ts *TimeSeriesAlgorithms) variance(data []float64) float64 {
	mean := ts.mean(data)
	sum := 0.0
	for _, value := range data {
		diff := value - mean
		sum += diff * diff
	}
	return sum / float64(len(data)-1)
}

func (ts *TimeSeriesAlgorithms) standardDeviation(data []float64) float64 {
	return math.Sqrt(ts.variance(data))
}

func (ts *TimeSeriesAlgorithms) percentile(sortedData []float64, p float64) float64 {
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

func (ts *TimeSeriesAlgorithms) leastSquares(X [][]float64, y []float64) []float64 {
	// Simple least squares solution: (X'X)^-1 X'y
	if len(X) == 0 || len(X[0]) == 0 {
		return []float64{}
	}

	m := len(X)    // number of observations
	n := len(X[0]) // number of features

	// X'X
	XTX := make([][]float64, n)
	for i := range XTX {
		XTX[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			for k := 0; k < m; k++ {
				XTX[i][j] += X[k][i] * X[k][j]
			}
		}
	}

	// X'y
	XTy := make([]float64, n)
	for i := 0; i < n; i++ {
		for k := 0; k < m; k++ {
			XTy[i] += X[k][i] * y[k]
		}
	}

	// Solve using Gaussian elimination (simplified)
	return ts.gaussianElimination(XTX, XTy)
}

func (ts *TimeSeriesAlgorithms) gaussianElimination(A [][]float64, b []float64) []float64 {
	n := len(b)
	x := make([]float64, n)

	// Forward elimination
	for i := 0; i < n; i++ {
		// Find pivot
		maxRow := i
		for k := i + 1; k < n; k++ {
			if math.Abs(A[k][i]) > math.Abs(A[maxRow][i]) {
				maxRow = k
			}
		}

		// Swap rows
		A[i], A[maxRow] = A[maxRow], A[i]
		b[i], b[maxRow] = b[maxRow], b[i]

		// Make all rows below this one 0 in current column
		for k := i + 1; k < n; k++ {
			if math.Abs(A[i][i]) < 1e-10 {
				continue
			}
			factor := A[k][i] / A[i][i]
			for j := i; j < n; j++ {
				A[k][j] -= factor * A[i][j]
			}
			b[k] -= factor * b[i]
		}
	}

	// Back substitution
	for i := n - 1; i >= 0; i-- {
		x[i] = b[i]
		for j := i + 1; j < n; j++ {
			x[i] -= A[i][j] * x[j]
		}
		if math.Abs(A[i][i]) > 1e-10 {
			x[i] /= A[i][i]
		}
	}

	return x
}

func (ts *TimeSeriesAlgorithms) rootMeanSquareError(residuals []float64) float64 {
	sum := 0.0
	for _, r := range residuals {
		sum += r * r
	}
	return math.Sqrt(sum / float64(len(residuals)))
}

func (ts *TimeSeriesAlgorithms) isolationForestScores(data []float64) []float64 {
	// Simplified isolation forest scoring
	n := len(data)
	scores := make([]float64, n)

	// Calculate average path length for each point
	for i := 0; i < n; i++ {
		pathLength := 0.0
		value := data[i]

		// Simulate isolation tree traversal
		min := data[0]
		max := data[0]
		for _, v := range data {
			if v < min {
				min = v
			}
			if v > max {
				max = v
			}
		}

		// Simple path length estimation
		for depth := 0; depth < 10; depth++ {
			mid := (min + max) / 2
			if value < mid {
				max = mid
			} else {
				min = mid
			}
			pathLength++

			if max-min < 1e-6 {
				break
			}
		}

		// Normalize score
		expectedLength := 2 * (math.Log(float64(n-1)) + 0.5772156649) // Euler's constant
		scores[i] = math.Pow(2, -pathLength/expectedLength)
	}

	return scores
}
