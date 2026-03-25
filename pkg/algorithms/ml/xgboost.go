package ml

import (
	"math"
	"math/rand"
	"sort"
)

// XGBoost implements a simplified XGBoost (Gradient Boosting) algorithm
type XGBoost struct {
	Trees        []*XGBoostTree
	NumTrees     int
	MaxDepth     int
	LearningRate float64
	Lambda       float64 // L2 regularization
	Gamma        float64 // Minimum loss reduction
	MinSamples   int
	RandomState  *rand.Rand
}

// XGBoostTree represents a single gradient boosting tree
type XGBoostTree struct {
	Left      *XGBoostTree
	Right     *XGBoostTree
	SplitAttr int
	SplitVal  float64
	LeafValue float64
	IsLeaf    bool
	Cover     float64 // Sum of hessians
}

// XGBoostResult represents prediction result
type XGBoostResult struct {
	Prediction float64
	Confidence float64
	TreeScores []float64
}

// NewXGBoost creates a new XGBoost model
func NewXGBoost(numTrees, maxDepth, minSamples int, learningRate, lambda, gamma float64, randomState *rand.Rand) *XGBoost {
	return &XGBoost{
		Trees:        make([]*XGBoostTree, 0, numTrees),
		NumTrees:     numTrees,
		MaxDepth:     maxDepth,
		LearningRate: learningRate,
		Lambda:       lambda,
		Gamma:        gamma,
		MinSamples:   minSamples,
		RandomState:  randomState,
	}
}

// Fit trains the XGBoost model
func (xgb *XGBoost) Fit(X [][]float64, y []float64) {
	if len(X) == 0 || len(y) == 0 || len(X) != len(y) {
		return
	}

	// Initialize predictions with mean
	meanY := 0.0
	for _, val := range y {
		meanY += val
	}
	meanY /= float64(len(y))

	predictions := make([]float64, len(y))
	for i := range predictions {
		predictions[i] = meanY
	}

	// Build trees iteratively
	for i := 0; i < xgb.NumTrees; i++ {
		// Calculate gradients (residuals for regression)
		gradients := make([]float64, len(y))
		hessians := make([]float64, len(y))

		for j := 0; j < len(y); j++ {
			// For regression: gradient = prediction - actual
			gradients[j] = predictions[j] - y[j]
			// Hessian = 1 for squared loss
			hessians[j] = 1.0
		}

		// Build tree to fit gradients
		tree := xgb.buildTree(X, gradients, hessians, 0, xgb.MaxDepth)
		xgb.Trees = append(xgb.Trees, tree)

		// Update predictions
		for j := 0; j < len(X); j++ {
			pred := xgb.predictTree(tree, X[j])
			predictions[j] += xgb.LearningRate * pred
		}
	}
}

// buildTree recursively builds a gradient boosting tree
func (xgb *XGBoost) buildTree(X [][]float64, gradients, hessians []float64, depth, maxDepth int) *XGBoostTree {
	if len(X) == 0 {
		return &XGBoostTree{IsLeaf: true, LeafValue: 0.0}
	}

	if depth >= maxDepth || len(X) < xgb.MinSamples {
		// Leaf node: calculate optimal value
		sumGrad := 0.0
		sumHess := 0.0
		for i := 0; i < len(gradients); i++ {
			sumGrad += gradients[i]
			sumHess += hessians[i]
		}
		leafValue := -sumGrad / (sumHess + xgb.Lambda)
		return &XGBoostTree{
			IsLeaf:    true,
			LeafValue: leafValue,
			Cover:     sumHess,
		}
	}

	// Find best split
	bestGain := -math.Inf(1)
	bestAttr := -1
	bestVal := 0.0
	bestLeftIdx := make([]int, 0)
	bestRightIdx := make([]int, 0)

	numFeatures := len(X[0])
	for attr := 0; attr < numFeatures; attr++ {
		// Get unique values for this attribute
		values := make([]float64, 0, len(X))
		valueSet := make(map[float64]bool)
		for _, point := range X {
			if !valueSet[point[attr]] {
				values = append(values, point[attr])
				valueSet[point[attr]] = true
			}
		}
		sort.Float64s(values)

		// Try splits
		for i := 0; i < len(values)-1; i++ {
			splitVal := (values[i] + values[i+1]) / 2.0

			leftIdx := make([]int, 0)
			rightIdx := make([]int, 0)

			for j := 0; j < len(X); j++ {
				if X[j][attr] < splitVal {
					leftIdx = append(leftIdx, j)
				} else {
					rightIdx = append(rightIdx, j)
				}
			}

			if len(leftIdx) == 0 || len(rightIdx) == 0 {
				continue
			}

			// Calculate gain
			gain := xgb.calculateGain(gradients, hessians, leftIdx, rightIdx)
			if gain > bestGain {
				bestGain = gain
				bestAttr = attr
				bestVal = splitVal
				bestLeftIdx = leftIdx
				bestRightIdx = rightIdx
			}
		}
	}

	if bestGain < xgb.Gamma {
		// No good split found, create leaf
		sumGrad := 0.0
		sumHess := 0.0
		for i := 0; i < len(gradients); i++ {
			sumGrad += gradients[i]
			sumHess += hessians[i]
		}
		leafValue := -sumGrad / (sumHess + xgb.Lambda)
		return &XGBoostTree{
			IsLeaf:    true,
			LeafValue: leafValue,
			Cover:     sumHess,
		}
	}

	// Split data
	leftX := make([][]float64, len(bestLeftIdx))
	leftGrad := make([]float64, len(bestLeftIdx))
	leftHess := make([]float64, len(bestLeftIdx))
	for i, idx := range bestLeftIdx {
		leftX[i] = X[idx]
		leftGrad[i] = gradients[idx]
		leftHess[i] = hessians[idx]
	}

	rightX := make([][]float64, len(bestRightIdx))
	rightGrad := make([]float64, len(bestRightIdx))
	rightHess := make([]float64, len(bestRightIdx))
	for i, idx := range bestRightIdx {
		rightX[i] = X[idx]
		rightGrad[i] = gradients[idx]
		rightHess[i] = hessians[idx]
	}

	return &XGBoostTree{
		Left:      xgb.buildTree(leftX, leftGrad, leftHess, depth+1, maxDepth),
		Right:     xgb.buildTree(rightX, rightGrad, rightHess, depth+1, maxDepth),
		SplitAttr: bestAttr,
		SplitVal:  bestVal,
		IsLeaf:    false,
	}
}

