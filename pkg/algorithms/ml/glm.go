package ml

import (
	"math"
)

// GLM implements Generalized Linear Models for insurance pricing
type GLM struct {
	Coefficients []float64
	Intercept    float64
	Family       string // "gaussian", "gamma", "poisson", "binomial"
	Link         string // "identity", "log", "logit"
	IsTrained    bool
}

// GLMResult represents GLM prediction result
type GLMResult struct {
	Prediction   float64
	Variance     float64
	Confidence   float64
	Residual     float64
}

// NewGLM creates a new GLM model
func NewGLM(family, link string) *GLM {
	return &GLM{
		Family:    family,
		Link:      link,
		IsTrained: false,
	}
}

// Fit trains the GLM model
func (glm *GLM) Fit(X [][]float64, y []float64, weights []float64) error {
	if len(X) == 0 || len(y) == 0 || len(X) != len(y) {
		return nil
	}

	numFeatures := len(X[0])
	glm.Coefficients = make([]float64, numFeatures)

	// Initialize weights if not provided
	if weights == nil {
		weights = make([]float64, len(y))
		for i := range weights {
			weights[i] = 1.0
		}
	}

	// Iteratively reweighted least squares (IRLS)
	maxIter := 100
	tolerance := 1e-6

	for iter := 0; iter < maxIter; iter++ {
		// Calculate working response and weights
		workingY := make([]float64, len(y))
		workingWeights := make([]float64, len(y))

		for i := 0; i < len(y); i++ {
			// Linear predictor
			eta := glm.Intercept
			for j := 0; j < numFeatures; j++ {
				eta += glm.Coefficients[j] * X[i][j]
			}

			// Mean (mu) from link function
			mu := glm.linkInverse(eta)

			// Variance function
			variance := glm.varianceFunction(mu)

			// Working response
			workingY[i] = eta + (y[i]-mu)/variance

			// Working weights
			workingWeights[i] = weights[i] / variance
		}

		// Weighted least squares
		newCoeffs, newIntercept := glm.weightedLeastSquares(X, workingY, workingWeights)

		// Check convergence
		converged := true
		diff := math.Abs(newIntercept - glm.Intercept)
		if diff > tolerance {
			converged = false
		}
		for j := 0; j < numFeatures; j++ {
			diff := math.Abs(newCoeffs[j] - glm.Coefficients[j])
			if diff > tolerance {
				converged = false
			}
		}

		glm.Coefficients = newCoeffs
		glm.Intercept = newIntercept

		if converged {
			break
		}
	}

	glm.IsTrained = true
	return nil
}

// weightedLeastSquares solves weighted least squares
func (glm *GLM) weightedLeastSquares(X [][]float64, y, weights []float64) ([]float64, float64) {
	numFeatures := len(X[0])
	n := len(X)

	// Build weighted design matrix
	XW := make([][]float64, n)
	yw := make([]float64, n)
	for i := 0; i < n; i++ {
		XW[i] = make([]float64, numFeatures+1)
		XW[i][0] = 1.0 // Intercept
		for j := 0; j < numFeatures; j++ {
			XW[i][j+1] = X[i][j] * math.Sqrt(weights[i])
		}
		yw[i] = y[i] * math.Sqrt(weights[i])
	}

	// Normal equations: (X'WX)^-1 X'Wy
	XTX := make([][]float64, numFeatures+1)
	XTy := make([]float64, numFeatures+1)

	for i := 0; i <= numFeatures; i++ {
		XTX[i] = make([]float64, numFeatures+1)
		for j := 0; j <= numFeatures; j++ {
			for k := 0; k < n; k++ {
				XTX[i][j] += XW[k][i] * XW[k][j]
			}
		}
		for k := 0; k < n; k++ {
			XTy[i] += XW[k][i] * yw[k]
		}
	}

	// Solve system (simplified - use Gaussian elimination)
	coeffs := glm.solveLinearSystem(XTX, XTy)

	intercept := coeffs[0]
	coefficients := coeffs[1:]

	return coefficients, intercept
}

// solveLinearSystem solves Ax = b using Gaussian elimination
func (glm *GLM) solveLinearSystem(A [][]float64, b []float64) []float64 {
	n := len(b)
	x := make([]float64, n)
	
	// Create augmented matrix
	aug := make([][]float64, n)
	for i := 0; i < n; i++ {
		aug[i] = make([]float64, n+1)
		for j := 0; j < n; j++ {
			aug[i][j] = A[i][j]
		}
		aug[i][n] = b[i]
	}

	// Forward elimination
	for i := 0; i < n; i++ {
		// Find pivot
		maxRow := i
		for k := i + 1; k < n; k++ {
			if math.Abs(aug[k][i]) > math.Abs(aug[maxRow][i]) {
				maxRow = k
			}
		}
		aug[i], aug[maxRow] = aug[maxRow], aug[i]

		// Eliminate
		for k := i + 1; k < n; k++ {
			if math.Abs(aug[i][i]) > 1e-10 {
				factor := aug[k][i] / aug[i][i]
				for j := i; j <= n; j++ {
					aug[k][j] -= factor * aug[i][j]
				}
			}
		}
	}

	// Back substitution
	for i := n - 1; i >= 0; i-- {
		x[i] = aug[i][n]
		for j := i + 1; j < n; j++ {
			x[i] -= aug[i][j] * x[j]
		}
		if math.Abs(aug[i][i]) > 1e-10 {
			x[i] /= aug[i][i]
		}
	}

	return x
}

// linkInverse applies inverse link function
func (glm *GLM) linkInverse(eta float64) float64 {
	switch glm.Link {
	case "identity":
		return eta
	case "log":
		return math.Exp(eta)
	case "logit":
		return 1.0 / (1.0 + math.Exp(-eta))
	default:
		return eta
	}
}

// linkFunction applies link function
func (glm *GLM) linkFunction(mu float64) float64 {
	switch glm.Link {
	case "identity":
		return mu
	case "log":
		return math.Log(mu)
	case "logit":
		return math.Log(mu / (1.0 - mu))
	default:
		return mu
	}
}

// varianceFunction returns variance for given mean
func (glm *GLM) varianceFunction(mu float64) float64 {
	switch glm.Family {
	case "gaussian":
		return 1.0
	case "gamma":
		return mu * mu
	case "poisson":
		return mu
	case "binomial":
		return mu * (1.0 - mu)
	default:
		return 1.0
	}
}

// Predict makes a prediction
func (glm *GLM) Predict(X []float64) *GLMResult {
	if !glm.IsTrained {
		return &GLMResult{Prediction: 0.0}
	}

	// Linear predictor
	eta := glm.Intercept
	for i := 0; i < len(X) && i < len(glm.Coefficients); i++ {
		eta += glm.Coefficients[i] * X[i]
	}

	// Apply inverse link
	mu := glm.linkInverse(eta)
	variance := glm.varianceFunction(mu)

	return &GLMResult{
		Prediction: mu,
		Variance:   variance,
		Confidence: 1.0 / (1.0 + math.Sqrt(variance)),
	}
}

// BatchPredict predicts for multiple points
func (glm *GLM) BatchPredict(X [][]float64) []*GLMResult {
	results := make([]*GLMResult, len(X))
	for i, point := range X {
		results[i] = glm.Predict(point)
	}
	return results
}


