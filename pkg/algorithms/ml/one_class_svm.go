package ml

import (
	"math"
)

// OneClassSVM implements one-class SVM for outlier detection
type OneClassSVM struct {
	SupportVectors [][]float64
	Alpha          []float64
	Rho            float64
	Gamma          float64
	Nu             float64
	IsTrained      bool
}

// OneClassSVMResult represents prediction result
type OneClassSVMResult struct {
	IsInlier    bool
	Distance    float64
	Score       float64
}

// NewOneClassSVM creates a new one-class SVM
func NewOneClassSVM(gamma, nu float64) *OneClassSVM {
	if gamma <= 0 {
		gamma = 1.0
	}
	if nu <= 0 || nu >= 1 {
		nu = 0.1
	}
	return &OneClassSVM{
		Gamma:     gamma,
		Nu:        nu,
		IsTrained: false,
	}
}

// Fit trains the one-class SVM
func (svm *OneClassSVM) Fit(data [][]float64) error {
	if len(data) == 0 {
		return nil
	}

	// Simplified training using kernel method
	// In production, would use proper QP solver

	n := len(data)
	kernelMatrix := make([][]float64, n)
	for i := 0; i < n; i++ {
		kernelMatrix[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			kernelMatrix[i][j] = svm.rbfKernel(data[i], data[j])
		}
	}

	// Initialize alpha (simplified - would solve QP)
	svm.Alpha = make([]float64, n)
	for i := range svm.Alpha {
		svm.Alpha[i] = svm.Nu / float64(n)
	}

	// Calculate rho (threshold)
	svm.calculateRho(data, kernelMatrix)

	// Store support vectors
	svm.SupportVectors = make([][]float64, 0)
	for i, alpha := range svm.Alpha {
		if alpha > 1e-6 {
			svm.SupportVectors = append(svm.SupportVectors, data[i])
		}
	}

	svm.IsTrained = true
	return nil
}

// Predict predicts if a point is inlier or outlier
func (svm *OneClassSVM) Predict(point []float64) *OneClassSVMResult {
	if !svm.IsTrained {
		return &OneClassSVMResult{IsInlier: true}
	}

	// Calculate decision function
	decision := 0.0
	for i, sv := range svm.SupportVectors {
		if i < len(svm.Alpha) {
			decision += svm.Alpha[i] * svm.rbfKernel(sv, point)
		}
	}
	decision -= svm.Rho

	isInlier := decision >= 0
	distance := math.Abs(decision)
	score := 1.0 / (1.0 + math.Exp(-decision)) // Sigmoid for probability-like score

	return &OneClassSVMResult{
		IsInlier: isInlier,
		Distance: distance,
		Score:    score,
	}
}

// Helper methods

func (svm *OneClassSVM) rbfKernel(x, y []float64) float64 {
	// RBF kernel: exp(-gamma * ||x-y||^2)
	diff := 0.0
	minLen := len(x)
	if len(y) < minLen {
		minLen = len(y)
	}

	for i := 0; i < minLen; i++ {
		d := x[i] - y[i]
		diff += d * d
	}

	return math.Exp(-svm.Gamma * diff)
}

func (svm *OneClassSVM) calculateRho(data [][]float64, kernelMatrix [][]float64) {
	// Calculate rho as median of decision values
	decisionValues := make([]float64, 0)

	for i := 0; i < len(data); i++ {
		decision := 0.0
		for j := 0; j < len(data); j++ {
			if j < len(svm.Alpha) {
				decision += svm.Alpha[j] * kernelMatrix[j][i]
			}
		}
		decisionValues = append(decisionValues, decision)
	}

	// Sort and find median
	for i := 0; i < len(decisionValues)-1; i++ {
		for j := i + 1; j < len(decisionValues); j++ {
			if decisionValues[i] > decisionValues[j] {
				decisionValues[i], decisionValues[j] = decisionValues[j], decisionValues[i]
			}
		}
	}

	if len(decisionValues) > 0 {
		mid := len(decisionValues) / 2
		svm.Rho = decisionValues[mid]
	} else {
		svm.Rho = 0.0
	}
}

