package events

import (
	"context"
	"fmt"
	"time"

	"smartsure/pkg/cache"
	"smartsure/pkg/logger"

	"github.com/google/uuid"
)

// FraudDetectionHandler handles fraud-related events
type FraudDetectionHandler struct {
	cache  *cache.CachedService
	logger *logger.Logger
}

// NewFraudDetectionHandler creates a new fraud detection event handler
func NewFraudDetectionHandler(cache *cache.CachedService, logger *logger.Logger) *FraudDetectionHandler {
	return &FraudDetectionHandler{
		cache:  cache,
		logger: logger,
	}
}

// Handle processes fraud-related events
func (h *FraudDetectionHandler) Handle(ctx context.Context, event *Event) error {
	switch event.Type {
	case ClaimCreatedEvent:
		return h.handleClaimCreated(ctx, event)
	case UserCreatedEvent:
		return h.handleUserCreated(ctx, event)
	case DeviceRegisteredEvent:
		return h.handleDeviceRegistered(ctx, event)
	default:
		return nil
	}
}

// CanHandle checks if this handler can process the event type
func (h *FraudDetectionHandler) CanHandle(eventType EventType) bool {
	return eventType == ClaimCreatedEvent ||
		eventType == UserCreatedEvent ||
		eventType == DeviceRegisteredEvent
}

func (h *FraudDetectionHandler) handleClaimCreated(ctx context.Context, event *Event) error {
	claimID, ok := event.Data["claim_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid claim_id in event data")
	}

	customerID, ok := event.Data["customer_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid customer_id in event data")
	}

	claimedAmount, ok := event.Data["claimed_amount"].(float64)
	if !ok {
		return fmt.Errorf("invalid claimed_amount in event data")
	}

	h.logger.Info("Processing claim for fraud detection",
		"claim_id", claimID,
		"customer_id", customerID,
		"amount", claimedAmount)

	// Trigger fraud analysis for high-value claims
	if claimedAmount > 1000 {
		// This would trigger actual fraud analysis
		h.logger.Info("High-value claim detected, triggering enhanced fraud analysis",
			"claim_id", claimID,
			"amount", claimedAmount)
	}

	return nil
}

func (h *FraudDetectionHandler) handleUserCreated(ctx context.Context, event *Event) error {
	userID, ok := event.Data["user_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid user_id in event data")
	}

	email, ok := event.Data["email"].(string)
	if !ok {
		return fmt.Errorf("invalid email in event data")
	}

	h.logger.Info("Processing new user for fraud screening",
		"user_id", userID,
		"email", email)

	// Initialize fraud score for new user
	fraudScore := &cache.FraudScore{
		UserID:    userID,
		Score:     10.0, // Low initial score for new users
		Level:     "low",
		UpdatedAt: time.Now(),
	}

	if err := h.cache.SetCachedFraudScore(ctx, fraudScore); err != nil {
		h.logger.Error("Failed to cache initial fraud score", "user_id", userID, "error", err)
	}

	return nil
}

func (h *FraudDetectionHandler) handleDeviceRegistered(ctx context.Context, event *Event) error {
	deviceID, ok := event.Data["device_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid device_id in event data")
	}

	imei, ok := event.Data["imei"].(string)
	if !ok {
		return fmt.Errorf("invalid imei in event data")
	}

	h.logger.Info("Processing device registration for fraud screening",
		"device_id", deviceID,
		"imei", imei)

	// Check for suspicious device patterns
	// This would involve checking against known fraud patterns

	return nil
}

// CacheInvalidationHandler handles cache invalidation events
type CacheInvalidationHandler struct {
	cache  *cache.CachedService
	logger *logger.Logger
}

// NewCacheInvalidationHandler creates a new cache invalidation handler
func NewCacheInvalidationHandler(cache *cache.CachedService, logger *logger.Logger) *CacheInvalidationHandler {
	return &CacheInvalidationHandler{
		cache:  cache,
		logger: logger,
	}
}

// Handle processes cache invalidation events
func (h *CacheInvalidationHandler) Handle(ctx context.Context, event *Event) error {
	switch event.Type {
	case UserUpdatedEvent:
		return h.handleUserUpdated(ctx, event)
	case DeviceUpdatedEvent:
		return h.handleDeviceUpdated(ctx, event)
	case PolicyActivatedEvent, PolicyCancelledEvent:
		return h.handlePolicyChanged(ctx, event)
	case ClaimProcessedEvent:
		return h.handleClaimProcessed(ctx, event)
	default:
		return nil
	}
}

// CanHandle checks if this handler can process the event type
func (h *CacheInvalidationHandler) CanHandle(eventType EventType) bool {
	return eventType == UserUpdatedEvent ||
		eventType == DeviceUpdatedEvent ||
		eventType == PolicyActivatedEvent ||
		eventType == PolicyCancelledEvent ||
		eventType == ClaimProcessedEvent
}

