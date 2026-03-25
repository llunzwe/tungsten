package cache

import (
	"context"
	"fmt"
	"time"
	
	"smartsure/internal/domain/models"
	"smartsure/pkg/logger"
	
	"github.com/google/uuid"
)

// CachedService provides caching wrapper for service operations
type CachedService struct {
	cache  *RedisCache
	logger *logger.Logger
}

// NewEmptyCachedService creates a new empty cached service (no-op)
func NewEmptyCachedService() *CachedService {
	return &CachedService{
		cache:  nil,
		logger: nil,
	}
}

// NewCachedService creates a new cached service wrapper
func NewCachedService(cache *RedisCache, logger *logger.Logger) *CachedService {
	return &CachedService{
		cache:  cache,
		logger: logger,
	}
}

// GetRedisCache returns the underlying Redis cache
func (c *CachedService) GetRedisCache() *RedisCache {
	if c == nil || c.cache == nil {
		return nil
	}
	return c.cache
}

// Cache TTL constants
const (
	UserCacheTTL       = 15 * time.Minute
	DeviceCacheTTL     = 30 * time.Minute
	PolicyCacheTTL     = 10 * time.Minute
	ClaimCacheTTL      = 5 * time.Minute
	FraudScoreCacheTTL = 1 * time.Hour
	PricingCacheTTL    = 30 * time.Minute
	ComplianceCacheTTL = 2 * time.Hour
	AnalyticsCacheTTL  = 1 * time.Hour
)

// Cache key generators
func (c *CachedService) userKey(userID uuid.UUID) string {
	return fmt.Sprintf("user:%s", userID.String())
}

func (c *CachedService) deviceKey(deviceID uuid.UUID) string {
	return fmt.Sprintf("device:%s", deviceID.String())
}

func (c *CachedService) deviceByIMEIKey(imei string) string {
	return fmt.Sprintf("device:imei:%s", imei)
}

func (c *CachedService) policyKey(policyID uuid.UUID) string {
	return fmt.Sprintf("policy:%s", policyID.String())
}

func (c *CachedService) claimKey(claimID uuid.UUID) string {
	return fmt.Sprintf("claim:%s", claimID.String())
}

func (c *CachedService) fraudScoreKey(userID uuid.UUID) string {
	return fmt.Sprintf("fraud:score:%s", userID.String())
}

func (c *CachedService) pricingQuoteKey(deviceIMEI, policyType string) string {
	return fmt.Sprintf("pricing:quote:%s:%s", deviceIMEI, policyType)
}

func (c *CachedService) complianceStatusKey(userID uuid.UUID) string {
	return fmt.Sprintf("compliance:status:%s", userID.String())
}

