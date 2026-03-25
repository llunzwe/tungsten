package external

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// FallbackStrategy implements multi-tier fallback system
type FallbackStrategy struct {
	tier1 OpenAIAPI      // Primary: OpenAI API
	tier2 LocalML        // Secondary: Local ML models
	tier3 RuleBased     // Tertiary: Rule-based logic
	tier4 Manual        // Final: Human review
	
	circuitBreaker *CircuitBreaker
	logger         *logrus.Logger
}

// OpenAIAPI represents the OpenAI API tier
type OpenAIAPI interface {
	Process(ctx context.Context, request interface{}) (interface{}, error)
	IsAvailable() bool
}

// LocalML represents local ML models tier
type LocalML interface {
	Process(ctx context.Context, request interface{}) (interface{}, error)
	IsAvailable() bool
}

// RuleBased represents rule-based logic tier
type RuleBased interface {
	Process(ctx context.Context, request interface{}) (interface{}, error)
	IsAvailable() bool
}

// Manual represents manual review tier
type Manual interface {
	QueueForReview(ctx context.Context, request interface{}) error
}

// CircuitBreaker implements circuit breaker pattern
type CircuitBreaker struct {
	mu sync.RWMutex
	
	state          string // closed, open, half-open
	failureCount   int
	successCount   int
	lastFailure    time.Time
	openUntil      time.Time
	
	// Configuration
	maxFailures    int
	resetTimeout   time.Duration
	halfOpenMax    int
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(maxFailures int, resetTimeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:        "closed",
		maxFailures: maxFailures,
		resetTimeout: resetTimeout,
		halfOpenMax:  3,
	}
}

// Call executes a function with circuit breaker protection
func (cb *CircuitBreaker) Call(ctx context.Context, fn func() error) error {
	cb.mu.Lock()
	
	// Check if circuit is open
	if cb.state == "open" {
		if time.Now().After(cb.openUntil) {
			// Try to transition to half-open
			cb.state = "half-open"
			cb.successCount = 0
			cb.mu.Unlock()
		} else {
			cb.mu.Unlock()
			return fmt.Errorf("circuit breaker is open")
		}
	}
	
	cb.mu.Unlock()
	
	// Execute the function
	err := fn()
	
	cb.mu.Lock()
	defer cb.mu.Unlock()
	
	if err != nil {
		// Record failure
		cb.failureCount++
		cb.lastFailure = time.Now()
		
		if cb.state == "half-open" {
			// Half-open failed, go back to open
			cb.state = "open"
			cb.openUntil = time.Now().Add(cb.resetTimeout)
			cb.failureCount = 0
		} else if cb.failureCount >= cb.maxFailures {
			// Too many failures, open the circuit
			cb.state = "open"
			cb.openUntil = time.Now().Add(cb.resetTimeout)
		}
	} else {
		// Record success
		cb.successCount++
		cb.failureCount = 0
		
		if cb.state == "half-open" {
			if cb.successCount >= cb.halfOpenMax {
				// Enough successes, close the circuit
				cb.state = "closed"
				cb.successCount = 0
			}
		}
	}
	
	return err
}

