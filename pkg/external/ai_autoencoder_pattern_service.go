package external

import (
	"context"
	"fmt"

	"smartsure/pkg/algorithms/ml"

	"github.com/sirupsen/logrus"
)

// AIAutoencoderPatternService provides enhanced novel pattern detection using autoencoders
type AIAutoencoderPatternService struct {
	securityController *AISecurityController
	autoencoder        *ml.Autoencoder
	logger             *logrus.Logger
}

// PatternDetectionRequest represents a pattern detection request
type PatternDetectionRequest struct {
	DataPoints     [][]float64
	DataContext    string // "fraud", "claims", "pricing", "usage"
	HistoricalData [][]float64
	Threshold      float64
}

// PatternDetectionResult represents pattern detection result
type PatternDetectionResult struct {
	NovelPatternsDetected []NovelPattern
	AnomalyScores         []AnomalyScore
	PatternClusters       []PatternCluster
	Confidence            float64
	RequiresApproval      bool // For critical patterns
	Reasoning             string
}

// NovelPattern represents a detected novel pattern
type NovelPattern struct {
	PatternID      string
	PatternType    string // "fraud", "anomaly", "trend", "cluster"
	DataIndices    []int
	AnomalyScore   float64
	Description    string
	Severity       string // "low", "medium", "high", "critical"
	RecommendedAction string
}

// AnomalyScore represents an anomaly score for a data point
type AnomalyScore struct {
	DataIndex     int
	Score         float64
	IsAnomaly     bool
	ReconstructionError float64
}

// PatternCluster represents a cluster of similar patterns
type PatternCluster struct {
	ClusterID     string
	MemberIndices []int
	Centroid      []float64
	Size          int
	AnomalyLevel  string
}

// NewAIAutoencoderPatternService creates a new autoencoder pattern detection service
func NewAIAutoencoderPatternService(
	securityController *AISecurityController,
	logger *logrus.Logger,
) *AIAutoencoderPatternService {
	return &AIAutoencoderPatternService{
		securityController: securityController,
		autoencoder:        ml.NewAutoencoder(50, 25, 0.01, 100, nil),
		logger:             logger,
	}
}

// DetectNovelPatterns detects novel patterns using autoencoder
func (s *AIAutoencoderPatternService) DetectNovelPatterns(ctx context.Context, request *PatternDetectionRequest) (*PatternDetectionResult, error) {
	// Security check - pattern detection is allowed but monitored
	operation := &AIOperation{
		OperationID:      "novel_pattern_detection",
		OperationType:    OperationAutomated,
		SecurityLevel:    SecurityLevelMedium,
		Domain:           request.DataContext,
		RequiresApproval: false,
		Context:          map[string]interface{}{"data_points": len(request.DataPoints), "context": request.DataContext},
	}

	authResult, err := s.securityController.AuthorizeOperation(ctx, operation)
	if err != nil || !authResult.Success {
		return nil, fmt.Errorf("pattern detection operation not authorized: %w", err)
	}

	// Step 1: Train autoencoder on historical data (normal patterns)
	if len(request.HistoricalData) > 0 {
		if err := s.autoencoder.Train(request.HistoricalData); err != nil {
			s.logger.Warnf("Autoencoder training failed: %v", err)
		}
	} else {
		// Train on current data if no historical data
		if err := s.autoencoder.Train(request.DataPoints); err != nil {
			s.logger.Warnf("Autoencoder training failed: %v", err)
		}
	}

	// Step 2: Detect anomalies in current data
	anomalyScores := s.detectAnomalies(request.DataPoints, request.Threshold)

	// Step 3: Identify novel patterns
	novelPatterns := s.identifyNovelPatterns(anomalyScores, request)

	// Step 4: Cluster similar patterns
	patternClusters := s.clusterPatterns(novelPatterns, request.DataPoints)

	// Step 5: Generate reasoning
	reasoning := s.generateReasoning(novelPatterns, patternClusters, request.DataContext)

	// Check if approval is required (for critical patterns)
	requiresApproval := s.requiresApproval(novelPatterns, request.DataContext)

	result := &PatternDetectionResult{
		NovelPatternsDetected: novelPatterns,
		AnomalyScores:         anomalyScores,
		PatternClusters:        patternClusters,
		Confidence:            s.calculateConfidence(anomalyScores, novelPatterns),
		RequiresApproval:      requiresApproval,
		Reasoning:             reasoning,
	}

	// Validate result
	if err := s.securityController.ValidateAIResult(ctx, operation, result); err != nil {
		return nil, fmt.Errorf("pattern detection result validation failed: %w", err)
	}

	return result, nil
}

