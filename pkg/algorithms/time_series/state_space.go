package timeseries

import (
	"math"
)

// StateSpaceModel implements state space model (Kalman filter)
type StateSpaceModel struct {
	StateDim     int
	ObsDim       int
	F            [][]float64 // State transition
	H            [][]float64 // Observation
	Q            [][]float64 // Process noise
	R            [][]float64 // Observation noise
	P            [][]float64 // Covariance
	State        []float64
	IsTrained    bool
}

// StateSpaceResult represents result
type StateSpaceResult struct {
	State      []float64
	Covariance [][]float64
	Likelihood float64
}

// NewStateSpaceModel creates a new state space model
func NewStateSpaceModel(stateDim, obsDim int) *StateSpaceModel {
	// Initialize matrices
	F := make([][]float64, stateDim)
	H := make([][]float64, obsDim)
	Q := make([][]float64, stateDim)
	R := make([][]float64, obsDim)
	P := make([][]float64, stateDim)

	for i := range F {
		F[i] = make([]float64, stateDim)
		F[i][i] = 1.0 // Identity
		Q[i] = make([]float64, stateDim)
		Q[i][i] = 0.1
		P[i] = make([]float64, stateDim)
		P[i][i] = 1.0
	}

	for i := range H {
		H[i] = make([]float64, stateDim)
		if i < stateDim {
			H[i][i] = 1.0
		}
		R[i] = make([]float64, obsDim)
		R[i][i] = 0.1
	}

	return &StateSpaceModel{
		StateDim:  stateDim,
		ObsDim:    obsDim,
		F:         F,
		H:         H,
		Q:         Q,
		R:         R,
		P:         P,
		State:     make([]float64, stateDim),
		IsTrained: false,
	}
}

// Predict predicts next state
func (ssm *StateSpaceModel) Predict() []float64 {
	// State prediction: x = F * x
	newState := make([]float64, ssm.StateDim)
	for i := 0; i < ssm.StateDim; i++ {
		for j := 0; j < ssm.StateDim; j++ {
			newState[i] += ssm.F[i][j] * ssm.State[j]
		}
	}

	// Covariance prediction: P = F * P * F' + Q
	ssm.P = ssm.predictCovariance()

	return newState
}

// Update updates state with observation (Kalman update)
func (ssm *StateSpaceModel) Update(observation []float64) *StateSpaceResult {
	// Innovation: y = z - H * x
	innovation := make([]float64, ssm.ObsDim)
	predictedObs := make([]float64, ssm.ObsDim)

	for i := 0; i < ssm.ObsDim; i++ {
		for j := 0; j < ssm.StateDim; j++ {
			predictedObs[i] += ssm.H[i][j] * ssm.State[j]
		}
		innovation[i] = observation[i] - predictedObs[i]
	}

	// Innovation covariance: S = H * P * H' + R
	S := ssm.calculateInnovationCovariance()

	// Kalman gain: K = P * H' * S^-1
	K := ssm.calculateKalmanGain(S)

	// Update state: x = x + K * innovation
	for i := 0; i < ssm.StateDim; i++ {
		for j := 0; j < ssm.ObsDim; j++ {
			ssm.State[i] += K[i][j] * innovation[j]
		}
	}

	// Update covariance: P = (I - K * H) * P
	ssm.updateCovariance(K)

	return &StateSpaceResult{
		State:      ssm.State,
		Covariance: ssm.P,
		Likelihood: ssm.calculateLikelihood(innovation, S),
	}
}

// Helper methods

func (ssm *StateSpaceModel) predictCovariance() [][]float64 {
	// P = F * P * F' + Q
	FP := ssm.matMul(ssm.F, ssm.P)
	FPFT := ssm.matMul(FP, ssm.transpose(ssm.F))
	return ssm.matAdd(FPFT, ssm.Q)
}

func (ssm *StateSpaceModel) calculateInnovationCovariance() [][]float64 {
	// S = H * P * H' + R
	HP := ssm.matMul(ssm.H, ssm.P)
	HPHT := ssm.matMul(HP, ssm.transpose(ssm.H))
	return ssm.matAdd(HPHT, ssm.R)
}

func (ssm *StateSpaceModel) calculateKalmanGain(S [][]float64) [][]float64 {
	// K = P * H' * S^-1
	PHT := ssm.matMul(ssm.P, ssm.transpose(ssm.H))
	SInv := ssm.matrixInverse(S)
	return ssm.matMul(PHT, SInv)
}

func (ssm *StateSpaceModel) updateCovariance(K [][]float64) {
	// P = (I - K * H) * P
	KH := ssm.matMul(K, ssm.H)
	I := ssm.identityMatrix(ssm.StateDim)
	IKH := ssm.matSub(I, KH)
	ssm.P = ssm.matMul(IKH, ssm.P)
}

func (ssm *StateSpaceModel) calculateLikelihood(innovation []float64, S [][]float64) float64 {
	// Simplified likelihood calculation
	sum := 0.0
	for i, v := range innovation {
		if i < len(S) && len(S[i]) > 0 {
			sum += v * v / S[i][i]
		}
	}
	return math.Exp(-0.5 * sum)
}

// Matrix operations

func (ssm *StateSpaceModel) matMul(A, B [][]float64) [][]float64 {
	rows := len(A)
	cols := len(B[0])
	result := make([][]float64, rows)

	for i := 0; i < rows; i++ {
		result[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			for k := 0; k < len(A[0]); k++ {
				result[i][j] += A[i][k] * B[k][j]
			}
		}
	}

	return result
}

func (ssm *StateSpaceModel) transpose(A [][]float64) [][]float64 {
	rows := len(A)
	cols := len(A[0])
	result := make([][]float64, cols)

	for i := 0; i < cols; i++ {
		result[i] = make([]float64, rows)
		for j := 0; j < rows; j++ {
			result[i][j] = A[j][i]
		}
	}

	return result
}

func (ssm *StateSpaceModel) matAdd(A, B [][]float64) [][]float64 {
	result := make([][]float64, len(A))
	for i := range A {
		result[i] = make([]float64, len(A[i]))
		for j := range A[i] {
			if j < len(B[i]) {
				result[i][j] = A[i][j] + B[i][j]
			} else {
				result[i][j] = A[i][j]
			}
		}
	}
	return result
}

func (ssm *StateSpaceModel) matSub(A, B [][]float64) [][]float64 {
	result := make([][]float64, len(A))
	for i := range A {
		result[i] = make([]float64, len(A[i]))
		for j := range A[i] {
			if j < len(B[i]) {
				result[i][j] = A[i][j] - B[i][j]
			} else {
				result[i][j] = A[i][j]
			}
		}
	}
	return result
}

func (ssm *StateSpaceModel) identityMatrix(n int) [][]float64 {
	I := make([][]float64, n)
	for i := 0; i < n; i++ {
		I[i] = make([]float64, n)
		I[i][i] = 1.0
	}
	return I
}

func (ssm *StateSpaceModel) matrixInverse(A [][]float64) [][]float64 {
	// Simplified: assume diagonal matrix
	n := len(A)
	inv := make([][]float64, n)
	for i := 0; i < n; i++ {
		inv[i] = make([]float64, n)
		if i < len(A[i]) && A[i][i] != 0 {
			inv[i][i] = 1.0 / A[i][i]
		}
	}
	return inv
}

