package observability

import (
	"context"
	"sync"
	"time"

	"smartsure/pkg/logger"

	"github.com/google/uuid"
)

// MetricsCollector provides custom metrics collection
type MetricsCollector struct {
	counters   map[string]*Counter
	gauges     map[string]*Gauge
	histograms map[string]*Histogram
	mutex      sync.RWMutex
	logger     *logger.Logger
}

// Counter represents a monotonically increasing counter
type Counter struct {
	Name   string            `json:"name"`
	Value  int64             `json:"value"`
	Labels map[string]string `json:"labels"`
	mutex  sync.RWMutex
}

// Gauge represents a value that can go up and down
type Gauge struct {
	Name   string            `json:"name"`
	Value  float64           `json:"value"`
	Labels map[string]string `json:"labels"`
	mutex  sync.RWMutex
}

// Histogram represents a distribution of values
type Histogram struct {
	Name    string            `json:"name"`
	Count   int64             `json:"count"`
	Sum     float64           `json:"sum"`
	Buckets map[float64]int64 `json:"buckets"`
	Labels  map[string]string `json:"labels"`
	mutex   sync.RWMutex
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector(logger *logger.Logger) *MetricsCollector {
	mc := &MetricsCollector{
		counters:   make(map[string]*Counter),
		gauges:     make(map[string]*Gauge),
		histograms: make(map[string]*Histogram),
		logger:     logger,
	}

	// Initialize business-specific metrics
	mc.initializeBusinessMetrics()

	return mc
}

// initializeBusinessMetrics initializes SmartSure-specific metrics
func (mc *MetricsCollector) initializeBusinessMetrics() {
	// User metrics
	mc.NewCounter("users_registered_total", "Total number of users registered", nil)
	mc.NewCounter("users_verified_total", "Total number of users verified", nil)
	mc.NewGauge("users_active_current", "Current number of active users", nil)

	// Device metrics
	mc.NewCounter("devices_registered_total", "Total number of devices registered", nil)
	mc.NewGauge("devices_active_current", "Current number of active devices", nil)
	mc.NewHistogram("device_value_distribution", "Distribution of device values", nil)

	// Policy metrics
	mc.NewCounter("policies_created_total", "Total number of policies created", nil)
	mc.NewCounter("policies_activated_total", "Total number of policies activated", nil)
	mc.NewGauge("policies_active_current", "Current number of active policies", nil)
	mc.NewHistogram("premium_amount_distribution", "Distribution of premium amounts", nil)

	// Claims metrics
	mc.NewCounter("claims_created_total", "Total number of claims created", nil)
	mc.NewCounter("claims_approved_total", "Total number of claims approved", nil)
	mc.NewCounter("claims_rejected_total", "Total number of claims rejected", nil)
	mc.NewHistogram("claim_amount_distribution", "Distribution of claim amounts", nil)
	mc.NewHistogram("claim_processing_duration", "Time taken to process claims", nil)

	// Fraud metrics
	mc.NewCounter("fraud_detected_total", "Total number of fraud cases detected", nil)
	mc.NewGauge("fraud_score_average", "Average fraud score", nil)
	mc.NewCounter("fraud_alerts_sent_total", "Total number of fraud alerts sent", nil)

	// API metrics
	mc.NewCounter("api_requests_total", "Total number of API requests", nil)
	mc.NewCounter("api_errors_total", "Total number of API errors", nil)
	mc.NewHistogram("api_request_duration", "API request duration", nil)

	// Business KPI metrics
	mc.NewGauge("revenue_monthly", "Monthly revenue", nil)
	mc.NewGauge("customer_acquisition_cost", "Customer acquisition cost", nil)
	mc.NewGauge("customer_lifetime_value", "Customer lifetime value", nil)
	mc.NewGauge("claim_ratio", "Claims ratio (claims/policies)", nil)
}

// NewCounter creates a new counter metric
func (mc *MetricsCollector) NewCounter(name, description string, labels map[string]string) *Counter {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	if labels == nil {
		labels = make(map[string]string)
	}

	counter := &Counter{
		Name:   name,
		Value:  0,
		Labels: labels,
	}

	mc.counters[name] = counter
	mc.logger.Debug("Counter metric created", "name", name, "description", description)

	return counter
}

// NewGauge creates a new gauge metric
func (mc *MetricsCollector) NewGauge(name, description string, labels map[string]string) *Gauge {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	if labels == nil {
		labels = make(map[string]string)
	}

	gauge := &Gauge{
		Name:   name,
		Value:  0,
		Labels: labels,
	}

	mc.gauges[name] = gauge
	mc.logger.Debug("Gauge metric created", "name", name, "description", description)

	return gauge
}

// NewHistogram creates a new histogram metric
func (mc *MetricsCollector) NewHistogram(name, description string, labels map[string]string) *Histogram {
	mc.mutex.Lock()
	defer mc.mutex.Unlock()

	if labels == nil {
		labels = make(map[string]string)
	}

	// Default buckets for histogram
	buckets := map[float64]int64{
		0.1:     0,
		0.5:     0,
		1.0:     0,
		2.5:     0,
		5.0:     0,
		10.0:    0,
		25.0:    0,
		50.0:    0,
		100.0:   0,
		250.0:   0,
		500.0:   0,
		1000.0:  0,
		2500.0:  0,
		5000.0:  0,
		10000.0: 0,
	}

	histogram := &Histogram{
		Name:    name,
		Count:   0,
		Sum:     0,
		Buckets: buckets,
		Labels:  labels,
	}

	mc.histograms[name] = histogram
	mc.logger.Debug("Histogram metric created", "name", name, "description", description)

	return histogram
}

// Counter methods
func (c *Counter) Inc() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.Value++
}

