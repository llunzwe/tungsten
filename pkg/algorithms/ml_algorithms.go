package algorithms

import (
	"errors"
	"math"
	"sort"
)

// MLAlgorithms provides machine learning algorithm implementations
type MLAlgorithms struct{}

// NewMLAlgorithms creates a new MLAlgorithms instance
func NewMLAlgorithms() *MLAlgorithms {
	return &MLAlgorithms{}
}

// DataPoint represents a single data point with features and label
type DataPoint struct {
	Features []float64
	Label    float64
	Weight   float64
}

// Dataset represents a collection of data points
type Dataset struct {
	Points   []DataPoint
	Features int
}

// Model represents a trained machine learning model
type Model struct {
	ModelType  string
	Parameters map[string]interface{}
	Weights    []float64
	Bias       float64
	Accuracy   float64
	IsTrained  bool
}

// PredictionResult represents the result of a prediction
type PredictionResult struct {
	Value      float64
	Confidence float64
	Features   []float64
}

// LinearRegression implements linear regression algorithm
func (ml *MLAlgorithms) LinearRegression(dataset *Dataset, learningRate float64, epochs int) (*Model, error) {
	if len(dataset.Points) == 0 {
		return nil, errors.New("empty dataset")
	}

	numFeatures := dataset.Features
	weights := make([]float64, numFeatures)
	bias := 0.0

	// Initialize weights randomly
	for i := range weights {
		weights[i] = (math.Mod(float64(i*7+13), 1000) / 1000.0) - 0.5
	}

	// Gradient descent
	for epoch := 0; epoch < epochs; epoch++ {
		totalError := 0.0

		for _, point := range dataset.Points {
			// Forward pass
			prediction := bias
			for i, feature := range point.Features {
				prediction += weights[i] * feature
			}

			// Calculate error
			error := prediction - point.Label
			totalError += error * error

			// Backward pass (gradient descent)
			bias -= learningRate * error
			for i, feature := range point.Features {
				weights[i] -= learningRate * error * feature
			}
		}

		// Early stopping if error is small enough
		if totalError/float64(len(dataset.Points)) < 0.001 {
			break
		}
	}

	model := &Model{
		ModelType: "linear_regression",
		Weights:   weights,
		Bias:      bias,
		IsTrained: true,
		Parameters: map[string]interface{}{
			"learning_rate": learningRate,
			"epochs":        epochs,
		},
	}

	// Calculate accuracy
	model.Accuracy = ml.calculateRegressionAccuracy(model, dataset)

	return model, nil
}

// LogisticRegression implements logistic regression for binary classification
func (ml *MLAlgorithms) LogisticRegression(dataset *Dataset, learningRate float64, epochs int) (*Model, error) {
	if len(dataset.Points) == 0 {
		return nil, errors.New("empty dataset")
	}

	numFeatures := dataset.Features
	weights := make([]float64, numFeatures)
	bias := 0.0

	// Initialize weights
	for i := range weights {
		weights[i] = (math.Mod(float64(i*11+17), 1000) / 1000.0) - 0.5
	}

	// Gradient descent with sigmoid activation
	for epoch := 0; epoch < epochs; epoch++ {
		for _, point := range dataset.Points {
			// Forward pass
			z := bias
			for i, feature := range point.Features {
				z += weights[i] * feature
			}

			// Sigmoid activation
			prediction := ml.sigmoid(z)

			// Calculate error
			error := prediction - point.Label

			// Backward pass
			bias -= learningRate * error
			for i, feature := range point.Features {
				weights[i] -= learningRate * error * feature
			}
		}
	}

	model := &Model{
		ModelType: "logistic_regression",
		Weights:   weights,
		Bias:      bias,
		IsTrained: true,
		Parameters: map[string]interface{}{
			"learning_rate": learningRate,
			"epochs":        epochs,
		},
	}

	model.Accuracy = ml.calculateClassificationAccuracy(model, dataset)

	return model, nil
}

