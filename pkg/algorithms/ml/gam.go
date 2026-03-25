package ml

import (
	"math"
)

// GAM implements Generalized Additive Models
type GAM struct {
	Smoothers    []Smoother
	Coefficients []float64
	Intercept    float64
	IsTrained    bool
}

// Smoother represents a smooth function for a feature
type Smoother struct {
	FeatureIndex int
	Basis         []BasisFunction
	Coefficients  []float64
}

// BasisFunction represents a basis function (spline)
type BasisFunction struct {
	Knots      []float64
	Degree     int
	Evaluate   func(float64) float64
}

// GAMResult represents GAM prediction result
type GAMResult struct {
	Prediction   float64
	Contributions []float64 // Contribution of each feature
	Confidence   float64
}

// NewGAM creates a new GAM model
func NewGAM(numFeatures int) *GAM {
	return &GAM{
		Smoothers:    make([]Smoother, numFeatures),
		Coefficients: make([]float64, numFeatures),
		IsTrained:    false,
	}
}

// Fit trains the GAM model
func (gam *GAM) Fit(X [][]float64, y []float64) error {
	if len(X) == 0 || len(y) == 0 || len(X) != len(y) {
		return nil
	}

	numFeatures := len(X[0])

	// Initialize smoothers for each feature
	for i := 0; i < numFeatures; i++ {
		// Extract feature values
		featureValues := make([]float64, len(X))
		for j := 0; j < len(X); j++ {
			featureValues[j] = X[j][i]
		}

		// Create smoother with cubic splines
		smoother := gam.createCubicSplineSmoother(featureValues, 5) // 5 knots
		gam.Smoothers[i] = smoother
	}

	// Fit using backfitting algorithm
	gam.backfitting(X, y)

	gam.IsTrained = true
	return nil
}

// createCubicSplineSmoother creates a cubic spline smoother
func (gam *GAM) createCubicSplineSmoother(values []float64, numKnots int) Smoother {
	// Find min and max
	min := values[0]
	max := values[0]
	for _, val := range values {
		if val < min {
			min = val
		}
		if val > max {
			max = val
		}
	}

	// Create knots
	knots := make([]float64, numKnots)
	for i := 0; i < numKnots; i++ {
		knots[i] = min + (max-min)*float64(i)/float64(numKnots-1)
	}

	// Create basis functions (cubic B-splines)
	basis := make([]BasisFunction, numKnots+2) // numKnots + degree + 1
	for i := 0; i < numKnots+2; i++ {
		knotIdx := i
		basis[i] = BasisFunction{
			Knots:  knots,
			Degree: 3,
			Evaluate: func(x float64) float64 {
				return gam.evaluateBSpline(x, knots, knotIdx, 3)
			},
		}
	}

	// Initialize coefficients
	coefficients := make([]float64, len(basis))

	return Smoother{
		FeatureIndex: 0,
		Basis:        basis,
		Coefficients: coefficients,
	}
}

// evaluateBSpline evaluates a B-spline basis function
func (gam *GAM) evaluateBSpline(x float64, knots []float64, i, degree int) float64 {
	if degree == 0 {
		if i < len(knots)-1 && x >= knots[i] && x < knots[i+1] {
			return 1.0
		}
		return 0.0
	}

	// Recursive B-spline evaluation
	term1 := 0.0
	if i+degree < len(knots) && knots[i+degree] != knots[i] {
		term1 = (x - knots[i]) / (knots[i+degree] - knots[i]) * gam.evaluateBSpline(x, knots, i, degree-1)
	}

	term2 := 0.0
	if i+degree+1 < len(knots) && knots[i+degree+1] != knots[i+1] {
		term2 = (knots[i+degree+1] - x) / (knots[i+degree+1] - knots[i+1]) * gam.evaluateBSpline(x, knots, i+1, degree-1)
	}

	return term1 + term2
}

// backfitting performs backfitting algorithm
func (gam *GAM) backfitting(X [][]float64, y []float64) error {
	if len(X) == 0 || len(y) == 0 || len(X) != len(y) {
		return nil
	}

	numFeatures := len(X[0])
	maxIterations := 100
	tolerance := 1e-6

	// Initialize
	residuals := make([]float64, len(y))
	copy(residuals, y)
	gam.Intercept = gam.mean(y)

	// Subtract intercept
	for i := range residuals {
		residuals[i] -= gam.Intercept
	}

	// Backfitting iterations
	for iter := 0; iter < maxIterations; iter++ {
		maxChange := 0.0

		for featureIdx := 0; featureIdx < numFeatures; featureIdx++ {
			// Extract feature values
			featureValues := make([]float64, len(X))
			for i := 0; i < len(X); i++ {
				featureValues[i] = X[i][featureIdx]
			}

			// Fit smoother to residuals
			oldSmooth := gam.smoothFeature(featureValues, featureIdx)
			newSmooth := gam.fitSmootherToResiduals(featureValues, residuals, featureIdx)

			// Update residuals
			for i := 0; i < len(residuals); i++ {
				change := newSmooth[i] - oldSmooth[i]
				residuals[i] += oldSmooth[i] - newSmooth[i]
				if math.Abs(change) > maxChange {
					maxChange = math.Abs(change)
				}
			}

			// Update smoother
			gam.updateSmoother(featureIdx, featureValues, newSmooth)
		}

		// Check convergence
		if maxChange < tolerance {
			break
		}
	}

	gam.IsTrained = true
	return nil
}