// GetState returns the current circuit breaker state
func (cb *CircuitBreaker) GetState() string {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// NewFallbackStrategy creates a new fallback strategy
func NewFallbackStrategy(
	tier1 OpenAIAPI,
	tier2 LocalML,
	tier3 RuleBased,
	tier4 Manual,
	logger *logrus.Logger,
) *FallbackStrategy {
	return &FallbackStrategy{
		tier1:          tier1,
		tier2:          tier2,
		tier3:          tier3,
		tier4:          tier4,
		circuitBreaker: NewCircuitBreaker(5, 30*time.Second),
		logger:         logger,
	}
}

// Process processes a request with fallback strategy
func (fs *FallbackStrategy) Process(ctx context.Context, request interface{}) (interface{}, error) {
	// Tier 1: Try OpenAI API
	if fs.tier1 != nil && fs.tier1.IsAvailable() {
		var result interface{}
		var err error
		
		callErr := fs.circuitBreaker.Call(ctx, func() error {
			result, err = fs.tier1.Process(ctx, request)
			return err
		})
		
		if callErr == nil && err == nil {
			fs.logger.Debug("Request processed by Tier 1 (OpenAI API)")
			return result, nil
		}
		
		fs.logger.Warn("Tier 1 (OpenAI API) failed, trying fallback", "error", err)
	}
	
	// Tier 2: Try Local ML
	if fs.tier2 != nil && fs.tier2.IsAvailable() {
		result, err := fs.tier2.Process(ctx, request)
		if err == nil {
			fs.logger.Debug("Request processed by Tier 2 (Local ML)")
			return result, nil
		}
		fs.logger.Warn("Tier 2 (Local ML) failed, trying fallback", "error", err)
	}
	
	// Tier 3: Try Rule-based
	if fs.tier3 != nil && fs.tier3.IsAvailable() {
		result, err := fs.tier3.Process(ctx, request)
		if err == nil {
			fs.logger.Debug("Request processed by Tier 3 (Rule-based)")
			return result, nil
		}
		fs.logger.Warn("Tier 3 (Rule-based) failed, trying fallback", "error", err)
	}
	
	// Tier 4: Queue for manual review
	if fs.tier4 != nil {
		err := fs.tier4.QueueForReview(ctx, request)
		if err == nil {
			fs.logger.Info("Request queued for Tier 4 (Manual review)")
			return map[string]interface{}{
				"status":  "queued_for_review",
				"message": "Request has been queued for manual review",
			}, nil
		}
		fs.logger.Error("Tier 4 (Manual review) failed", "error", err)
	}
	
	return nil, fmt.Errorf("all fallback tiers failed")
}

// OpenAIClientFallback implements OpenAIAPI interface for fallback
type OpenAIClientFallback struct {
	client *OpenAIClient
}

// NewOpenAIClientFallback creates a new OpenAI client fallback
func NewOpenAIClientFallback(client *OpenAIClient) *OpenAIClientFallback {
	return &OpenAIClientFallback{
		client: client,
	}
}

// Process processes a request using OpenAI API
func (f *OpenAIClientFallback) Process(ctx context.Context, request interface{}) (interface{}, error) {
	// Convert request to ChatCompletionRequest
	req, ok := request.(ChatCompletionRequest)
	if !ok {
		return nil, fmt.Errorf("invalid request type")
	}
	
	response, err := f.client.CreateChatCompletion(ctx, req)
	if err != nil {
		return nil, err
	}
	
	return response, nil
}

// IsAvailable checks if OpenAI API is available
func (f *OpenAIClientFallback) IsAvailable() bool {
	return f.client != nil && f.client.IsEnabled()
}

// MockLocalML implements LocalML interface for testing/fallback
type MockLocalML struct {
	available bool
}

// NewMockLocalML creates a new mock local ML
func NewMockLocalML(available bool) *MockLocalML {
	return &MockLocalML{
		available: available,
	}
}

// Process processes a request using local ML
func (m *MockLocalML) Process(ctx context.Context, request interface{}) (interface{}, error) {
	// In production, this would use actual local ML models
	// For now, return a basic response
	return map[string]interface{}{
		"source": "local_ml",
		"result": "processed_by_local_model",
	}, nil
}

// IsAvailable checks if local ML is available
func (m *MockLocalML) IsAvailable() bool {
	return m.available
}

// MockRuleBased implements RuleBased interface
type MockRuleBased struct {
	available bool
}

// NewMockRuleBased creates a new mock rule-based processor
func NewMockRuleBased(available bool) *MockRuleBased {
	return &MockRuleBased{
		available: available,
	}
}

// Process processes a request using rule-based logic
func (r *MockRuleBased) Process(ctx context.Context, request interface{}) (interface{}, error) {
	// In production, this would use actual rule-based logic
	return map[string]interface{}{
		"source": "rule_based",
		"result": "processed_by_rules",
	}, nil
}

// IsAvailable checks if rule-based processor is available
func (r *MockRuleBased) IsAvailable() bool {
	return r.available
}

// MockManualReview implements Manual interface
type MockManualReview struct {
	queue []interface{}
	mu    sync.Mutex
}

// NewMockManualReview creates a new mock manual review queue
func NewMockManualReview() *MockManualReview {
	return &MockManualReview{
		queue: make([]interface{}, 0),
	}
}

// QueueForReview queues a request for manual review
func (m *MockManualReview) QueueForReview(ctx context.Context, request interface{}) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.queue = append(m.queue, request)
	return nil
}

// GetQueue returns the current queue
func (m *MockManualReview) GetQueue() []interface{} {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	queue := make([]interface{}, len(m.queue))
	copy(queue, m.queue)
	return queue
}