// DecisionTree implements a simple decision tree algorithm
func (ml *MLAlgorithms) DecisionTree(dataset *Dataset, maxDepth int, minSamples int) (*Model, error) {
	if len(dataset.Points) == 0 {
		return nil, errors.New("empty dataset")
	}

	tree := ml.buildDecisionTree(dataset.Points, 0, maxDepth, minSamples)

	model := &Model{
		ModelType: "decision_tree",
		IsTrained: true,
		Parameters: map[string]interface{}{
			"max_depth":   maxDepth,
			"min_samples": minSamples,
			"tree":        tree,
		},
	}

	model.Accuracy = ml.calculateTreeAccuracy(model, dataset)

	return model, nil
}

// RandomForest implements random forest ensemble method
func (ml *MLAlgorithms) RandomForest(dataset *Dataset, numTrees int, maxDepth int, minSamples int) (*Model, error) {
	if len(dataset.Points) == 0 {
		return nil, errors.New("empty dataset")
	}

	var trees []interface{}

	for i := 0; i < numTrees; i++ {
		// Bootstrap sampling
		bootstrapData := ml.bootstrapSample(dataset.Points)
		bootstrapDataset := &Dataset{
			Points:   bootstrapData,
			Features: dataset.Features,
		}

		// Build tree
		tree := ml.buildDecisionTree(bootstrapDataset.Points, 0, maxDepth, minSamples)
		trees = append(trees, tree)
	}

	model := &Model{
		ModelType: "random_forest",
		IsTrained: true,
		Parameters: map[string]interface{}{
			"num_trees":   numTrees,
			"max_depth":   maxDepth,
			"min_samples": minSamples,
			"trees":       trees,
		},
	}

	model.Accuracy = ml.calculateForestAccuracy(model, dataset)

	return model, nil
}

// KMeans implements k-means clustering algorithm
func (ml *MLAlgorithms) KMeans(dataset *Dataset, k int, maxIterations int) (*Model, error) {
	if len(dataset.Points) == 0 {
		return nil, errors.New("empty dataset")
	}

	if k <= 0 || k > len(dataset.Points) {
		return nil, errors.New("invalid number of clusters")
	}

	// Initialize centroids randomly
	centroids := make([][]float64, k)
	for i := 0; i < k; i++ {
		centroids[i] = make([]float64, dataset.Features)
		for j := 0; j < dataset.Features; j++ {
			centroids[i][j] = dataset.Points[i%len(dataset.Points)].Features[j]
		}
	}

	assignments := make([]int, len(dataset.Points))

	// K-means iterations
	for iter := 0; iter < maxIterations; iter++ {
		changed := false

		// Assign points to nearest centroid
		for i, point := range dataset.Points {
			minDistance := math.Inf(1)
			bestCluster := 0

			for j, centroid := range centroids {
				distance := ml.euclideanDistance(point.Features, centroid)
				if distance < minDistance {
					minDistance = distance
					bestCluster = j
				}
			}

			if assignments[i] != bestCluster {
				changed = true
				assignments[i] = bestCluster
			}
		}

		// Update centroids
		for j := 0; j < k; j++ {
			clusterPoints := [][]float64{}
			for i, assignment := range assignments {
				if assignment == j {
					clusterPoints = append(clusterPoints, dataset.Points[i].Features)
				}
			}

			if len(clusterPoints) > 0 {
				for f := 0; f < dataset.Features; f++ {
					sum := 0.0
					for _, point := range clusterPoints {
						sum += point[f]
					}
					centroids[j][f] = sum / float64(len(clusterPoints))
				}
			}
		}

		if !changed {
			break
		}
	}

	model := &Model{
		ModelType: "kmeans",
		IsTrained: true,
		Parameters: map[string]interface{}{
			"k":              k,
			"max_iterations": maxIterations,
			"centroids":      centroids,
			"assignments":    assignments,
		},
	}

	return model, nil
}

