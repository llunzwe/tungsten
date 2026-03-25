package external

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// AIMonitoringService provides comprehensive monitoring for AI operations
type AIMonitoringService struct {
	metricsCollector *AIMetricsCollector
	costMonitor      *CostMonitor
	qualityAssessor  *QualityAssessor
	alertManager     *AlertManager
	logger           *logrus.Logger
}

// AIMetricsCollector tracks all AI operation metrics
type AIMetricsCollector struct {
	mu sync.RWMutex
	
	// Performance metrics
	requestLatency    map[string]*LatencyTracker
	cacheHitRate      map[string]*RateTracker
	tokenUsage        map[string]*TokenUsageTracker
	
	// Quality metrics
	predictionAccuracy map[string]*AccuracyTracker
	confidenceScores   map[string]*ConfidenceTracker
	humanOverrideRate  map[string]*RateTracker
	
	// Reliability metrics
	successRate  map[string]*RateTracker
	fallbackRate map[string]*RateTracker
	errorRate    map[string]*RateTracker
}

// LatencyTracker tracks latency metrics
type LatencyTracker struct {
	Count       int64
	Sum         time.Duration
	Min         time.Duration
	Max         time.Duration
	Percentiles map[float64]time.Duration
	mu          sync.RWMutex
}

// RateTracker tracks rate-based metrics
type RateTracker struct {
	Total   int64
	Success int64
	mu      sync.RWMutex
}

// TokenUsageTracker tracks token usage
type TokenUsageTracker struct {
	TotalTokens      int64
	PromptTokens     int64
	CompletionTokens int64
	RequestCount     int64
	mu               sync.RWMutex
}

// AccuracyTracker tracks prediction accuracy
type AccuracyTracker struct {
	TotalPredictions int64
	CorrectPredictions int64
	mu               sync.RWMutex
}

// ConfidenceTracker tracks confidence scores
type ConfidenceTracker struct {
	Count   int64
	Sum     float64
	Min     float64
	Max     float64
	mu      sync.RWMutex
}

// CostMonitor tracks and manages AI API costs
type CostMonitor struct {
	mu sync.RWMutex
	
	// Cost tracking
	dailyCosts    map[string]float64 // cost by service type
	monthlyCosts map[string]float64
	totalCost     float64
	
	// Limits
	dailyLimit   float64
	monthlyLimit float64
	
	// Pricing (per 1M tokens)
	pricing map[string]TokenPricing
}

// TokenPricing represents pricing for a model
type TokenPricing struct {
	PromptPrice     float64 // per 1M tokens
	CompletionPrice float64 // per 1M tokens
}

// QualityAssessor monitors AI output quality
type QualityAssessor struct {
	mu sync.RWMutex
	
	qualityScores map[string][]float64 // service type -> quality scores
	feedback      map[string][]QualityFeedback
}

// QualityFeedback represents human feedback on AI quality
type QualityFeedback struct {
	ServiceType string
	Score       float64 // 0-1
	Comment     string
	Timestamp   time.Time
}

// AlertManager manages alerts for AI operations
type AlertManager struct {
	mu sync.RWMutex
	
	alerts      []Alert
	subscribers []AlertSubscriber
}

// Alert represents an alert condition
type Alert struct {
	Type        string    // cost, quality, performance, reliability
	Severity    string    // info, warning, critical
	Message     string
	ServiceType string
	Timestamp   time.Time
	Acknowledged bool
}

// AlertSubscriber receives alerts
type AlertSubscriber interface {
	OnAlert(alert Alert)
}

// NewAIMonitoringService creates a new AI monitoring service
func NewAIMonitoringService(logger *logrus.Logger) *AIMonitoringService {
	return &AIMonitoringService{
		metricsCollector: NewAIMetricsCollector(),
		costMonitor:      NewCostMonitor(),
		qualityAssessor:  NewQualityAssessor(),
		alertManager:     NewAlertManager(),
		logger:           logger,
	}
}

