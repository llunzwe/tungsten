package ml

import (
	"math"
)

// QuantileRegression implements quantile regression
type QuantileRegression struct {
	Quantile      float64
	Coefficients  []float64
	Intercept     float64
	IsTrained     bool
}

// QuantileResult represents quantile regression result
type QuantileResult struct {
	Prediction   float64
	Quantile     float64
	Confidence   float64
}

// NewQuantileRegression creates a new quantile regression model
func NewQuantileRegression(quantile float64) *QuantileRegression {
	if quantile <= 0 || quantile >= 1 {
		quantile = 0.5 // Median
	}
	return &QuantileRegression{
		Quantile: quantile,
		IsTrained: false,
	}
}

// Fit trains the quantile regression model
func (qr *QuantileRegression) Fit(X [][]float64, y []float64) error {
	if len(X) == 0 || len(y) == 0 || len(X) != len(y) {
		return nil
	}

	qr.Coefficients = make([]float64, len(X[0]))

	// Use iterative reweighted least squares (simplified)
	qr.fitIRLS(X, y)

	qr.IsTrained = true
	return nil
}

// fitIRLS fits using iterative reweighted least squares
func (qr *QuantileRegression) fitIRLS(X [][]float64, y []float64) {
	maxIterations := 100
	tolerance := 1e-6

	// Initialize with median regression
	qr.fitMedianRegression(X, y)

	for iter := 0; iter < maxIterations; iter++ {
		// Calculate residuals
		residuals := make([]float64, len(y))
		for i := 0; i < len(y); i++ {
			prediction := qr.predictSingle(X[i])
			residuals[i] = y[i] - prediction
		}

		// Calculate weights based on quantile loss
		weights := make([]float64, len(y))
		for i, residual := range residuals {
			if residual >= 0 {
				weights[i] = qr.Quantile
			} else {
				weights[i] = 1.0 - qr.Quantile
			}
			// Add small value to avoid division by zero
			weights[i] = math.Max(weights[i], 1e-6)
		}

		// Weighted least squares
		oldCoeffs := make([]float64, len(qr.Coefficients))
		copy(oldCoeffs, qr.Coefficients)

		qr.fitWeightedLeastSquares(X, y, weights)

		// Check convergence
		maxDiff := 0.0
		for i := range qr.Coefficients {
			diff := math.Abs(qr.Coefficients[i] - oldCoeffs[i])
			if diff > maxDiff {
				maxDiff = diff
			}
		}

		if maxDiff < tolerance {
			break
		}
	}
}

// fitMedianRegression fits median regression (quantile = 0.5)
func (qr *QuantileRegression) fitMedianRegression(X [][]float64, y []float64) {
	// Use least absolute deviations (LAD)
	// Simplified: use regular least squares as initialization
	qr.fitLeastSquares(X, y)
}

// fitLeastSquares fits using ordinary least squares
func (qr *QuantileRegression) fitLeastSquares(X [][]float64, y []float64) {
	numFeatures := len(X[0])
	n := len(X)

	// Build design matrix with intercept
	designMatrix := make([][]float64, n)
	for i := 0; i < n; i++ {
		designMatrix[i] = make([]float64, numFeatures+1)
		copy(designMatrix[i], X[i])
		designMatrix[i][numFeatures] = 1.0 // Intercept
	}

	// Solve normal equations
	coeffs := qr.solveNormalEquations(designMatrix, y)

	qr.Coefficients = coeffs[:numFeatures]
	qr.Intercept = coeffs[numFeatures]
}

// fitWeightedLeastSquares fits using weighted least squares
func (qr *QuantileRegression) fitWeightedLeastSquares(X [][]float64, y []float64, weights []float64) {
	numFeatures := len(X[0])
	n := len(X)

	// Build weighted design matrix
	designMatrix := make([][]float64, n)
	weightedY := make([]float64, n)

	for i := 0; i < n; i++ {
		designMatrix[i] = make([]float64, numFeatures+1)
		sqrtWeight := math.Sqrt(weights[i])
		for j := 0; j < numFeatures; j++ {
			designMatrix[i][j] = X[i][j] * sqrtWeight
		}
		designMatrix[i][numFeatures] = sqrtWeight // Intercept
		weightedY[i] = y[i] * sqrtWeight
	}

	// Solve
	coeffs := qr.solveNormalEquations(designMatrix, weightedY)

	qr.Coefficients = coeffs[:numFeatures]
	qr.Intercept = coeffs[numFeatures]
}

// solveNormalEquations solves normal equations
func (qr *QuantileRegression) solveNormalEquations(X [][]float64, y []float64) []float64 {
	if len(X) == 0 || len(X[0]) == 0 {
		return nil
	}

	n := len(X[0]) // Number of features
	m := len(X)     // Number of samples

	// X'X
	XTX := make([][]float64, n)
	for i := 0; i < n; i++ {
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

	// Solve XTX * beta = XTy
	return qr.solveLinearSystem(XTX, XTy)
}

// solveLinearSystem solves linear system
func (qr *QuantileRegression) solveLinearSystem(A [][]float64, b []float64) []float64 {
	n := len(b)
	x := make([]float64, n)

	// Gaussian elimination
	augmented := make([][]float64, n)
	for i := 0; i < n; i++ {
		augmented[i] = make([]float64, n+1)
		for j := 0; j < n; j++ {
			augmented[i][j] = A[i][j]
		}
		augmented[i][n] = b[i]
	}

	// Forward elimination
	for i := 0; i < n; i++ {
		maxRow := i
		for k := i + 1; k < n; k++ {
			if math.Abs(augmented[k][i]) > math.Abs(augmented[maxRow][i]) {
				maxRow = k
			}
		}
		augmented[i], augmented[maxRow] = augmented[maxRow], augmented[i]

		for k := i + 1; k < n; k++ {
			if math.Abs(augmented[i][i]) > 1e-10 {
				factor := augmented[k][i] / augmented[i][i]
				for j := i; j <= n; j++ {
					augmented[k][j] -= factor * augmented[i][j]
				}
			}
		}
	}

	// Back substitution
	for i := n - 1; i >= 0; i-- {
		x[i] = augmented[i][n]
		for j := i + 1; j < n; j++ {
			x[i] -= augmented[i][j] * x[j]
		}
		if math.Abs(augmented[i][i]) > 1e-10 {
			x[i] /= augmented[i][i]
		}
	}

	return x
}

// Predict makes a prediction
func (qr *QuantileRegression) Predict(X []float64) *QuantileResult {
	if !qr.IsTrained {
		return &QuantileResult{Prediction: 0.0}
	}

	prediction := qr.predictSingle(X)

	return &QuantileResult{
		Prediction: prediction,
		Quantile:   qr.Quantile,
		Confidence: 0.8, // Simplified
	}
}

// predictSingle predicts for a single sample
func (qr *QuantileRegression) predictSingle(X []float64) float64 {
	prediction := qr.Intercept
	for i := 0; i < len(X) && i < len(qr.Coefficients); i++ {
		prediction += qr.Coefficients[i] * X[i]
	}
	return prediction
}

