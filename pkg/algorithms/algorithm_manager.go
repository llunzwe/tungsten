package algorithms

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// AlgorithmManager provides centralized access to all algorithmic components
type AlgorithmManager struct {
	ml           *MLAlgorithms
	optimization *OptimizationAlgorithms
	statistics   *StatisticalAlgorithms
	timeSeries   *TimeSeriesAlgorithms
	dataStructs  *DataStructures
	logger       *logrus.Logger
	cache        *LRUCache
	mutex        sync.RWMutex
}

// DataStructures provides access to all data structure implementations
type DataStructures struct {
	PriorityQueues map[string]*PriorityQueue
	Tries          map[string]*Trie
	BloomFilters   map[string]*BloomFilter
	LRUCaches      map[string]*LRUCache
	Graphs         map[string]*Graph
	SegmentTrees   map[string]*SegmentTree
	DisjointSets   map[string]*DisjointSet
	mutex          sync.RWMutex
}

// AlgorithmConfig represents configuration for algorithm execution
type AlgorithmConfig struct {
	CacheEnabled    bool                   `json:"cache_enabled"`
	CacheSize       int                    `json:"cache_size"`
	TimeoutSeconds  int                    `json:"timeout_seconds"`
	MaxConcurrency  int                    `json:"max_concurrency"`
	EnableProfiling bool                   `json:"enable_profiling"`
	CustomParams    map[string]interface{} `json:"custom_params"`
}

// ExecutionResult represents the result of algorithm execution
type ExecutionResult struct {
	Result        interface{}            `json:"result"`
	ExecutionTime time.Duration          `json:"execution_time"`
	MemoryUsed    int64                  `json:"memory_used"`
	CacheHit      bool                   `json:"cache_hit"`
	Error         error                  `json:"error,omitempty"`
	Metadata      map[string]interface{} `json:"metadata"`
}

// NewAlgorithmManager creates a new algorithm manager
func NewAlgorithmManager(logger *logrus.Logger, config *AlgorithmConfig) *AlgorithmManager {
	cacheSize := 1000
	if config != nil && config.CacheSize > 0 {
		cacheSize = config.CacheSize
	}

	return &AlgorithmManager{
		ml:           NewMLAlgorithms(),
		optimization: NewOptimizationAlgorithms(),
		statistics:   NewStatisticalAlgorithms(),
		timeSeries:   NewTimeSeriesAlgorithms(),
		dataStructs:  NewDataStructures(),
		logger:       logger,
		cache:        NewLRUCache(cacheSize),
	}
}

// NewDataStructures creates a new data structures manager
func NewDataStructures() *DataStructures {
	return &DataStructures{
		PriorityQueues: make(map[string]*PriorityQueue),
		Tries:          make(map[string]*Trie),
		BloomFilters:   make(map[string]*BloomFilter),
		LRUCaches:      make(map[string]*LRUCache),
		Graphs:         make(map[string]*Graph),
		SegmentTrees:   make(map[string]*SegmentTree),
		DisjointSets:   make(map[string]*DisjointSet),
	}
}

// Machine Learning Operations

