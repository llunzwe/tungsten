package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// MetricsCollector provides Prometheus metrics collection
type MetricsCollector struct {
	// HTTP metrics
	httpRequestsTotal   *prometheus.CounterVec
	httpRequestDuration *prometheus.HistogramVec
	httpRequestSize     *prometheus.HistogramVec
	httpResponseSize    *prometheus.HistogramVec

	// Business metrics
	userRegistrations   prometheus.Counter
	deviceRegistrations prometheus.Counter
	policyCreations     prometheus.Counter
	claimSubmissions    prometheus.Counter

	// Database metrics
	databaseConnections   prometheus.Gauge
	databaseQueriesTotal  *prometheus.CounterVec
	databaseQueryDuration *prometheus.HistogramVec

	// Cache metrics
	cacheHits       *prometheus.CounterVec
	cacheMisses     *prometheus.CounterVec
	cacheOperations *prometheus.CounterVec

	// System metrics
	activeUsers    prometheus.Gauge
	activePolicies prometheus.Gauge
	activeDevices  prometheus.Gauge
}

// NewMetricsCollector creates a new metrics collector
func NewMetricsCollector() *MetricsCollector {
	return &MetricsCollector{
		// HTTP metrics
		httpRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "smartsure_http_requests_total",
				Help: "Total number of HTTP requests",
			},
			[]string{"method", "endpoint", "status_code"},
		),
		httpRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "smartsure_http_request_duration_seconds",
				Help:    "HTTP request duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "endpoint"},
		),
		httpRequestSize: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "smartsure_http_request_size_bytes",
				Help:    "HTTP request size in bytes",
				Buckets: prometheus.ExponentialBuckets(100, 10, 8),
			},
			[]string{"method", "endpoint"},
		),
		httpResponseSize: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "smartsure_http_response_size_bytes",
				Help:    "HTTP response size in bytes",
				Buckets: prometheus.ExponentialBuckets(100, 10, 8),
			},
			[]string{"method", "endpoint"},
		),

		// Business metrics
		userRegistrations: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "smartsure_user_registrations_total",
				Help: "Total number of user registrations",
			},
		),
		deviceRegistrations: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "smartsure_device_registrations_total",
				Help: "Total number of device registrations",
			},
		),
		policyCreations: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "smartsure_policy_creations_total",
				Help: "Total number of policy creations",
			},
		),
		claimSubmissions: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "smartsure_claim_submissions_total",
				Help: "Total number of claim submissions",
			},
		),

		// Database metrics
		databaseConnections: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "smartsure_database_connections_active",
				Help: "Number of active database connections",
			},
		),
		databaseQueriesTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "smartsure_database_queries_total",
				Help: "Total number of database queries",
			},
			[]string{"operation", "table"},
		),
		databaseQueryDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "smartsure_database_query_duration_seconds",
				Help:    "Database query duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"operation", "table"},
		),

		// Cache metrics
		cacheHits: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "smartsure_cache_hits_total",
				Help: "Total number of cache hits",
			},
			[]string{"cache_type", "key_pattern"},
		),
		cacheMisses: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "smartsure_cache_misses_total",
				Help: "Total number of cache misses",
			},
			[]string{"cache_type", "key_pattern"},
		),
		cacheOperations: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "smartsure_cache_operations_total",
				Help: "Total number of cache operations",
			},
			[]string{"operation", "cache_type"},
		),

		// System metrics
		activeUsers: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "smartsure_active_users",
				Help: "Number of active users",
			},
		),
		activePolicies: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "smartsure_active_policies",
				Help: "Number of active policies",
			},
		),
		activeDevices: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "smartsure_active_devices",
				Help: "Number of active devices",
			},
		),
	}
}

// RecordHTTPRequest records an HTTP request
func (mc *MetricsCollector) RecordHTTPRequest(method, endpoint, statusCode string, duration time.Duration, requestSize, responseSize int64) {
	mc.httpRequestsTotal.WithLabelValues(method, endpoint, statusCode).Inc()
	mc.httpRequestDuration.WithLabelValues(method, endpoint).Observe(duration.Seconds())
	mc.httpRequestSize.WithLabelValues(method, endpoint).Observe(float64(requestSize))
	mc.httpResponseSize.WithLabelValues(method, endpoint).Observe(float64(responseSize))
}

// RecordUserRegistration records a user registration
func (mc *MetricsCollector) RecordUserRegistration() {
	mc.userRegistrations.Inc()
}

// RecordDeviceRegistration records a device registration
func (mc *MetricsCollector) RecordDeviceRegistration() {
	mc.deviceRegistrations.Inc()
}

// RecordPolicyCreation records a policy creation
func (mc *MetricsCollector) RecordPolicyCreation() {
	mc.policyCreations.Inc()
}

// RecordClaimSubmission records a claim submission
func (mc *MetricsCollector) RecordClaimSubmission() {
	mc.claimSubmissions.Inc()
}

// RecordDatabaseQuery records a database query
func (mc *MetricsCollector) RecordDatabaseQuery(operation, table string, duration time.Duration) {
	mc.databaseQueriesTotal.WithLabelValues(operation, table).Inc()
	mc.databaseQueryDuration.WithLabelValues(operation, table).Observe(duration.Seconds())
}

// SetDatabaseConnections sets the number of active database connections
func (mc *MetricsCollector) SetDatabaseConnections(count float64) {
	mc.databaseConnections.Set(count)
}

// RecordCacheHit records a cache hit
func (mc *MetricsCollector) RecordCacheHit(cacheType, keyPattern string) {
	mc.cacheHits.WithLabelValues(cacheType, keyPattern).Inc()
}

// RecordCacheMiss records a cache miss
func (mc *MetricsCollector) RecordCacheMiss(cacheType, keyPattern string) {
	mc.cacheMisses.WithLabelValues(cacheType, keyPattern).Inc()
}

// RecordCacheOperation records a cache operation
func (mc *MetricsCollector) RecordCacheOperation(operation, cacheType string) {
	mc.cacheOperations.WithLabelValues(operation, cacheType).Inc()
}

// SetActiveUsers sets the number of active users
func (mc *MetricsCollector) SetActiveUsers(count float64) {
	mc.activeUsers.Set(count)
}

// SetActivePolicies sets the number of active policies
func (mc *MetricsCollector) SetActivePolicies(count float64) {
	mc.activePolicies.Set(count)
}

// SetActiveDevices sets the number of active devices
func (mc *MetricsCollector) SetActiveDevices(count float64) {
	mc.activeDevices.Set(count)
}

// GetMetricsSummary returns a summary of all metrics
func (mc *MetricsCollector) GetMetricsSummary() map[string]interface{} {
	return map[string]interface{}{
		"user_registrations":   "implemented",
		"device_registrations": "implemented",
		"policy_creations":     "implemented",
		"claim_submissions":    "implemented",
		"database_connections": "implemented",
		"active_users":         "implemented",
		"active_policies":      "implemented",
		"active_devices":       "implemented",
		"status":               "metrics_collection_ready",
	}
}