// detectAnomalies detects anomalies using autoencoder
func (s *AIAutoencoderPatternService) detectAnomalies(dataPoints [][]float64, threshold float64) []AnomalyScore {
	anomalyScores := make([]AnomalyScore, 0)

	for i, point := range dataPoints {
		// Predict using autoencoder
		result := s.autoencoder.Predict(point, threshold)

		if result != nil {
			anomalyScores = append(anomalyScores, AnomalyScore{
				DataIndex:          i,
				Score:              result.AnomalyScore,
				IsAnomaly:          result.IsAnomaly,
				ReconstructionError: result.Error,
			})
		} else {
			// Default score if prediction fails
			anomalyScores = append(anomalyScores, AnomalyScore{
				DataIndex:          i,
				Score:              0.5,
				IsAnomaly:          false,
				ReconstructionError: 0.0,
			})
		}
	}

	return anomalyScores
}

// identifyNovelPatterns identifies novel patterns from anomalies
func (s *AIAutoencoderPatternService) identifyNovelPatterns(
	anomalyScores []AnomalyScore,
	request *PatternDetectionRequest,
) []NovelPattern {
	novelPatterns := make([]NovelPattern, 0)

	// Group anomalies by severity
	criticalIndices := make([]int, 0)
	highIndices := make([]int, 0)
	mediumIndices := make([]int, 0)

	for _, score := range anomalyScores {
		if score.IsAnomaly {
			if score.Score > 0.9 {
				criticalIndices = append(criticalIndices, score.DataIndex)
			} else if score.Score > 0.7 {
				highIndices = append(highIndices, score.DataIndex)
			} else if score.Score > 0.5 {
				mediumIndices = append(mediumIndices, score.DataIndex)
			}
		}
	}

	// Create patterns for each severity level
	patternID := 1
	if len(criticalIndices) > 0 {
		novelPatterns = append(novelPatterns, NovelPattern{
			PatternID:        fmt.Sprintf("PATTERN-%d", patternID),
			PatternType:      s.determinePatternType(request.DataContext, criticalIndices),
			DataIndices:      criticalIndices,
			AnomalyScore:     s.calculateAverageScore(anomalyScores, criticalIndices),
			Description:      fmt.Sprintf("Critical novel pattern detected: %d anomalies", len(criticalIndices)),
			Severity:         "critical",
			RecommendedAction: "Immediate investigation required",
		})
		patternID++
	}

	if len(highIndices) > 0 {
		novelPatterns = append(novelPatterns, NovelPattern{
			PatternID:        fmt.Sprintf("PATTERN-%d", patternID),
			PatternType:      s.determinePatternType(request.DataContext, highIndices),
			DataIndices:      highIndices,
			AnomalyScore:     s.calculateAverageScore(anomalyScores, highIndices),
			Description:      fmt.Sprintf("High-severity novel pattern: %d anomalies", len(highIndices)),
			Severity:         "high",
			RecommendedAction: "Investigation recommended",
		})
		patternID++
	}

	if len(mediumIndices) > 0 {
		novelPatterns = append(novelPatterns, NovelPattern{
			PatternID:        fmt.Sprintf("PATTERN-%d", patternID),
			PatternType:      s.determinePatternType(request.DataContext, mediumIndices),
			DataIndices:      mediumIndices,
			AnomalyScore:     s.calculateAverageScore(anomalyScores, mediumIndices),
			Description:      fmt.Sprintf("Medium-severity pattern: %d anomalies", len(mediumIndices)),
			Severity:         "medium",
			RecommendedAction: "Monitor and review",
		})
	}

	return novelPatterns
}

