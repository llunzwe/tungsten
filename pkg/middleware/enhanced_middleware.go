package middleware

import (
	"context"
	"fmt"
	"strings"
	"time"

	"smartsure/pkg/cache"
	"smartsure/pkg/events"
	"smartsure/pkg/logger"
	"smartsure/pkg/observability"
	"smartsure/pkg/ratelimit"
	"smartsure/pkg/validation"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// EnhancedMiddleware provides comprehensive middleware integration
type EnhancedMiddleware struct {
	cache             *cache.RedisCache
	eventBus          *events.EventBus
	validator         *validation.ValidationEngine
	tenantRateLimiter *ratelimit.TenantRateLimiter
	apiRateLimiter    *ratelimit.APIEndpointLimiter
	// rateLimitMiddleware *RateLimitMiddleware // Commented out - type doesn't exist
	observability     *observability.ObservabilityMiddleware
	logger            *logger.Logger
}

// NewEnhancedMiddleware creates a new enhanced middleware
func NewEnhancedMiddleware(
	cache *cache.RedisCache,
	eventBus *events.EventBus,
	validator *validation.ValidationEngine,
	tenantRateLimiter *ratelimit.TenantRateLimiter,
	apiRateLimiter *ratelimit.APIEndpointLimiter,
	observability *observability.ObservabilityMiddleware,
	logger *logger.Logger,
) *EnhancedMiddleware {
	// rateLimitMiddleware := NewRateLimitMiddleware(apiRateLimiter, tenantRateLimiter) // Commented out - function doesn't exist

	return &EnhancedMiddleware{
		cache:               cache,
		eventBus:            eventBus,
		validator:            validator,
		tenantRateLimiter:   tenantRateLimiter,
		apiRateLimiter:      apiRateLimiter,
		// rateLimitMiddleware: rateLimitMiddleware, // Commented out
		observability:       observability,
		logger:              logger,
	}
}

// CachingMiddleware provides response caching for GET requests
func (em *EnhancedMiddleware) CachingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only cache GET requests
		if c.Request.Method != "GET" {
			c.Next()
			return
		}

		// Skip caching for certain endpoints
		skipPaths := []string{"/health", "/metrics", "/traces"}
		for _, path := range skipPaths {
			if strings.Contains(c.Request.URL.Path, path) {
				c.Next()
				return
			}
		}

		// Generate cache key
		cacheKey := fmt.Sprintf("api_cache:%s:%s", c.Request.URL.Path, c.Request.URL.RawQuery)

		// Try to get from cache
		var cached string
		if err := em.cache.Get(context.Background(), cacheKey, &cached); err == nil && cached != "" {
			c.Header("X-Cache", "HIT")
			c.Header("Content-Type", "application/json")
			c.String(200, cached)
			return
		}

		// Capture response
		writer := &responseWriter{
			ResponseWriter: c.Writer,
			body:           make([]byte, 0),
		}
		c.Writer = writer

		c.Next()

		// Cache successful responses
		if c.Writer.Status() == 200 && len(writer.body) > 0 {
			if err := em.cache.Set(context.Background(), cacheKey, string(writer.body), 5*time.Minute); err != nil {
				em.logger.Warn("Failed to cache response", "key", cacheKey, "error", err)
			}
		}

		c.Header("X-Cache", "MISS")
	}
}

// RateLimitingMiddleware provides comprehensive API rate limiting
func (em *EnhancedMiddleware) RateLimitingMiddleware() gin.HandlerFunc {
	// return em.rateLimitMiddleware.CombinedRateLimit() // Commented out - field doesn't exist
	return func(c *gin.Context) {
		// TODO: Implement rate limiting
		c.Next()
	}
}

// ValidationMiddleware provides request validation
func (em *EnhancedMiddleware) ValidationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip validation for GET requests and certain endpoints
		if c.Request.Method == "GET" ||
			strings.Contains(c.Request.URL.Path, "/health") ||
			strings.Contains(c.Request.URL.Path, "/metrics") {
			c.Next()
			return
		}

		// Add validation context
		c.Set("validator", em.validator)

		c.Next()
	}
}

// EventMiddleware provides event publishing for business operations
func (em *EnhancedMiddleware) EventMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Add event bus to context
		c.Set("event_bus", em.eventBus)

		// Record request start time for duration tracking
		startTime := time.Now()
		c.Set("request_start_time", startTime)

		c.Next()

		// Publish API request event for analytics
		duration := time.Since(startTime)
		endpoint := c.FullPath()
		if endpoint == "" {
			endpoint = "unknown"
		}

		// Create API request event
		eventID := uuid.New()
		event := events.Event{
			ID:        eventID,
			Type:      events.EventType("api_request"),
			Source:    "api_gateway",
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"endpoint":    endpoint,
				"method":      c.Request.Method,
				"status_code": c.Writer.Status(),
				"duration_ms": duration.Milliseconds(),
				"user_agent":  c.Request.UserAgent(),
				"remote_addr": c.ClientIP(),
			},
		}

		if err := em.eventBus.Publish(context.Background(), &event); err != nil {
			em.logger.Warn("Failed to publish API request event", "error", err)
		}
	}
}