// User caching methods
func (c *CachedService) GetCachedUser(ctx context.Context, userID uuid.UUID) (*models.User, error) {
	var user models.User
	err := c.cache.Get(ctx, c.userKey(userID), &user)
	if err != nil {
		if err == ErrCacheMiss {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("failed to get cached user: %w", err)
	}
	return &user, nil
}

func (c *CachedService) SetCachedUser(ctx context.Context, user *models.User) error {
	return c.cache.Set(ctx, c.userKey(user.ID), user, UserCacheTTL)
}

func (c *CachedService) InvalidateUser(ctx context.Context, userID uuid.UUID) error {
	// Invalidate user and related caches
	keys := []string{
		c.userKey(userID),
		c.fraudScoreKey(userID),
		c.complianceStatusKey(userID),
	}
	
	for _, key := range keys {
		if err := c.cache.Delete(ctx, key); err != nil {
			c.logger.Error("Failed to invalidate cache key", "key", key, "error", err)
		}
	}
	
	// Invalidate user's devices and policies pattern
	c.cache.DeletePattern(ctx, fmt.Sprintf("device:owner:%s:*", userID.String()))
	c.cache.DeletePattern(ctx, fmt.Sprintf("policy:customer:%s:*", userID.String()))
	
	return nil
}

// Device caching methods
func (c *CachedService) GetCachedDevice(ctx context.Context, deviceID uuid.UUID) (*models.Device, error) {
	var device models.Device
	err := c.cache.Get(ctx, c.deviceKey(deviceID), &device)
	if err != nil {
		if err == ErrCacheMiss {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("failed to get cached device: %w", err)
	}
	return &device, nil
}

func (c *CachedService) GetCachedDeviceByIMEI(ctx context.Context, imei string) (*models.Device, error) {
	var device models.Device
	err := c.cache.Get(ctx, c.deviceByIMEIKey(imei), &device)
	if err != nil {
		if err == ErrCacheMiss {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("failed to get cached device by IMEI: %w", err)
	}
	return &device, nil
}

func (c *CachedService) SetCachedDevice(ctx context.Context, device *models.Device) error {
	// Cache by both ID and IMEI
	if err := c.cache.Set(ctx, c.deviceKey(device.ID), device, DeviceCacheTTL); err != nil {
		return err
	}
	return c.cache.Set(ctx, c.deviceByIMEIKey(device.GetIMEI()), device, DeviceCacheTTL)
}

func (c *CachedService) InvalidateDevice(ctx context.Context, deviceID uuid.UUID, imei string) error {
	keys := []string{
		c.deviceKey(deviceID),
		c.deviceByIMEIKey(imei),
	}
	
	for _, key := range keys {
		if err := c.cache.Delete(ctx, key); err != nil {
			c.logger.Error("Failed to invalidate device cache", "key", key, "error", err)
		}
	}
	
	// Invalidate pricing quotes for this device
	c.cache.DeletePattern(ctx, fmt.Sprintf("pricing:quote:%s:*", imei))
	
	return nil
}

// Policy caching methods
func (c *CachedService) GetCachedPolicy(ctx context.Context, policyID uuid.UUID) (*models.Policy, error) {
	var policy models.Policy
	err := c.cache.Get(ctx, c.policyKey(policyID), &policy)
	if err != nil {
		if err == ErrCacheMiss {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("failed to get cached policy: %w", err)
	}
	return &policy, nil
}

func (c *CachedService) SetCachedPolicy(ctx context.Context, policy *models.Policy) error {
	return c.cache.Set(ctx, c.policyKey(policy.ID), policy, PolicyCacheTTL)
}

func (c *CachedService) InvalidatePolicy(ctx context.Context, policyID uuid.UUID) error {
	return c.cache.Delete(ctx, c.policyKey(policyID))
}

// Claim caching methods
func (c *CachedService) GetCachedClaim(ctx context.Context, claimID uuid.UUID) (*models.Claim, error) {
	var claim models.Claim
	err := c.cache.Get(ctx, c.claimKey(claimID), &claim)
	if err != nil {
		if err == ErrCacheMiss {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("failed to get cached claim: %w", err)
	}
	return &claim, nil
}

func (c *CachedService) SetCachedClaim(ctx context.Context, claim *models.Claim) error {
	return c.cache.Set(ctx, c.claimKey(claim.ID), claim, ClaimCacheTTL)
}

func (c *CachedService) InvalidateClaim(ctx context.Context, claimID uuid.UUID) error {
	return c.cache.Delete(ctx, c.claimKey(claimID))
}

// Fraud score caching
type FraudScore struct {
	UserID    uuid.UUID `json:"user_id"`
	Score     float64   `json:"score"`
	Level     string    `json:"level"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (c *CachedService) GetCachedFraudScore(ctx context.Context, userID uuid.UUID) (*FraudScore, error) {
	var score FraudScore
	err := c.cache.Get(ctx, c.fraudScoreKey(userID), &score)
	if err != nil {
		if err == ErrCacheMiss {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("failed to get cached fraud score: %w", err)
	}
	return &score, nil
}

func (c *CachedService) SetCachedFraudScore(ctx context.Context, score *FraudScore) error {
	return c.cache.Set(ctx, c.fraudScoreKey(score.UserID), score, FraudScoreCacheTTL)
}

// Pricing quote caching
type PricingQuote struct {
	DeviceIMEI  string    `json:"device_imei"`
	PolicyType  string    `json:"policy_type"`
	Premium     float64   `json:"premium"`
	Coverage    float64   `json:"coverage"`
	Deductible  float64   `json:"deductible"`
	ValidUntil  time.Time `json:"valid_until"`
	GeneratedAt time.Time `json:"generated_at"`
}

func (c *CachedService) GetCachedPricingQuote(ctx context.Context, deviceIMEI, policyType string) (*PricingQuote, error) {
	var quote PricingQuote
	err := c.cache.Get(ctx, c.pricingQuoteKey(deviceIMEI, policyType), &quote)
	if err != nil {
		if err == ErrCacheMiss {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("failed to get cached pricing quote: %w", err)
	}
	
	// Check if quote is still valid
	if time.Now().After(quote.ValidUntil) {
		c.cache.Delete(ctx, c.pricingQuoteKey(deviceIMEI, policyType))
		return nil, ErrCacheMiss
	}
	
	return &quote, nil
}

func (c *CachedService) SetCachedPricingQuote(ctx context.Context, quote *PricingQuote) error {
	return c.cache.Set(ctx, c.pricingQuoteKey(quote.DeviceIMEI, quote.PolicyType), quote, PricingCacheTTL)
}

// Compliance status caching
type ComplianceStatus struct {
	UserID      uuid.UUID `json:"user_id"`
	KYCStatus   string    `json:"kyc_status"`
	RiskLevel   string    `json:"risk_level"`
	Sanctions   bool      `json:"sanctions"`
	LastChecked time.Time `json:"last_checked"`
}

func (c *CachedService) GetCachedComplianceStatus(ctx context.Context, userID uuid.UUID) (*ComplianceStatus, error) {
	var status ComplianceStatus
	err := c.cache.Get(ctx, c.complianceStatusKey(userID), &status)
	if err != nil {
		if err == ErrCacheMiss {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("failed to get cached compliance status: %w", err)
	}
	return &status, nil
}

func (c *CachedService) SetCachedComplianceStatus(ctx context.Context, status *ComplianceStatus) error {
	return c.cache.Set(ctx, c.complianceStatusKey(status.UserID), status, ComplianceCacheTTL)
}

// Analytics caching
func (c *CachedService) GetCachedAnalytics(ctx context.Context, key string) (map[string]interface{}, error) {
	var analytics map[string]interface{}
	err := c.cache.Get(ctx, fmt.Sprintf("analytics:%s", key), &analytics)
	if err != nil {
		if err == ErrCacheMiss {
			return nil, ErrCacheMiss
		}
		return nil, fmt.Errorf("failed to get cached analytics: %w", err)
	}
	return analytics, nil
}

func (c *CachedService) SetCachedAnalytics(ctx context.Context, key string, analytics map[string]interface{}) error {
	return c.cache.Set(ctx, fmt.Sprintf("analytics:%s", key), analytics, AnalyticsCacheTTL)
}

// Bulk invalidation methods
func (c *CachedService) InvalidateUserRelatedCaches(ctx context.Context, userID uuid.UUID) error {
	patterns := []string{
		fmt.Sprintf("user:%s", userID.String()),
		fmt.Sprintf("fraud:score:%s", userID.String()),
		fmt.Sprintf("compliance:status:%s", userID.String()),
		fmt.Sprintf("device:owner:%s:*", userID.String()),
		fmt.Sprintf("policy:customer:%s:*", userID.String()),
		fmt.Sprintf("claim:customer:%s:*", userID.String()),
	}
	
	for _, pattern := range patterns {
		if err := c.cache.DeletePattern(ctx, pattern); err != nil {
			c.logger.Error("Failed to invalidate cache pattern", "pattern", pattern, "error", err)
		}
	}
	
	return nil
}

// Cache warming methods
func (c *CachedService) WarmUserCache(ctx context.Context, users []models.User) error {
	for _, user := range users {
		if err := c.SetCachedUser(ctx, &user); err != nil {
			c.logger.Error("Failed to warm user cache", "user_id", user.ID, "error", err)
		}
	}
	return nil
}

func (c *CachedService) WarmDeviceCache(ctx context.Context, devices []models.Device) error {
	for _, device := range devices {
		if err := c.SetCachedDevice(ctx, &device); err != nil {
			c.logger.Error("Failed to warm device cache", "device_id", device.ID, "error", err)
		}
	}
	return nil
}

// Cache statistics
type CacheStats struct {
	Hits        int64   `json:"hits"`
	Misses      int64   `json:"misses"`
	HitRatio    float64 `json:"hit_ratio"`
	KeyCount    int64   `json:"key_count"`
	MemoryUsage int64   `json:"memory_usage"`
}

func (c *CachedService) GetCacheStats(ctx context.Context) (*CacheStats, error) {
	stats := c.cache.GetStats()
	
	return &CacheStats{
		Hits:     int64(stats.Hits),
		Misses:   int64(stats.Misses),
		HitRatio: float64(stats.Hits) / float64(stats.Hits+stats.Misses),
	}, nil
}
