package ml

import (
	"math/rand"
)

// LDA implements Latent Dirichlet Allocation for topic modeling
type LDA struct {
	NumTopics     int
	NumIterations int
	Alpha         float64
	Beta          float64
	Topics        [][]float64 // topic -> word probabilities
	DocTopics     [][]float64 // document -> topic probabilities
	IsTrained     bool
	RandomState   *rand.Rand
}

// LDAResult represents LDA result
type LDAResult struct {
	Topics        [][]float64
	DocTopics     [][]float64
	Perplexity    float64
	TopWords      map[int][]int
}

// NewLDA creates a new LDA model
func NewLDA(numTopics, numIterations int, alpha, beta float64, randomState *rand.Rand) *LDA {
	if randomState == nil {
		randomState = rand.New(rand.NewSource(42))
	}
	if alpha <= 0 {
		alpha = 0.1
	}
	if beta <= 0 {
		beta = 0.01
	}

	return &LDA{
		NumTopics:     numTopics,
		NumIterations: numIterations,
		Alpha:         alpha,
		Beta:          beta,
		IsTrained:     false,
		RandomState:   randomState,
	}
}

// Fit trains the LDA model using Gibbs sampling
func (lda *LDA) Fit(documents [][]int, vocabularySize int) error {
	if len(documents) == 0 {
		return nil
	}

	// Initialize topic assignments
	topicAssignments := make([][]int, len(documents))
	wordTopicCount := make([][]int, vocabularySize) // word -> topic counts
	topicCount := make([]int, lda.NumTopics)        // topic -> total count
	docTopicCount := make([][]int, len(documents))  // doc -> topic counts

	for i := range wordTopicCount {
		wordTopicCount[i] = make([]int, lda.NumTopics)
	}
	for i := range docTopicCount {
		docTopicCount[i] = make([]int, lda.NumTopics)
	}

	// Random initialization
	for docIdx, doc := range documents {
		topicAssignments[docIdx] = make([]int, len(doc))
		for wordIdx, wordID := range doc {
			topic := lda.RandomState.Intn(lda.NumTopics)
			topicAssignments[docIdx][wordIdx] = topic
			wordTopicCount[wordID][topic]++
			topicCount[topic]++
			docTopicCount[docIdx][topic]++
		}
	}

	// Gibbs sampling iterations
	for iter := 0; iter < lda.NumIterations; iter++ {
		for docIdx, doc := range documents {
			for wordIdx, wordID := range doc {
				oldTopic := topicAssignments[docIdx][wordIdx]

				// Remove current assignment
				wordTopicCount[wordID][oldTopic]--
				topicCount[oldTopic]--
				docTopicCount[docIdx][oldTopic]--

				// Sample new topic
				probs := make([]float64, lda.NumTopics)
				for topic := 0; topic < lda.NumTopics; topic++ {
					// P(topic | doc, word) proportional to:
					// (docTopicCount[doc][topic] + alpha) * (wordTopicCount[word][topic] + beta) / (topicCount[topic] + beta * vocabularySize)
					docProb := float64(docTopicCount[docIdx][topic]) + lda.Alpha
					wordProb := float64(wordTopicCount[wordID][topic]) + lda.Beta
					topicProb := float64(topicCount[topic]) + lda.Beta*float64(vocabularySize)

					probs[topic] = docProb * wordProb / topicProb
				}

				// Normalize and sample
				newTopic := lda.sampleFromProbs(probs)

				// Update assignment
				topicAssignments[docIdx][wordIdx] = newTopic
				wordTopicCount[wordID][newTopic]++
				topicCount[newTopic]++
				docTopicCount[docIdx][newTopic]++
			}
		}
	}

	// Estimate topic-word and doc-topic distributions
	lda.estimateDistributions(wordTopicCount, topicCount, docTopicCount, vocabularySize)

	lda.IsTrained = true
	return nil
}

// estimateDistributions estimates final distributions
func (lda *LDA) estimateDistributions(wordTopicCount [][]int, topicCount []int, docTopicCount [][]int, vocabularySize int) {
	// Topic-word distributions
	lda.Topics = make([][]float64, lda.NumTopics)
	for topic := 0; topic < lda.NumTopics; topic++ {
		lda.Topics[topic] = make([]float64, vocabularySize)
		denominator := float64(topicCount[topic]) + lda.Beta*float64(vocabularySize)
		for word := 0; word < vocabularySize; word++ {
			lda.Topics[topic][word] = (float64(wordTopicCount[word][topic]) + lda.Beta) / denominator
		}
	}

	// Doc-topic distributions
	lda.DocTopics = make([][]float64, len(docTopicCount))
	for docIdx := range docTopicCount {
		lda.DocTopics[docIdx] = make([]float64, lda.NumTopics)
		totalWords := 0
		for _, count := range docTopicCount[docIdx] {
			totalWords += count
		}
		denominator := float64(totalWords) + lda.Alpha*float64(lda.NumTopics)
		for topic := 0; topic < lda.NumTopics; topic++ {
			lda.DocTopics[docIdx][topic] = (float64(docTopicCount[docIdx][topic]) + lda.Alpha) / denominator
		}
	}
}

// sampleFromProbs samples from probability distribution
func (lda *LDA) sampleFromProbs(probs []float64) int {
	// Normalize
	sum := 0.0
	for _, p := range probs {
		sum += p
	}

	if sum == 0 {
		return lda.RandomState.Intn(len(probs))
	}

	// Sample
	r := lda.RandomState.Float64() * sum
	cumSum := 0.0
	for i, p := range probs {
		cumSum += p
		if cumSum >= r {
			return i
		}
	}

	return len(probs) - 1
}

// Predict predicts topics for a new document
func (lda *LDA) Predict(document []int) []float64 {
	if !lda.IsTrained {
		return make([]float64, lda.NumTopics)
	}

	// Simplified: use topic-word distributions
	topicProbs := make([]float64, lda.NumTopics)
	for topic := 0; topic < lda.NumTopics; topic++ {
		prob := 1.0
		for _, wordID := range document {
			if wordID < len(lda.Topics[topic]) {
				prob *= lda.Topics[topic][wordID]
			}
		}
		topicProbs[topic] = prob
	}

	// Normalize
	sum := 0.0
	for _, p := range topicProbs {
		sum += p
	}
	if sum > 0 {
		for i := range topicProbs {
			topicProbs[i] /= sum
		}
	}

	return topicProbs
}

// GetTopWords returns top words for each topic
func (lda *LDA) GetTopWords(numWords int) map[int][]int {
	if !lda.IsTrained {
		return make(map[int][]int)
	}

	topWords := make(map[int][]int)

	for topic := 0; topic < lda.NumTopics; topic++ {
		// Sort words by probability
		wordProbs := make([]struct {
			wordID int
			prob   float64
		}, len(lda.Topics[topic]))

		for wordID, prob := range lda.Topics[topic] {
			wordProbs[wordID] = struct {
				wordID int
				prob   float64
			}{wordID, prob}
		}

		// Sort
		for i := 0; i < len(wordProbs)-1; i++ {
			for j := i + 1; j < len(wordProbs); j++ {
				if wordProbs[i].prob < wordProbs[j].prob {
					wordProbs[i], wordProbs[j] = wordProbs[j], wordProbs[i]
				}
			}
		}

		// Get top N
		topN := numWords
		if topN > len(wordProbs) {
			topN = len(wordProbs)
		}

		words := make([]int, topN)
		for i := 0; i < topN; i++ {
			words[i] = wordProbs[i].wordID
		}
		topWords[topic] = words
	}

	return topWords
}

