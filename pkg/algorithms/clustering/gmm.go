package clustering

import (
	"math"
	"math/rand"
)

// GMM implements Gaussian Mixture Model for probabilistic clustering
type GMM struct {
	NumComponents int
	Means         [][]float64
	Covariances   [][][]float64
	Weights       []float64
	Responsibilities [][]float64 // Posterior probabilities
	IsTrained     bool
	MaxIterations int
	Tolerance     float64
	RandomState   *rand.Rand
}

// GMMResult represents GMM clustering result
type GMMResult struct {
	Labels          []int
	Probabilities   [][]float64
	LogLikelihood   float64
	NumComponents   int
	BIC             float64
	AIC             float64
}

// NewGMM creates a new GMM instance
func NewGMM(numComponents int, maxIterations int, tolerance float64, randomState *rand.Rand) *GMM {
	if randomState == nil {
		randomState = rand.New(rand.NewSource(42))
	}
	if maxIterations <= 0 {
		maxIterations = 100
	}
	if tolerance <= 0 {
		tolerance = 1e-6
	}

	return &GMM{
		NumComponents: numComponents,
		MaxIterations: maxIterations,
		Tolerance:     tolerance,
		RandomState:   randomState,
	}
}

// Fit trains the GMM using EM algorithm
func (gmm *GMM) Fit(data [][]float64) error {
	if len(data) == 0 {
		return nil
	}

	// Initialize parameters
	gmm.initialize(data)

	// EM algorithm
	prevLogLikelihood := math.Inf(-1)

	for iter := 0; iter < gmm.MaxIterations; iter++ {
		// E-step: Calculate responsibilities
		gmm.expectationStep(data)

		// M-step: Update parameters
		gmm.maximizationStep(data)

		// Calculate log-likelihood
		logLikelihood := gmm.calculateLogLikelihood(data)

		// Check convergence
		if math.Abs(logLikelihood-prevLogLikelihood) < gmm.Tolerance {
			break
		}

		prevLogLikelihood = logLikelihood
	}

	gmm.IsTrained = true
	return nil
}

// initialize initializes GMM parameters
func (gmm *GMM) initialize(data [][]float64) {
	n := len(data)
	numFeatures := len(data[0])

	// Initialize means using k-means++ style
	gmm.Means = make([][]float64, gmm.NumComponents)
	gmm.Covariances = make([][][]float64, gmm.NumComponents)
	gmm.Weights = make([]float64, gmm.NumComponents)

	// First mean: random point
	firstIdx := gmm.RandomState.Intn(n)
	gmm.Means[0] = make([]float64, numFeatures)
	copy(gmm.Means[0], data[firstIdx])

	// Initialize other means
	for k := 1; k < gmm.NumComponents; k++ {
		// Choose point with probability proportional to distance^2
		distances := make([]float64, n)
		for i, point := range data {
			minDist := math.Inf(1)
			for j := 0; j < k; j++ {
				dist := gmm.euclideanDistance(point, gmm.Means[j])
				if dist < minDist {
					minDist = dist
				}
			}
			distances[i] = minDist * minDist
		}

		// Select based on distances
		totalDist := 0.0
		for _, d := range distances {
			totalDist += d
		}

		r := gmm.RandomState.Float64() * totalDist
		sum := 0.0
		selectedIdx := 0
		for i, d := range distances {
			sum += d
			if sum >= r {
				selectedIdx = i
				break
			}
		}

		gmm.Means[k] = make([]float64, numFeatures)
		copy(gmm.Means[k], data[selectedIdx])
	}

	// Initialize covariances (identity matrix scaled)
	for k := 0; k < gmm.NumComponents; k++ {
		gmm.Covariances[k] = make([][]float64, numFeatures)
		for i := 0; i < numFeatures; i++ {
			gmm.Covariances[k][i] = make([]float64, numFeatures)
			for j := 0; j < numFeatures; j++ {
				if i == j {
					gmm.Covariances[k][i][j] = 1.0
				}
			}
		}
	}

	// Initialize weights uniformly
	for k := 0; k < gmm.NumComponents; k++ {
		gmm.Weights[k] = 1.0 / float64(gmm.NumComponents)
	}
}