// Predict makes a prediction using a trained model
func (ml *MLAlgorithms) Predict(model *Model, features []float64) (*PredictionResult, error) {
	if !model.IsTrained {
		return nil, errors.New("model is not trained")
	}

	var value float64
	var confidence float64

	switch model.ModelType {
	case "linear_regression":
		value = model.Bias
		for i, feature := range features {
			if i < len(model.Weights) {
				value += model.Weights[i] * feature
			}
		}
		confidence = model.Accuracy

	case "logistic_regression":
		z := model.Bias
		for i, feature := range features {
			if i < len(model.Weights) {
				z += model.Weights[i] * feature
			}
		}
		value = ml.sigmoid(z)
		confidence = model.Accuracy

	case "decision_tree":
		if tree, ok := model.Parameters["tree"]; ok {
			value = ml.predictTree(tree, features)
			confidence = model.Accuracy
		}

	case "random_forest":
		if trees, ok := model.Parameters["trees"].([]interface{}); ok {
			predictions := []float64{}
			for _, tree := range trees {
				pred := ml.predictTree(tree, features)
				predictions = append(predictions, pred)
			}
			value = ml.averagePredictions(predictions)
			confidence = model.Accuracy
		}

	case "kmeans":
		if centroids, ok := model.Parameters["centroids"].([][]float64); ok {
			minDistance := math.Inf(1)
			bestCluster := 0
			for i, centroid := range centroids {
				distance := ml.euclideanDistance(features, centroid)
				if distance < minDistance {
					minDistance = distance
					bestCluster = i
				}
			}
			value = float64(bestCluster)
			confidence = 1.0 / (1.0 + minDistance) // Inverse distance as confidence
		}

	default:
		return nil, errors.New("unsupported model type")
	}

	return &PredictionResult{
		Value:      value,
		Confidence: confidence,
		Features:   features,
	}, nil
}

// Helper methods

func (ml *MLAlgorithms) sigmoid(x float64) float64 {
	return 1.0 / (1.0 + math.Exp(-x))
}

func (ml *MLAlgorithms) euclideanDistance(a, b []float64) float64 {
	sum := 0.0
	for i := 0; i < len(a) && i < len(b); i++ {
		diff := a[i] - b[i]
		sum += diff * diff
	}
	return math.Sqrt(sum)
}

func (ml *MLAlgorithms) calculateRegressionAccuracy(model *Model, dataset *Dataset) float64 {
	totalError := 0.0
	for _, point := range dataset.Points {
		prediction := model.Bias
		for i, feature := range point.Features {
			if i < len(model.Weights) {
				prediction += model.Weights[i] * feature
			}
		}
		error := prediction - point.Label
		totalError += error * error
	}

	mse := totalError / float64(len(dataset.Points))
	// Convert MSE to R-squared approximation
	return math.Max(0, 1.0-mse/100.0)
}

func (ml *MLAlgorithms) calculateClassificationAccuracy(model *Model, dataset *Dataset) float64 {
	correct := 0
	for _, point := range dataset.Points {
		z := model.Bias
		for i, feature := range point.Features {
			if i < len(model.Weights) {
				z += model.Weights[i] * feature
			}
		}
		prediction := ml.sigmoid(z)

		predicted := 0.0
		if prediction > 0.5 {
			predicted = 1.0
		}

		if predicted == point.Label {
			correct++
		}
	}
	return float64(correct) / float64(len(dataset.Points))
}

func (ml *MLAlgorithms) buildDecisionTree(points []DataPoint, depth, maxDepth, minSamples int) interface{} {
	if depth >= maxDepth || len(points) < minSamples {
		// Leaf node - return average label
		sum := 0.0
		for _, point := range points {
			sum += point.Label
		}
		return sum / float64(len(points))
	}

	// Find best split
	bestFeature := 0
	bestThreshold := 0.0
	bestGain := 0.0

	for feature := 0; feature < len(points[0].Features); feature++ {
		values := make([]float64, len(points))
		for i, point := range points {
			values[i] = point.Features[feature]
		}
		sort.Float64s(values)

		for i := 1; i < len(values); i++ {
			threshold := (values[i-1] + values[i]) / 2
			gain := ml.calculateInformationGain(points, feature, threshold)
			if gain > bestGain {
				bestGain = gain
				bestFeature = feature
				bestThreshold = threshold
			}
		}
	}

	if bestGain == 0 {
		// No good split found
		sum := 0.0
		for _, point := range points {
			sum += point.Label
		}
		return sum / float64(len(points))
	}

	// Split data
	leftPoints := []DataPoint{}
	rightPoints := []DataPoint{}

	for _, point := range points {
		if point.Features[bestFeature] <= bestThreshold {
			leftPoints = append(leftPoints, point)
		} else {
			rightPoints = append(rightPoints, point)
		}
	}

	// Recursive build
	return map[string]interface{}{
		"feature":   bestFeature,
		"threshold": bestThreshold,
		"left":      ml.buildDecisionTree(leftPoints, depth+1, maxDepth, minSamples),
		"right":     ml.buildDecisionTree(rightPoints, depth+1, maxDepth, minSamples),
	}
}