// determinePatternType determines the type of pattern
func (s *AIAutoencoderPatternService) determinePatternType(context string, indices []int) string {
	switch context {
	case "fraud":
		return "fraud"
	case "claims":
		return "anomaly"
	case "pricing":
		return "trend"
	case "usage":
		return "cluster"
	default:
		return "anomaly"
	}
}

// calculateAverageScore calculates average anomaly score
func (s *AIAutoencoderPatternService) calculateAverageScore(scores []AnomalyScore, indices []int) float64 {
	if len(indices) == 0 {
		return 0.0
	}

	sum := 0.0
	count := 0
	for _, idx := range indices {
		if idx < len(scores) {
			sum += scores[idx].Score
			count++
		}
	}

	if count > 0 {
		return sum / float64(count)
	}

	return 0.0
}

// clusterPatterns clusters similar patterns
func (s *AIAutoencoderPatternService) clusterPatterns(
	patterns []NovelPattern,
	dataPoints [][]float64,
) []PatternCluster {
	clusters := make([]PatternCluster, 0)

	for i, pattern := range patterns {
		if len(pattern.DataIndices) == 0 {
			continue
		}

		// Calculate centroid
		centroid := make([]float64, 0)
		if len(pattern.DataIndices) > 0 && pattern.DataIndices[0] < len(dataPoints) {
			centroid = make([]float64, len(dataPoints[pattern.DataIndices[0]]))
		}

		for _, idx := range pattern.DataIndices {
			if idx < len(dataPoints) {
				for j, val := range dataPoints[idx] {
					if j < len(centroid) {
						centroid[j] += val
					}
				}
			}
		}

		// Normalize centroid
		for j := range centroid {
			centroid[j] /= float64(len(pattern.DataIndices))
		}

		clusters = append(clusters, PatternCluster{
			ClusterID:     fmt.Sprintf("CLUSTER-%d", i+1),
			MemberIndices: pattern.DataIndices,
			Centroid:      centroid,
			Size:          len(pattern.DataIndices),
			AnomalyLevel:  pattern.Severity,
		})
	}

	return clusters
}

// generateReasoning generates reasoning for pattern detection
func (s *AIAutoencoderPatternService) generateReasoning(
	patterns []NovelPattern,
	clusters []PatternCluster,
	context string,
) string {
	reasoning := fmt.Sprintf("Novel pattern detection in %s context: ", context)
	reasoning += fmt.Sprintf("%d patterns detected across %d clusters. ", len(patterns), len(clusters))

	if len(patterns) > 0 {
		criticalCount := 0
		highCount := 0
		for _, pattern := range patterns {
			if pattern.Severity == "critical" {
				criticalCount++
			} else if pattern.Severity == "high" {
				highCount++
			}
		}

		if criticalCount > 0 {
			reasoning += fmt.Sprintf("%d critical patterns require immediate attention. ", criticalCount)
		}
		if highCount > 0 {
			reasoning += fmt.Sprintf("%d high-severity patterns recommended for investigation. ", highCount)
		}
	}

	return reasoning
}

// requiresApproval checks if approval is required
func (s *AIAutoencoderPatternService) requiresApproval(patterns []NovelPattern, context string) bool {
	// Critical patterns always require approval
	for _, pattern := range patterns {
		if pattern.Severity == "critical" {
			return true
		}
	}

	// Fraud context patterns require approval
	if context == "fraud" {
		for _, pattern := range patterns {
			if pattern.Severity == "high" || pattern.Severity == "critical" {
				return true
			}
		}
	}

	return false
}

// calculateConfidence calculates confidence in pattern detection
func (s *AIAutoencoderPatternService) calculateConfidence(
	anomalyScores []AnomalyScore,
	patterns []NovelPattern,
) float64 {
	if len(anomalyScores) == 0 {
		return 0.5
	}

	// Confidence based on anomaly score distribution
	highScores := 0
	for _, score := range anomalyScores {
		if score.Score > 0.7 {
			highScores++
		}
	}

	// More high scores = higher confidence in detection
	confidence := float64(highScores) / float64(len(anomalyScores))

	// Boost confidence if patterns detected
	if len(patterns) > 0 {
		confidence += 0.2
	}

	if confidence > 1.0 {
		confidence = 1.0
	}

	return confidence
}

