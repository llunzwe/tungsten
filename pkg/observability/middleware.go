package observability

import (
	"strconv"
	"time"

	"smartsure/pkg/logger"

	"github.com/gin-gonic/gin"
)

// ObservabilityMiddleware provides comprehensive observability for HTTP requests
type ObservabilityMiddleware struct {
	metrics *MetricsCollector
	tracer  *Tracer
	health  *HealthChecker
	logger  *logger.Logger
}

// NewObservabilityMiddleware creates a new observability middleware
func NewObservabilityMiddleware(logger *logger.Logger) *ObservabilityMiddleware {
	return &ObservabilityMiddleware{
		metrics: NewMetricsCollector(logger),
		tracer:  NewTracer("smartsure-api", logger),
		health:  NewHealthChecker(logger),
		logger:  logger,
	}
}

// GetMetrics returns the metrics collector
func (om *ObservabilityMiddleware) GetMetrics() *MetricsCollector {
	return om.metrics
}

// GetTracer returns the tracer
func (om *ObservabilityMiddleware) GetTracer() *Tracer {
	return om.tracer
}

// GetHealthChecker returns the health checker
func (om *ObservabilityMiddleware) GetHealthChecker() *HealthChecker {
	return om.health
}

// TracingMiddleware adds distributed tracing to HTTP requests
func (om *ObservabilityMiddleware) TracingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Start a new trace span for this request
		operation := c.Request.Method + " " + c.FullPath()
		trace, ctx := om.tracer.StartSpan(c.Request.Context(), operation)

		// Add request information to trace
		trace.AddTag("http.method", c.Request.Method)
		trace.AddTag("http.url", c.Request.URL.String())
		trace.AddTag("http.user_agent", c.Request.UserAgent())
		trace.AddTag("http.remote_addr", c.ClientIP())

		// Add trace ID to response headers for debugging
		c.Header("X-Trace-ID", trace.TraceID)
		c.Header("X-Span-ID", trace.SpanID)

		// Update request context with trace
		c.Request = c.Request.WithContext(ctx)

		// Continue with request processing
		c.Next()

		// Finish the trace span
		var err error
		if len(c.Errors) > 0 {
			err = c.Errors.Last()
		}

		// Add response information to trace
		trace.AddTag("http.status_code", strconv.Itoa(c.Writer.Status()))
		trace.AddTag("http.response_size", strconv.Itoa(c.Writer.Size()))

		om.tracer.FinishSpan(trace, err)
	}
}

// MetricsMiddleware adds metrics collection to HTTP requests
func (om *ObservabilityMiddleware) MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Continue with request processing
		c.Next()

		// Record metrics
		duration := time.Since(start)
		endpoint := c.FullPath()
		if endpoint == "" {
			endpoint = "unknown"
		}

		om.metrics.RecordAPIRequest(endpoint, duration, c.Writer.Status())

		// Record business-specific metrics based on endpoint
		om.recordBusinessMetrics(c, duration)
	}
}

// recordBusinessMetrics records business-specific metrics based on the endpoint
func (om *ObservabilityMiddleware) recordBusinessMetrics(c *gin.Context, duration time.Duration) {
	endpoint := c.FullPath()
	method := c.Request.Method
	status := c.Writer.Status()

	// Only record successful operations
	if status < 200 || status >= 300 {
		return
	}

	switch {
	case endpoint == "/api/v1/auth/register" && method == "POST":
		om.metrics.RecordUserRegistration()

	case endpoint == "/api/v1/devices" && method == "POST":
		// Try to extract device value from request/response if available
		om.metrics.RecordDeviceRegistration(0) // Default value, could be enhanced

	case endpoint == "/api/v1/policies" && method == "POST":
		// Try to extract premium amount from request/response if available
		om.metrics.RecordPolicyCreation(0) // Default value, could be enhanced

	case endpoint == "/api/v1/policies/:id/activate" && method == "POST":
		om.metrics.RecordPolicyActivation()

	case endpoint == "/api/v1/claims" && method == "POST":
		// Try to extract claim amount from request/response if available
		om.metrics.RecordClaimCreation(0) // Default value, could be enhanced

	case endpoint == "/api/v1/admin/claims/:id/approve" && method == "POST":
		om.metrics.RecordClaimApproval()

	case endpoint == "/api/v1/admin/claims/:id/reject" && method == "POST":
		om.metrics.RecordClaimRejection()
	}
}

// HealthCheckHandler provides HTTP endpoint for health checks
func (om *ObservabilityMiddleware) HealthCheckHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		health := om.health.GetOverallHealth()

		status := 200
		if health["status"] == "unhealthy" {
			status = 503
		}

		c.JSON(status, health)
	}
}

// MetricsHandler provides HTTP endpoint for metrics
func (om *ObservabilityMiddleware) MetricsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		metrics := om.metrics.GetAllMetrics()
		c.JSON(200, metrics)
	}
}

// TracesHandler provides HTTP endpoint for traces
func (om *ObservabilityMiddleware) TracesHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		traces := om.tracer.GetAllTraces()
		c.JSON(200, traces)
	}
}

// BusinessMetricsHandler provides HTTP endpoint for business-specific metrics
func (om *ObservabilityMiddleware) BusinessMetricsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		businessMetrics := om.getBusinessMetricsSummary()
		c.JSON(200, businessMetrics)
	}
}

