package clustering

import (
	"math"
)

// DBSCAN implements Density-Based Spatial Clustering of Applications with Noise
type DBSCAN struct {
	Eps          float64 // Maximum distance for neighborhood
	MinPts       int     // Minimum points to form cluster
	Labels       []int   // Cluster labels (-1 for noise)
	Clusters     [][]int // Points in each cluster
	NoisePoints  []int   // Indices of noise points
}

// DBSCANResult represents clustering result
type DBSCANResult struct {
	NumClusters int
	Labels      []int
	Clusters    [][]int
	NoiseCount  int
	NoisePoints []int
}

// NewDBSCAN creates a new DBSCAN instance
func NewDBSCAN(eps float64, minPts int) *DBSCAN {
	return &DBSCAN{
		Eps:    eps,
		MinPts: minPts,
	}
}

// Fit performs DBSCAN clustering
func (db *DBSCAN) Fit(data [][]float64) *DBSCANResult {
	if len(data) == 0 {
		return &DBSCANResult{}
	}

	n := len(data)
	db.Labels = make([]int, n)
	for i := range db.Labels {
		db.Labels[i] = -1 // Unvisited
	}

	clusterID := 0
	db.Clusters = make([][]int, 0)
	db.NoisePoints = make([]int, 0)

	for i := 0; i < n; i++ {
		if db.Labels[i] != -1 {
			continue // Already processed
		}

		// Get neighbors
		neighbors := db.getNeighbors(data, i)

		if len(neighbors) < db.MinPts {
			// Mark as noise
			db.Labels[i] = -1
			db.NoisePoints = append(db.NoisePoints, i)
			continue
		}

		// Start new cluster
		db.Labels[i] = clusterID
		cluster := []int{i}

		// Expand cluster
		seedSet := make([]int, len(neighbors))
		copy(seedSet, neighbors)

		for j := 0; j < len(seedSet); j++ {
			pointIdx := seedSet[j]

			if db.Labels[pointIdx] == -2 {
				// Noise point, add to cluster
				db.Labels[pointIdx] = clusterID
				cluster = append(cluster, pointIdx)
				// Remove from noise
				for k, noiseIdx := range db.NoisePoints {
					if noiseIdx == pointIdx {
						db.NoisePoints = append(db.NoisePoints[:k], db.NoisePoints[k+1:]...)
						break
					}
				}
			}

			if db.Labels[pointIdx] != -1 {
				continue // Already processed
			}

			// Add to cluster
			db.Labels[pointIdx] = clusterID
			cluster = append(cluster, pointIdx)

			// Get neighbors of this point
			pointNeighbors := db.getNeighbors(data, pointIdx)
			if len(pointNeighbors) >= db.MinPts {
				// Add to seed set
				for _, neighborIdx := range pointNeighbors {
					if db.Labels[neighborIdx] == -1 {
						seedSet = append(seedSet, neighborIdx)
					}
				}
			}
		}

		db.Clusters = append(db.Clusters, cluster)
		clusterID++
	}

	return &DBSCANResult{
		NumClusters: clusterID,
		Labels:      db.Labels,
		Clusters:    db.Clusters,
		NoiseCount:  len(db.NoisePoints),
		NoisePoints: db.NoisePoints,
	}
}

// getNeighbors returns indices of points within eps distance
func (db *DBSCAN) getNeighbors(data [][]float64, pointIdx int) []int {
	neighbors := make([]int, 0)
	point := data[pointIdx]

	for i, other := range data {
		if i == pointIdx {
			continue
		}
		distance := db.euclideanDistance(point, other)
		if distance <= db.Eps {
			neighbors = append(neighbors, i)
		}
	}

	return neighbors
}

// euclideanDistance calculates Euclidean distance
func (db *DBSCAN) euclideanDistance(a, b []float64) float64 {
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

// Predict assigns a point to the nearest cluster or marks as noise
func (db *DBSCAN) Predict(point []float64, data [][]float64) int {
	if len(db.Clusters) == 0 {
		return -1
	}

	minDistance := math.Inf(1)
	nearestCluster := -1

	for clusterID, cluster := range db.Clusters {
		// Find minimum distance to cluster
		for _, pointIdx := range cluster {
			distance := db.euclideanDistance(point, data[pointIdx])
			if distance < minDistance {
				minDistance = distance
				nearestCluster = clusterID
			}
		}
	}

	// Check if within eps of cluster
	if minDistance <= db.Eps {
		return nearestCluster
	}

	return -1 // Noise
}