// TrainModel trains a machine learning model with caching
func (am *AlgorithmManager) TrainModel(ctx context.Context, modelType string, dataset *Dataset, params map[string]interface{}) (*ExecutionResult, error) {
	startTime := time.Now()

	// Generate cache key
	cacheKey := am.generateCacheKey("train_model", modelType, params)

	// Check cache
	if cached, found := am.cache.Get(cacheKey); found {
		am.logger.Debug("Model training cache hit", "model_type", modelType)
		return &ExecutionResult{
			Result:        cached,
			ExecutionTime: time.Since(startTime),
			CacheHit:      true,
		}, nil
	}

	var model *Model
	var err error

	// Execute with timeout
	done := make(chan bool, 1)
	go func() {
		defer func() { done <- true }()

		switch modelType {
		case "linear_regression":
			learningRate := am.getFloatParam(params, "learning_rate", 0.01)
			epochs := am.getIntParam(params, "epochs", 1000)
			model, err = am.ml.LinearRegression(dataset, learningRate, epochs)

		case "logistic_regression":
			learningRate := am.getFloatParam(params, "learning_rate", 0.01)
			epochs := am.getIntParam(params, "epochs", 1000)
			model, err = am.ml.LogisticRegression(dataset, learningRate, epochs)

		case "decision_tree":
			maxDepth := am.getIntParam(params, "max_depth", 10)
			minSamples := am.getIntParam(params, "min_samples", 5)
			model, err = am.ml.DecisionTree(dataset, maxDepth, minSamples)

		case "random_forest":
			numTrees := am.getIntParam(params, "num_trees", 100)
			maxDepth := am.getIntParam(params, "max_depth", 10)
			minSamples := am.getIntParam(params, "min_samples", 5)
			model, err = am.ml.RandomForest(dataset, numTrees, maxDepth, minSamples)

		case "kmeans":
			k := am.getIntParam(params, "k", 3)
			maxIter := am.getIntParam(params, "max_iterations", 100)
			model, err = am.ml.KMeans(dataset, k, maxIter)

		default:
			err = errors.New("unsupported model type")
		}
	}()

	// Wait for completion or timeout
	select {
	case <-done:
		// Training completed
	case <-time.After(300 * time.Second): // 5 minute timeout
		err = errors.New("model training timeout")
	case <-ctx.Done():
		err = ctx.Err()
	}

	executionTime := time.Since(startTime)

	if err != nil {
		return &ExecutionResult{
			ExecutionTime: executionTime,
			Error:         err,
		}, err
	}

	// Cache the result
	am.cache.Put(cacheKey, model)

	am.logger.Info("Model trained successfully",
		"model_type", modelType,
		"accuracy", model.Accuracy,
		"execution_time", executionTime)

	return &ExecutionResult{
		Result:        model,
		ExecutionTime: executionTime,
		CacheHit:      false,
		Metadata: map[string]interface{}{
			"model_type": modelType,
			"accuracy":   model.Accuracy,
		},
	}, nil
}

// PredictWithModel makes predictions using a trained model
func (am *AlgorithmManager) PredictWithModel(ctx context.Context, model *Model, features []float64) (*ExecutionResult, error) {
	startTime := time.Now()

	result, err := am.ml.Predict(model, features)
	executionTime := time.Since(startTime)

	if err != nil {
		return &ExecutionResult{
			ExecutionTime: executionTime,
			Error:         err,
		}, err
	}

	return &ExecutionResult{
		Result:        result,
		ExecutionTime: executionTime,
		Metadata: map[string]interface{}{
			"model_type": model.ModelType,
			"confidence": result.Confidence,
		},
	}, nil
}

// Optimization Operations

