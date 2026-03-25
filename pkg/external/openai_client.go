package external

import (
	"context"
	"fmt"
	"sync"
	"time"

	"smartsure/pkg/config"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/packages/param"
	"github.com/sirupsen/logrus"
)

// Cache interface for OpenAI client - matches RedisCache interface
type Cache interface {
	Get(ctx context.Context, key string, dest interface{}) error
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
}

// OpenAIClient wraps the OpenAI API client with caching and rate limiting
type OpenAIClient struct {
	client       openai.Client
	cache        Cache // Use interface, will accept *cache.RedisCache
	logger       *logrus.Logger
	model        string
	baseURL      string
	timeout      time.Duration
	maxRetries   int
	retryDelay   time.Duration
	cacheEnabled bool
	
	// Rate limiting
	rateLimiter *RateLimiter
	mu          sync.Mutex
	
	// Token usage tracking
	tokenUsage struct {
		sync.RWMutex
		totalTokens      int64
		promptTokens     int64
		completionTokens int64
		requestCount     int64
	}
}

// RateLimiter implements simple token bucket rate limiting
type RateLimiter struct {
	tokens     int
	maxTokens  int
	refillRate time.Duration
	lastRefill time.Time
	mu         sync.Mutex
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(maxTokens int, refillRate time.Duration) *RateLimiter {
	return &RateLimiter{
		tokens:     maxTokens,
		maxTokens:  maxTokens,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

// Allow checks if a request is allowed
func (rl *RateLimiter) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	
	// Refill tokens based on time elapsed
	now := time.Now()
	elapsed := now.Sub(rl.lastRefill)
	if elapsed >= rl.refillRate {
		refillCount := int(elapsed / rl.refillRate)
		rl.tokens = min(rl.maxTokens, rl.tokens+refillCount)
		rl.lastRefill = now
	}
	
	if rl.tokens > 0 {
		rl.tokens--
		return true
	}
	return false
}

// NewOpenAIClient creates a new OpenAI client wrapper
// cache parameter should implement the Cache interface (e.g., *cache.RedisCache)
func NewOpenAIClient(cache Cache, logger *logrus.Logger) (*OpenAIClient, error) {
	apiKey := config.GetString("ai.openai.api_key")
	if apiKey == "" {
		logger.Warn("OpenAI API key not configured, AI features will be disabled")
		return nil, fmt.Errorf("openai api key not configured")
	}
	
	model := config.GetString("ai.openai.model")
	if model == "" {
		model = "gpt-4o-mini" // Default to cost-effective model
	}
	
	baseURL := config.GetString("ai.openai.base_url")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	
	timeout := config.GetDuration("ai.openai.timeout")
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	
	maxRetries := config.GetInt("ai.openai.max_retries")
	if maxRetries == 0 {
		maxRetries = 3
	}
	
	retryDelay := config.GetDuration("ai.openai.retry_delay")
	if retryDelay == 0 {
		retryDelay = 2 * time.Second
	}
	
	cacheEnabled := config.GetBool("ai.openai.cache.enabled")
	
	// Rate limiting configuration
	requestsPerMinute := config.GetInt("ai.openai.rate_limit.requests_per_minute")
	if requestsPerMinute == 0 {
		requestsPerMinute = 50
	}
	
	rateLimiter := NewRateLimiter(requestsPerMinute, time.Minute)
	
	// Initialize OpenAI client
	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL(baseURL),
	)
	
	return &OpenAIClient{
		client:       client,
		cache:        cache,
		logger:       logger,
		model:        model,
		baseURL:      baseURL,
		timeout:      timeout,
		maxRetries:   maxRetries,
		retryDelay:   retryDelay,
		cacheEnabled: cacheEnabled,
		rateLimiter:  rateLimiter,
	}, nil
}

// ChatCompletionRequest represents a chat completion request
type ChatCompletionRequest struct {
	Messages       []openai.ChatCompletionMessageParamUnion
	SystemPrompt   string
	Temperature    float64
	MaxTokens      int64
	ResponseFormat *openai.ChatCompletionNewParamsResponseFormatUnion
	CacheKey       string
	CacheTTL       time.Duration
}

// ChatCompletionResponse represents a chat completion response
type ChatCompletionResponse struct {
	Content        string
	FinishReason   string
	PromptTokens   int
	CompletionTokens int
	TotalTokens    int
	FromCache      bool
}

// CreateChatCompletion creates a chat completion with caching and rate limiting
func (c *OpenAIClient) CreateChatCompletion(ctx context.Context, req ChatCompletionRequest) (*ChatCompletionResponse, error) {
	// Check rate limit
	if !c.rateLimiter.Allow() {
		return nil, fmt.Errorf("rate limit exceeded, please try again later")
	}
	
	// Check cache if enabled and cache key provided
	if c.cacheEnabled && req.CacheKey != "" && c.cache != nil {
		var cachedResponse ChatCompletionResponse
		if err := c.cache.Get(ctx, req.CacheKey, &cachedResponse); err == nil {
			c.logger.Debug("Returning cached OpenAI response", "cache_key", req.CacheKey)
			cachedResponse.FromCache = true
			return &cachedResponse, nil
		}
		// Cache miss is fine, continue to API call
	}
	
	// Build messages
	messages := make([]openai.ChatCompletionMessageParamUnion, 0)
	if req.SystemPrompt != "" {
		messages = append(messages, openai.SystemMessage(req.SystemPrompt))
	}
	messages = append(messages, req.Messages...)
	
	// Set defaults
	temperature := req.Temperature
	if temperature == 0 {
		temperature = 0.7
	}
	
	maxTokens := req.MaxTokens
	if maxTokens == 0 {
		maxTokens = 500
	}
	
	// Create completion request
	completionReq := openai.ChatCompletionNewParams{
		Model:       openai.ChatModel(c.model),
		Messages:    messages,
		Temperature: param.NewOpt(temperature),
		MaxTokens:   param.NewOpt(maxTokens),
	}
	
	if req.ResponseFormat != nil {
		completionReq.ResponseFormat = *req.ResponseFormat
	}
	
	// Execute with retries
	var resp *openai.ChatCompletion
	var err error
	
	for attempt := 0; attempt < c.maxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(c.retryDelay * time.Duration(attempt))
		}
		
		reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
		resp, err = c.client.Chat.Completions.New(reqCtx, completionReq)
		cancel()
		
		if err == nil {
			break
		}
		
		c.logger.Warn("OpenAI API call failed, retrying",
			"attempt", attempt+1,
			"max_retries", c.maxRetries,
			"error", err)
	}
	
	if err != nil {
		c.logger.Error("OpenAI API call failed after retries", "error", err)
		return nil, fmt.Errorf("openai api error: %w", err)
	}
	
	// Extract response
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in openai response")
	}
	
	choice := resp.Choices[0]
	
	response := &ChatCompletionResponse{
		Content:          choice.Message.Content,
		FinishReason:     choice.FinishReason,
		PromptTokens:     int(resp.Usage.PromptTokens),
		CompletionTokens: int(resp.Usage.CompletionTokens),
		TotalTokens:      int(resp.Usage.TotalTokens),
		FromCache:        false,
	}
	
	// Update token usage tracking
	c.tokenUsage.Lock()
	c.tokenUsage.totalTokens += resp.Usage.TotalTokens
	c.tokenUsage.promptTokens += resp.Usage.PromptTokens
	c.tokenUsage.completionTokens += resp.Usage.CompletionTokens
	c.tokenUsage.requestCount++
	c.tokenUsage.Unlock()
	
	// Cache response if enabled
	if c.cacheEnabled && req.CacheKey != "" && c.cache != nil {
		ttl := req.CacheTTL
		if ttl == 0 {
			ttl = 1 * time.Hour // Default TTL
		}
		if err := c.cache.Set(ctx, req.CacheKey, response, ttl); err != nil {
			c.logger.Warn("Failed to cache OpenAI response", "error", err)
		}
	}
	
	c.logger.Debug("OpenAI API call successful",
		"model", c.model,
		"tokens", int(resp.Usage.TotalTokens),
		"from_cache", false)
	
	return response, nil
}

// GetTokenUsage returns current token usage statistics
func (c *OpenAIClient) GetTokenUsage() (totalTokens, promptTokens, completionTokens, requestCount int64) {
	c.tokenUsage.RLock()
	defer c.tokenUsage.RUnlock()
	return c.tokenUsage.totalTokens, c.tokenUsage.promptTokens, c.tokenUsage.completionTokens, c.tokenUsage.requestCount
}

// ResetTokenUsage resets token usage statistics
func (c *OpenAIClient) ResetTokenUsage() {
	c.tokenUsage.Lock()
	defer c.tokenUsage.Unlock()
	c.tokenUsage.totalTokens = 0
	c.tokenUsage.promptTokens = 0
	c.tokenUsage.completionTokens = 0
	c.tokenUsage.requestCount = 0
}

// IsEnabled checks if OpenAI is enabled
func (c *OpenAIClient) IsEnabled() bool {
	return c != nil
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

