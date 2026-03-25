package ratelimit

import (
	"context"
	"fmt"
	"sync"
	"time"

	"smartsure/pkg/cache"
	"smartsure/pkg/logger"

	"github.com/google/uuid"
	"golang.org/x/time/rate"
)

// RateLimiter provides rate limiting functionality
type RateLimiter struct {
	limits     map[string]*rate.Limiter
	mutex      sync.RWMutex
	cache      *cache.RedisCache
	logger     *logger.Logger
	defaultTPS int
	burstSize  int
}

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	DefaultTPS      int           // Transactions per second
	BurstSize       int           // Burst size
	CleanupInterval time.Duration // Cleanup interval for unused limiters
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(config RateLimitConfig, cache *cache.RedisCache, logger *logger.Logger) *RateLimiter {
	rl := &RateLimiter{
		limits:     make(map[string]*rate.Limiter),
		cache:      cache,
		logger:     logger,
		defaultTPS: config.DefaultTPS,
		burstSize:  config.BurstSize,
	}

	// Start cleanup goroutine
	go rl.cleanup(config.CleanupInterval)

	return rl
}

// Allow checks if a request is allowed for the given key
func (rl *RateLimiter) Allow(key string) bool {
	limiter := rl.getLimiter(key)
	allowed := limiter.Allow()

	if !allowed {
		rl.logger.Warn("Rate limit exceeded", "key", key)
	}

	return allowed
}

// AllowN checks if N requests are allowed for the given key
func (rl *RateLimiter) AllowN(key string, n int) bool {
	limiter := rl.getLimiter(key)
	allowed := limiter.AllowN(time.Now(), n)

	if !allowed {
		rl.logger.Warn("Rate limit exceeded for batch", "key", key, "requested", n)
	}

	return allowed
}

// Reserve reserves a token for future use
func (rl *RateLimiter) Reserve(key string) *rate.Reservation {
	limiter := rl.getLimiter(key)
	return limiter.Reserve()
}

// Wait waits until a request can be made
func (rl *RateLimiter) Wait(ctx context.Context, key string) error {
	limiter := rl.getLimiter(key)
	return limiter.Wait(ctx)
}

// getLimiter gets or creates a limiter for the given key
func (rl *RateLimiter) getLimiter(key string) *rate.Limiter {
	rl.mutex.RLock()
	limiter, exists := rl.limits[key]
	rl.mutex.RUnlock()

	if exists {
		return limiter
	}

	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	// Double-check after acquiring write lock
	if limiter, exists := rl.limits[key]; exists {
		return limiter
	}

	// Create new limiter
	limiter = rate.NewLimiter(rate.Limit(rl.defaultTPS), rl.burstSize)
	rl.limits[key] = limiter

	rl.logger.Debug("Created new rate limiter", "key", key, "tps", rl.defaultTPS, "burst", rl.burstSize)

	return limiter
}

// SetLimit sets a custom limit for a specific key
func (rl *RateLimiter) SetLimit(key string, tps int, burst int) {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	rl.limits[key] = rate.NewLimiter(rate.Limit(tps), burst)
	rl.logger.Info("Custom rate limit set", "key", key, "tps", tps, "burst", burst)
}

// cleanup removes unused limiters periodically
func (rl *RateLimiter) cleanup(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		rl.mutex.Lock()

		// Remove limiters that haven't been used recently
		// This is a simple implementation - in production, you'd track last access time
		if len(rl.limits) > 1000 { // Arbitrary threshold
			rl.logger.Info("Cleaning up rate limiters", "count", len(rl.limits))
			// Clear half of the limiters (simple strategy)
			newLimits := make(map[string]*rate.Limiter)
			count := 0
			for k, v := range rl.limits {
				if count < len(rl.limits)/2 {
					newLimits[k] = v
					count++
				}
			}
			rl.limits = newLimits
		}

		rl.mutex.Unlock()
	}
}

// GetStats returns rate limiter statistics
func (rl *RateLimiter) GetStats() map[string]interface{} {
	rl.mutex.RLock()
	defer rl.mutex.RUnlock()

	return map[string]interface{}{
		"active_limiters": len(rl.limits),
		"default_tps":     rl.defaultTPS,
		"burst_size":      rl.burstSize,
	}
}

// TenantRateLimiter provides tenant-specific rate limiting
type TenantRateLimiter struct {
	rateLimiter *RateLimiter
	cache       *cache.RedisCache
	logger      *logger.Logger
}

// TenantLimits defines rate limits for different tenant tiers
type TenantLimits struct {
	TierName        string `json:"tier_name"`
	RequestsPerHour int    `json:"requests_per_hour"`
	BurstSize       int    `json:"burst_size"`
	ConcurrentUsers int    `json:"concurrent_users"`
}

