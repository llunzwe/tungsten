package external

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// RequestBatcher batches similar requests for efficient processing
type RequestBatcher struct {
	batchSize    int
	batchTimeout time.Duration
	batches      map[string]*Batch
	mu           sync.Mutex
	logger       *logrus.Logger
}

// Batch represents a batch of requests
type Batch struct {
	requests  []BatchRequest
	responses chan BatchResponse
	createdAt time.Time
	mu        sync.Mutex
}

// BatchRequest represents a request in a batch
type BatchRequest struct {
	ID      string
	Data    interface{}
	Type    string
	Context context.Context
}

// BatchResponse represents a response from a batch
type BatchResponse struct {
	ID       string
	Result   interface{}
	Error    error
	FromBatch bool
}

// NewRequestBatcher creates a new request batcher
func NewRequestBatcher(batchSize int, batchTimeout time.Duration, logger *logrus.Logger) *RequestBatcher {
	batcher := &RequestBatcher{
		batchSize:    batchSize,
		batchTimeout: batchTimeout,
		batches:      make(map[string]*Batch),
		logger:       logger,
	}
	
	// Start batch processor
	go batcher.processBatches()
	
	return batcher
}

// AddRequest adds a request to a batch
func (rb *RequestBatcher) AddRequest(ctx context.Context, requestType string, data interface{}) (<-chan BatchResponse, error) {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	
	// Get or create batch for this type
	batch, exists := rb.batches[requestType]
	if !exists || batch.isFull() || batch.isExpired(rb.batchTimeout) {
		batch = rb.createBatch(requestType)
		rb.batches[requestType] = batch
	}
	
	// Create response channel
	responseChan := make(chan BatchResponse, 1)
	
	// Add request to batch
	batch.mu.Lock()
	requestID := fmt.Sprintf("%s-%d", requestType, len(batch.requests))
	batch.requests = append(batch.requests, BatchRequest{
		ID:      requestID,
		Data:    data,
		Type:    requestType,
		Context: ctx,
	})
	batch.responses = responseChan
	batch.mu.Unlock()
	
	// Check if batch is full
	if batch.isFull() {
		go rb.processBatch(requestType)
	}
	
	return responseChan, nil
}

// createBatch creates a new batch
func (rb *RequestBatcher) createBatch(requestType string) *Batch {
	return &Batch{
		requests:  make([]BatchRequest, 0, rb.batchSize),
		responses: make(chan BatchResponse, rb.batchSize),
		createdAt: time.Now(),
	}
}

// isFull checks if batch is full
func (b *Batch) isFull() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.requests) >= cap(b.requests)
}

// isExpired checks if batch is expired
func (b *Batch) isExpired(timeout time.Duration) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return time.Since(b.createdAt) > timeout
}

// processBatches processes batches periodically
func (rb *RequestBatcher) processBatches() {
	ticker := time.NewTicker(rb.batchTimeout / 2)
	defer ticker.Stop()
	
	for range ticker.C {
		rb.mu.Lock()
		for requestType, batch := range rb.batches {
			if batch.isExpired(rb.batchTimeout) && len(batch.requests) > 0 {
				go rb.processBatch(requestType)
			}
		}
		rb.mu.Unlock()
	}
}

// processBatch processes a batch of requests
func (rb *RequestBatcher) processBatch(requestType string) {
	rb.mu.Lock()
	batch, exists := rb.batches[requestType]
	if !exists {
		rb.mu.Unlock()
		return
	}
	
	// Remove batch from map
	delete(rb.batches, requestType)
	rb.mu.Unlock()
	
	batch.mu.Lock()
	requests := make([]BatchRequest, len(batch.requests))
	copy(requests, batch.requests)
	batch.mu.Unlock()
	
	// Process batch (simplified - in production, would call OpenAI API with batched requests)
	rb.logger.Debug("Processing batch", "type", requestType, "size", len(requests))
	
	for _, req := range requests {
		// In production, this would batch the actual API calls
		// For now, send individual responses
		response := BatchResponse{
			ID:        req.ID,
			Result:    map[string]interface{}{"processed": true, "type": requestType},
			FromBatch: true,
		}
		
		select {
		case batch.responses <- response:
		case <-req.Context.Done():
			rb.logger.Debug("Request context cancelled", "id", req.ID)
		}
	}
}

// BatchProcessor processes batched requests efficiently
type BatchProcessor struct {
	batcher  *RequestBatcher
	client   *OpenAIClient
	monitoring *AIMonitoringService
	logger   *logrus.Logger
}

// NewBatchProcessor creates a new batch processor
func NewBatchProcessor(client *OpenAIClient, monitoring *AIMonitoringService, logger *logrus.Logger) *BatchProcessor {
	return &BatchProcessor{
		batcher:    NewRequestBatcher(10, 100*time.Millisecond, logger),
		client:     client,
		monitoring: monitoring,
		logger:     logger,
	}
}

// ProcessBatch processes a batch of requests
func (bp *BatchProcessor) ProcessBatch(ctx context.Context, requests []BatchRequest) ([]BatchResponse, error) {
	if len(requests) == 0 {
		return []BatchResponse{}, nil
	}
	
	// Group requests by type
	grouped := make(map[string][]BatchRequest)
	for _, req := range requests {
		grouped[req.Type] = append(grouped[req.Type], req)
	}
	
	responses := make([]BatchResponse, 0, len(requests))
	
	// Process each group
	for requestType, group := range grouped {
		groupResponses, err := bp.processGroup(ctx, requestType, group)
		if err != nil {
			// Return error for all requests in group
			for _, req := range group {
				responses = append(responses, BatchResponse{
					ID:    req.ID,
					Error: err,
				})
			}
			continue
		}
		responses = append(responses, groupResponses...)
	}
	
	return responses, nil
}

// processGroup processes a group of requests of the same type
func (bp *BatchProcessor) processGroup(ctx context.Context, requestType string, requests []BatchRequest) ([]BatchResponse, error) {
	// In production, this would batch the actual OpenAI API calls
	// For now, process individually but efficiently
	responses := make([]BatchResponse, len(requests))
	
	for i, req := range requests {
		// Process request (simplified)
		responses[i] = BatchResponse{
			ID:        req.ID,
			Result:    map[string]interface{}{"type": requestType, "processed": true},
			FromBatch: true,
		}
	}
	
	return responses, nil
}

