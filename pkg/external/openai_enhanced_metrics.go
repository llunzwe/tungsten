package external

import (
	"fmt"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// EnhancedMetricsCollector provides comprehensive real-world metrics collection
type EnhancedMetricsCollector struct {
	metrics      map[string]*ServiceMetricsHistory
	aggregations map[string]*TimeSeriesAggregation
	mu           sync.RWMutex
	logger       *logrus.Logger
}

// ServiceMetricsHistory tracks historical metrics for a service
type ServiceMetricsHistory struct {
	ServiceType string
	DataPoints  []MetricsDataPoint
	mu          sync.RWMutex
}

// MetricsDataPoint represents a single metrics data point
type MetricsDataPoint struct {
	Timestamp         time.Time
	RequestCount      int64
	AvgLatency        time.Duration
	P95Latency        time.Duration
	P99Latency        time.Duration
	CacheHitRate      float64
	TotalTokens       int64
	PromptTokens      int64
	CompletionTokens  int64
	SuccessRate       float64
	ErrorRate         float64
	Cost              float64
	QualityScore      float64
	FallbackRate      float64
}

// TimeSeriesAggregation represents aggregated time series data
type TimeSeriesAggregation struct {
	ServiceType   string
	TimeWindow    time.Duration
	DataPoints    []AggregatedDataPoint
	LastUpdated   time.Time
}

// AggregatedDataPoint represents aggregated metrics
type AggregatedDataPoint struct {
	TimeWindow    time.Time
	RequestCount  int64
	TotalCost     float64
	AvgLatency    time.Duration
	CacheHitRate  float64
	SuccessRate   float64
	ErrorRate     float64
	TokenUsage    int64
	QualityScore  float64
}

// NewEnhancedMetricsCollector creates a new enhanced metrics collector
func NewEnhancedMetricsCollector(logger *logrus.Logger) *EnhancedMetricsCollector {
	collector := &EnhancedMetricsCollector{
		metrics:      make(map[string]*ServiceMetricsHistory),
		aggregations: make(map[string]*TimeSeriesAggregation),
		logger:       logger,
	}
	
	// Start background aggregation
	go collector.startAggregation()
	
	return collector
}

// RecordMetrics records metrics for a service
func (emc *EnhancedMetricsCollector) RecordMetrics(serviceType string, metrics *ServiceMetrics) {
	emc.mu.Lock()
	defer emc.mu.Unlock()
	
	history, exists := emc.metrics[serviceType]
	if !exists {
		history = &ServiceMetricsHistory{
			ServiceType: serviceType,
			DataPoints:  make([]MetricsDataPoint, 0),
		}
		emc.metrics[serviceType] = history
	}
	
	// Create data point
	dataPoint := MetricsDataPoint{
		Timestamp:        time.Now(),
		RequestCount:     metrics.RequestCount,
		AvgLatency:       metrics.AvgLatency,
		CacheHitRate:     metrics.CacheHitRate,
		TotalTokens:      metrics.TotalTokens,
		PromptTokens:     metrics.PromptTokens,
		CompletionTokens: metrics.CompletionTokens,
		SuccessRate:      metrics.SuccessRate,
		ErrorRate:        metrics.ErrorRate,
	}
	
	history.mu.Lock()
	history.DataPoints = append(history.DataPoints, dataPoint)
	
	// Keep only last 1000 data points
	if len(history.DataPoints) > 1000 {
		history.DataPoints = history.DataPoints[len(history.DataPoints)-1000:]
	}
	history.mu.Unlock()
}

// GetMetricsHistory returns historical metrics for a service
func (emc *EnhancedMetricsCollector) GetMetricsHistory(serviceType string, timeRange time.Duration) ([]MetricsDataPoint, error) {
	emc.mu.RLock()
	history, exists := emc.metrics[serviceType]
	emc.mu.RUnlock()
	
	if !exists {
		return []MetricsDataPoint{}, nil
	}
	
	cutoff := time.Now().Add(-timeRange)
	
	history.mu.RLock()
	defer history.mu.RUnlock()
	
	filtered := make([]MetricsDataPoint, 0)
	for _, point := range history.DataPoints {
		if point.Timestamp.After(cutoff) {
			filtered = append(filtered, point)
		}
	}
	
	return filtered, nil
}

// GetAggregatedMetrics returns aggregated metrics for a time window
func (emc *EnhancedMetricsCollector) GetAggregatedMetrics(
	serviceType string,
	timeWindow time.Duration,
) (*TimeSeriesAggregation, error) {
	emc.mu.RLock()
	defer emc.mu.RUnlock()
	
	key := fmt.Sprintf("%s:%v", serviceType, timeWindow)
	aggregation, exists := emc.aggregations[key]
	
	if !exists {
		return nil, fmt.Errorf("aggregation not found for %s with window %v", serviceType, timeWindow)
	}
	
	return aggregation, nil
}

// startAggregation starts background aggregation process
func (emc *EnhancedMetricsCollector) startAggregation() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	
	for range ticker.C {
		emc.aggregateMetrics()
	}
}

