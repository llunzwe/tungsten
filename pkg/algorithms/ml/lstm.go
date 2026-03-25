package ml

import (
	"math"
	"math/rand"
)

// LSTM implements Long Short-Term Memory network
type LSTM struct {
	InputSize      int
	HiddenSize     int
	OutputSize     int
	SequenceLength int
	Weights        LSTMParams
	IsTrained      bool
	LearningRate   float64
	RandomState    *rand.Rand
}

// LSTMParams contains all LSTM weights
type LSTMParams struct {
	// Forget gate
	Wf [][]float64 // Input to forget
	Uf [][]float64 // Hidden to forget
	Bf []float64   // Forget bias

	// Input gate
	Wi [][]float64 // Input to input
	Ui [][]float64 // Hidden to input
	Bi []float64   // Input bias

	// Candidate values
	Wc [][]float64 // Input to candidate
	Uc [][]float64 // Hidden to candidate
	Bc []float64   // Candidate bias

	// Output gate
	Wo [][]float64 // Input to output
	Uo [][]float64 // Hidden to output
	Bo []float64   // Output bias

	// Output layer
	Wy [][]float64 // Hidden to output
	By []float64   // Output bias
}

// LSTMResult represents LSTM prediction result
type LSTMResult struct {
	Predictions []float64
	HiddenStates [][]float64
	CellStates   [][]float64
	Loss         float64
}

// NewLSTM creates a new LSTM network
func NewLSTM(inputSize, hiddenSize, outputSize, sequenceLength int, learningRate float64, randomState *rand.Rand) *LSTM {
	if randomState == nil {
		randomState = rand.New(rand.NewSource(42))
	}

	lstm := &LSTM{
		InputSize:      inputSize,
		HiddenSize:     hiddenSize,
		OutputSize:      outputSize,
		SequenceLength: sequenceLength,
		LearningRate:   learningRate,
		RandomState:    randomState,
	}

	lstm.initializeWeights()

	return lstm
}

// initializeWeights initializes LSTM weights
func (lstm *LSTM) initializeWeights() {
	// Initialize all weight matrices
	lstm.Weights = LSTMParams{}

	// Forget gate
	lstm.Weights.Wf = lstm.initMatrix(lstm.InputSize, lstm.HiddenSize)
	lstm.Weights.Uf = lstm.initMatrix(lstm.HiddenSize, lstm.HiddenSize)
	lstm.Weights.Bf = lstm.initVector(lstm.HiddenSize, 1.0) // Bias for forget gate

	// Input gate
	lstm.Weights.Wi = lstm.initMatrix(lstm.InputSize, lstm.HiddenSize)
	lstm.Weights.Ui = lstm.initMatrix(lstm.HiddenSize, lstm.HiddenSize)
	lstm.Weights.Bi = lstm.initVector(lstm.HiddenSize, 0.0)

	// Candidate values
	lstm.Weights.Wc = lstm.initMatrix(lstm.InputSize, lstm.HiddenSize)
	lstm.Weights.Uc = lstm.initMatrix(lstm.HiddenSize, lstm.HiddenSize)
	lstm.Weights.Bc = lstm.initVector(lstm.HiddenSize, 0.0)

	// Output gate
	lstm.Weights.Wo = lstm.initMatrix(lstm.InputSize, lstm.HiddenSize)
	lstm.Weights.Uo = lstm.initMatrix(lstm.HiddenSize, lstm.HiddenSize)
	lstm.Weights.Bo = lstm.initVector(lstm.HiddenSize, 0.0)

	// Output layer
	lstm.Weights.Wy = lstm.initMatrix(lstm.HiddenSize, lstm.OutputSize)
	lstm.Weights.By = lstm.initVector(lstm.OutputSize, 0.0)
}

// initMatrix initializes a matrix with small random values
func (lstm *LSTM) initMatrix(rows, cols int) [][]float64 {
	matrix := make([][]float64, rows)
	limit := math.Sqrt(6.0 / float64(rows+cols))
	for i := 0; i < rows; i++ {
		matrix[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			matrix[i][j] = (lstm.RandomState.Float64()*2 - 1) * limit
		}
	}
	return matrix
}

// initVector initializes a vector
func (lstm *LSTM) initVector(size int, bias float64) []float64 {
	vector := make([]float64, size)
	for i := range vector {
		vector[i] = bias
	}
	return vector
}