// expectationStep performs E-step of EM algorithm
func (gmm *GMM) expectationStep(data [][]float64) {
	n := len(data)
	gmm.Responsibilities = make([][]float64, n)

	for i, point := range data {
		gmm.Responsibilities[i] = make([]float64, gmm.NumComponents)
		
		// Calculate unnormalized responsibilities
		sum := 0.0
		for k := 0; k < gmm.NumComponents; k++ {
			prob := gmm.gaussianPDF(point, gmm.Means[k], gmm.Covariances[k])
			responsibility := gmm.Weights[k] * prob
			gmm.Responsibilities[i][k] = responsibility
			sum += responsibility
		}

		// Normalize
		if sum > 0 {
			for k := 0; k < gmm.NumComponents; k++ {
				gmm.Responsibilities[i][k] /= sum
			}
		} else {
			// Uniform if all probabilities are zero
			for k := 0; k < gmm.NumComponents; k++ {
				gmm.Responsibilities[i][k] = 1.0 / float64(gmm.NumComponents)
			}
		}
	}
}

// maximizationStep performs M-step of EM algorithm
func (gmm *GMM) maximizationStep(data [][]float64) {
	n := len(data)
	numFeatures := len(data[0])

	// Calculate effective number of points per component
	Nk := make([]float64, gmm.NumComponents)
	for k := 0; k < gmm.NumComponents; k++ {
		for i := 0; i < n; i++ {
			Nk[k] += gmm.Responsibilities[i][k]
		}
	}

	// Update weights
	for k := 0; k < gmm.NumComponents; k++ {
		gmm.Weights[k] = Nk[k] / float64(n)
	}

	// Update means
	for k := 0; k < gmm.NumComponents; k++ {
		gmm.Means[k] = make([]float64, numFeatures)
		for i := 0; i < n; i++ {
			for j := 0; j < numFeatures; j++ {
				gmm.Means[k][j] += gmm.Responsibilities[i][k] * data[i][j]
			}
		}
		if Nk[k] > 0 {
			for j := 0; j < numFeatures; j++ {
				gmm.Means[k][j] /= Nk[k]
			}
		}
	}

	// Update covariances
	for k := 0; k < gmm.NumComponents; k++ {
		gmm.Covariances[k] = make([][]float64, numFeatures)
		for i := 0; i < numFeatures; i++ {
			gmm.Covariances[k][i] = make([]float64, numFeatures)
		}

		for i := 0; i < n; i++ {
			diff := make([]float64, numFeatures)
			for j := 0; j < numFeatures; j++ {
				diff[j] = data[i][j] - gmm.Means[k][j]
			}

			for p := 0; p < numFeatures; p++ {
				for q := 0; q < numFeatures; q++ {
					gmm.Covariances[k][p][q] += gmm.Responsibilities[i][k] * diff[p] * diff[q]
				}
			}
		}

		if Nk[k] > 0 {
			for p := 0; p < numFeatures; p++ {
				for q := 0; q < numFeatures; q++ {
					gmm.Covariances[k][p][q] /= Nk[k]
					// Add regularization to prevent singular matrix
					if p == q {
						gmm.Covariances[k][p][q] += 1e-6
					}
				}
			}
		}
	}
}

// Predict assigns points to clusters
func (gmm *GMM) Predict(data [][]float64) *GMMResult {
	if !gmm.IsTrained {
		return &GMMResult{}
	}

	n := len(data)
	labels := make([]int, n)
	probabilities := make([][]float64, n)

	for i, point := range data {
		probs := make([]float64, gmm.NumComponents)
		maxProb := 0.0
		bestCluster := 0

		for k := 0; k < gmm.NumComponents; k++ {
			prob := gmm.gaussianPDF(point, gmm.Means[k], gmm.Covariances[k])
			probs[k] = gmm.Weights[k] * prob

			if probs[k] > maxProb {
				maxProb = probs[k]
				bestCluster = k
			}
		}

		// Normalize probabilities
		sum := 0.0
		for _, p := range probs {
			sum += p
		}
		if sum > 0 {
			for k := range probs {
				probs[k] /= sum
			}
		}

		labels[i] = bestCluster
		probabilities[i] = probs
	}

	// Calculate log-likelihood
	logLikelihood := gmm.calculateLogLikelihood(data)

	// Calculate BIC and AIC
	bic, aic := gmm.calculateInformationCriteria(data, logLikelihood)

	return &GMMResult{
		Labels:        labels,
		Probabilities: probabilities,
		LogLikelihood: logLikelihood,
		NumComponents: gmm.NumComponents,
		BIC:           bic,
		AIC:           aic,
	}
}

