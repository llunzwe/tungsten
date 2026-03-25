package ml

import (
	"math"
	"math/rand"
)

// Autoencoder implements a simple autoencoder for anomaly detection
type Autoencoder struct {
	InputSize     int
	HiddenSize    int
	OutputSize    int
	Weights1      [][]float64 // Input -> Hidden
	Weights2      [][]float64 // Hidden -> Output
	Bias1         []float64  // Hidden layer bias
	Bias2         []float64  // Output layer bias
	IsTrained     bool
	LearningRate  float64
	Epochs        int
	RandomState   *rand.Rand
}

// AutoencoderResult represents autoencoder result
type AutoencoderResult struct {
	Reconstruction []float64
	Error          float64
	AnomalyScore   float64
	IsAnomaly      bool
	Threshold      float64
}

// NewAutoencoder creates a new autoencoder
func NewAutoencoder(inputSize, hiddenSize int, learningRate float64, epochs int, randomState *rand.Rand) *Autoencoder {
	if randomState == nil {
		randomState = rand.New(rand.NewSource(42))
	}

	ae := &Autoencoder{
		InputSize:    inputSize,
		HiddenSize:   hiddenSize,
		OutputSize:   inputSize,
		LearningRate: learningRate,
		Epochs:        epochs,
		RandomState:  randomState,
	}

	// Initialize weights
	ae.initializeWeights()

	return ae
}

// initializeWeights initializes weights using Xavier initialization
func (ae *Autoencoder) initializeWeights() {
	// Input -> Hidden
	ae.Weights1 = make([][]float64, ae.InputSize)
	for i := 0; i < ae.InputSize; i++ {
		ae.Weights1[i] = make([]float64, ae.HiddenSize)
		for j := 0; j < ae.HiddenSize; j++ {
			limit := math.Sqrt(6.0 / float64(ae.InputSize+ae.HiddenSize))
			ae.Weights1[i][j] = (ae.RandomState.Float64()*2 - 1) * limit
		}
	}

	// Hidden -> Output
	ae.Weights2 = make([][]float64, ae.HiddenSize)
	for i := 0; i < ae.HiddenSize; i++ {
		ae.Weights2[i] = make([]float64, ae.OutputSize)
		for j := 0; j < ae.OutputSize; j++ {
			limit := math.Sqrt(6.0 / float64(ae.HiddenSize+ae.OutputSize))
			ae.Weights2[i][j] = (ae.RandomState.Float64()*2 - 1) * limit
		}
	}

	// Biases
	ae.Bias1 = make([]float64, ae.HiddenSize)
	ae.Bias2 = make([]float64, ae.OutputSize)
}

// Train trains the autoencoder
func (ae *Autoencoder) Train(data [][]float64) error {
	if len(data) == 0 {
		return nil
	}

	// Normalize data
	normalized := ae.normalizeData(data)

	// Training loop
	for epoch := 0; epoch < ae.Epochs; epoch++ {
		totalError := 0.0

		for _, sample := range normalized {
			// Forward pass
			hidden := ae.forwardHidden(sample)
			output := ae.forwardOutput(hidden)

			// Calculate error
			error := ae.calculateError(sample, output)
			totalError += error

			// Backward pass
			ae.backward(sample, hidden, output)
		}

		// Early stopping if error is small
		avgError := totalError / float64(len(normalized))
		if avgError < 0.001 {
			break
		}
	}

	ae.IsTrained = true
	return nil
}

// forwardHidden forward pass to hidden layer
func (ae *Autoencoder) forwardHidden(input []float64) []float64 {
	hidden := make([]float64, ae.HiddenSize)

	for j := 0; j < ae.HiddenSize; j++ {
		sum := ae.Bias1[j]
		for i := 0; i < ae.InputSize && i < len(input); i++ {
			sum += ae.Weights1[i][j] * input[i]
		}
		hidden[j] = ae.relu(sum)
	}

	return hidden
}

// forwardOutput forward pass to output layer
func (ae *Autoencoder) forwardOutput(hidden []float64) []float64 {
	output := make([]float64, ae.OutputSize)

	for j := 0; j < ae.OutputSize; j++ {
		sum := ae.Bias2[j]
		for i := 0; i < ae.HiddenSize && i < len(hidden); i++ {
			sum += ae.Weights2[i][j] * hidden[i]
		}
		output[j] = ae.sigmoid(sum)
	}

	return output
}

// backward performs backpropagation
func (ae *Autoencoder) backward(input, hidden, output []float64) {
	// Output layer error
	outputError := make([]float64, ae.OutputSize)
	for i := 0; i < ae.OutputSize && i < len(input); i++ {
		outputError[i] = (output[i] - input[i]) * ae.sigmoidDerivative(output[i])
	}

	// Hidden layer error
	hiddenError := make([]float64, ae.HiddenSize)
	for j := 0; j < ae.HiddenSize; j++ {
		sum := 0.0
		for i := 0; i < ae.OutputSize; i++ {
			sum += outputError[i] * ae.Weights2[j][i]
		}
		hiddenError[j] = sum * ae.reluDerivative(hidden[j])
	}

	// Update weights and biases
	ae.updateWeights(input, hidden, outputError, hiddenError)
}