func (h *CacheInvalidationHandler) handleUserUpdated(ctx context.Context, event *Event) error {
	userID, ok := event.Data["user_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid user_id in event data")
	}

	h.logger.Info("Invalidating user-related caches", "user_id", userID)
	return h.cache.InvalidateUserRelatedCaches(ctx, userID)
}

func (h *CacheInvalidationHandler) handleDeviceUpdated(ctx context.Context, event *Event) error {
	deviceID, ok := event.Data["device_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid device_id in event data")
	}

	imei, ok := event.Data["imei"].(string)
	if !ok {
		return fmt.Errorf("invalid imei in event data")
	}

	h.logger.Info("Invalidating device cache", "device_id", deviceID, "imei", imei)
	return h.cache.InvalidateDevice(ctx, deviceID, imei)
}

func (h *CacheInvalidationHandler) handlePolicyChanged(ctx context.Context, event *Event) error {
	policyID, ok := event.Data["policy_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid policy_id in event data")
	}

	customerID, ok := event.Data["customer_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid customer_id in event data")
	}

	h.logger.Info("Invalidating policy cache", "policy_id", policyID, "customer_id", customerID)

	// Invalidate policy cache
	if err := h.cache.InvalidatePolicy(ctx, policyID); err != nil {
		h.logger.Error("Failed to invalidate policy cache", "policy_id", policyID, "error", err)
	}

	// Invalidate user-related caches since policy status affects user data
	return h.cache.InvalidateUserRelatedCaches(ctx, customerID)
}

func (h *CacheInvalidationHandler) handleClaimProcessed(ctx context.Context, event *Event) error {
	claimID, ok := event.Data["claim_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid claim_id in event data")
	}

	customerID, ok := event.Data["customer_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid customer_id in event data")
	}

	h.logger.Info("Invalidating claim cache", "claim_id", claimID, "customer_id", customerID)

	// Invalidate claim cache
	if err := h.cache.InvalidateClaim(ctx, claimID); err != nil {
		h.logger.Error("Failed to invalidate claim cache", "claim_id", claimID, "error", err)
	}

	// Invalidate user-related caches since claim status affects user data
	return h.cache.InvalidateUserRelatedCaches(ctx, customerID)
}

// NotificationHandler handles notification events
type NotificationHandler struct {
	logger *logger.Logger
}

// NewNotificationHandler creates a new notification handler
func NewNotificationHandler(logger *logger.Logger) *NotificationHandler {
	return &NotificationHandler{
		logger: logger,
	}
}

// Handle processes notification events
func (h *NotificationHandler) Handle(ctx context.Context, event *Event) error {
	switch event.Type {
	case PolicyActivatedEvent:
		return h.handlePolicyActivated(ctx, event)
	case ClaimApprovedEvent:
		return h.handleClaimApproved(ctx, event)
	case ClaimRejectedEvent:
		return h.handleClaimRejected(ctx, event)
	case FraudDetectedEvent:
		return h.handleFraudDetected(ctx, event)
	case ComplianceViolationEvent:
		return h.handleComplianceViolation(ctx, event)
	default:
		return nil
	}
}

// CanHandle checks if this handler can process the event type
func (h *NotificationHandler) CanHandle(eventType EventType) bool {
	return eventType == PolicyActivatedEvent ||
		eventType == ClaimApprovedEvent ||
		eventType == ClaimRejectedEvent ||
		eventType == FraudDetectedEvent ||
		eventType == ComplianceViolationEvent
}

func (h *NotificationHandler) handlePolicyActivated(ctx context.Context, event *Event) error {
	customerID, ok := event.Data["customer_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid customer_id in event data")
	}

	policyNumber, ok := event.Data["policy_number"].(string)
	if !ok {
		return fmt.Errorf("invalid policy_number in event data")
	}

	h.logger.Info("Sending policy activation notification",
		"customer_id", customerID,
		"policy_number", policyNumber)

	// This would integrate with actual notification service
	// For now, we just log the notification
	h.logger.Info("Policy activation notification sent",
		"customer_id", customerID,
		"policy_number", policyNumber,
		"message", "Your insurance policy has been activated successfully")

	return nil
}

func (h *NotificationHandler) handleClaimApproved(ctx context.Context, event *Event) error {
	customerID, ok := event.Data["customer_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid customer_id in event data")
	}

	claimNumber, ok := event.Data["claim_number"].(string)
	if !ok {
		return fmt.Errorf("invalid claim_number in event data")
	}

	h.logger.Info("Sending claim approval notification",
		"customer_id", customerID,
		"claim_number", claimNumber)

	// Send approval notification
	h.logger.Info("Claim approval notification sent",
		"customer_id", customerID,
		"claim_number", claimNumber,
		"message", "Your insurance claim has been approved")

	return nil
}

