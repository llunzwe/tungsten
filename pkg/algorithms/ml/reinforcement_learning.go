package ml

import (
	"math"
	"math/rand"
)

// ReinforcementLearning implements multi-armed bandit for dynamic pricing
type ReinforcementLearning struct {
	Arms          []Arm
	Epsilon       float64 // Exploration rate
	Alpha         float64 // Learning rate
	Gamma         float64 // Discount factor
	RandomState   *rand.Rand
}

// Arm represents an action (e.g., price point)
type Arm struct {
	ID           int
	Value        float64 // Action value (e.g., price)
	QValue       float64 // Q-value estimate
	Count        int     // Number of times selected
	TotalReward  float64
	AverageReward float64
}

// RLResult represents RL result
type RLResult struct {
	SelectedArm    int
	ExpectedReward float64
	Confidence     float64
	Recommendation string
}

// NewReinforcementLearning creates a new RL instance
func NewReinforcementLearning(arms []float64, epsilon, alpha, gamma float64, randomState *rand.Rand) *ReinforcementLearning {
	if randomState == nil {
		randomState = rand.New(rand.NewSource(42))
	}

	rlArms := make([]Arm, len(arms))
	for i, value := range arms {
		rlArms[i] = Arm{
			ID:            i,
			Value:         value,
			QValue:        0.0,
			Count:         0,
			TotalReward:   0.0,
			AverageReward: 0.0,
		}
	}

	return &ReinforcementLearning{
		Arms:        rlArms,
		Epsilon:     epsilon,
		Alpha:       alpha,
		Gamma:       gamma,
		RandomState: randomState,
	}
}

// SelectArm selects an arm using epsilon-greedy policy
func (rl *ReinforcementLearning) SelectArm() *RLResult {
	var selectedArm *Arm

	// Epsilon-greedy: explore with probability epsilon
	if rl.RandomState.Float64() < rl.Epsilon {
		// Exploration: random arm
		idx := rl.RandomState.Intn(len(rl.Arms))
		selectedArm = &rl.Arms[idx]
	} else {
		// Exploitation: best arm
		bestIdx := 0
		bestQ := rl.Arms[0].QValue
		for i, arm := range rl.Arms {
			if arm.QValue > bestQ {
				bestQ = arm.QValue
				bestIdx = i
			}
		}
		selectedArm = &rl.Arms[bestIdx]
	}

	return &RLResult{
		SelectedArm:    selectedArm.ID,
		ExpectedReward: selectedArm.QValue,
		Confidence:     rl.calculateConfidence(selectedArm),
		Recommendation: rl.generateRecommendation(selectedArm),
	}
}

// Update updates Q-value based on reward
func (rl *ReinforcementLearning) Update(armID int, reward float64) {
	if armID < 0 || armID >= len(rl.Arms) {
		return
	}

	arm := &rl.Arms[armID]
	arm.Count++
	arm.TotalReward += reward
	arm.AverageReward = arm.TotalReward / float64(arm.Count)

	// Q-learning update: Q(s,a) = Q(s,a) + alpha * (reward + gamma * max(Q(s',a')) - Q(s,a))
	// Simplified: Q = Q + alpha * (reward - Q)
	arm.QValue = arm.QValue + rl.Alpha*(reward-arm.QValue)
}

// UCB selects arm using Upper Confidence Bound
func (rl *ReinforcementLearning) UCB() *RLResult {
	totalCount := 0
	for _, arm := range rl.Arms {
		totalCount += arm.Count
	}

	if totalCount == 0 {
		// First selection: random
		idx := rl.RandomState.Intn(len(rl.Arms))
		return &RLResult{
			SelectedArm:    rl.Arms[idx].ID,
			ExpectedReward: rl.Arms[idx].QValue,
		}
	}

	// UCB formula: Q + c * sqrt(ln(N) / n)
	bestIdx := 0
	bestUCB := 0.0
	c := 2.0 // Exploration constant

	for i, arm := range rl.Arms {
		ucb := arm.QValue
		if arm.Count > 0 {
			ucb += c * math.Sqrt(math.Log(float64(totalCount))/float64(arm.Count))
		} else {
			ucb = math.Inf(1) // Prefer unexplored arms
		}

		if ucb > bestUCB {
			bestUCB = ucb
			bestIdx = i
		}
	}

	selectedArm := &rl.Arms[bestIdx]
	return &RLResult{
		SelectedArm:    selectedArm.ID,
		ExpectedReward: selectedArm.QValue,
		Confidence:     rl.calculateConfidence(selectedArm),
		Recommendation: rl.generateRecommendation(selectedArm),
	}
}

// ThompsonSampling selects arm using Thompson Sampling
func (rl *ReinforcementLearning) ThompsonSampling() *RLResult {
	bestIdx := 0
	bestSample := 0.0

	for i, arm := range rl.Arms {
		// Beta distribution sampling (simplified)
		alpha := arm.Count + 1
		beta := int(arm.AverageReward*float64(arm.Count)) + 1
		if beta <= 0 {
			beta = 1
		}

		// Sample from beta distribution (simplified)
		sample := rl.sampleBeta(alpha, beta)

		if sample > bestSample {
			bestSample = sample
			bestIdx = i
		}
	}

	selectedArm := &rl.Arms[bestIdx]
	return &RLResult{
		SelectedArm:    selectedArm.ID,
		ExpectedReward: selectedArm.QValue,
		Confidence:     rl.calculateConfidence(selectedArm),
		Recommendation: rl.generateRecommendation(selectedArm),
	}
}

// Helper methods

func (rl *ReinforcementLearning) calculateConfidence(arm *Arm) float64 {
	if arm.Count == 0 {
		return 0.0
	}

	// Confidence based on number of trials
	confidence := math.Min(1.0, float64(arm.Count)/100.0)

	// Adjust based on variance (simplified)
	if arm.AverageReward > 0 {
		confidence *= (1.0 - 1.0/(1.0+arm.AverageReward))
	}

	return confidence
}

func (rl *ReinforcementLearning) generateRecommendation(arm *Arm) string {
	if arm.Count < 10 {
		return "More data needed for reliable recommendation"
	}

	if arm.QValue > 0.7 {
		return "High-performing option, continue using"
	} else if arm.QValue > 0.4 {
		return "Moderate performance, consider alternatives"
	}

	return "Low performance, explore other options"
}

func (rl *ReinforcementLearning) sampleBeta(alpha, beta int) float64 {
	// Simplified beta sampling using gamma approximation
	// In production, use proper beta distribution
	x := rl.sampleGamma(alpha)
	y := rl.sampleGamma(beta)
	if x+y > 0 {
		return x / (x + y)
	}
	return 0.5
}

func (rl *ReinforcementLearning) sampleGamma(shape int) float64 {
	// Simplified gamma sampling
	// In production, use proper gamma distribution
	sum := 0.0
	for i := 0; i < shape; i++ {
		sum += -math.Log(rl.RandomState.Float64())
	}
	return sum
}


