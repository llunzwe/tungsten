// Package middleware provides enterprise-grade CORS middleware
package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CORSConfig holds CORS configuration
type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	ExposedHeaders   []string
	AllowCredentials bool
	MaxAge           int
}

// DefaultCORSConfig returns a secure default CORS configuration
func DefaultCORSConfig() *CORSConfig {
	return &CORSConfig{
		AllowedOrigins:   []string{}, // Empty by default - must be explicitly configured
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowedHeaders:   []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID", "X-Tenant-ID"},
		ExposedHeaders:   []string{"Content-Length", "Content-Type", "X-Request-ID", "X-Trace-ID"},
		AllowCredentials: true,
		MaxAge:           86400, // 24 hours
	}
}

// NewEnterpriseCORS creates enterprise-grade CORS middleware with strict validation
func NewEnterpriseCORS(config *CORSConfig, logger *zap.Logger) gin.HandlerFunc {
	if config == nil {
		config = DefaultCORSConfig()
	}

	// Pre-process allowed origins for efficiency
	allowedOrigins := make([]string, 0, len(config.AllowedOrigins))
	for _, origin := range config.AllowedOrigins {
		// Filter out wildcard if credentials are allowed (security requirement)
		if origin == "*" && config.AllowCredentials {
			logger.Warn("wildcard origin (*) not allowed with credentials, skipping")
			continue
		}
		allowedOrigins = append(allowedOrigins, strings.ToLower(origin))
	}

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// No origin header - not a CORS request
		if origin == "" {
			c.Next()
			return
		}

		// Strict origin validation
		allowed := false
		matchedOrigin := ""

		for _, pattern := range allowedOrigins {
			if matchOrigin(strings.ToLower(origin), pattern) {
				allowed = true
				matchedOrigin = pattern
				break
			}
		}

		if !allowed {
			logger.Warn("CORS origin not allowed",
				zap.String("origin", origin),
				zap.String("path", c.Request.URL.Path),
				zap.String("client_ip", c.ClientIP()),
			)
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error":   "forbidden",
				"message": "Origin not allowed",
			})
			return
		}

		// Set CORS headers
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Vary", "Origin")

		if len(config.AllowedMethods) > 0 {
			c.Header("Access-Control-Allow-Methods", strings.Join(config.AllowedMethods, ", "))
		}

		if len(config.AllowedHeaders) > 0 {
			c.Header("Access-Control-Allow-Headers", strings.Join(config.AllowedHeaders, ", "))
		}

		if len(config.ExposedHeaders) > 0 {
			c.Header("Access-Control-Expose-Headers", strings.Join(config.ExposedHeaders, ", "))
		}

		if config.AllowCredentials {
			c.Header("Access-Control-Allow-Credentials", "true")
		}

		if config.MaxAge > 0 {
			c.Header("Access-Control-Max-Age", strconv.Itoa(config.MaxAge))
		}

		// Handle preflight request
		if c.Request.Method == "OPTIONS" {
			logger.Debug("CORS preflight request",
				zap.String("origin", origin),
				zap.String("matched_pattern", matchedOrigin),
			)
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// matchOrigin checks if an origin matches a pattern
// Supports exact match and wildcard subdomains (e.g., *.example.com)
func matchOrigin(origin, pattern string) bool {
	origin = strings.ToLower(origin)
	pattern = strings.ToLower(pattern)

	// Exact match
	if pattern == origin {
		return true
	}

	// Wildcard match for subdomains
	if strings.HasPrefix(pattern, "*.") {
		suffix := pattern[1:] // .example.com
		return strings.HasSuffix(origin, suffix)
	}

	return false
}

// CORSMiddleware is a simplified CORS middleware for common use cases
func CORSMiddleware(allowedOrigins []string) gin.HandlerFunc {
	config := &CORSConfig{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Request-ID"},
		AllowCredentials: true,
		MaxAge:           86400,
	}
	return NewEnterpriseCORS(config, zap.NewNop())
}