// NewAIMetricsCollector creates a new metrics collector
func NewAIMetricsCollector() *AIMetricsCollector {
	return &AIMetricsCollector{
		requestLatency:     make(map[string]*LatencyTracker),
		cacheHitRate:       make(map[string]*RateTracker),
		tokenUsage:         make(map[string]*TokenUsageTracker),
		predictionAccuracy: make(map[string]*AccuracyTracker),
		confidenceScores:   make(map[string]*ConfidenceTracker),
		humanOverrideRate:  make(map[string]*RateTracker),
		successRate:        make(map[string]*RateTracker),
		fallbackRate:       make(map[string]*RateTracker),
		errorRate:          make(map[string]*RateTracker),
	}
}

// NewCostMonitor creates a new cost monitor
func NewCostMonitor() *CostMonitor {
	return &CostMonitor{
		dailyCosts:    make(map[string]float64),
		monthlyCosts:  make(map[string]float64),
		pricing:       getDefaultPricing(),
		dailyLimit:    100.0,   // $100/day default
		monthlyLimit:  2000.0,  // $2000/month default
	}
}

// getDefaultPricing returns default pricing for OpenAI models
func getDefaultPricing() map[string]TokenPricing {
	return map[string]TokenPricing{
		"gpt-4o-mini": {
			PromptPrice:     0.15,  // $0.15 per 1M tokens
			CompletionPrice: 0.60,  // $0.60 per 1M tokens
		},
		"gpt-4o": {
			PromptPrice:     2.50,  // $2.50 per 1M tokens
			CompletionPrice: 10.00, // $10.00 per 1M tokens
		},
		"o1-mini": {
			PromptPrice:     0.15,  // $0.15 per 1M tokens
			CompletionPrice: 0.60,  // $0.60 per 1M tokens
		},
	}
}

// NewQualityAssessor creates a new quality assessor
func NewQualityAssessor() *QualityAssessor {
	return &QualityAssessor{
		qualityScores: make(map[string][]float64),
		feedback:     make(map[string][]QualityFeedback),
	}
}

// NewAlertManager creates a new alert manager
func NewAlertManager() *AlertManager {
	return &AlertManager{
		alerts:      make([]Alert, 0),
		subscribers: make([]AlertSubscriber, 0),
	}
}

// MonitorRequest monitors an AI request
func (s *AIMonitoringService) MonitorRequest(ctx context.Context, requestType string, 
	request *AIRequest, response *AIResponse) {
	
	// Record latency
	s.metricsCollector.RecordLatency(requestType, response.Latency)
	
	// Record token usage
	if response.Tokens > 0 {
		s.metricsCollector.RecordTokenUsage(requestType, response.Tokens, response.PromptTokens, response.CompletionTokens)
	}
	
	// Record cache hit
	if response.FromCache {
		s.metricsCollector.RecordCacheHit(requestType)
	} else {
		s.metricsCollector.RecordCacheMiss(requestType)
	}
	
	// Record success/failure
	if response.Error != nil {
		s.metricsCollector.RecordError(requestType)
	} else {
		s.metricsCollector.RecordSuccess(requestType)
	}
	
	// Calculate and record cost
	if response.Tokens > 0 {
		cost := s.costMonitor.CalculateCost(request.Model, response.PromptTokens, response.CompletionTokens)
		s.costMonitor.RecordCost(requestType, cost)
		
		// Check cost limits
		if s.costMonitor.WouldExceedDailyLimit() {
			s.alertManager.SendAlert(Alert{
				Type:        "cost",
				Severity:    "warning",
				Message:     fmt.Sprintf("Daily cost limit approaching: $%.2f", s.costMonitor.GetDailyCost()),
				ServiceType: requestType,
				Timestamp:   time.Now(),
			})
		}
	}
	
	// Assess quality if confidence score available
	if response.Confidence > 0 {
		s.qualityAssessor.RecordQuality(requestType, response.Confidence)
	}
	
	s.logger.Debug("AI request monitored",
		"type", requestType,
		"latency", response.Latency,
		"tokens", response.Tokens,
		"from_cache", response.FromCache,
		"error", response.Error)
}

