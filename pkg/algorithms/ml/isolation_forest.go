package ml

import (
	"math"
	"math/rand"
)

// IsolationForest implements the Isolation Forest algorithm for anomaly detection
type IsolationForest struct {
	Trees        []*IsolationTree
	NumTrees     int
	MaxDepth     int
	SampleSize   int
	RandomState  *rand.Rand
}

// IsolationTree represents a single isolation tree
type IsolationTree struct {
	Left      *IsolationTree
	Right     *IsolationTree
	SplitAttr int
	SplitVal  float64
	Size      int
	Height    int
}

// IsolationForestResult represents the result of anomaly detection
type IsolationForestResult struct {
	AnomalyScore float64
	IsAnomaly    bool
	PathLength   float64
	Threshold    float64
}

// NewIsolationForest creates a new Isolation Forest
func NewIsolationForest(numTrees, maxDepth, sampleSize int, randomState *rand.Rand) *IsolationForest {
	return &IsolationForest{
		Trees:       make([]*IsolationTree, numTrees),
		NumTrees:    numTrees,
		MaxDepth:    maxDepth,
		SampleSize:  sampleSize,
		RandomState: randomState,
	}
}

// Fit trains the Isolation Forest on the dataset
func (iforest *IsolationForest) Fit(data [][]float64) {
	if len(data) == 0 {
		return
	}

	actualSampleSize := int(math.Min(float64(iforest.SampleSize), float64(len(data))))

	for i := 0; i < iforest.NumTrees; i++ {
		// Random sampling
		sample := make([][]float64, actualSampleSize)
		indices := make(map[int]bool)
		
		for j := 0; j < actualSampleSize; j++ {
			idx := iforest.RandomState.Intn(len(data))
			for indices[idx] {
				idx = iforest.RandomState.Intn(len(data))
			}
			indices[idx] = true
			sample[j] = make([]float64, len(data[idx]))
			copy(sample[j], data[idx])
		}

		// Build tree
		iforest.Trees[i] = iforest.buildTree(sample, 0, iforest.MaxDepth)
	}
}

// buildTree recursively builds an isolation tree
func (iforest *IsolationForest) buildTree(data [][]float64, currentHeight, maxHeight int) *IsolationTree {
	if len(data) <= 1 || currentHeight >= maxHeight {
		return &IsolationTree{
			Size:   len(data),
			Height: currentHeight,
		}
	}

	// Randomly select attribute and split value
	numFeatures := len(data[0])
	attr := iforest.RandomState.Intn(numFeatures)

	// Find min and max for this attribute
	minVal := data[0][attr]
	maxVal := data[0][attr]
	for i := 1; i < len(data); i++ {
		if data[i][attr] < minVal {
			minVal = data[i][attr]
		}
		if data[i][attr] > maxVal {
			maxVal = data[i][attr]
		}
	}

	if minVal == maxVal {
		return &IsolationTree{
			Size:   len(data),
			Height: currentHeight,
		}
	}

	splitVal := minVal + iforest.RandomState.Float64()*(maxVal-minVal)

	// Split data
	leftData := make([][]float64, 0)
	rightData := make([][]float64, 0)

	for _, point := range data {
		if point[attr] < splitVal {
			leftData = append(leftData, point)
		} else {
			rightData = append(rightData, point)
		}
	}

	return &IsolationTree{
		Left:      iforest.buildTree(leftData, currentHeight+1, maxHeight),
		Right:     iforest.buildTree(rightData, currentHeight+1, maxHeight),
		SplitAttr: attr,
		SplitVal:  splitVal,
		Size:      len(data),
		Height:    currentHeight,
	}
}

// Predict calculates anomaly score for a data point
func (iforest *IsolationForest) Predict(point []float64, threshold float64) *IsolationForestResult {
	if len(iforest.Trees) == 0 {
		return &IsolationForestResult{
			AnomalyScore: 0.5,
			IsAnomaly:    false,
		}
	}

	totalPathLength := 0.0
	for _, tree := range iforest.Trees {
		pathLength := iforest.pathLength(tree, point, 0)
		totalPathLength += pathLength
	}

	avgPathLength := totalPathLength / float64(len(iforest.Trees))
	
	// Expected path length for random data
	n := float64(iforest.SampleSize)
	expectedPathLength := 2*(math.Log(n-1)+0.5772156649) - (2*(n-1)/n)

	// Anomaly score: closer to 1 means more anomalous
	anomalyScore := math.Pow(2, -avgPathLength/expectedPathLength)

	return &IsolationForestResult{
		AnomalyScore: anomalyScore,
		IsAnomaly:    anomalyScore > threshold,
		PathLength:   avgPathLength,
		Threshold:    threshold,
	}
}

// pathLength calculates the path length to isolate a point
func (iforest *IsolationForest) pathLength(tree *IsolationTree, point []float64, currentLength float64) float64 {
	if tree.Left == nil && tree.Right == nil {
		// Leaf node
		if tree.Size <= 1 {
			return currentLength
		}
		// Adjust for leaf node
		return currentLength + iforest.cFactor(tree.Size)
	}

	if point[tree.SplitAttr] < tree.SplitVal {
		return iforest.pathLength(tree.Left, point, currentLength+1)
	}
	return iforest.pathLength(tree.Right, point, currentLength+1)
}

// cFactor calculates the average path length for unsuccessful search
func (iforest *IsolationForest) cFactor(n int) float64 {
	if n <= 1 {
		return 0
	}
	H := math.Log(float64(n-1)) + 0.5772156649
	return 2*H - (2*float64(n-1))/float64(n)
}

// BatchPredict predicts anomaly scores for multiple points
func (iforest *IsolationForest) BatchPredict(data [][]float64, threshold float64) []*IsolationForestResult {
	results := make([]*IsolationForestResult, len(data))
	for i, point := range data {
		results[i] = iforest.Predict(point, threshold)
	}
	return results
}