func (c *Counter) Add(value int64) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.Value += value
}

func (c *Counter) Get() int64 {
	c.mutex.RLock()
	defer c.mutex.RUnlock()
	return c.Value
}

// Gauge methods
func (g *Gauge) Set(value float64) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.Value = value
}

func (g *Gauge) Inc() {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.Value++
}

func (g *Gauge) Dec() {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.Value--
}

func (g *Gauge) Add(value float64) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.Value += value
}

func (g *Gauge) Get() float64 {
	g.mutex.RLock()
	defer g.mutex.RUnlock()
	return g.Value
}

// Histogram methods
func (h *Histogram) Observe(value float64) {
	h.mutex.Lock()
	defer h.mutex.Unlock()

	h.Count++
	h.Sum += value

	// Update buckets
	for bucket := range h.Buckets {
		if value <= bucket {
			h.Buckets[bucket]++
		}
	}
}

func (h *Histogram) GetCount() int64 {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	return h.Count
}

func (h *Histogram) GetSum() float64 {
	h.mutex.RLock()
	defer h.mutex.RUnlock()
	return h.Sum
}

func (h *Histogram) GetAverage() float64 {
	h.mutex.RLock()
	defer h.mutex.RUnlock()

	if h.Count == 0 {
		return 0
	}
	return h.Sum / float64(h.Count)
}

// MetricsCollector methods for accessing metrics
func (mc *MetricsCollector) GetCounter(name string) *Counter {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()
	return mc.counters[name]
}

func (mc *MetricsCollector) GetGauge(name string) *Gauge {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()
	return mc.gauges[name]
}

func (mc *MetricsCollector) GetHistogram(name string) *Histogram {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()
	return mc.histograms[name]
}

// Business metric helper methods
func (mc *MetricsCollector) RecordUserRegistration() {
	if counter := mc.GetCounter("users_registered_total"); counter != nil {
		counter.Inc()
	}
}

func (mc *MetricsCollector) RecordUserVerification() {
	if counter := mc.GetCounter("users_verified_total"); counter != nil {
		counter.Inc()
	}
}