// RecordLatency records latency for a service type
func (mc *AIMetricsCollector) RecordLatency(serviceType string, latency time.Duration) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	
	tracker, exists := mc.requestLatency[serviceType]
	if !exists {
		tracker = &LatencyTracker{
			Count:      0,
			Sum:        0,
			Min:        latency,
			Max:        latency,
			Percentiles: make(map[float64]time.Duration),
		}
		mc.requestLatency[serviceType] = tracker
	}
	
	tracker.mu.Lock()
	tracker.Count++
	tracker.Sum += latency
	if latency < tracker.Min {
		tracker.Min = latency
	}
	if latency > tracker.Max {
		tracker.Max = latency
	}
	tracker.mu.Unlock()
}

// RecordTokenUsage records token usage
func (mc *AIMetricsCollector) RecordTokenUsage(serviceType string, total, prompt, completion int64) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	
	tracker, exists := mc.tokenUsage[serviceType]
	if !exists {
		tracker = &TokenUsageTracker{}
		mc.tokenUsage[serviceType] = tracker
	}
	
	tracker.mu.Lock()
	tracker.TotalTokens += total
	tracker.PromptTokens += prompt
	tracker.CompletionTokens += completion
	tracker.RequestCount++
	tracker.mu.Unlock()
}

// RecordCacheHit records a cache hit
func (mc *AIMetricsCollector) RecordCacheHit(serviceType string) {
	mc.recordRate(mc.cacheHitRate, serviceType, true)
}

// RecordCacheMiss records a cache miss
func (mc *AIMetricsCollector) RecordCacheMiss(serviceType string) {
	mc.recordRate(mc.cacheHitRate, serviceType, false)
}

// RecordSuccess records a successful request
func (mc *AIMetricsCollector) RecordSuccess(serviceType string) {
	mc.recordRate(mc.successRate, serviceType, true)
}

// RecordError records an error
func (mc *AIMetricsCollector) RecordError(serviceType string) {
	mc.recordRate(mc.errorRate, serviceType, true)
}

// recordRate is a helper to record rate-based metrics
func (mc *AIMetricsCollector) recordRate(rateMap map[string]*RateTracker, serviceType string, success bool) {
	mc.mu.Lock()
	defer mc.mu.Unlock()
	
	tracker, exists := rateMap[serviceType]
	if !exists {
		tracker = &RateTracker{}
		rateMap[serviceType] = tracker
	}
	
	tracker.mu.Lock()
	tracker.Total++
	if success {
		tracker.Success++
	}
	tracker.mu.Unlock()
}

// GetMetrics returns current metrics for a service type
func (mc *AIMetricsCollector) GetMetrics(serviceType string) *ServiceMetrics {
	mc.mu.RLock()
	defer mc.mu.RUnlock()
	
	metrics := &ServiceMetrics{
		ServiceType: serviceType,
	}
	
	// Latency
	if tracker, exists := mc.requestLatency[serviceType]; exists {
		tracker.mu.RLock()
		if tracker.Count > 0 {
			metrics.AvgLatency = tracker.Sum / time.Duration(tracker.Count)
			metrics.MinLatency = tracker.Min
			metrics.MaxLatency = tracker.Max
		}
		tracker.mu.RUnlock()
	}
	
	// Cache hit rate
	if tracker, exists := mc.cacheHitRate[serviceType]; exists {
		tracker.mu.RLock()
		if tracker.Total > 0 {
			metrics.CacheHitRate = float64(tracker.Success) / float64(tracker.Total)
		}
		tracker.mu.RUnlock()
	}
	
	// Token usage
	if tracker, exists := mc.tokenUsage[serviceType]; exists {
		tracker.mu.RLock()
		metrics.TotalTokens = tracker.TotalTokens
		metrics.PromptTokens = tracker.PromptTokens
		metrics.CompletionTokens = tracker.CompletionTokens
		metrics.RequestCount = tracker.RequestCount
		tracker.mu.RUnlock()
	}
	
	// Success rate
	if tracker, exists := mc.successRate[serviceType]; exists {
		tracker.mu.RLock()
		if tracker.Total > 0 {
			metrics.SuccessRate = float64(tracker.Success) / float64(tracker.Total)
		}
		tracker.mu.RUnlock()
	}
	
	// Error rate
	if tracker, exists := mc.errorRate[serviceType]; exists {
		tracker.mu.RLock()
		if tracker.Total > 0 {
			metrics.ErrorRate = float64(tracker.Success) / float64(tracker.Total)
		}
		tracker.mu.RUnlock()
	}
	
	return metrics
}