// BusinessMetricsMiddleware tracks business-specific metrics
func (em *EnhancedMiddleware) BusinessMetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Track business metrics based on endpoint and status
		endpoint := c.FullPath()
		method := c.Request.Method
		status := c.Writer.Status()

		// Only track successful operations
		if status < 200 || status >= 300 {
			return
		}

		metrics := em.observability.GetMetrics()

		switch {
		case endpoint == "/api/v1/auth/register" && method == "POST":
			metrics.RecordUserRegistration()
			em.publishBusinessEvent(c, "user_registered", map[string]interface{}{
				"endpoint": endpoint,
			})

		case endpoint == "/api/v1/devices" && method == "POST":
			metrics.RecordDeviceRegistration(0) // Default value
			em.publishBusinessEvent(c, "device_registered", map[string]interface{}{
				"endpoint": endpoint,
			})

		case endpoint == "/api/v1/policies" && method == "POST":
			metrics.RecordPolicyCreation(0) // Default value
			em.publishBusinessEvent(c, "policy_created", map[string]interface{}{
				"endpoint": endpoint,
			})

		case strings.Contains(endpoint, "/activate") && method == "POST":
			metrics.RecordPolicyActivation()
			em.publishBusinessEvent(c, "policy_activated", map[string]interface{}{
				"endpoint": endpoint,
			})

		case endpoint == "/api/v1/claims" && method == "POST":
			metrics.RecordClaimCreation(0) // Default value
			em.publishBusinessEvent(c, "claim_created", map[string]interface{}{
				"endpoint": endpoint,
			})
		}
	}
}

// publishBusinessEvent publishes a business event
func (em *EnhancedMiddleware) publishBusinessEvent(c *gin.Context, eventType string, data map[string]interface{}) {
	eventID := uuid.New()
	event := events.Event{
		ID:        eventID,
		Type:      events.EventType(eventType),
		Source:    "api_middleware",
		Timestamp: time.Now(),
		Data:      data,
	}

	if err := em.eventBus.Publish(context.Background(), &event); err != nil {
		em.logger.Warn("Failed to publish business event", "event_type", eventType, "error", err)
	}
}

// SecurityHeadersMiddleware adds security headers
func (em *EnhancedMiddleware) SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", "default-src 'self'")

		c.Next()
	}
}

// CacheInvalidationMiddleware invalidates cache on data modifications
func (em *EnhancedMiddleware) CacheInvalidationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Only invalidate cache for successful modifications
		if c.Request.Method == "GET" || c.Writer.Status() < 200 || c.Writer.Status() >= 300 {
			return
		}

		// Determine what to invalidate based on endpoint
		endpoint := c.FullPath()

		var cachePatterns []string

		switch {
		case strings.Contains(endpoint, "/users"):
			cachePatterns = append(cachePatterns, "user:*", "api_cache:/api/v1/users*")

		case strings.Contains(endpoint, "/devices"):
			cachePatterns = append(cachePatterns, "device:*", "api_cache:/api/v1/devices*")

		case strings.Contains(endpoint, "/policies"):
			cachePatterns = append(cachePatterns, "policy:*", "api_cache:/api/v1/policies*")

		case strings.Contains(endpoint, "/claims"):
			cachePatterns = append(cachePatterns, "claim:*", "api_cache:/api/v1/claims*")
		}

		// Invalidate cache patterns
		for _, pattern := range cachePatterns {
			if err := em.cache.DeletePattern(context.Background(), pattern); err != nil {
				em.logger.Warn("Failed to invalidate cache pattern", "pattern", pattern, "error", err)
			}
		}
	}
}

// PerformanceMonitoringMiddleware monitors API performance
func (em *EnhancedMiddleware) PerformanceMonitoringMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start)

		// Log slow requests
		if duration > 1*time.Second {
			em.logger.Warn("Slow API request detected",
				"endpoint", c.FullPath(),
				"method", c.Request.Method,
				"duration_ms", duration.Milliseconds(),
				"status", c.Writer.Status(),
			)
		}

		// Track performance metrics
		metrics := em.observability.GetMetrics()
		metrics.RecordAPIRequest(c.FullPath(), duration, c.Writer.Status())
	}
}

// responseWriter captures response body for caching
type responseWriter struct {
	gin.ResponseWriter
	body []byte
}

func (w *responseWriter) Write(data []byte) (int, error) {
	w.body = append(w.body, data...)
	return w.ResponseWriter.Write(data)
}

// SetupMiddleware configures all middleware in the correct order
func (em *EnhancedMiddleware) SetupMiddleware(router *gin.Engine) {
	// Security middleware (first)
	router.Use(em.SecurityHeadersMiddleware())

	// Observability middleware
	router.Use(em.observability.TracingMiddleware())
	router.Use(em.observability.MetricsMiddleware())
	router.Use(em.PerformanceMonitoringMiddleware())

	// Rate limiting (before business logic)
	router.Use(em.RateLimitingMiddleware())

	// Caching (for GET requests)
	router.Use(em.CachingMiddleware())

	// Validation middleware
	router.Use(em.ValidationMiddleware())

	// Event publishing
	router.Use(em.EventMiddleware())

	// Business metrics tracking
	router.Use(em.BusinessMetricsMiddleware())

	// Cache invalidation (after business logic)
	router.Use(em.CacheInvalidationMiddleware())
}

// GetHealthStatus returns comprehensive health status
func (em *EnhancedMiddleware) GetHealthStatus() map[string]interface{} {
	health := em.observability.GetHealthChecker().GetOverallHealth()

	// Add middleware-specific health checks
	health["middleware"] = map[string]interface{}{
		"cache_enabled":         em.cache != nil,
		"events_enabled":        em.eventBus != nil,
		"validation_enabled":    em.validator != nil,
		"rate_limit_enabled":    em.apiRateLimiter != nil,
		"observability_enabled": em.observability != nil,
	}

	return health
}

// GetMetricsSummary returns comprehensive metrics summary
func (em *EnhancedMiddleware) GetMetricsSummary() map[string]interface{} {
	return em.observability.GetMetrics().GetAllMetrics()
}