// Forward performs forward pass
func (lstm *LSTM) Forward(sequence [][]float64) *LSTMResult {
	if len(sequence) == 0 {
		return &LSTMResult{}
	}

	hiddenStates := make([][]float64, len(sequence)+1)
	cellStates := make([][]float64, len(sequence)+1)
	outputs := make([]float64, len(sequence))

	// Initialize hidden and cell states
	hiddenStates[0] = make([]float64, lstm.HiddenSize)
	cellStates[0] = make([]float64, lstm.HiddenSize)

	// Process sequence
	for t, input := range sequence {
		// Forget gate
		ft := lstm.sigmoid(
			lstm.add(
				lstm.add(
					lstm.matVecMul(lstm.Weights.Wf, input),
					lstm.matVecMul(lstm.Weights.Uf, hiddenStates[t]),
				),
				lstm.Weights.Bf,
			),
		)

		// Input gate
		it := lstm.sigmoid(
			lstm.add(
				lstm.add(
					lstm.matVecMul(lstm.Weights.Wi, input),
					lstm.matVecMul(lstm.Weights.Ui, hiddenStates[t]),
				),
				lstm.Weights.Bi,
			),
		)

		// Candidate values
		ct := lstm.tanh(
			lstm.add(
				lstm.add(
					lstm.matVecMul(lstm.Weights.Wc, input),
					lstm.matVecMul(lstm.Weights.Uc, hiddenStates[t]),
				),
				lstm.Weights.Bc,
			),
		)

		// Update cell state
		cellStates[t+1] = lstm.add(
			lstm.elementWiseMul(ft, cellStates[t]),
			lstm.elementWiseMul(it, ct),
		)

		// Output gate
		ot := lstm.sigmoid(
			lstm.add(
				lstm.add(
					lstm.matVecMul(lstm.Weights.Wo, input),
					lstm.matVecMul(lstm.Weights.Uo, hiddenStates[t]),
				),
				lstm.Weights.Bo,
			),
		)

		// Update hidden state
		hiddenStates[t+1] = lstm.elementWiseMul(
			ot,
			lstm.tanhVec(cellStates[t+1]),
		)

		// Output
		outputs[t] = lstm.linearOutput(hiddenStates[t+1])
	}

	return &LSTMResult{
		Predictions:  outputs,
		HiddenStates: hiddenStates[1:],
		CellStates:   cellStates[1:],
	}
}

// Predict makes predictions on a sequence
func (lstm *LSTM) Predict(sequence [][]float64) []float64 {
	result := lstm.Forward(sequence)
	return result.Predictions
}

// Helper methods

func (lstm *LSTM) matVecMul(matrix [][]float64, vector []float64) []float64 {
	result := make([]float64, len(matrix))
	for i, row := range matrix {
		sum := 0.0
		for j, val := range row {
			if j < len(vector) {
				sum += val * vector[j]
			}
		}
		result[i] = sum
	}
	return result
}

func (lstm *LSTM) add(a, b []float64) []float64 {
	result := make([]float64, len(a))
	for i := range a {
		if i < len(b) {
			result[i] = a[i] + b[i]
		} else {
			result[i] = a[i]
		}
	}
	return result
}

func (lstm *LSTM) elementWiseMul(a, b []float64) []float64 {
	result := make([]float64, len(a))
	for i := range a {
		if i < len(b) {
			result[i] = a[i] * b[i]
		}
	}
	return result
}

func (lstm *LSTM) sigmoid(x []float64) []float64 {
	result := make([]float64, len(x))
	for i, val := range x {
		result[i] = 1.0 / (1.0 + math.Exp(-val))
	}
	return result
}

func (lstm *LSTM) tanh(x []float64) []float64 {
	result := make([]float64, len(x))
	for i, val := range x {
		result[i] = math.Tanh(val)
	}
	return result
}

func (lstm *LSTM) tanhVec(x []float64) []float64 {
	return lstm.tanh(x)
}

func (lstm *LSTM) linearOutput(hidden []float64) float64 {
	output := 0.0
	for i, val := range hidden {
		if i < len(lstm.Weights.Wy) && len(lstm.Weights.Wy[i]) > 0 {
			output += lstm.Weights.Wy[i][0] * val
		}
	}
	if len(lstm.Weights.By) > 0 {
		output += lstm.Weights.By[0]
	}
	return output
}

// GRU implements Gated Recurrent Unit (simpler than LSTM)
type GRU struct {
	InputSize    int
	HiddenSize   int
	OutputSize   int
	Weights      GRUParams
	IsTrained    bool
	LearningRate float64
	RandomState  *rand.Rand
}

// GRUParams contains GRU weights
type GRUParams struct {
	// Update gate
	Wz [][]float64
	Uz [][]float64
	Bz []float64

	// Reset gate
	Wr [][]float64
	Ur [][]float64
	Br []float64

	// Hidden state
	Wh [][]float64
	Uh [][]float64
	Bh []float64

	// Output
	Wy [][]float64
	By []float64
}

// NewGRU creates a new GRU network
func NewGRU(inputSize, hiddenSize, outputSize int, learningRate float64, randomState *rand.Rand) *GRU {
	if randomState == nil {
		randomState = rand.New(rand.NewSource(42))
	}

	gru := &GRU{
		InputSize:    inputSize,
		HiddenSize:   hiddenSize,
		OutputSize:   outputSize,
		LearningRate: learningRate,
		RandomState:  randomState,
	}

	gru.initializeWeights()

	return gru
}

