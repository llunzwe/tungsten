package anomaly

import (
	"math"
	"sort"
)

// LOF implements Local Outlier Factor algorithm
type LOF struct {
	Data      [][]float64
	K         int     // Number of neighbors
	Distances [][]float64
}

// LOFResult represents LOF detection result
type LOFResult struct {
	LOFScore  float64
	IsAnomaly bool
	Threshold float64
	KDist     float64
	ReachDist float64
}

// NewLOF creates a new LOF instance
func NewLOF(k int) *LOF {
	return &LOF{
		K: k,
	}
}

// Fit calculates LOF scores for all points
func (lof *LOF) Fit(data [][]float64) []*LOFResult {
	if len(data) == 0 {
		return nil
	}

	lof.Data = data
	n := len(data)
	results := make([]*LOFResult, n)

	// Calculate k-distances and reachability distances
	for i := 0; i < n; i++ {
		results[i] = lof.calculateLOF(i)
	}

	return results
}

// calculateLOF calculates LOF for a single point
func (lof *LOF) calculateLOF(pointIdx int) *LOFResult {
	// Find k-nearest neighbors
	neighbors := lof.findKNeighbors(pointIdx)

	if len(neighbors) == 0 {
		return &LOFResult{LOFScore: 1.0, IsAnomaly: false}
	}

	// Calculate k-distance
	kDist := lof.kDistance(pointIdx, neighbors)

	// Calculate local reachability density
	lrd := lof.localReachabilityDensity(pointIdx, neighbors, kDist)

	// Calculate average LRD of neighbors
	avgLRD := 0.0
	for _, neighborIdx := range neighbors {
		neighborNeighbors := lof.findKNeighbors(neighborIdx)
		neighborKDist := lof.kDistance(neighborIdx, neighborNeighbors)
		neighborLRD := lof.localReachabilityDensity(neighborIdx, neighborNeighbors, neighborKDist)
		if neighborLRD > 0 {
			avgLRD += neighborLRD
		}
	}
	avgLRD /= float64(len(neighbors))

	// Calculate LOF
	lofScore := 0.0
	if lrd > 0 {
		lofScore = avgLRD / lrd
	} else {
		lofScore = math.Inf(1)
	}

	threshold := 1.5 // Typical threshold
	return &LOFResult{
		LOFScore:  lofScore,
		IsAnomaly: lofScore > threshold,
		Threshold: threshold,
		KDist:     kDist,
	}
}

// findKNeighbors finds k-nearest neighbors
func (lof *LOF) findKNeighbors(pointIdx int) []int {
	distances := make([]struct {
		idx      int
		distance float64
	}, 0, len(lof.Data))

	for i, point := range lof.Data {
		if i == pointIdx {
			continue
		}
		dist := lof.euclideanDistance(lof.Data[pointIdx], point)
		distances = append(distances, struct {
			idx      int
			distance float64
		}{idx: i, distance: dist})
	}

	// Sort by distance
	sort.Slice(distances, func(i, j int) bool {
		return distances[i].distance < distances[j].distance
	})

	// Take k nearest
	k := int(math.Min(float64(lof.K), float64(len(distances))))
	neighbors := make([]int, k)
	for i := 0; i < k; i++ {
		neighbors[i] = distances[i].idx
	}

	return neighbors
}

// kDistance calculates k-distance
func (lof *LOF) kDistance(pointIdx int, neighbors []int) float64 {
	if len(neighbors) == 0 {
		return 0.0
	}
	maxDist := 0.0
	for _, neighborIdx := range neighbors {
		dist := lof.euclideanDistance(lof.Data[pointIdx], lof.Data[neighborIdx])
		if dist > maxDist {
			maxDist = dist
		}
	}
	return maxDist
}

// localReachabilityDensity calculates LRD
func (lof *LOF) localReachabilityDensity(pointIdx int, neighbors []int, kDist float64) float64 {
	if len(neighbors) == 0 {
		return 0.0
	}

	sumReachDist := 0.0
	for _, neighborIdx := range neighbors {
		dist := lof.euclideanDistance(lof.Data[pointIdx], lof.Data[neighborIdx])
		reachDist := math.Max(dist, kDist)
		sumReachDist += reachDist
	}

	if sumReachDist == 0 {
		return 0.0
	}

	return float64(len(neighbors)) / sumReachDist
}

// euclideanDistance calculates Euclidean distance
func (lof *LOF) euclideanDistance(a, b []float64) float64 {
	sum := 0.0
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}

	for i := 0; i < minLen; i++ {
		diff := a[i] - b[i]
		sum += diff * diff
	}

	return math.Sqrt(sum)
}

// Predict calculates LOF for a new point
func (lof *LOF) Predict(point []float64, threshold float64) *LOFResult {
	if len(lof.Data) == 0 {
		return &LOFResult{LOFScore: 1.0, IsAnomaly: false}
	}

	// Add point temporarily
	originalData := lof.Data
	lof.Data = append(lof.Data, point)
	pointIdx := len(lof.Data) - 1

	result := lof.calculateLOF(pointIdx)
	result.IsAnomaly = result.LOFScore > threshold
	result.Threshold = threshold

	// Restore original data
	lof.Data = originalData

	return result
}