func (mc *MetricsCollector) RecordDeviceRegistration(value float64) {
	if counter := mc.GetCounter("devices_registered_total"); counter != nil {
		counter.Inc()
	}
	if histogram := mc.GetHistogram("device_value_distribution"); histogram != nil {
		histogram.Observe(value)
	}
}

func (mc *MetricsCollector) RecordPolicyCreation(premiumAmount float64) {
	if counter := mc.GetCounter("policies_created_total"); counter != nil {
		counter.Inc()
	}
	if histogram := mc.GetHistogram("premium_amount_distribution"); histogram != nil {
		histogram.Observe(premiumAmount)
	}
}

func (mc *MetricsCollector) RecordPolicyActivation() {
	if counter := mc.GetCounter("policies_activated_total"); counter != nil {
		counter.Inc()
	}
}

func (mc *MetricsCollector) RecordClaimCreation(amount float64) {
	if counter := mc.GetCounter("claims_created_total"); counter != nil {
		counter.Inc()
	}
	if histogram := mc.GetHistogram("claim_amount_distribution"); histogram != nil {
		histogram.Observe(amount)
	}
}

func (mc *MetricsCollector) RecordClaimApproval() {
	if counter := mc.GetCounter("claims_approved_total"); counter != nil {
		counter.Inc()
	}
}

func (mc *MetricsCollector) RecordClaimRejection() {
	if counter := mc.GetCounter("claims_rejected_total"); counter != nil {
		counter.Inc()
	}
}

func (mc *MetricsCollector) RecordClaimProcessingTime(duration time.Duration) {
	if histogram := mc.GetHistogram("claim_processing_duration"); histogram != nil {
		histogram.Observe(duration.Seconds())
	}
}

func (mc *MetricsCollector) RecordFraudDetection(score float64) {
	if counter := mc.GetCounter("fraud_detected_total"); counter != nil {
		counter.Inc()
	}
	if gauge := mc.GetGauge("fraud_score_average"); gauge != nil {
		// Simple moving average (in production, use proper sliding window)
		currentAvg := gauge.Get()
		newAvg := (currentAvg + score) / 2
		gauge.Set(newAvg)
	}
}

func (mc *MetricsCollector) RecordAPIRequest(endpoint string, duration time.Duration, statusCode int) {
	if counter := mc.GetCounter("api_requests_total"); counter != nil {
		counter.Inc()
	}

	if statusCode >= 400 {
		if counter := mc.GetCounter("api_errors_total"); counter != nil {
			counter.Inc()
		}
	}

	if histogram := mc.GetHistogram("api_request_duration"); histogram != nil {
		histogram.Observe(duration.Seconds())
	}
}

// GetAllMetrics returns all metrics in a structured format
func (mc *MetricsCollector) GetAllMetrics() map[string]interface{} {
	mc.mutex.RLock()
	defer mc.mutex.RUnlock()

	metrics := make(map[string]interface{})

	// Add counters
	counters := make(map[string]interface{})
	for name, counter := range mc.counters {
		counters[name] = map[string]interface{}{
			"value":  counter.Get(),
			"labels": counter.Labels,
		}
	}
	metrics["counters"] = counters

	// Add gauges
	gauges := make(map[string]interface{})
	for name, gauge := range mc.gauges {
		gauges[name] = map[string]interface{}{
			"value":  gauge.Get(),
			"labels": gauge.Labels,
		}
	}
	metrics["gauges"] = gauges

	// Add histograms
	histograms := make(map[string]interface{})
	for name, histogram := range mc.histograms {
		histograms[name] = map[string]interface{}{
			"count":   histogram.GetCount(),
			"sum":     histogram.GetSum(),
			"average": histogram.GetAverage(),
			"buckets": histogram.Buckets,
			"labels":  histogram.Labels,
		}
	}
	metrics["histograms"] = histograms

	return metrics
}