// calculateGain calculates the gain from a split
func (xgb *XGBoost) calculateGain(gradients, hessians []float64, leftIdx, rightIdx []int) float64 {
	// Calculate sum of gradients and hessians for left and right
	leftGrad := 0.0
	leftHess := 0.0
	for _, idx := range leftIdx {
		leftGrad += gradients[idx]
		leftHess += hessians[idx]
	}

	rightGrad := 0.0
	rightHess := 0.0
	for _, idx := range rightIdx {
		rightGrad += gradients[idx]
		rightHess += hessians[idx]
	}

	// Calculate gain
	leftGain := (leftGrad * leftGrad) / (leftHess + xgb.Lambda)
	rightGain := (rightGrad * rightGrad) / (rightHess + xgb.Lambda)
	parentGrad := leftGrad + rightGrad
	parentHess := leftHess + rightHess
	parentGain := (parentGrad * parentGrad) / (parentHess + xgb.Lambda)

	gain := leftGain + rightGain - parentGain
	return gain
}

// Predict makes a prediction for a single point
func (xgb *XGBoost) Predict(point []float64) *XGBoostResult {
	prediction := 0.0
	treeScores := make([]float64, len(xgb.Trees))

	for i, tree := range xgb.Trees {
		treePred := xgb.predictTree(tree, point)
		treeScores[i] = treePred
		prediction += xgb.LearningRate * treePred
	}

	// Calculate confidence based on variance of tree predictions
	variance := 0.0
	mean := prediction / float64(len(xgb.Trees))
	for _, score := range treeScores {
		diff := score - mean
		variance += diff * diff
	}
	variance /= float64(len(xgb.Trees))
	confidence := 1.0 / (1.0 + math.Sqrt(variance))

	return &XGBoostResult{
		Prediction: prediction,
		Confidence: confidence,
		TreeScores: treeScores,
	}
}

// predictTree predicts using a single tree
func (xgb *XGBoost) predictTree(tree *XGBoostTree, point []float64) float64 {
	if tree.IsLeaf {
		return tree.LeafValue
	}

	if point[tree.SplitAttr] < tree.SplitVal {
		return xgb.predictTree(tree.Left, point)
	}
	return xgb.predictTree(tree.Right, point)
}

// BatchPredict predicts for multiple points
func (xgb *XGBoost) BatchPredict(X [][]float64) []*XGBoostResult {
	results := make([]*XGBoostResult, len(X))
	for i, point := range X {
		results[i] = xgb.Predict(point)
	}
	return results
}

// GetFeatureImportance calculates feature importance
func (xgb *XGBoost) GetFeatureImportance() map[int]float64 {
	importance := make(map[int]float64)

	for _, tree := range xgb.Trees {
		xgb.calculateTreeImportance(tree, importance)
	}

	// Normalize
	total := 0.0
	for _, val := range importance {
		total += val
	}
	if total > 0 {
		for attr := range importance {
			importance[attr] /= total
		}
	}

	return importance
}

// calculateTreeImportance recursively calculates feature importance for a tree
func (xgb *XGBoost) calculateTreeImportance(tree *XGBoostTree, importance map[int]float64) {
	if tree.IsLeaf {
		return
	}

	// Add gain to importance
	gain := math.Abs(tree.Left.Cover - tree.Right.Cover)
	importance[tree.SplitAttr] += gain

	xgb.calculateTreeImportance(tree.Left, importance)
	xgb.calculateTreeImportance(tree.Right, importance)
}