// OptimizeFunction performs function optimization
func (am *AlgorithmManager) OptimizeFunction(ctx context.Context, method string, objective ObjectiveFunction, params map[string]interface{}) (*ExecutionResult, error) {
	startTime := time.Now()

	var result *OptimizationResult
	var err error

	switch method {
	case "genetic_algorithm":
		dimensions := am.getIntParam(params, "dimensions", 2)
		bounds := am.getBoundsParam(params, "bounds", dimensions)
		populationSize := am.getIntParam(params, "population_size", 50)
		generations := am.getIntParam(params, "generations", 100)
		mutationRate := am.getFloatParam(params, "mutation_rate", 0.1)
		crossoverRate := am.getFloatParam(params, "crossover_rate", 0.8)

		result = am.optimization.GeneticAlgorithm(objective, dimensions, bounds, populationSize, generations, mutationRate, crossoverRate)

	case "particle_swarm":
		dimensions := am.getIntParam(params, "dimensions", 2)
		bounds := am.getBoundsParam(params, "bounds", dimensions)
		numParticles := am.getIntParam(params, "num_particles", 30)
		maxIterations := am.getIntParam(params, "max_iterations", 100)
		w := am.getFloatParam(params, "w", 0.7)
		c1 := am.getFloatParam(params, "c1", 1.5)
		c2 := am.getFloatParam(params, "c2", 1.5)

		result = am.optimization.ParticleSwarmOptimization(objective, dimensions, bounds, numParticles, maxIterations, w, c1, c2)

	case "simulated_annealing":
		initialSolution := am.getFloatSliceParam(params, "initial_solution")
		bounds := am.getBoundsParam(params, "bounds", len(initialSolution))
		initialTemp := am.getFloatParam(params, "initial_temp", 100.0)
		finalTemp := am.getFloatParam(params, "final_temp", 0.01)
		coolingRate := am.getFloatParam(params, "cooling_rate", 0.95)
		maxIterations := am.getIntParam(params, "max_iterations", 1000)

		result = am.optimization.SimulatedAnnealing(objective, initialSolution, bounds, initialTemp, finalTemp, coolingRate, maxIterations)

	default:
		err = errors.New("unsupported optimization method")
	}

	executionTime := time.Since(startTime)

	if err != nil {
		return &ExecutionResult{
			ExecutionTime: executionTime,
			Error:         err,
		}, err
	}

	am.logger.Info("Optimization completed",
		"method", method,
		"value", result.Value,
		"converged", result.Converged,
		"execution_time", executionTime)

	return &ExecutionResult{
		Result:        result,
		ExecutionTime: executionTime,
		Metadata: map[string]interface{}{
			"method":     method,
			"converged":  result.Converged,
			"iterations": result.Iterations,
		},
	}, nil
}

// Statistical Operations

// AnalyzeData performs comprehensive statistical analysis
func (am *AlgorithmManager) AnalyzeData(ctx context.Context, data []float64, analysisType string) (*ExecutionResult, error) {
	startTime := time.Now()

	var result interface{}
	var err error

	switch analysisType {
	case "descriptive":
		result, err = am.statistics.CalculateDescriptiveStats(data)

	case "normality_test":
		// Simplified normality test using skewness and kurtosis
		stats, statErr := am.statistics.CalculateDescriptiveStats(data)
		if statErr != nil {
			err = statErr
		} else {
			result = map[string]interface{}{
				"skewness":  stats.Skewness,
				"kurtosis":  stats.Kurtosis,
				"is_normal": math.Abs(stats.Skewness) < 1 && math.Abs(stats.Kurtosis) < 3,
			}
		}

	default:
		err = errors.New("unsupported analysis type")
	}

	executionTime := time.Since(startTime)

	if err != nil {
		return &ExecutionResult{
			ExecutionTime: executionTime,
			Error:         err,
		}, err
	}

	return &ExecutionResult{
		Result:        result,
		ExecutionTime: executionTime,
		Metadata: map[string]interface{}{
			"analysis_type": analysisType,
			"data_points":   len(data),
		},
	}, nil
}

// Time Series Operations

// AnalyzeTimeSeries performs time series analysis
func (am *AlgorithmManager) AnalyzeTimeSeries(ctx context.Context, data []float64, analysisType string, params map[string]interface{}) (*ExecutionResult, error) {
	startTime := time.Now()

	var result interface{}
	var err error

	switch analysisType {
	case "forecast_holt_winters":
		alpha := am.getFloatParam(params, "alpha", 0.3)
		beta := am.getFloatParam(params, "beta", 0.3)
		gamma := am.getFloatParam(params, "gamma", 0.3)
		period := am.getIntParam(params, "period", 12)
		forecast := am.getIntParam(params, "forecast", 12)

		result, err = am.timeSeries.HoltWinters(data, alpha, beta, gamma, period, forecast)

	case "seasonal_decompose":
		period := am.getIntParam(params, "period", 12)
		result, err = am.timeSeries.SeasonalDecompose(data, period)

	case "anomaly_detection":
		method := am.getStringParam(params, "method", "zscore")
		threshold := am.getFloatParam(params, "threshold", 2.0)
		result, err = am.timeSeries.DetectAnomalies(data, method, threshold)

	case "change_point_detection":
		minSegmentLength := am.getIntParam(params, "min_segment_length", 10)
		result, err = am.timeSeries.ChangePointDetection(data, minSegmentLength)

	default:
		err = errors.New("unsupported time series analysis type")
	}

	executionTime := time.Since(startTime)

	if err != nil {
		return &ExecutionResult{
			ExecutionTime: executionTime,
			Error:         err,
		}, err
	}

	return &ExecutionResult{
		Result:        result,
		ExecutionTime: executionTime,
		Metadata: map[string]interface{}{
			"analysis_type": analysisType,
			"data_points":   len(data),
		},
	}, nil
}