// TraceContext represents distributed tracing context
type TraceContext struct {
	TraceID   string            `json:"trace_id"`
	SpanID    string            `json:"span_id"`
	ParentID  string            `json:"parent_id,omitempty"`
	Operation string            `json:"operation"`
	StartTime time.Time         `json:"start_time"`
	EndTime   *time.Time        `json:"end_time,omitempty"`
	Duration  *time.Duration    `json:"duration,omitempty"`
	Tags      map[string]string `json:"tags"`
	Logs      []TraceLog        `json:"logs"`
	Status    string            `json:"status"`
	Error     string            `json:"error,omitempty"`
}

// TraceLog represents a log entry within a trace
type TraceLog struct {
	Timestamp time.Time         `json:"timestamp"`
	Level     string            `json:"level"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields"`
}

// Tracer provides distributed tracing functionality
type Tracer struct {
	serviceName string
	traces      map[string]*TraceContext
	mutex       sync.RWMutex
	logger      *logger.Logger
}

// NewTracer creates a new tracer
func NewTracer(serviceName string, logger *logger.Logger) *Tracer {
	return &Tracer{
		serviceName: serviceName,
		traces:      make(map[string]*TraceContext),
		logger:      logger,
	}
}

// StartSpan starts a new trace span
func (t *Tracer) StartSpan(ctx context.Context, operation string) (*TraceContext, context.Context) {
	traceID := uuid.New().String()
	spanID := uuid.New().String()

	trace := &TraceContext{
		TraceID:   traceID,
		SpanID:    spanID,
		Operation: operation,
		StartTime: time.Now(),
		Tags:      make(map[string]string),
		Logs:      make([]TraceLog, 0),
		Status:    "started",
	}

	// Check if there's a parent span in context
	if parentTrace := TraceFromContext(ctx); parentTrace != nil {
		trace.TraceID = parentTrace.TraceID
		trace.ParentID = parentTrace.SpanID
	}

	t.mutex.Lock()
	t.traces[spanID] = trace
	t.mutex.Unlock()

	t.logger.Debug("Trace span started",
		"trace_id", traceID,
		"span_id", spanID,
		"operation", operation)

	// Add trace to context
	ctx = ContextWithTrace(ctx, trace)

	return trace, ctx
}

// FinishSpan finishes a trace span
func (t *Tracer) FinishSpan(trace *TraceContext, err error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	endTime := time.Now()
	duration := endTime.Sub(trace.StartTime)

	trace.EndTime = &endTime
	trace.Duration = &duration

	if err != nil {
		trace.Status = "error"
		trace.Error = err.Error()
	} else {
		trace.Status = "completed"
	}

	t.logger.Info("Trace span finished",
		"trace_id", trace.TraceID,
		"span_id", trace.SpanID,
		"operation", trace.Operation,
		"duration_ms", duration.Milliseconds(),
		"status", trace.Status)
}

// AddTag adds a tag to the trace
func (trace *TraceContext) AddTag(key, value string) {
	trace.Tags[key] = value
}

// AddLog adds a log entry to the trace
func (trace *TraceContext) AddLog(level, message string, fields map[string]string) {
	log := TraceLog{
		Timestamp: time.Now(),
		Level:     level,
		Message:   message,
		Fields:    fields,
	}
	trace.Logs = append(trace.Logs, log)
}

// Context helpers for tracing
type traceKey struct{}

// ContextWithTrace adds a trace to the context
func ContextWithTrace(ctx context.Context, trace *TraceContext) context.Context {
	return context.WithValue(ctx, traceKey{}, trace)
}

// TraceFromContext extracts a trace from the context
func TraceFromContext(ctx context.Context) *TraceContext {
	if trace, ok := ctx.Value(traceKey{}).(*TraceContext); ok {
		return trace
	}
	return nil
}

// GetTrace retrieves a trace by span ID
func (t *Tracer) GetTrace(spanID string) *TraceContext {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	return t.traces[spanID]
}

// GetAllTraces returns all active traces
func (t *Tracer) GetAllTraces() map[string]*TraceContext {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	traces := make(map[string]*TraceContext)
	for k, v := range t.traces {
		traces[k] = v
	}
	return traces
}