func (ml *MLAlgorithms) calculateInformationGain(points []DataPoint, feature int, threshold float64) float64 {
	// Simplified information gain calculation
	leftCount := 0
	rightCount := 0
	leftSum := 0.0
	rightSum := 0.0

	for _, point := range points {
		if point.Features[feature] <= threshold {
			leftCount++
			leftSum += point.Label
		} else {
			rightCount++
			rightSum += point.Label
		}
	}

	if leftCount == 0 || rightCount == 0 {
		return 0
	}

	leftMean := leftSum / float64(leftCount)
	rightMean := rightSum / float64(rightCount)

	// Calculate variance reduction as information gain
	totalVariance := 0.0
	for _, point := range points {
		totalVariance += (point.Label - (leftSum+rightSum)/float64(len(points))) * (point.Label - (leftSum+rightSum)/float64(len(points)))
	}

	leftVariance := 0.0
	rightVariance := 0.0
	for _, point := range points {
		if point.Features[feature] <= threshold {
			leftVariance += (point.Label - leftMean) * (point.Label - leftMean)
		} else {
			rightVariance += (point.Label - rightMean) * (point.Label - rightMean)
		}
	}

	weightedVariance := (float64(leftCount)/float64(len(points)))*leftVariance + (float64(rightCount)/float64(len(points)))*rightVariance

	return totalVariance - weightedVariance
}

func (ml *MLAlgorithms) predictTree(tree interface{}, features []float64) float64 {
	switch node := tree.(type) {
	case float64:
		return node
	case map[string]interface{}:
		feature := node["feature"].(int)
		threshold := node["threshold"].(float64)

		if features[feature] <= threshold {
			return ml.predictTree(node["left"], features)
		} else {
			return ml.predictTree(node["right"], features)
		}
	default:
		return 0.0
	}
}

func (ml *MLAlgorithms) calculateTreeAccuracy(model *Model, dataset *Dataset) float64 {
	correct := 0
	tree := model.Parameters["tree"]

	for _, point := range dataset.Points {
		prediction := ml.predictTree(tree, point.Features)

		// For regression, consider close predictions as correct
		if math.Abs(prediction-point.Label) < 0.5 {
			correct++
		}
	}

	return float64(correct) / float64(len(dataset.Points))
}

func (ml *MLAlgorithms) calculateForestAccuracy(model *Model, dataset *Dataset) float64 {
	correct := 0
	trees := model.Parameters["trees"].([]interface{})

	for _, point := range dataset.Points {
		predictions := []float64{}
		for _, tree := range trees {
			pred := ml.predictTree(tree, point.Features)
			predictions = append(predictions, pred)
		}

		avgPrediction := ml.averagePredictions(predictions)

		if math.Abs(avgPrediction-point.Label) < 0.5 {
			correct++
		}
	}

	return float64(correct) / float64(len(dataset.Points))
}

func (ml *MLAlgorithms) bootstrapSample(points []DataPoint) []DataPoint {
	sample := make([]DataPoint, len(points))
	for i := 0; i < len(points); i++ {
		// Random sampling with replacement
		idx := int(math.Mod(float64(i*13+7), float64(len(points))))
		sample[i] = points[idx]
	}
	return sample
}

func (ml *MLAlgorithms) averagePredictions(predictions []float64) float64 {
	sum := 0.0
	for _, pred := range predictions {
		sum += pred
	}
	return sum / float64(len(predictions))
}
