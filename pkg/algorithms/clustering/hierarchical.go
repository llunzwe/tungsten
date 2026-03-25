package clustering

import (
	"math"
)

// HierarchicalClustering implements hierarchical clustering
type HierarchicalClustering struct {
	Linkage      string // "single", "complete", "average", "ward"
	Distance     [][]float64
	Clusters     []Cluster
}

// Cluster represents a cluster in hierarchical clustering
type Cluster struct {
	Indices    []int
	Distance   float64
	Left       *Cluster
	Right      *Cluster
	Height     float64
}

// HierarchicalResult represents clustering result
type HierarchicalResult struct {
	Dendrogram   []Cluster
	NumClusters  int
	Labels       []int
	CutHeight    float64
}

// NewHierarchicalClustering creates a new hierarchical clustering instance
func NewHierarchicalClustering(linkage string) *HierarchicalClustering {
	if linkage == "" {
		linkage = "average"
	}
	return &HierarchicalClustering{
		Linkage: linkage,
		Clusters: make([]Cluster, 0),
	}
}

// Fit performs hierarchical clustering
func (hc *HierarchicalClustering) Fit(data [][]float64) *HierarchicalResult {
	if len(data) == 0 {
		return &HierarchicalResult{}
	}

	n := len(data)

	// Initialize: each point is its own cluster
	clusters := make([]*Cluster, n)
	for i := 0; i < n; i++ {
		clusters[i] = &Cluster{
			Indices: []int{i},
			Height:  0.0,
		}
	}

	// Calculate distance matrix
	hc.Distance = hc.calculateDistanceMatrix(data)

	// Agglomerative clustering
	dendrogram := make([]Cluster, 0)

	for len(clusters) > 1 {
		// Find two closest clusters
		minDist := math.Inf(1)
		bestI, bestJ := 0, 1

		for i := 0; i < len(clusters); i++ {
			for j := i + 1; j < len(clusters); j++ {
				dist := hc.clusterDistance(clusters[i], clusters[j])
				if dist < minDist {
					minDist = dist
					bestI = i
					bestJ = j
				}
			}
		}

		// Merge clusters
		merged := &Cluster{
			Indices:  append(clusters[bestI].Indices, clusters[bestJ].Indices...),
			Distance: minDist,
			Left:     clusters[bestI],
			Right:    clusters[bestJ],
			Height:   minDist,
		}

		dendrogram = append(dendrogram, *merged)

		// Remove old clusters and add merged
		newClusters := make([]*Cluster, 0)
		for i, cluster := range clusters {
			if i != bestI && i != bestJ {
				newClusters = append(newClusters, cluster)
			}
		}
		newClusters = append(newClusters, merged)
		clusters = newClusters
	}

	// Cut dendrogram to get desired number of clusters
	labels := hc.cutDendrogram(dendrogram, float64(n), 0) // Default: all separate

	return &HierarchicalResult{
		Dendrogram:  dendrogram,
		NumClusters: len(dendrogram) + 1,
		Labels:      labels,
		CutHeight:   0.0,
	}
}

// FitWithClusters performs clustering with specified number of clusters
func (hc *HierarchicalClustering) FitWithClusters(data [][]float64, numClusters int) *HierarchicalResult {
	result := hc.Fit(data)
	
	// Cut dendrogram at appropriate height
	if len(result.Dendrogram) > 0 && numClusters > 0 && numClusters <= len(data) {
		cutHeight := result.Dendrogram[len(result.Dendrogram)-numClusters+1].Height
		result.CutHeight = cutHeight
		result.Labels = hc.cutDendrogram(result.Dendrogram, float64(len(data)), cutHeight)
		result.NumClusters = numClusters
	}

	return result
}

// calculateDistanceMatrix calculates pairwise distances
func (hc *HierarchicalClustering) calculateDistanceMatrix(data [][]float64) [][]float64 {
	n := len(data)
	distances := make([][]float64, n)

	for i := 0; i < n; i++ {
		distances[i] = make([]float64, n)
		for j := 0; j < n; j++ {
			if i == j {
				distances[i][j] = 0.0
			} else {
				distances[i][j] = hc.euclideanDistance(data[i], data[j])
			}
		}
	}

	return distances
}

// clusterDistance calculates distance between two clusters
func (hc *HierarchicalClustering) clusterDistance(c1, c2 *Cluster) float64 {
	switch hc.Linkage {
	case "single":
		return hc.singleLinkage(c1, c2)
	case "complete":
		return hc.completeLinkage(c1, c2)
	case "average":
		return hc.averageLinkage(c1, c2)
	case "ward":
		return hc.wardLinkage(c1, c2)
	default:
		return hc.averageLinkage(c1, c2)
	}
}

// singleLinkage: minimum distance between points
func (hc *HierarchicalClustering) singleLinkage(c1, c2 *Cluster) float64 {
	minDist := math.Inf(1)
	for _, i := range c1.Indices {
		for _, j := range c2.Indices {
			dist := hc.Distance[i][j]
			if dist < minDist {
				minDist = dist
			}
		}
	}
	return minDist
}

// completeLinkage: maximum distance between points
func (hc *HierarchicalClustering) completeLinkage(c1, c2 *Cluster) float64 {
	maxDist := 0.0
	for _, i := range c1.Indices {
		for _, j := range c2.Indices {
			dist := hc.Distance[i][j]
			if dist > maxDist {
				maxDist = dist
			}
		}
	}
	return maxDist
}

// averageLinkage: average distance between points
func (hc *HierarchicalClustering) averageLinkage(c1, c2 *Cluster) float64 {
	sumDist := 0.0
	count := 0
	for _, i := range c1.Indices {
		for _, j := range c2.Indices {
			sumDist += hc.Distance[i][j]
			count++
		}
	}
	if count > 0 {
		return sumDist / float64(count)
	}
	return 0.0
}

// wardLinkage: Ward's minimum variance method
func (hc *HierarchicalClustering) wardLinkage(c1, c2 *Cluster) float64 {
	// Simplified Ward's linkage
	// In production, would calculate increase in within-cluster variance
	return hc.averageLinkage(c1, c2) * 1.5 // Approximation
}

// cutDendrogram cuts dendrogram at specified height
func (hc *HierarchicalClustering) cutDendrogram(dendrogram []Cluster, n, cutHeight float64) []int {
	labels := make([]int, int(n))
	for i := range labels {
		labels[i] = i // Initialize: each point in own cluster
	}

	clusterID := 0
	for _, cluster := range dendrogram {
		if cluster.Height <= cutHeight {
			// Assign same cluster ID to all points in merged cluster
			for _, idx := range cluster.Indices {
				if idx < len(labels) {
					labels[idx] = clusterID
				}
			}
			clusterID++
		}
	}

	return labels
}

// euclideanDistance calculates Euclidean distance
func (hc *HierarchicalClustering) euclideanDistance(a, b []float64) float64 {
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