// Data Structure Operations

// CreateDataStructure creates and manages data structures
func (am *AlgorithmManager) CreateDataStructure(structType, name string, params map[string]interface{}) error {
	am.dataStructs.mutex.Lock()
	defer am.dataStructs.mutex.Unlock()

	switch structType {
	case "priority_queue":
		am.dataStructs.PriorityQueues[name] = NewPriorityQueue()

	case "trie":
		am.dataStructs.Tries[name] = NewTrie()

	case "bloom_filter":
		size := am.getIntParam(params, "size", 1000)
		hashFuncs := am.getIntParam(params, "hash_funcs", 3)
		am.dataStructs.BloomFilters[name] = NewBloomFilter(size, hashFuncs)

	case "lru_cache":
		capacity := am.getIntParam(params, "capacity", 100)
		am.dataStructs.LRUCaches[name] = NewLRUCache(capacity)

	case "graph":
		vertices := am.getIntParam(params, "vertices", 10)
		directed := am.getBoolParam(params, "directed", false)
		am.dataStructs.Graphs[name] = NewGraph(vertices, directed)

	case "segment_tree":
		arr := am.getFloatSliceParam(params, "array")
		if len(arr) > 0 {
			am.dataStructs.SegmentTrees[name] = NewSegmentTree(arr)
		}

	case "disjoint_set":
		size := am.getIntParam(params, "size", 10)
		am.dataStructs.DisjointSets[name] = NewDisjointSet(size)

	default:
		return errors.New("unsupported data structure type")
	}

	am.logger.Info("Data structure created", "type", structType, "name", name)
	return nil
}

// GetDataStructure retrieves a data structure by name and type
func (am *AlgorithmManager) GetDataStructure(structType, name string) (interface{}, error) {
	am.dataStructs.mutex.RLock()
	defer am.dataStructs.mutex.RUnlock()

	switch structType {
	case "priority_queue":
		if pq, exists := am.dataStructs.PriorityQueues[name]; exists {
			return pq, nil
		}
	case "trie":
		if trie, exists := am.dataStructs.Tries[name]; exists {
			return trie, nil
		}
	case "bloom_filter":
		if bf, exists := am.dataStructs.BloomFilters[name]; exists {
			return bf, nil
		}
	case "lru_cache":
		if cache, exists := am.dataStructs.LRUCaches[name]; exists {
			return cache, nil
		}
	case "graph":
		if graph, exists := am.dataStructs.Graphs[name]; exists {
			return graph, nil
		}
	case "segment_tree":
		if st, exists := am.dataStructs.SegmentTrees[name]; exists {
			return st, nil
		}
	case "disjoint_set":
		if ds, exists := am.dataStructs.DisjointSets[name]; exists {
			return ds, nil
		}
	}

	return nil, errors.New("data structure not found")
}

// Helper methods for parameter extraction

func (am *AlgorithmManager) getIntParam(params map[string]interface{}, key string, defaultValue int) int {
	if val, exists := params[key]; exists {
		if intVal, ok := val.(int); ok {
			return intVal
		}
		if floatVal, ok := val.(float64); ok {
			return int(floatVal)
		}
	}
	return defaultValue
}

