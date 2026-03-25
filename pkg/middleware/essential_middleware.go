package middleware

import (
	"net/http"
	"strings"
	"time"

	"smartsure/pkg/cache"
	"smartsure/pkg/logger"
	"smartsure/pkg/ratelimit"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// EssentialMiddleware provides essential middleware for the SmartSure API
type EssentialMiddleware struct {
	rateLimiter     *ratelimit.RateLimiter
	endpointLimiter *ratelimit.APIEndpointLimiter
	cache           *cache.RedisCache
	logger          *logger.Logger
}

// NewEssentialMiddleware creates a new essential middleware instance
func NewEssentialMiddleware(
	rateLimiter *ratelimit.RateLimiter,
	endpointLimiter *ratelimit.APIEndpointLimiter,
	cache *cache.RedisCache,
	logger *logger.Logger,
) *EssentialMiddleware {
	return &EssentialMiddleware{
		rateLimiter:     rateLimiter,
		endpointLimiter: endpointLimiter,
		cache:           cache,
		logger:          logger,
	}
}

// CORSMiddleware handles Cross-Origin Resource Sharing
func (em *EssentialMiddleware) CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// Allow specific origins or all origins for development
		allowedOrigins := []string{
			"http://localhost:3000",
			"http://localhost:3001",
			"http://localhost:8080",
			"http://localhost:8081",
			"http://localhost:8082",
			"https://smartsure.com",
			"https://www.smartsure.com",
		}

		allowed := false
		for _, allowedOrigin := range allowedOrigins {
			if origin == allowedOrigin {
				allowed = true
				break
			}
		}

		if allowed || origin == "" {
			c.Header("Access-Control-Allow-Origin", origin)
		} else {
			c.Header("Access-Control-Allow-Origin", "*")
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, X-Requested-With, X-API-Key")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// SecurityHeadersMiddleware adds security headers
func (em *EssentialMiddleware) SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Prevent clickjacking
		c.Header("X-Frame-Options", "DENY")

		// Prevent MIME type sniffing
		c.Header("X-Content-Type-Options", "nosniff")

		// Enable XSS protection
		c.Header("X-XSS-Protection", "1; mode=block")

		// Strict Transport Security (HTTPS only)
		if c.Request.TLS != nil {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}

		// Content Security Policy
		c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self' data:; connect-src 'self'")

		// Referrer Policy
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		c.Next()
	}
}

// RateLimitingMiddleware provides rate limiting
func (em *EssentialMiddleware) RateLimitingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get client IP
		clientIP := c.ClientIP()

		// Get user ID if authenticated
		var userID *uuid.UUID
		if userIDValue, exists := c.Get("user_id"); exists {
			if id, ok := userIDValue.(uuid.UUID); ok {
				userID = &id
			}
		}

		// Check endpoint-specific rate limits
		method := c.Request.Method
		path := c.Request.URL.Path

		// Normalize path for rate limiting (remove IDs)
		normalizedPath := em.normalizePath(path)

		allowed := em.endpointLimiter.AllowEndpointRequest(method, normalizedPath, clientIP, userID)
		if !allowed {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":       "rate_limit_exceeded",
				"message":     "Too many requests. Please try again later.",
				"retry_after": 60, // seconds
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequestLoggingMiddleware logs HTTP requests
func (em *EssentialMiddleware) RequestLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get response status
		status := c.Writer.Status()

		// Get client IP
		clientIP := c.ClientIP()

		// Get user ID if available
		userID := ""
		if userIDValue, exists := c.Get("user_id"); exists {
			if id, ok := userIDValue.(uuid.UUID); ok {
				userID = id.String()
			}
		}

		// Build query string
		if raw != "" {
			path = path + "?" + raw
		}

		// Log request
		em.logger.Info("HTTP Request",
			"method", c.Request.Method,
			"path", path,
			"status", status,
			"latency", latency,
			"client_ip", clientIP,
			"user_id", userID,
			"user_agent", c.Request.UserAgent(),
		)
	}
}

// ErrorHandlingMiddleware provides centralized error handling
func (em *EssentialMiddleware) ErrorHandlingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// Handle errors if any
		if len(c.Errors) > 0 {
			err := c.Errors.Last()

			// Log error
			em.logger.Error("Request error",
				"error", err.Error(),
				"path", c.Request.URL.Path,
				"method", c.Request.Method,
				"client_ip", c.ClientIP(),
			)

			// Return appropriate error response
			switch err.Type {
			case gin.ErrorTypeBind:
				c.JSON(http.StatusBadRequest, gin.H{
					"error":   "validation_failed",
					"message": "Invalid request data",
					"details": err.Error(),
				})
			case gin.ErrorTypeRender:
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":   "render_failed",
					"message": "Failed to render response",
				})
			case gin.ErrorTypePublic:
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":   "internal_error",
					"message": err.Error(),
				})
			default:
				c.JSON(http.StatusInternalServerError, gin.H{
					"error":   "internal_error",
					"message": "An unexpected error occurred",
				})
			}
		}
	}
}

// HealthCheckMiddleware provides health check endpoint
func (em *EssentialMiddleware) HealthCheckMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.URL.Path == "/health" {
			// Perform health checks
			health := map[string]interface{}{
				"status":    "healthy",
				"service":   "smartsure-api",
				"version":   "1.0.0",
				"timestamp": time.Now().UTC(),
			}

			// Check Redis health
			if em.cache != nil {
				ctx := c.Request.Context()
				if err := em.cache.Health(ctx); err != nil {
					health["status"] = "degraded"
					health["redis"] = "unhealthy"
					health["redis_error"] = err.Error()
				} else {
					health["redis"] = "healthy"
				}
			}

			// Check rate limiter stats
			if em.rateLimiter != nil {
				health["rate_limiter"] = em.rateLimiter.GetStats()
			}

			c.JSON(http.StatusOK, health)
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequestIDMiddleware adds unique request ID to each request
func (em *EssentialMiddleware) RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}

		c.Header("X-Request-ID", requestID)
		c.Set("request_id", requestID)

		c.Next()
	}
}

// normalizePath normalizes API paths for rate limiting
func (em *EssentialMiddleware) normalizePath(path string) string {
	// Remove UUIDs and replace with placeholders
	path = strings.ReplaceAll(path, "/", "/")

	// Replace UUID patterns with placeholders
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if len(part) == 36 { // UUID length
			// Check if it's a valid UUID
			if _, err := uuid.Parse(part); err == nil {
				parts[i] = ":id"
			}
		}
	}

	return strings.Join(parts, "/")
}

// SetupEssentialMiddleware configures all essential middleware
func (em *EssentialMiddleware) SetupEssentialMiddleware(router *gin.Engine) {
	// Request ID (first)
	router.Use(em.RequestIDMiddleware())

	// Security headers
	router.Use(em.SecurityHeadersMiddleware())

	// CORS
	router.Use(em.CORSMiddleware())

	// Health check (before rate limiting)
	router.Use(em.HealthCheckMiddleware())

	// Rate limiting
	router.Use(em.RateLimitingMiddleware())

	// Request logging
	router.Use(em.RequestLoggingMiddleware())

	// Error handling (last)
	router.Use(em.ErrorHandlingMiddleware())
}