// ServiceMetrics represents metrics for a service type
type ServiceMetrics struct {
	ServiceType       string
	RequestCount      int64
	AvgLatency        time.Duration
	MinLatency        time.Duration
	MaxLatency        time.Duration
	CacheHitRate      float64
	TotalTokens        int64
	PromptTokens       int64
	CompletionTokens   int64
	SuccessRate        float64
	ErrorRate          float64
}

// CalculateCost calculates the cost for token usage
func (cm *CostMonitor) CalculateCost(model string, promptTokens, completionTokens int64) float64 {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	
	pricing, exists := cm.pricing[model]
	if !exists {
		// Default to gpt-4o-mini pricing
		pricing = cm.pricing["gpt-4o-mini"]
	}
	
	promptCost := (float64(promptTokens) / 1_000_000.0) * pricing.PromptPrice
	completionCost := (float64(completionTokens) / 1_000_000.0) * pricing.CompletionPrice
	
	return promptCost + completionCost
}

// RecordCost records cost for a service type
func (cm *CostMonitor) RecordCost(serviceType string, cost float64) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	
	cm.dailyCosts[serviceType] += cost
	cm.monthlyCosts[serviceType] += cost
	cm.totalCost += cost
}

// GetDailyCost returns total daily cost
func (cm *CostMonitor) GetDailyCost() float64 {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.totalCost
}

// GetDailyCostByService returns daily cost by service type
func (cm *CostMonitor) GetDailyCostByService() map[string]float64 {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	
	result := make(map[string]float64)
	for k, v := range cm.dailyCosts {
		result[k] = v
	}
	return result
}

// WouldExceedDailyLimit checks if adding cost would exceed daily limit
func (cm *CostMonitor) WouldExceedDailyLimit() bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.totalCost >= cm.dailyLimit*0.9 // Alert at 90% of limit
}

// SetDailyLimit sets the daily cost limit
func (cm *CostMonitor) SetDailyLimit(limit float64) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.dailyLimit = limit
}

// RecordQuality records quality score
func (qa *QualityAssessor) RecordQuality(serviceType string, score float64) {
	qa.mu.Lock()
	defer qa.mu.Unlock()
	
	if qa.qualityScores[serviceType] == nil {
		qa.qualityScores[serviceType] = make([]float64, 0)
	}
	qa.qualityScores[serviceType] = append(qa.qualityScores[serviceType], score)
}

// GetAverageQuality returns average quality score for a service type
func (qa *QualityAssessor) GetAverageQuality(serviceType string) float64 {
	qa.mu.RLock()
	defer qa.mu.RUnlock()
	
	scores, exists := qa.qualityScores[serviceType]
	if !exists || len(scores) == 0 {
		return 0.0
	}
	
	sum := 0.0
	for _, score := range scores {
		sum += score
	}
	return sum / float64(len(scores))
}

// SendAlert sends an alert
func (am *AlertManager) SendAlert(alert Alert) {
	am.mu.Lock()
	am.alerts = append(am.alerts, alert)
	subscribers := make([]AlertSubscriber, len(am.subscribers))
	copy(subscribers, am.subscribers)
	am.mu.Unlock()
	
	// Notify subscribers
	for _, sub := range subscribers {
		sub.OnAlert(alert)
	}
}

// Subscribe adds an alert subscriber
func (am *AlertManager) Subscribe(subscriber AlertSubscriber) {
	am.mu.Lock()
	defer am.mu.Unlock()
	am.subscribers = append(am.subscribers, subscriber)
}

// AIRequest represents an AI request for monitoring
type AIRequest struct {
	Type    string
	Model   string
	Service string
}

// AIResponse represents an AI response for monitoring
type AIResponse struct {
	Latency        time.Duration
	Tokens         int64
	PromptTokens   int64
	CompletionTokens int64
	FromCache      bool
	Error          error
	Confidence     float64
}

