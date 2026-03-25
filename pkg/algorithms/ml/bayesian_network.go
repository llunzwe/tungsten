package ml

import (
	"math/rand"
)

// BayesianNetwork implements a Bayesian network
type BayesianNetwork struct {
	Nodes       []string
	Edges       map[string][]string // node -> parents
	CPTs        map[string]CPT     // Conditional Probability Tables
	IsTrained   bool
	RandomState *rand.Rand
}

// CPT represents a Conditional Probability Table
type CPT struct {
	Parents []string
	Probs   map[string]float64 // "parent1=val1,parent2=val2" -> probability
}

// BayesianResult represents inference result
type BayesianResult struct {
	Probabilities map[string]float64
	MostLikely    string
	Confidence    float64
}

// NewBayesianNetwork creates a new Bayesian network
func NewBayesianNetwork(randomState *rand.Rand) *BayesianNetwork {
	if randomState == nil {
		randomState = rand.New(rand.NewSource(42))
	}
	return &BayesianNetwork{
		Edges:       make(map[string][]string),
		CPTs:        make(map[string]CPT),
		RandomState: randomState,
	}
}

// AddNode adds a node to the network
func (bn *BayesianNetwork) AddNode(node string, parents []string) {
	bn.Nodes = append(bn.Nodes, node)
	bn.Edges[node] = parents
	bn.CPTs[node] = CPT{
		Parents: parents,
		Probs:   make(map[string]float64),
	}
}

// Fit learns CPTs from data
func (bn *BayesianNetwork) Fit(data []map[string]string) error {
	if len(data) == 0 {
		return nil
	}

	// Count occurrences
	for _, node := range bn.Nodes {
		cpt := bn.CPTs[node]
		parentConfigs := make(map[string]map[string]int) // parent config -> node value -> count

		for _, sample := range data {
			// Get parent configuration
			parentConfig := ""
			for i, parent := range cpt.Parents {
				if i > 0 {
					parentConfig += ","
				}
				parentConfig += parent + "=" + sample[parent]
			}

			if parentConfigs[parentConfig] == nil {
				parentConfigs[parentConfig] = make(map[string]int)
			}

			nodeValue := sample[node]
			parentConfigs[parentConfig][nodeValue]++
		}

		// Calculate probabilities
		for parentConfig, valueCounts := range parentConfigs {
			total := 0
			for _, count := range valueCounts {
				total += count
			}

			for value, count := range valueCounts {
				key := parentConfig + "|" + value
				cpt.Probs[key] = float64(count) / float64(total)
			}
		}

		bn.CPTs[node] = cpt
	}

	bn.IsTrained = true
	return nil
}

// Infer performs probabilistic inference
func (bn *BayesianNetwork) Infer(query map[string]string, evidence map[string]string) *BayesianResult {
	if !bn.IsTrained {
		return &BayesianResult{Probabilities: make(map[string]float64)}
	}

	// Simplified inference using variable elimination
	probs := make(map[string]float64)

	// For each possible value of query variable
	for queryVar, queryVal := range query {
		// Calculate P(query | evidence)
		prob := bn.calculateProbability(queryVar, queryVal, evidence)
		probs[queryVal] = prob
	}

	// Normalize
	sum := 0.0
	for _, p := range probs {
		sum += p
	}

	mostLikely := ""
	maxProb := 0.0
	for val, p := range probs {
		if sum > 0 {
			probs[val] = p / sum
		}
		if probs[val] > maxProb {
			maxProb = probs[val]
			mostLikely = val
		}
	}

	return &BayesianResult{
		Probabilities: probs,
		MostLikely:    mostLikely,
		Confidence:    maxProb,
	}
}

// calculateProbability calculates P(node=value | evidence)
func (bn *BayesianNetwork) calculateProbability(node, value string, evidence map[string]string) float64 {
	cpt := bn.CPTs[node]

	// Get parent values from evidence
	parentConfig := ""
	for i, parent := range cpt.Parents {
		if i > 0 {
			parentConfig += ","
		}
		parentConfig += parent + "=" + evidence[parent]
	}

	key := parentConfig + "|" + value
	if prob, exists := cpt.Probs[key]; exists {
		return prob
	}

	// Default: uniform
	return 1.0 / float64(len(cpt.Probs))
}