// aggregateMetrics aggregates metrics for all services
func (emc *EnhancedMetricsCollector) aggregateMetrics() {
	emc.mu.Lock()
	defer emc.mu.Unlock()
	
	timeWindows := []time.Duration{
		1 * time.Hour,
		24 * time.Hour,
		7 * 24 * time.Hour,
		30 * 24 * time.Hour,
	}
	
	for serviceType, history := range emc.metrics {
		for _, window := range timeWindows {
			key := fmt.Sprintf("%s:%v", serviceType, window)
			
			aggregation := &TimeSeriesAggregation{
				ServiceType: serviceType,
				TimeWindow:  window,
				DataPoints:  make([]AggregatedDataPoint, 0),
				LastUpdated: time.Now(),
			}
			
			// Aggregate data points
			cutoff := time.Now().Add(-window)
			history.mu.RLock()
			
			var totalRequests int64
			var totalCost float64
			var totalLatency time.Duration
			var totalCacheHits float64
			var totalCacheRequests float64
			var totalSuccesses float64
			var totalErrors float64
			var totalTokens int64
			var totalQuality float64
			var count int
			
			for _, point := range history.DataPoints {
				if point.Timestamp.After(cutoff) {
					totalRequests += point.RequestCount
					totalCost += point.Cost
					totalLatency += point.AvgLatency * time.Duration(point.RequestCount)
					totalCacheHits += point.CacheHitRate * float64(point.RequestCount)
					totalCacheRequests += float64(point.RequestCount)
					totalSuccesses += point.SuccessRate * float64(point.RequestCount)
					totalErrors += point.ErrorRate * float64(point.RequestCount)
					totalTokens += point.TotalTokens
					totalQuality += point.QualityScore * float64(point.RequestCount)
					count++
				}
			}
			
			history.mu.RUnlock()
			
			if count > 0 {
				aggregation.DataPoints = append(aggregation.DataPoints, AggregatedDataPoint{
					TimeWindow:   time.Now().Truncate(window),
					RequestCount: totalRequests,
					TotalCost:    totalCost,
					AvgLatency:   totalLatency / time.Duration(totalRequests),
					CacheHitRate: totalCacheHits / totalCacheRequests,
					SuccessRate:  totalSuccesses / float64(totalRequests),
					ErrorRate:    totalErrors / float64(totalRequests),
					TokenUsage:   totalTokens,
					QualityScore: totalQuality / float64(totalRequests),
				})
			}
			
			emc.aggregations[key] = aggregation
		}
	}
}