// DefaultTenantLimits returns default limits for different tenant tiers
func DefaultTenantLimits() map[string]TenantLimits {
	return map[string]TenantLimits{
		"basic": {
			TierName:        "basic",
			RequestsPerHour: 1000,
			BurstSize:       50,
			ConcurrentUsers: 10,
		},
		"standard": {
			TierName:        "standard",
			RequestsPerHour: 5000,
			BurstSize:       100,
			ConcurrentUsers: 50,
		},
		"premium": {
			TierName:        "premium",
			RequestsPerHour: 20000,
			BurstSize:       200,
			ConcurrentUsers: 200,
		},
		"enterprise": {
			TierName:        "enterprise",
			RequestsPerHour: 100000,
			BurstSize:       500,
			ConcurrentUsers: 1000,
		},
	}
}

// NewTenantRateLimiter creates a new tenant-specific rate limiter
func NewTenantRateLimiter(rateLimiter *RateLimiter, cache *cache.RedisCache, logger *logger.Logger) *TenantRateLimiter {
	return &TenantRateLimiter{
		rateLimiter: rateLimiter,
		cache:       cache,
		logger:      logger,
	}
}

// AllowTenantRequest checks if a tenant request is allowed
func (trl *TenantRateLimiter) AllowTenantRequest(ctx context.Context, tenantID uuid.UUID, userID uuid.UUID) (bool, error) {
	// Get tenant limits
	limits, err := trl.getTenantLimits(ctx, tenantID)
	if err != nil {
		trl.logger.Error("Failed to get tenant limits", "tenant_id", tenantID, "error", err)
		// Allow request if we can't get limits (fail open)
		return true, nil
	}

	// Check tenant-level rate limit
	tenantKey := fmt.Sprintf("tenant:%s", tenantID.String())
	tps := limits.RequestsPerHour / 3600 // Convert hourly to per-second
	if tps < 1 {
		tps = 1
	}

	trl.rateLimiter.SetLimit(tenantKey, tps, limits.BurstSize)

	if !trl.rateLimiter.Allow(tenantKey) {
		trl.logger.Warn("Tenant rate limit exceeded", "tenant_id", tenantID)
		return false, nil
	}

	// Check user-level rate limit within tenant
	userKey := fmt.Sprintf("tenant:%s:user:%s", tenantID.String(), userID.String())
	userTPS := tps / 10 // User gets 1/10th of tenant limit
	if userTPS < 1 {
		userTPS = 1
	}

	trl.rateLimiter.SetLimit(userKey, userTPS, limits.BurstSize/5)

	if !trl.rateLimiter.Allow(userKey) {
		trl.logger.Warn("User rate limit exceeded", "tenant_id", tenantID, "user_id", userID)
		return false, nil
	}

	return true, nil
}

// getTenantLimits retrieves tenant limits from cache or defaults
func (trl *TenantRateLimiter) getTenantLimits(ctx context.Context, tenantID uuid.UUID) (*TenantLimits, error) {
	// Try to get from cache first
	var limits TenantLimits
	err := trl.cache.Get(ctx, fmt.Sprintf("tenant_limits:%s", tenantID.String()), &limits)
	if err == nil {
		return &limits, nil
	}

	// If not in cache, get from database or use default
	// For now, return standard tier as default
	defaultLimits := DefaultTenantLimits()["standard"]

	// Cache the limits
	trl.cache.Set(ctx, fmt.Sprintf("tenant_limits:%s", tenantID.String()), defaultLimits, 1*time.Hour)

	return &defaultLimits, nil
}

// UpdateTenantLimits updates rate limits for a tenant
func (trl *TenantRateLimiter) UpdateTenantLimits(ctx context.Context, tenantID uuid.UUID, limits TenantLimits) error {
	key := fmt.Sprintf("tenant_limits:%s", tenantID.String())
	err := trl.cache.Set(ctx, key, limits, 24*time.Hour)
	if err != nil {
		return fmt.Errorf("failed to update tenant limits: %w", err)
	}

	trl.logger.Info("Tenant limits updated",
		"tenant_id", tenantID,
		"tier", limits.TierName,
		"requests_per_hour", limits.RequestsPerHour)

	return nil
}

// APIEndpointLimiter provides endpoint-specific rate limiting
type APIEndpointLimiter struct {
	rateLimiter *RateLimiter
	logger      *logger.Logger
}

// EndpointLimits defines limits for specific API endpoints
type EndpointLimits struct {
	Endpoint       string `json:"endpoint"`
	RequestsPerMin int    `json:"requests_per_minute"`
	BurstSize      int    `json:"burst_size"`
	RequiresAuth   bool   `json:"requires_auth"`
}

