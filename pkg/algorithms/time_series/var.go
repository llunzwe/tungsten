package timeseries

import (
	"fmt"
	"math"
)

// VAR implements Vector Autoregression for multivariate time series
type VAR struct {
	Lags          int
	NumVariables  int
	Coefficients  [][][]float64 // [lag][variable][variable] coefficients
	Intercepts    []float64
	IsTrained     bool
}

// VARResult represents VAR forecast result
type VARResult struct {
	Forecast      [][]float64
	LowerBound    [][]float64
	UpperBound    [][]float64
	RMSE          []float64
	Confidence    float64
}

// NewVAR creates a new VAR model
func NewVAR(lags, numVariables int) *VAR {
	return &VAR{
		Lags:         lags,
		NumVariables: numVariables,
		IsTrained:    false,
	}
}

// Fit trains the VAR model
func (varModel *VAR) Fit(data [][]float64) error {
	if len(data) == 0 {
		return nil
	}

	numSamples := len(data)
	numVars := len(data[0])

	if numSamples < varModel.Lags+1 {
		return nil // Not enough data
	}

	// Build design matrix
	X := make([][]float64, 0)
	y := make([][]float64, 0)

	for t := varModel.Lags; t < numSamples; t++ {
		// Features: lagged values
		features := make([]float64, 0)
		for lag := 1; lag <= varModel.Lags; lag++ {
			for v := 0; v < numVars; v++ {
				features = append(features, data[t-lag][v])
			}
		}
		features = append(features, 1.0) // Intercept term
		X = append(X, features)

		// Targets: current values
		y = append(y, data[t])
	}

	// Fit using OLS for each variable
	varModel.Coefficients = make([][][]float64, varModel.Lags)
	for lag := 0; lag < varModel.Lags; lag++ {
		varModel.Coefficients[lag] = make([][]float64, numVars)
		for v := 0; v < numVars; v++ {
			varModel.Coefficients[lag][v] = make([]float64, numVars)
		}
	}

	varModel.Intercepts = make([]float64, numVars)

	// Fit each equation separately
	for v := 0; v < numVars; v++ {
		yVar := make([]float64, len(y))
		for i, row := range y {
			yVar[i] = row[v]
		}

		// Solve least squares
		coeffs := varModel.solveLeastSquares(X, yVar)

		// Extract coefficients
		idx := 0
		for lag := 0; lag < varModel.Lags; lag++ {
			for varIdx := 0; varIdx < numVars; varIdx++ {
				varModel.Coefficients[lag][varIdx][v] = coeffs[idx]
				idx++
			}
		}
		varModel.Intercepts[v] = coeffs[len(coeffs)-1]
	}

	varModel.IsTrained = true
	return nil
}

// Forecast makes forecasts
func (varModel *VAR) Forecast(data [][]float64, periods int) (*VARResult, error) {
	if !varModel.IsTrained {
		return nil, fmt.Errorf("model not trained")
	}

	forecast := make([][]float64, periods)
	lowerBound := make([][]float64, periods)
	upperBound := make([][]float64, periods)

	// Use last Lags observations
	history := make([][]float64, varModel.Lags)
	for i := 0; i < varModel.Lags; i++ {
		history[i] = make([]float64, varModel.NumVariables)
		copy(history[i], data[len(data)-varModel.Lags+i])
	}

	// Forecast each period
	for p := 0; p < periods; p++ {
		prediction := make([]float64, varModel.NumVariables)

		// Calculate prediction
		for v := 0; v < varModel.NumVariables; v++ {
			prediction[v] = varModel.Intercepts[v]

			for lag := 0; lag < varModel.Lags; lag++ {
				lagIdx := varModel.Lags - 1 - lag
				for varIdx := 0; varIdx < varModel.NumVariables; varIdx++ {
					prediction[v] += varModel.Coefficients[lag][varIdx][v] * history[lagIdx][varIdx]
				}
			}
		}

		forecast[p] = prediction

		// Calculate confidence intervals (simplified)
		for v := 0; v < varModel.NumVariables; v++ {
			stdDev := varModel.estimateStdDev(data, v)
			lowerBound[p] = append(lowerBound[p], prediction[v]-1.96*stdDev)
			upperBound[p] = append(upperBound[p], prediction[v]+1.96*stdDev)
		}

		// Update history
		history = append(history[1:], prediction)
	}

	// Calculate RMSE (on training data)
	rmse := varModel.calculateRMSE(data)

	return &VARResult{
		Forecast:   forecast,
		LowerBound: lowerBound,
		UpperBound: upperBound,
		RMSE:       rmse,
		Confidence: 0.95,
	}, nil
}

// Helper methods

func (varModel *VAR) solveLeastSquares(X [][]float64, y []float64) []float64 {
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
	return varModel.solveLinearSystem(XTX, XTy)
}

func (varModel *VAR) solveLinearSystem(A [][]float64, b []float64) []float64 {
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

func (varModel *VAR) estimateStdDev(data [][]float64, variable int) float64 {
	if len(data) == 0 {
		return 1.0
	}

	mean := 0.0
	for _, row := range data {
		if variable < len(row) {
			mean += row[variable]
		}
	}
	mean /= float64(len(data))

	variance := 0.0
	for _, row := range data {
		if variable < len(row) {
			diff := row[variable] - mean
			variance += diff * diff
		}
	}
	variance /= float64(len(data) - 1)

	return math.Sqrt(variance)
}

func (varModel *VAR) calculateRMSE(data [][]float64) []float64 {
	if !varModel.IsTrained || len(data) < varModel.Lags+1 {
		return make([]float64, varModel.NumVariables)
	}

	rmse := make([]float64, varModel.NumVariables)
	squaredErrors := make([]float64, varModel.NumVariables)
	count := 0

	for t := varModel.Lags; t < len(data); t++ {
		prediction := make([]float64, varModel.NumVariables)

		for v := 0; v < varModel.NumVariables; v++ {
			prediction[v] = varModel.Intercepts[v]

			for lag := 0; lag < varModel.Lags; lag++ {
				lagIdx := t - lag - 1
				if lagIdx >= 0 {
					for varIdx := 0; varIdx < varModel.NumVariables; varIdx++ {
						prediction[v] += varModel.Coefficients[lag][varIdx][v] * data[lagIdx][varIdx]
					}
				}
			}

			error := data[t][v] - prediction[v]
			squaredErrors[v] += error * error
		}
		count++
	}

	for v := 0; v < varModel.NumVariables; v++ {
		if count > 0 {
			rmse[v] = math.Sqrt(squaredErrors[v] / float64(count))
		}
	}

	return rmse
}

