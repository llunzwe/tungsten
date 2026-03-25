package privacy

import (
	"math"
	"math/rand"
)

// DifferentialPrivacy implements differential privacy mechanisms
type DifferentialPrivacy struct {
	Epsilon    float64 // Privacy parameter
	Delta       float64 // Approximate DP parameter
	RandomState *rand.Rand
}

// NewDifferentialPrivacy creates a new DP instance
func NewDifferentialPrivacy(epsilon, delta float64, randomState *rand.Rand) *DifferentialPrivacy {
	if randomState == nil {
		randomState = rand.New(rand.NewSource(42))
	}
	return &DifferentialPrivacy{
		Epsilon:    epsilon,
		Delta:      delta,
		RandomState: randomState,
	}
}

// LaplaceMechanism adds Laplace noise
func (dp *DifferentialPrivacy) LaplaceMechanism(value float64, sensitivity float64) float64 {
	scale := sensitivity / dp.Epsilon
	noise := dp.sampleLaplace(scale)
	return value + noise
}

// GaussianMechanism adds Gaussian noise
func (dp *DifferentialPrivacy) GaussianMechanism(value float64, sensitivity float64) float64 {
	sigma := math.Sqrt(2*math.Log(1.25/dp.Delta)) * sensitivity / dp.Epsilon
	noise := dp.RandomState.NormFloat64() * sigma
	return value + noise
}

// ExponentialMechanism selects from options with exponential weights
func (dp *DifferentialPrivacy) ExponentialMechanism(options []int, scores []float64, sensitivity float64) int {
	if len(options) != len(scores) {
		return 0
	}

	// Calculate probabilities
	probs := make([]float64, len(options))
	maxScore := scores[0]
	for _, score := range scores {
		if score > maxScore {
			maxScore = score
		}
	}

	sumExp := 0.0
	for i, score := range scores {
		probs[i] = math.Exp(dp.Epsilon * (score - maxScore) / (2 * sensitivity))
		sumExp += probs[i]
	}

	// Normalize
	for i := range probs {
		probs[i] /= sumExp
	}

	// Sample
	r := dp.RandomState.Float64()
	cumSum := 0.0
	for i, prob := range probs {
		cumSum += prob
		if cumSum >= r {
			return options[i]
		}
	}

	return options[len(options)-1]
}

// sampleLaplace samples from Laplace distribution
func (dp *DifferentialPrivacy) sampleLaplace(scale float64) float64 {
	u := dp.RandomState.Float64() - 0.5
	if u == 0 {
		return 0.0
	}
	return -scale * math.Copysign(math.Log(1-2*math.Abs(u)), u)
}

// CalculatePrivacyBudget calculates remaining privacy budget
func (dp *DifferentialPrivacy) CalculatePrivacyBudget(queries []float64, sensitivity float64) (float64, float64) {
	// Composition: sequential composition
	totalEpsilon := dp.Epsilon * float64(len(queries))
	totalDelta := dp.Delta * float64(len(queries))

	return totalEpsilon, totalDelta
}