// Helper methods

func (gmm *GMM) gaussianPDF(x, mean []float64, covariance [][]float64) float64 {
	numFeatures := len(x)
	
	// Calculate (x - mean)
	diff := make([]float64, numFeatures)
	for i := 0; i < numFeatures; i++ {
		diff[i] = x[i] - mean[i]
	}

	// Calculate covariance matrix inverse and determinant
	det := gmm.matrixDeterminant(covariance)
	if det <= 0 {
		return 1e-10 // Small probability for singular matrix
	}

	invCov := gmm.matrixInverse(covariance)

	// Calculate (x - mean)^T * inv(Cov) * (x - mean)
	quadForm := 0.0
	for i := 0; i < numFeatures; i++ {
		for j := 0; j < numFeatures; j++ {
			quadForm += diff[i] * invCov[i][j] * diff[j]
		}
	}

	// Multivariate Gaussian PDF
	coefficient := 1.0 / math.Sqrt(math.Pow(2*math.Pi, float64(numFeatures))*det)
	exponent := -0.5 * quadForm

	return coefficient * math.Exp(exponent)
}

func (gmm *GMM) matrixDeterminant(matrix [][]float64) float64 {
	n := len(matrix)
	if n == 1 {
		return matrix[0][0]
	}
	if n == 2 {
		return matrix[0][0]*matrix[1][1] - matrix[0][1]*matrix[1][0]
	}

	// Simplified: assume diagonal covariance for efficiency
	det := 1.0
	for i := 0; i < n; i++ {
		det *= matrix[i][i]
	}
	return det
}

func (gmm *GMM) matrixInverse(matrix [][]float64) [][]float64 {
	n := len(matrix)
	
	// Simplified: assume diagonal covariance
	inverse := make([][]float64, n)
	for i := 0; i < n; i++ {
		inverse[i] = make([]float64, n)
		if matrix[i][i] > 0 {
			inverse[i][i] = 1.0 / matrix[i][i]
		}
	}
	return inverse
}

func (gmm *GMM) calculateLogLikelihood(data [][]float64) float64 {
	logLikelihood := 0.0
	for _, point := range data {
		pointLikelihood := 0.0
		for k := 0; k < gmm.NumComponents; k++ {
			prob := gmm.gaussianPDF(point, gmm.Means[k], gmm.Covariances[k])
			pointLikelihood += gmm.Weights[k] * prob
		}
		if pointLikelihood > 0 {
			logLikelihood += math.Log(pointLikelihood)
		}
	}
	return logLikelihood
}

func (gmm *GMM) calculateInformationCriteria(data [][]float64, logLikelihood float64) (float64, float64) {
	n := len(data)
	numFeatures := len(data[0])
	
	// Number of parameters
	numParams := gmm.NumComponents * (1 + numFeatures + numFeatures*numFeatures)

	// BIC = -2 * log(L) + k * log(n)
	bic := -2*logLikelihood + float64(numParams)*math.Log(float64(n))

	// AIC = -2 * log(L) + 2 * k
	aic := -2*logLikelihood + 2*float64(numParams)

	return bic, aic
}

func (gmm *GMM) euclideanDistance(a, b []float64) float64 {
	sum := 0.0
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}

	for i := 0; i < minLen; i++ {
		diff := a[i] - b[i]
		sum += diff * diff
	}

	return math.Sqrt(sum)
}


