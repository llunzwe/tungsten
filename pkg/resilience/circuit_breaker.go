package resilience

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	// ErrCircuitBreakerOpen is returned when circuit breaker is open
	ErrCircuitBreakerOpen = errors.New("circuit breaker is open")
	// ErrCircuitBreakerHalfOpen is returned when circuit breaker is half-open
	ErrCircuitBreakerHalfOpen = errors.New("circuit breaker is half-open")
)

// CircuitBreakerState represents the state of a circuit breaker
type CircuitBreakerState string

const (
	StateClosed   CircuitBreakerState = "closed"
	StateOpen     CircuitBreakerState = "open"
	StateHalfOpen CircuitBreakerState = "half-open"
)

// CircuitBreakerConfig holds circuit breaker configuration
type CircuitBreakerConfig struct {
	FailureThreshold    int           // Number of failures before opening
	SuccessThreshold    int           // Number of successes in half-open to close
	Timeout             time.Duration // Time to wait before attempting half-open
	TimeoutDuration     time.Duration // Duration circuit stays open
	OnStateChange       func(from, to CircuitBreakerState)
}

// CircuitBreaker implements the circuit breaker pattern
type CircuitBreaker struct {
	config          CircuitBreakerConfig
	state           CircuitBreakerState
	failureCount    int
	successCount    int
	lastFailureTime time.Time
	mu              sync.RWMutex
}

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(config CircuitBreakerConfig) *CircuitBreaker {
	if config.FailureThreshold == 0 {
		config.FailureThreshold = 5
	}
	if config.SuccessThreshold == 0 {
		config.SuccessThreshold = 2
	}
	if config.TimeoutDuration == 0 {
		config.TimeoutDuration = 60 * time.Second
	}

	return &CircuitBreaker{
		config: config,
		state:  StateClosed,
	}
}

// Execute executes a function with circuit breaker protection
func (cb *CircuitBreaker) Execute(ctx context.Context, fn func() error) error {
	cb.mu.Lock()
	state := cb.state
	cb.mu.Unlock()

	// Check if circuit breaker is open
	if state == StateOpen {
		// Check if timeout has passed
		cb.mu.Lock()
		if time.Since(cb.lastFailureTime) >= cb.config.TimeoutDuration {
			cb.state = StateHalfOpen
			cb.successCount = 0
			cb.mu.Unlock()
			if cb.config.OnStateChange != nil {
				cb.config.OnStateChange(StateOpen, StateHalfOpen)
			}
			state = StateHalfOpen
		} else {
			cb.mu.Unlock()
			return ErrCircuitBreakerOpen
		}
	}

	// Execute function
	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		// Operation failed
		cb.failureCount++
		cb.lastFailureTime = time.Now()

		if cb.state == StateHalfOpen {
			// Half-open: any failure opens the circuit
			cb.state = StateOpen
			cb.successCount = 0
			if cb.config.OnStateChange != nil {
				cb.config.OnStateChange(StateHalfOpen, StateOpen)
			}
		} else if cb.failureCount >= cb.config.FailureThreshold {
			// Closed: too many failures, open the circuit
			cb.state = StateOpen
			if cb.config.OnStateChange != nil {
				cb.config.OnStateChange(StateClosed, StateOpen)
			}
		}
	} else {
		// Operation succeeded
		cb.failureCount = 0

		if cb.state == StateHalfOpen {
			cb.successCount++
			if cb.successCount >= cb.config.SuccessThreshold {
				// Half-open: enough successes, close the circuit
				cb.state = StateClosed
				cb.successCount = 0
				if cb.config.OnStateChange != nil {
					cb.config.OnStateChange(StateHalfOpen, StateClosed)
				}
			}
		}
	}

	return err
}

// GetState returns the current state
func (cb *CircuitBreaker) GetState() CircuitBreakerState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// Reset resets the circuit breaker to closed state
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.state = StateClosed
	cb.failureCount = 0
	cb.successCount = 0
}