// getBusinessMetricsSummary returns a summary of business metrics
func (om *ObservabilityMiddleware) getBusinessMetricsSummary() map[string]interface{} {
	summary := make(map[string]interface{})

	// User metrics
	userMetrics := map[string]interface{}{
		"total_registered": om.metrics.GetCounter("users_registered_total").Get(),
		"total_verified":   om.metrics.GetCounter("users_verified_total").Get(),
		"currently_active": om.metrics.GetGauge("users_active_current").Get(),
	}
	summary["users"] = userMetrics

	// Device metrics
	deviceMetrics := map[string]interface{}{
		"total_registered": om.metrics.GetCounter("devices_registered_total").Get(),
		"currently_active": om.metrics.GetGauge("devices_active_current").Get(),
	}
	if histogram := om.metrics.GetHistogram("device_value_distribution"); histogram != nil {
		deviceMetrics["average_value"] = histogram.GetAverage()
		deviceMetrics["total_value"] = histogram.GetSum()
	}
	summary["devices"] = deviceMetrics

	// Policy metrics
	policyMetrics := map[string]interface{}{
		"total_created":    om.metrics.GetCounter("policies_created_total").Get(),
		"total_activated":  om.metrics.GetCounter("policies_activated_total").Get(),
		"currently_active": om.metrics.GetGauge("policies_active_current").Get(),
	}
	if histogram := om.metrics.GetHistogram("premium_amount_distribution"); histogram != nil {
		policyMetrics["average_premium"] = histogram.GetAverage()
		policyMetrics["total_premiums"] = histogram.GetSum()
	}
	summary["policies"] = policyMetrics

	// Claims metrics
	claimsMetrics := map[string]interface{}{
		"total_created":  om.metrics.GetCounter("claims_created_total").Get(),
		"total_approved": om.metrics.GetCounter("claims_approved_total").Get(),
		"total_rejected": om.metrics.GetCounter("claims_rejected_total").Get(),
	}
	if histogram := om.metrics.GetHistogram("claim_amount_distribution"); histogram != nil {
		claimsMetrics["average_amount"] = histogram.GetAverage()
		claimsMetrics["total_amount"] = histogram.GetSum()
	}
	if histogram := om.metrics.GetHistogram("claim_processing_duration"); histogram != nil {
		claimsMetrics["average_processing_time_seconds"] = histogram.GetAverage()
	}
	summary["claims"] = claimsMetrics

	// Fraud metrics
	fraudMetrics := map[string]interface{}{
		"total_detected":    om.metrics.GetCounter("fraud_detected_total").Get(),
		"average_score":     om.metrics.GetGauge("fraud_score_average").Get(),
		"total_alerts_sent": om.metrics.GetCounter("fraud_alerts_sent_total").Get(),
	}
	summary["fraud"] = fraudMetrics

	// API metrics
	apiMetrics := map[string]interface{}{
		"total_requests": om.metrics.GetCounter("api_requests_total").Get(),
		"total_errors":   om.metrics.GetCounter("api_errors_total").Get(),
	}
	if histogram := om.metrics.GetHistogram("api_request_duration"); histogram != nil {
		apiMetrics["average_response_time_seconds"] = histogram.GetAverage()
	}
	summary["api"] = apiMetrics

	// Business KPIs
	kpis := map[string]interface{}{
		"monthly_revenue":           om.metrics.GetGauge("revenue_monthly").Get(),
		"customer_acquisition_cost": om.metrics.GetGauge("customer_acquisition_cost").Get(),
		"customer_lifetime_value":   om.metrics.GetGauge("customer_lifetime_value").Get(),
		"claim_ratio":               om.metrics.GetGauge("claim_ratio").Get(),
	}
	summary["kpis"] = kpis

	return summary
}

// StartBackgroundTasks starts background tasks for observability
func (om *ObservabilityMiddleware) StartBackgroundTasks() {
	// Start trace cleanup routine
	go om.traceCleanupRoutine()

	// Start metrics calculation routine
	go om.metricsCalculationRoutine()
}

// traceCleanupRoutine periodically cleans up old traces
func (om *ObservabilityMiddleware) traceCleanupRoutine() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		om.tracer.CleanupOldTraces(30 * time.Minute)
	}
}

// metricsCalculationRoutine periodically calculates derived metrics
func (om *ObservabilityMiddleware) metricsCalculationRoutine() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		om.calculateDerivedMetrics()
	}
}

// calculateDerivedMetrics calculates derived business metrics
func (om *ObservabilityMiddleware) calculateDerivedMetrics() {
	// Calculate claim ratio
	totalPolicies := float64(om.metrics.GetCounter("policies_created_total").Get())
	totalClaims := float64(om.metrics.GetCounter("claims_created_total").Get())

	var claimRatio float64
	if totalPolicies > 0 {
		claimRatio = totalClaims / totalPolicies
	}

	if gauge := om.metrics.GetGauge("claim_ratio"); gauge != nil {
		gauge.Set(claimRatio)
	}

	// Calculate other derived metrics as needed
	om.logger.Debug("Derived metrics calculated", "claim_ratio", claimRatio)
}

// LogBusinessEvent logs a business event with tracing context
func (om *ObservabilityMiddleware) LogBusinessEvent(c *gin.Context, event string, data map[string]interface{}) {
	// Get trace context if available
	if trace := TraceFromContext(c.Request.Context()); trace != nil {
		trace.AddLog("info", event, convertToStringMap(data))
	}

	// Log the event
	fields := make([]interface{}, 0, len(data)*2+2)
	fields = append(fields, "event", event)
	for k, v := range data {
		fields = append(fields, k, v)
	}

	om.logger.Info("Business event", fields)
}

// convertToStringMap converts map[string]interface{} to map[string]string for tracing
func convertToStringMap(data map[string]interface{}) map[string]string {
	result := make(map[string]string)
	for k, v := range data {
		result[k] = toString(v)
	}
	return result
}

// toString converts interface{} to string
func toString(v interface{}) string {
	switch val := v.(type) {
	case string:
		return val
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case float64:
		return strconv.FormatFloat(val, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(val)
	default:
		return ""
	}
}