// CleanupOldTraces removes old completed traces
func (t *Tracer) CleanupOldTraces(maxAge time.Duration) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	cutoff := time.Now().Add(-maxAge)
	cleaned := 0

	for spanID, trace := range t.traces {
		if trace.EndTime != nil && trace.EndTime.Before(cutoff) {
			delete(t.traces, spanID)
			cleaned++
		}
	}

	if cleaned > 0 {
		t.logger.Info("Cleaned up old traces", "count", cleaned)
	}
}

// HealthChecker provides comprehensive health checking
type HealthChecker struct {
	checks map[string]HealthCheck
	mutex  sync.RWMutex
	logger *logger.Logger
}

// HealthCheck represents a single health check
type HealthCheck struct {
	Name      string                 `json:"name"`
	Status    string                 `json:"status"`
	LastCheck time.Time              `json:"last_check"`
	Duration  time.Duration          `json:"duration"`
	Error     string                 `json:"error,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	CheckFunc func() error           `json:"-"`
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(logger *logger.Logger) *HealthChecker {
	hc := &HealthChecker{
		checks: make(map[string]HealthCheck),
		logger: logger,
	}

	// Register default health checks
	hc.registerDefaultChecks()

	return hc
}

// registerDefaultChecks registers default system health checks
func (hc *HealthChecker) registerDefaultChecks() {
	// Database health check
	hc.RegisterCheck("database", func() error {
		// This would check database connectivity
		return nil
	})

	// Cache health check
	hc.RegisterCheck("cache", func() error {
		// This would check Redis connectivity
		return nil
	})

	// External API health check
	hc.RegisterCheck("external_apis", func() error {
		// This would check external service connectivity
		return nil
	})

	// Memory usage check
	hc.RegisterCheck("memory", func() error {
		// This would check memory usage
		return nil
	})

	// Disk space check
	hc.RegisterCheck("disk", func() error {
		// This would check disk space
		return nil
	})
}

// RegisterCheck registers a new health check
func (hc *HealthChecker) RegisterCheck(name string, checkFunc func() error) {
	hc.mutex.Lock()
	defer hc.mutex.Unlock()

	hc.checks[name] = HealthCheck{
		Name:      name,
		Status:    "unknown",
		CheckFunc: checkFunc,
		Metadata:  make(map[string]interface{}),
	}

	hc.logger.Info("Health check registered", "name", name)
}

// RunCheck runs a specific health check
func (hc *HealthChecker) RunCheck(name string) *HealthCheck {
	hc.mutex.Lock()
	defer hc.mutex.Unlock()

	check, exists := hc.checks[name]
	if !exists {
		return nil
	}

	start := time.Now()
	err := check.CheckFunc()
	duration := time.Since(start)

	check.LastCheck = time.Now()
	check.Duration = duration

	if err != nil {
		check.Status = "unhealthy"
		check.Error = err.Error()
	} else {
		check.Status = "healthy"
		check.Error = ""
	}

	hc.checks[name] = check

	hc.logger.Debug("Health check completed",
		"name", name,
		"status", check.Status,
		"duration_ms", duration.Milliseconds())

	return &check
}

// RunAllChecks runs all registered health checks
func (hc *HealthChecker) RunAllChecks() map[string]*HealthCheck {
	results := make(map[string]*HealthCheck)

	hc.mutex.RLock()
	checkNames := make([]string, 0, len(hc.checks))
	for name := range hc.checks {
		checkNames = append(checkNames, name)
	}
	hc.mutex.RUnlock()

	for _, name := range checkNames {
		results[name] = hc.RunCheck(name)
	}

	return results
}

// GetOverallHealth returns the overall system health status
func (hc *HealthChecker) GetOverallHealth() map[string]interface{} {
	checks := hc.RunAllChecks()

	overall := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
		"checks":    checks,
	}

	// Determine overall status
	for _, check := range checks {
		if check.Status == "unhealthy" {
			overall["status"] = "unhealthy"
			break
		}
	}

	return overall
}
