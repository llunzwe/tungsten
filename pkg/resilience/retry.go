package resilience

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// RetryConfig holds configuration for retry behavior
type RetryConfig struct {
	MaxAttempts     int
	InitialDelay    time.Duration
	MaxDelay        time.Duration
	Multiplier      float64
	Jitter          bool
	RetryableErrors func(error) bool
	Logger          *logrus.Logger
}

// DefaultRetryConfig returns a default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     30 * time.Second,
		Multiplier:   2.0,
		Jitter:       true,
		RetryableErrors: func(err error) bool {
			// Default: retry on network errors and timeouts
			if err == nil {
				return false
			}
			errMsg := err.Error()
			return containsAny(errMsg, []string{
				"connection refused",
				"connection reset",
				"timeout",
				"temporarily unavailable",
				"service unavailable",
				"internal server error",
				"bad gateway",
				"gateway timeout",
			})
		},
		Logger: logrus.New(),
	}
}

// Retry executes a function with exponential backoff retry logic
func Retry(ctx context.Context, config RetryConfig, fn func() error) error {
	if config.MaxAttempts <= 0 {
		config.MaxAttempts = 1
	}

	var lastErr error
	delay := config.InitialDelay

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		// Check if context is cancelled
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Execute the function
		err := fn()
		if err == nil {
			return nil // Success
		}

		lastErr = err

		// Check if error is retryable
		if config.RetryableErrors != nil && !config.RetryableErrors(err) {
			config.Logger.WithFields(logrus.Fields{
				"attempt": attempt,
				"error":   err.Error(),
			}).Debug("Error is not retryable, stopping retry")
			return err
		}

		// Don't retry on last attempt
		if attempt == config.MaxAttempts {
			break
		}

		config.Logger.WithFields(logrus.Fields{
			"attempt": attempt,
			"max_attempts": config.MaxAttempts,
			"delay":   delay.String(),
			"error":   err.Error(),
		}).Warn("Operation failed, retrying")

		// Wait before retrying
		if err := waitWithContext(ctx, delay); err != nil {
			return err
		}

		// Calculate next delay
		delay = time.Duration(float64(delay) * config.Multiplier)
		if delay > config.MaxDelay {
			delay = config.MaxDelay
		}

		// Add jitter
		if config.Jitter {
			jitter := time.Duration(rand.Int63n(int64(delay / 4)))
			delay += jitter
		}
	}

	return fmt.Errorf("operation failed after %d attempts: %w", config.MaxAttempts, lastErr)
}

// RetryWithCircuitBreaker combines retry logic with circuit breaker protection
func RetryWithCircuitBreaker(ctx context.Context, breaker *CircuitBreaker, config RetryConfig, fn func() error) error {
	return breaker.Execute(ctx, func() error {
		return Retry(ctx, config, fn)
	})
}

// waitWithContext waits for the specified duration or until context is cancelled
func waitWithContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// containsAny checks if the string contains any of the substrings
func containsAny(s string, substrings []string) bool {
	for _, substr := range substrings {
		if len(s) >= len(substr) && contains(s, substr) {
			return true
		}
	}
	return false
}

// contains checks if substring is in string
func contains(s, substr string) bool {
	return len(s) >= len(substr) && findIndex(s, substr) >= 0
}

// findIndex finds the index of substring in string
func findIndex(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// ExponentialBackoff calculates delay for exponential backoff
func ExponentialBackoff(attempt int, initialDelay time.Duration, maxDelay time.Duration, multiplier float64) time.Duration {
	if attempt <= 1 {
		return initialDelay
	}

	delay := float64(initialDelay) * math.Pow(multiplier, float64(attempt-1))
	if delay > float64(maxDelay) {
		delay = float64(maxDelay)
	}

	return time.Duration(delay)
}

// ResilienceManager combines multiple resilience patterns
type ResilienceManager struct {
	circuitBreakers map[string]*CircuitBreaker
	retryConfig     RetryConfig
	logger          *logrus.Logger
	mu              sync.RWMutex
}

// NewResilienceManager creates a new resilience manager
func NewResilienceManager(logger *logrus.Logger) *ResilienceManager {
	return &ResilienceManager{
		circuitBreakers: make(map[string]*CircuitBreaker),
		retryConfig:     DefaultRetryConfig(),
		logger:          logger,
	}
}

// GetBreaker gets or creates a circuit breaker for a service
func (rm *ResilienceManager) GetBreaker(serviceName string) *CircuitBreaker {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	
	if breaker, exists := rm.circuitBreakers[serviceName]; exists {
		return breaker
	}
	
	breaker := NewCircuitBreaker(CircuitBreakerConfig{
		FailureThreshold: 5,
		SuccessThreshold: 2,
		TimeoutDuration:  60 * time.Second,
	})
	rm.circuitBreakers[serviceName] = breaker
	return breaker
}

// ExecuteWithResilience executes a function with full resilience protection
func (rm *ResilienceManager) ExecuteWithResilience(ctx context.Context, serviceName string, fn func() error) error {
	breaker := rm.GetBreaker(serviceName)
	return RetryWithCircuitBreaker(ctx, breaker, rm.retryConfig, fn)
}

// GetServiceStats returns resilience statistics for a specific service
func (rm *ResilienceManager) GetServiceStats(serviceName string) (map[string]interface{}, bool) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	breaker, exists := rm.circuitBreakers[serviceName]
	if !exists {
		return nil, false
	}

	stats := map[string]interface{}{
		"state": breaker.GetState(),
	}
	return stats, true
}

// GetAllStats returns statistics for all services
func (rm *ResilienceManager) GetAllStats() map[string]interface{} {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	
	allStats := make(map[string]interface{})
	for name, breaker := range rm.circuitBreakers {
		allStats[name] = map[string]interface{}{
			"state": breaker.GetState(),
		}
	}
	return map[string]interface{}{
		"circuit_breakers": allStats,
		"retry_config": map[string]interface{}{
			"max_attempts":  rm.retryConfig.MaxAttempts,
			"initial_delay": rm.retryConfig.InitialDelay.String(),
			"max_delay":     rm.retryConfig.MaxDelay.String(),
			"multiplier":    rm.retryConfig.Multiplier,
			"jitter":        rm.retryConfig.Jitter,
		},
	}
}