// initializeWeights initializes GRU weights
func (gru *GRU) initializeWeights() {
	limit := math.Sqrt(6.0 / float64(gru.InputSize+gru.HiddenSize))

	// Update gate
	gru.Weights.Wz = gru.initMatrix(gru.InputSize, gru.HiddenSize, limit)
	gru.Weights.Uz = gru.initMatrix(gru.HiddenSize, gru.HiddenSize, limit)
	gru.Weights.Bz = make([]float64, gru.HiddenSize)

	// Reset gate
	gru.Weights.Wr = gru.initMatrix(gru.InputSize, gru.HiddenSize, limit)
	gru.Weights.Ur = gru.initMatrix(gru.HiddenSize, gru.HiddenSize, limit)
	gru.Weights.Br = make([]float64, gru.HiddenSize)

	// Hidden state
	gru.Weights.Wh = gru.initMatrix(gru.InputSize, gru.HiddenSize, limit)
	gru.Weights.Uh = gru.initMatrix(gru.HiddenSize, gru.HiddenSize, limit)
	gru.Weights.Bh = make([]float64, gru.HiddenSize)

	// Output
	gru.Weights.Wy = gru.initMatrix(gru.HiddenSize, gru.OutputSize, limit)
	gru.Weights.By = make([]float64, gru.OutputSize)
}

func (gru *GRU) initMatrix(rows, cols int, limit float64) [][]float64 {
	matrix := make([][]float64, rows)
	for i := 0; i < rows; i++ {
		matrix[i] = make([]float64, cols)
		for j := 0; j < cols; j++ {
			matrix[i][j] = (gru.RandomState.Float64()*2 - 1) * limit
		}
	}
	return matrix
}

// Forward performs forward pass
func (gru *GRU) Forward(sequence [][]float64) []float64 {
	if len(sequence) == 0 {
		return []float64{}
	}

	hidden := make([]float64, gru.HiddenSize)
	outputs := make([]float64, len(sequence))

	for t, input := range sequence {
		// Update gate
		z := gru.sigmoid(
			gru.add(
				gru.add(
					gru.matVecMul(gru.Weights.Wz, input),
					gru.matVecMul(gru.Weights.Uz, hidden),
				),
				gru.Weights.Bz,
			),
		)

		// Reset gate
		r := gru.sigmoid(
			gru.add(
				gru.add(
					gru.matVecMul(gru.Weights.Wr, input),
					gru.matVecMul(gru.Weights.Ur, hidden),
				),
				gru.Weights.Br,
			),
		)

		// Candidate hidden state
		rh := gru.elementWiseMul(r, hidden)
		hCandidate := gru.tanh(
			gru.add(
				gru.add(
					gru.matVecMul(gru.Weights.Wh, input),
					gru.matVecMul(gru.Weights.Uh, rh),
				),
				gru.Weights.Bh,
			),
		)

		// Update hidden state
		oneMinusZ := gru.subtractFromOne(z)
		hidden = gru.add(
			gru.elementWiseMul(z, hidden),
			gru.elementWiseMul(oneMinusZ, hCandidate),
		)

		// Output
		outputs[t] = gru.linearOutput(hidden)
	}

	return outputs
}

// Predict makes predictions
func (gru *GRU) Predict(sequence [][]float64) []float64 {
	return gru.Forward(sequence)
}

// Helper methods (same as LSTM)

func (gru *GRU) matVecMul(matrix [][]float64, vector []float64) []float64 {
	result := make([]float64, len(matrix))
	for i, row := range matrix {
		sum := 0.0
		for j, val := range row {
			if j < len(vector) {
				sum += val * vector[j]
			}
		}
		result[i] = sum
	}
	return result
}

func (gru *GRU) add(a, b []float64) []float64 {
	result := make([]float64, len(a))
	for i := range a {
		if i < len(b) {
			result[i] = a[i] + b[i]
		} else {
			result[i] = a[i]
		}
	}
	return result
}

func (gru *GRU) subtractFromOne(a []float64) []float64 {
	result := make([]float64, len(a))
	for i, val := range a {
		result[i] = 1.0 - val
	}
	return result
}

func (gru *GRU) elementWiseMul(a, b []float64) []float64 {
	result := make([]float64, len(a))
	for i := range a {
		if i < len(b) {
			result[i] = a[i] * b[i]
		}
	}
	return result
}

func (gru *GRU) sigmoid(x []float64) []float64 {
	result := make([]float64, len(x))
	for i, val := range x {
		result[i] = 1.0 / (1.0 + math.Exp(-val))
	}
	return result
}

func (gru *GRU) tanh(x []float64) []float64 {
	result := make([]float64, len(x))
	for i, val := range x {
		result[i] = math.Tanh(val)
	}
	return result
}

func (gru *GRU) linearOutput(hidden []float64) float64 {
	output := 0.0
	for i, val := range hidden {
		if i < len(gru.Weights.Wy) && len(gru.Weights.Wy[i]) > 0 {
			output += gru.Weights.Wy[i][0] * val
		}
	}
	if len(gru.Weights.By) > 0 {
		output += gru.Weights.By[0]
	}
	return output
}