// updateWeights updates weights using gradient descent
func (ae *Autoencoder) updateWeights(input, hidden []float64, outputError, hiddenError []float64) {
	// Update Weights2 (Hidden -> Output)
	for i := 0; i < ae.HiddenSize; i++ {
		for j := 0; j < ae.OutputSize; j++ {
			ae.Weights2[i][j] -= ae.LearningRate * outputError[j] * hidden[i]
		}
	}

	// Update Bias2
	for j := 0; j < ae.OutputSize; j++ {
		ae.Bias2[j] -= ae.LearningRate * outputError[j]
	}

	// Update Weights1 (Input -> Hidden)
	for i := 0; i < ae.InputSize; i++ {
		for j := 0; j < ae.HiddenSize; j++ {
			ae.Weights1[i][j] -= ae.LearningRate * hiddenError[j] * input[i]
		}
	}

	// Update Bias1
	for j := 0; j < ae.HiddenSize; j++ {
		ae.Bias1[j] -= ae.LearningRate * hiddenError[j]
	}
}

// Predict reconstructs input and calculates anomaly score
func (ae *Autoencoder) Predict(input []float64, threshold float64) *AutoencoderResult {
	if !ae.IsTrained {
		return &AutoencoderResult{
			AnomalyScore: 0.5,
			IsAnomaly:    false,
		}
	}

	// Normalize input
	normalized := ae.normalizeSample(input)

	// Forward pass
	hidden := ae.forwardHidden(normalized)
	reconstruction := ae.forwardOutput(hidden)

	// Denormalize reconstruction
	denormalized := ae.denormalizeSample(reconstruction)

	// Calculate reconstruction error
	error := ae.calculateMSE(input, denormalized)
	anomalyScore := math.Min(1.0, error*10.0) // Scale error to 0-1

	return &AutoencoderResult{
		Reconstruction: denormalized,
		Error:          error,
		AnomalyScore:   anomalyScore,
		IsAnomaly:      anomalyScore > threshold,
		Threshold:      threshold,
	}
}

// Helper methods

func (ae *Autoencoder) relu(x float64) float64 {
	if x > 0 {
		return x
	}
	return 0
}

func (ae *Autoencoder) reluDerivative(x float64) float64 {
	if x > 0 {
		return 1.0
	}
	return 0.0
}

func (ae *Autoencoder) sigmoid(x float64) float64 {
	return 1.0 / (1.0 + math.Exp(-x))
}

func (ae *Autoencoder) sigmoidDerivative(x float64) float64 {
	return x * (1.0 - x)
}

func (ae *Autoencoder) calculateError(input, output []float64) float64 {
	return ae.calculateMSE(input, output)
}

func (ae *Autoencoder) calculateMSE(input, output []float64) float64 {
	if len(input) != len(output) {
		return math.Inf(1)
	}

	sumSq := 0.0
	for i := 0; i < len(input); i++ {
		diff := input[i] - output[i]
		sumSq += diff * diff
	}

	return sumSq / float64(len(input))
}

func (ae *Autoencoder) normalizeData(data [][]float64) [][]float64 {
	if len(data) == 0 {
		return data
	}

	// Calculate min/max for each feature
	numFeatures := len(data[0])
	mins := make([]float64, numFeatures)
	maxs := make([]float64, numFeatures)

	for i := 0; i < numFeatures; i++ {
		mins[i] = math.Inf(1)
		maxs[i] = math.Inf(-1)
	}

	for _, sample := range data {
		for i := 0; i < numFeatures && i < len(sample); i++ {
			if sample[i] < mins[i] {
				mins[i] = sample[i]
			}
			if sample[i] > maxs[i] {
				maxs[i] = sample[i]
			}
		}
	}

	// Normalize
	normalized := make([][]float64, len(data))
	for i, sample := range data {
		normalized[i] = make([]float64, len(sample))
		for j := 0; j < len(sample) && j < numFeatures; j++ {
			rangeVal := maxs[j] - mins[j]
			if rangeVal > 0 {
				normalized[i][j] = (sample[j] - mins[j]) / rangeVal
			} else {
				normalized[i][j] = 0.5
			}
		}
	}

	return normalized
}

func (ae *Autoencoder) normalizeSample(sample []float64) []float64 {
	// Simplified normalization (would use training statistics in production)
	normalized := make([]float64, len(sample))
	for i, val := range sample {
		normalized[i] = val / 1000.0 // Simple scaling
	}
	return normalized
}

func (ae *Autoencoder) denormalizeSample(sample []float64) []float64 {
	denormalized := make([]float64, len(sample))
	for i, val := range sample {
		denormalized[i] = val * 1000.0 // Reverse scaling
	}
	return denormalized
}