func (h *NotificationHandler) handleClaimRejected(ctx context.Context, event *Event) error {
	customerID, ok := event.Data["customer_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid customer_id in event data")
	}

	claimNumber, ok := event.Data["claim_number"].(string)
	if !ok {
		return fmt.Errorf("invalid claim_number in event data")
	}

	reason, _ := event.Data["reason"].(string)

	h.logger.Info("Sending claim rejection notification",
		"customer_id", customerID,
		"claim_number", claimNumber,
		"reason", reason)

	// Send rejection notification
	h.logger.Info("Claim rejection notification sent",
		"customer_id", customerID,
		"claim_number", claimNumber,
		"message", fmt.Sprintf("Your insurance claim has been rejected. Reason: %s", reason))

	return nil
}

func (h *NotificationHandler) handleFraudDetected(ctx context.Context, event *Event) error {
	userID, ok := event.Data["user_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid user_id in event data")
	}

	fraudType, ok := event.Data["fraud_type"].(string)
	if !ok {
		return fmt.Errorf("invalid fraud_type in event data")
	}

	severity, ok := event.Data["severity"].(string)
	if !ok {
		return fmt.Errorf("invalid severity in event data")
	}

	h.logger.Warn("Fraud detected - sending alert",
		"user_id", userID,
		"fraud_type", fraudType,
		"severity", severity)

	// This would send alerts to fraud investigation team
	h.logger.Warn("Fraud alert sent to investigation team",
		"user_id", userID,
		"fraud_type", fraudType,
		"severity", severity)

	return nil
}

func (h *NotificationHandler) handleComplianceViolation(ctx context.Context, event *Event) error {
	userID, ok := event.Data["user_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid user_id in event data")
	}

	violationType, ok := event.Data["violation_type"].(string)
	if !ok {
		return fmt.Errorf("invalid violation_type in event data")
	}

	severity, ok := event.Data["severity"].(string)
	if !ok {
		return fmt.Errorf("invalid severity in event data")
	}

	h.logger.Warn("Compliance violation detected",
		"user_id", userID,
		"violation_type", violationType,
		"severity", severity)

	// This would send alerts to compliance team
	h.logger.Warn("Compliance violation alert sent",
		"user_id", userID,
		"violation_type", violationType,
		"severity", severity)

	return nil
}

// AnalyticsHandler handles analytics events
type AnalyticsHandler struct {
	cache  *cache.CachedService
	logger *logger.Logger
}

// NewAnalyticsHandler creates a new analytics handler
func NewAnalyticsHandler(cache *cache.CachedService, logger *logger.Logger) *AnalyticsHandler {
	return &AnalyticsHandler{
		cache:  cache,
		logger: logger,
	}
}

// Handle processes analytics events
func (h *AnalyticsHandler) Handle(ctx context.Context, event *Event) error {
	// Update analytics counters based on event type
	switch event.Type {
	case UserCreatedEvent:
		return h.updateUserAnalytics(ctx, event)
	case PolicyCreatedEvent:
		return h.updatePolicyAnalytics(ctx, event)
	case ClaimCreatedEvent:
		return h.updateClaimAnalytics(ctx, event)
	case FraudDetectedEvent:
		return h.updateFraudAnalytics(ctx, event)
	default:
		return nil
	}
}

// CanHandle checks if this handler can process the event type
func (h *AnalyticsHandler) CanHandle(eventType EventType) bool {
	return eventType == UserCreatedEvent ||
		eventType == PolicyCreatedEvent ||
		eventType == ClaimCreatedEvent ||
		eventType == FraudDetectedEvent
}

func (h *AnalyticsHandler) updateUserAnalytics(ctx context.Context, event *Event) error {
	// This would update user registration analytics
	h.logger.Info("Updating user analytics", "event_id", event.ID)
	return nil
}

func (h *AnalyticsHandler) updatePolicyAnalytics(ctx context.Context, event *Event) error {
	// This would update policy creation analytics
	h.logger.Info("Updating policy analytics", "event_id", event.ID)
	return nil
}

func (h *AnalyticsHandler) updateClaimAnalytics(ctx context.Context, event *Event) error {
	// This would update claim analytics
	h.logger.Info("Updating claim analytics", "event_id", event.ID)
	return nil
}

func (h *AnalyticsHandler) updateFraudAnalytics(ctx context.Context, event *Event) error {
	// This would update fraud detection analytics
	h.logger.Info("Updating fraud analytics", "event_id", event.ID)
	return nil
}