// GetTrends returns trend analysis for metrics
func (emc *EnhancedMetricsCollector) GetTrends(serviceType string, metric string, timeRange time.Duration) (*TrendAnalysis, error) {
	history, err := emc.GetMetricsHistory(serviceType, timeRange)
	if err != nil {
		return nil, err
	}
	
	if len(history) < 2 {
		return nil, fmt.Errorf("insufficient data for trend analysis")
	}
	
	trend := &TrendAnalysis{
		ServiceType: serviceType,
		Metric:      metric,
		TimeRange:   timeRange,
		DataPoints:  len(history),
	}
	
	// Calculate trend
	firstValue := emc.getMetricValue(history[0], metric)
	lastValue := emc.getMetricValue(history[len(history)-1], metric)
	
	trend.Change = lastValue - firstValue
	trend.ChangePercent = (trend.Change / firstValue) * 100
	
	if trend.Change > 0 {
		trend.Direction = "increasing"
	} else if trend.Change < 0 {
		trend.Direction = "decreasing"
	} else {
		trend.Direction = "stable"
	}
	
	// Calculate average
	var sum float64
	for _, point := range history {
		sum += emc.getMetricValue(point, metric)
	}
	trend.Average = sum / float64(len(history))
	
	return trend, nil
}

// getMetricValue extracts metric value from data point
func (emc *EnhancedMetricsCollector) getMetricValue(point MetricsDataPoint, metric string) float64 {
	switch metric {
	case "latency":
		return float64(point.AvgLatency.Milliseconds())
	case "cache_hit_rate":
		return point.CacheHitRate
	case "success_rate":
		return point.SuccessRate
	case "error_rate":
		return point.ErrorRate
	case "cost":
		return point.Cost
	case "quality_score":
		return point.QualityScore
	case "token_usage":
		return float64(point.TotalTokens)
	default:
		return 0.0
	}
}

// TrendAnalysis represents trend analysis results
type TrendAnalysis struct {
	ServiceType   string
	Metric        string
	TimeRange     time.Duration
	DataPoints    int
	Change        float64
	ChangePercent float64
	Direction     string // increasing, decreasing, stable
	Average       float64
}

// GenerateReport generates a comprehensive metrics report
func (emc *EnhancedMetricsCollector) GenerateReport(serviceType string, timeRange time.Duration) (*MetricsReport, error) {
	history, err := emc.GetMetricsHistory(serviceType, timeRange)
	if err != nil {
		return nil, err
	}
	
	if len(history) == 0 {
		return nil, fmt.Errorf("no metrics available for %s", serviceType)
	}
	
	report := &MetricsReport{
		ServiceType: serviceType,
		TimeRange:   timeRange,
		GeneratedAt: time.Now(),
	}
	
	// Calculate statistics
	var totalRequests int64
	var totalCost float64
	var totalLatency time.Duration
	var totalTokens int64
	var totalCacheHits float64
	var totalSuccesses float64
	var totalErrors float64
	var totalQuality float64
	
	for _, point := range history {
		totalRequests += point.RequestCount
		totalCost += point.Cost
		totalLatency += point.AvgLatency * time.Duration(point.RequestCount)
		totalTokens += point.TotalTokens
		totalCacheHits += point.CacheHitRate * float64(point.RequestCount)
		totalSuccesses += point.SuccessRate * float64(point.RequestCount)
		totalErrors += point.ErrorRate * float64(point.RequestCount)
		totalQuality += point.QualityScore * float64(point.RequestCount)
	}
	
	report.TotalRequests = totalRequests
	report.TotalCost = totalCost
	report.AvgLatency = totalLatency / time.Duration(totalRequests)
	report.TotalTokens = totalTokens
	report.AvgCacheHitRate = totalCacheHits / float64(totalRequests)
	report.AvgSuccessRate = totalSuccesses / float64(totalRequests)
	report.AvgErrorRate = totalErrors / float64(totalRequests)
	report.AvgQualityScore = totalQuality / float64(totalRequests)
	report.CostPerRequest = totalCost / float64(totalRequests)
	
	return report, nil
}

// MetricsReport represents a comprehensive metrics report
type MetricsReport struct {
	ServiceType     string
	TimeRange       time.Duration
	GeneratedAt     time.Time
	TotalRequests   int64
	TotalCost       float64
	AvgLatency      time.Duration
	TotalTokens     int64
	AvgCacheHitRate float64
	AvgSuccessRate  float64
	AvgErrorRate    float64
	AvgQualityScore float64
	CostPerRequest  float64
}