// smoothFeature applies smoother to feature values
func (gam *GAM) smoothFeature(values []float64, featureIdx int) []float64 {
	if featureIdx >= len(gam.Smoothers) {
		return values
	}

	smoother := gam.Smoothers[featureIdx]
	result := make([]float64, len(values))

	for i, val := range values {
		smoothVal := 0.0
		for j, basis := range smoother.Basis {
			if j < len(smoother.Coefficients) {
				smoothVal += smoother.Coefficients[j] * basis.Evaluate(val)
			}
		}
		result[i] = smoothVal
	}

	return result
}

// fitSmootherToResiduals fits smoother to residuals
func (gam *GAM) fitSmootherToResiduals(featureValues, residuals []float64, featureIdx int) []float64 {
	// Use local regression (simplified)
	// In production, would use penalized splines

	result := make([]float64, len(featureValues))
	bandwidth := 0.2 // 20% bandwidth

	for i, val := range featureValues {
		// Local weighted regression
		sumWeighted := 0.0
		sumWeights := 0.0

		for j, otherVal := range featureValues {
			// Epanechnikov kernel
			u := math.Abs(val - otherVal) / bandwidth
			weight := 0.0
			if u < 1 {
				weight = 0.75 * (1 - u*u)
			}

			sumWeighted += weight * residuals[j]
			sumWeights += weight
		}

		if sumWeights > 0 {
			result[i] = sumWeighted / sumWeights
		}
	}

	return result
}

// updateSmoother updates smoother coefficients
func (gam *GAM) updateSmoother(featureIdx int, values, smooth []float64) {
	if featureIdx >= len(gam.Smoothers) {
		return
	}

	smoother := gam.Smoothers[featureIdx]

	// Project smooth values onto basis functions
	// Simplified: use least squares
	numBasis := len(smoother.Basis)
	if numBasis == 0 {
		return
	}

	// Build design matrix
	designMatrix := make([][]float64, len(values))
	for i, val := range values {
		designMatrix[i] = make([]float64, numBasis)
		for j, basis := range smoother.Basis {
			designMatrix[i][j] = basis.Evaluate(val)
		}
	}

	// Solve least squares: (X'X)^-1 X'y
	coefficients := gam.solveLeastSquares(designMatrix, smooth)
	smoother.Coefficients = coefficients
	gam.Smoothers[featureIdx] = smoother
}

// solveLeastSquares solves least squares problem
func (gam *GAM) solveLeastSquares(X [][]float64, y []float64) []float64 {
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
	return gam.solveLinearSystem(XTX, XTy)
}

// solveLinearSystem solves linear system Ax = b
func (gam *GAM) solveLinearSystem(A [][]float64, b []float64) []float64 {
	n := len(b)
	x := make([]float64, n)

	// Gaussian elimination with partial pivoting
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
		// Find pivot
		maxRow := i
		for k := i + 1; k < n; k++ {
			if math.Abs(augmented[k][i]) > math.Abs(augmented[maxRow][i]) {
				maxRow = k
			}
		}
		augmented[i], augmented[maxRow] = augmented[maxRow], augmented[i]

		// Eliminate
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
func (gam *GAM) Predict(X []float64) *GAMResult {
	if !gam.IsTrained {
		return &GAMResult{Prediction: 0.0}
	}

	prediction := gam.Intercept
	contributions := make([]float64, len(X))

	for i, val := range X {
		if i < len(gam.Smoothers) {
			contribution := gam.smoothValue(val, i)
			contributions[i] = contribution
			prediction += contribution
		}
	}

	return &GAMResult{
		Prediction:   prediction,
		Contributions: contributions,
		Confidence:   0.8, // Simplified
	}
}

// smoothValue applies smoother to a single value
func (gam *GAM) smoothValue(val float64, featureIdx int) float64 {
	if featureIdx >= len(gam.Smoothers) {
		return 0.0
	}

	smoother := gam.Smoothers[featureIdx]
	result := 0.0

	for j, basis := range smoother.Basis {
		if j < len(smoother.Coefficients) {
			result += smoother.Coefficients[j] * basis.Evaluate(val)
		}
	}

	return result
}

func (gam *GAM) mean(data []float64) float64 {
	if len(data) == 0 {
		return 0.0
	}
	sum := 0.0
	for _, val := range data {
		sum += val
	}
	return sum / float64(len(data))
}