func (am *AlgorithmManager) getFloatParam(params map[string]interface{}, key string, defaultValue float64) float64 {
	if val, exists := params[key]; exists {
		if floatVal, ok := val.(float64); ok {
			return floatVal
		}
		if intVal, ok := val.(int); ok {
			return float64(intVal)
		}
	}
	return defaultValue
}

func (am *AlgorithmManager) getStringParam(params map[string]interface{}, key string, defaultValue string) string {
	if val, exists := params[key]; exists {
		if strVal, ok := val.(string); ok {
			return strVal
		}
	}
	return defaultValue
}

func (am *AlgorithmManager) getBoolParam(params map[string]interface{}, key string, defaultValue bool) bool {
	if val, exists := params[key]; exists {
		if boolVal, ok := val.(bool); ok {
			return boolVal
		}
	}
	return defaultValue
}

func (am *AlgorithmManager) getFloatSliceParam(params map[string]interface{}, key string) []float64 {
	if val, exists := params[key]; exists {
		if sliceVal, ok := val.([]float64); ok {
			return sliceVal
		}
		if interfaceSlice, ok := val.([]interface{}); ok {
			result := make([]float64, len(interfaceSlice))
			for i, v := range interfaceSlice {
				if floatVal, ok := v.(float64); ok {
					result[i] = floatVal
				}
			}
			return result
		}
	}
	return []float64{}
}

func (am *AlgorithmManager) getBoundsParam(params map[string]interface{}, key string, dimensions int) [][2]float64 {
	if val, exists := params[key]; exists {
		if boundsVal, ok := val.([][2]float64); ok {
			return boundsVal
		}
	}

	// Default bounds
	bounds := make([][2]float64, dimensions)
	for i := 0; i < dimensions; i++ {
		bounds[i] = [2]float64{-10.0, 10.0}
	}
	return bounds
}

func (am *AlgorithmManager) generateCacheKey(operation string, args ...interface{}) string {
	data := map[string]interface{}{
		"operation": operation,
		"args":      args,
	}

	jsonData, _ := json.Marshal(data)
	return fmt.Sprintf("%x", jsonData)
}

// GetStatistics returns algorithm execution statistics
func (am *AlgorithmManager) GetStatistics() map[string]interface{} {
	am.mutex.RLock()
	defer am.mutex.RUnlock()

	return map[string]interface{}{
		"cache_size":      len(am.cache.cache),
		"data_structures": am.getDataStructureStats(),
		"uptime":          time.Since(time.Now()), // Placeholder
	}
}

func (am *AlgorithmManager) getDataStructureStats() map[string]int {
	am.dataStructs.mutex.RLock()
	defer am.dataStructs.mutex.RUnlock()

	return map[string]int{
		"priority_queues": len(am.dataStructs.PriorityQueues),
		"tries":           len(am.dataStructs.Tries),
		"bloom_filters":   len(am.dataStructs.BloomFilters),
		"lru_caches":      len(am.dataStructs.LRUCaches),
		"graphs":          len(am.dataStructs.Graphs),
		"segment_trees":   len(am.dataStructs.SegmentTrees),
		"disjoint_sets":   len(am.dataStructs.DisjointSets),
	}
}

// Cleanup removes unused data structures and clears cache
func (am *AlgorithmManager) Cleanup() {
	am.mutex.Lock()
	defer am.mutex.Unlock()

	// Clear cache
	am.cache = NewLRUCache(1000)

	// Clear data structures
	am.dataStructs.mutex.Lock()
	defer am.dataStructs.mutex.Unlock()

	am.dataStructs.PriorityQueues = make(map[string]*PriorityQueue)
	am.dataStructs.Tries = make(map[string]*Trie)
	am.dataStructs.BloomFilters = make(map[string]*BloomFilter)
	am.dataStructs.LRUCaches = make(map[string]*LRUCache)
	am.dataStructs.Graphs = make(map[string]*Graph)
	am.dataStructs.SegmentTrees = make(map[string]*SegmentTree)
	am.dataStructs.DisjointSets = make(map[string]*DisjointSet)

	am.logger.Info("Algorithm manager cleanup completed")
}