// DefaultEndpointLimits returns default limits for API endpoints
func DefaultEndpointLimits() map[string]EndpointLimits {
	return map[string]EndpointLimits{
		"POST:/auth/login": {
			Endpoint:       "POST:/auth/login",
			RequestsPerMin: 10,
			BurstSize:      5,
			RequiresAuth:   false,
		},
		"POST:/auth/register": {
			Endpoint:       "POST:/auth/register",
			RequestsPerMin: 5,
			BurstSize:      2,
			RequiresAuth:   false,
		},
		"POST:/devices": {
			Endpoint:       "POST:/devices",
			RequestsPerMin: 60,
			BurstSize:      10,
			RequiresAuth:   true,
		},
		"POST:/policies": {
			Endpoint:       "POST:/policies",
			RequestsPerMin: 30,
			BurstSize:      5,
			RequiresAuth:   true,
		},
		"POST:/claims": {
			Endpoint:       "POST:/claims",
			RequestsPerMin: 20,
			BurstSize:      3,
			RequiresAuth:   true,
		},
		"GET:/health": {
			Endpoint:       "GET:/health",
			RequestsPerMin: 300,
			BurstSize:      50,
			RequiresAuth:   false,
		},
	}
}

// NewAPIEndpointLimiter creates a new endpoint-specific rate limiter
func NewAPIEndpointLimiter(rateLimiter *RateLimiter, logger *logger.Logger) *APIEndpointLimiter {
	return &APIEndpointLimiter{
		rateLimiter: rateLimiter,
		logger:      logger,
	}
}

// AllowEndpointRequest checks if a request to a specific endpoint is allowed
func (ael *APIEndpointLimiter) AllowEndpointRequest(method, path, clientIP string, userID *uuid.UUID) bool {
	endpoint := fmt.Sprintf("%s:%s", method, path)
	limits, exists := DefaultEndpointLimits()[endpoint]

	if !exists {
		// Use default limits for unknown endpoints
		limits = EndpointLimits{
			Endpoint:       endpoint,
			RequestsPerMin: 60,
			BurstSize:      10,
			RequiresAuth:   true,
		}
	}

	// Create rate limit key based on endpoint and client
	var key string
	if userID != nil {
		key = fmt.Sprintf("endpoint:%s:user:%s", endpoint, userID.String())
	} else {
		key = fmt.Sprintf("endpoint:%s:ip:%s", endpoint, clientIP)
	}

	// Set endpoint-specific limits
	tps := limits.RequestsPerMin / 60 // Convert per-minute to per-second
	if tps < 1 {
		tps = 1
	}

	ael.rateLimiter.SetLimit(key, tps, limits.BurstSize)

	allowed := ael.rateLimiter.Allow(key)

	if !allowed {
		ael.logger.Warn("Endpoint rate limit exceeded",
			"endpoint", endpoint,
			"client_ip", clientIP,
			"user_id", userID)
	}

	return allowed
}

// CircuitBreaker provides circuit breaker functionality
type CircuitBreaker struct {
	name         string
	maxFailures  int
	resetTimeout time.Duration
	failures     int
	lastFailTime time.Time
	state        string // "closed", "open", "half-open"
	mutex        sync.RWMutex
	logger       *logger.Logger
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(name string, maxFailures int, resetTimeout time.Duration, logger *logger.Logger) *CircuitBreaker {
	return &CircuitBreaker{
		name:         name,
		maxFailures:  maxFailures,
		resetTimeout: resetTimeout,
		state:        "closed",
		logger:       logger,
	}
}

// Call executes a function with circuit breaker protection
func (cb *CircuitBreaker) Call(fn func() error) error {
	cb.mutex.RLock()
	state := cb.state
	lastFailTime := cb.lastFailTime
	cb.mutex.RUnlock()

	// Check if circuit should be half-open
	if state == "open" && time.Since(lastFailTime) > cb.resetTimeout {
		cb.mutex.Lock()
		cb.state = "half-open"
		cb.mutex.Unlock()
		cb.logger.Info("Circuit breaker transitioning to half-open", "name", cb.name)
		state = "half-open"
	}

	// Reject if circuit is open
	if state == "open" {
		return fmt.Errorf("circuit breaker %s is open", cb.name)
	}

	// Execute function
	err := fn()

	cb.mutex.Lock()
	defer cb.mutex.Unlock()

	if err != nil {
		cb.failures++
		cb.lastFailTime = time.Now()

		if cb.failures >= cb.maxFailures {
			cb.state = "open"
			cb.logger.Warn("Circuit breaker opened",
				"name", cb.name,
				"failures", cb.failures,
				"max_failures", cb.maxFailures)
		}

		return err
	}

	// Success - reset if we were half-open
	if cb.state == "half-open" {
		cb.state = "closed"
		cb.failures = 0
		cb.logger.Info("Circuit breaker closed", "name", cb.name)
	}

	return nil
}

// GetState returns the current circuit breaker state
func (cb *CircuitBreaker) GetState() string {
	cb.mutex.RLock()
	defer cb.mutex.RUnlock()
	return cb.state
}

// GetStats returns circuit breaker statistics
func (cb *CircuitBreaker) GetStats() map[string]interface{} {
	cb.mutex.RLock()
	defer cb.mutex.RUnlock()

	return map[string]interface{}{
		"name":           cb.name,
		"state":          cb.state,
		"failures":       cb.failures,
		"max_failures":   cb.maxFailures,
		"last_fail_time": cb.lastFailTime,
		"reset_timeout":  cb.resetTimeout,
	}
}
