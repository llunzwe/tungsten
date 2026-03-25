package events

import (
	"context"
	"fmt"
	"time"
	
	"smartsure/internal/domain/models"
	"smartsure/pkg/logger"
	
	"github.com/google/uuid"
)

// EventType represents the type of event
type EventType string

const (
	// User events
	UserCreatedEvent  EventType = "user.created"
	UserUpdatedEvent  EventType = "user.updated"
	UserVerifiedEvent EventType = "user.verified"
	
	// Device events
	DeviceRegisteredEvent EventType = "device.registered"
	DeviceUpdatedEvent    EventType = "device.updated"
	DeviceVerifiedEvent   EventType = "device.verified"
	
	// Policy events
	PolicyCreatedEvent   EventType = "policy.created"
	PolicyActivatedEvent EventType = "policy.activated"
	PolicyRenewedEvent   EventType = "policy.renewed"
	PolicyCancelledEvent EventType = "policy.cancelled"
	
	// Claim events
	ClaimCreatedEvent   EventType = "claim.created"
	ClaimProcessedEvent EventType = "claim.processed"
	ClaimApprovedEvent  EventType = "claim.approved"
	ClaimRejectedEvent  EventType = "claim.rejected"
	
	// Fraud events
	FraudDetectedEvent EventType = "fraud.detected"
	FraudAlertEvent    EventType = "fraud.alert"
	
	// Compliance events
	ComplianceViolationEvent EventType = "compliance.violation"
	KYCStatusChangedEvent    EventType = "kyc.status_changed"
	
	// System events
	SystemHealthEvent EventType = "system.health"
	SystemErrorEvent  EventType = "system.error"
)

// Event represents a domain event
type Event struct {
	ID            uuid.UUID              `json:"id"`
	Type          EventType              `json:"type"`
	Source        string                 `json:"source"`
	Subject       string                 `json:"subject"`
	Data          map[string]interface{} `json:"data"`
	Metadata      map[string]interface{} `json:"metadata"`
	Timestamp     time.Time              `json:"timestamp"`
	Version       string                 `json:"version"`
	CorrelationID string                 `json:"correlation_id,omitempty"`
}

// NewEvent creates a new event
func NewEvent(eventType EventType, source, subject string, data map[string]interface{}) *Event {
	return &Event{
		ID:        uuid.New(),
		Type:      eventType,
		Source:    source,
		Subject:   subject,
		Data:      data,
		Metadata:  make(map[string]interface{}),
		Timestamp: time.Now(),
		Version:   "1.0",
	}
}

// WithCorrelationID sets the correlation ID for the event
func (e *Event) WithCorrelationID(correlationID string) *Event {
	e.CorrelationID = correlationID
	return e
}

// WithMetadata adds metadata to the event
func (e *Event) WithMetadata(key string, value interface{}) *Event {
	e.Metadata[key] = value
	return e
}

// EventPublisher interface for publishing events
type EventPublisher interface {
	Publish(ctx context.Context, event *Event) error
	PublishBatch(ctx context.Context, events []*Event) error
	Close() error
}

// EventHandler interface for handling events
type EventHandler interface {
	Handle(ctx context.Context, event *Event) error
	CanHandle(eventType EventType) bool
}

// InMemoryEventPublisher provides in-memory event publishing for development
type InMemoryEventPublisher struct {
	handlers map[EventType][]EventHandler
	logger   *logger.Logger
}

// NewInMemoryEventPublisher creates a new in-memory event publisher
func NewInMemoryEventPublisher(logger *logger.Logger) *InMemoryEventPublisher {
	return &InMemoryEventPublisher{
		handlers: make(map[EventType][]EventHandler),
		logger:   logger,
	}
}

// Subscribe registers an event handler for specific event types
func (p *InMemoryEventPublisher) Subscribe(eventType EventType, handler EventHandler) {
	p.handlers[eventType] = append(p.handlers[eventType], handler)
	p.logger.Info("Event handler subscribed", "event_type", eventType, "handler", fmt.Sprintf("%T", handler))
}

// Publish publishes an event to all registered handlers
func (p *InMemoryEventPublisher) Publish(ctx context.Context, event *Event) error {
	handlers, exists := p.handlers[event.Type]
	if !exists {
		p.logger.Debug("No handlers registered for event type", "event_type", event.Type)
		return nil
	}
	
	p.logger.Info("Publishing event", "event_id", event.ID, "event_type", event.Type, "handlers_count", len(handlers))
	
	for _, handler := range handlers {
		go func(h EventHandler) {
			if err := h.Handle(ctx, event); err != nil {
				p.logger.Error("Event handler failed",
					"event_id", event.ID,
					"event_type", event.Type,
					"handler", fmt.Sprintf("%T", h),
					"error", err)
			}
		}(handler)
	}
	
	return nil
}

// PublishBatch publishes multiple events
func (p *InMemoryEventPublisher) PublishBatch(ctx context.Context, events []*Event) error {
	for _, event := range events {
		if err := p.Publish(ctx, event); err != nil {
			return fmt.Errorf("failed to publish event %s: %w", event.ID, err)
		}
	}
	return nil
}

// Close closes the event publisher
func (p *InMemoryEventPublisher) Close() error {
	p.logger.Info("Event publisher closed")
	return nil
}

// Event builders for common domain events

// BuildUserCreatedEvent creates a user created event
func BuildUserCreatedEvent(user *models.User) *Event {
	return NewEvent(UserCreatedEvent, "user-service", user.ID.String(), map[string]interface{}{
		"user_id":    user.ID,
		"email":      user.Email,
		"first_name": user.FirstName,
		"last_name":  user.LastName,
		"role":       "user", // TODO: Get actual role from user model
		"created_at": user.CreatedAt,
	})
}

// BuildDeviceRegisteredEvent creates a device registered event
func BuildDeviceRegisteredEvent(device *models.Device) *Event {
	return NewEvent(DeviceRegisteredEvent, "device-service", device.ID.String(), map[string]interface{}{
		"device_id":  device.ID,
		"imei":       device.DeviceIdentification.IMEI,
		"brand":      device.DeviceClassification.Brand,
		"model":      device.DeviceClassification.Model,
		"owner_id":   device.DeviceOwnership.OwnerID,
		"grade":      "", // TODO: Get actual grade from device model
		"value":      device.DeviceFinancial.CurrentValue.Amount,
		"created_at": device.CreatedAt,
	})
}

// BuildPolicyCreatedEvent creates a policy created event
func BuildPolicyCreatedEvent(policy *models.Policy) *Event {
	return NewEvent(PolicyCreatedEvent, "policy-service", policy.ID.String(), map[string]interface{}{
		"policy_id":       policy.ID,
		"policy_number":   policy.PolicyIdentification.PolicyNumber,
		"customer_id":     policy.PolicyRelationships.CustomerID,
		"device_id":       policy.PolicyRelationships.DeviceID,
		"policy_type":     string(policy.PolicyClassification.PolicyType),
		"premium_amount":  policy.PolicyPricing.FinalPremium.Amount,
		"coverage_amount": policy.PolicyCoverageDetails.CoverageAmount.Amount,
		"status":          string(policy.PolicyLifecycle.Status),
		"created_at":      policy.CreatedAt,
	})
}

// BuildClaimCreatedEvent creates a claim created event
func BuildClaimCreatedEvent(claim *models.Claim) *Event {
	return NewEvent(ClaimCreatedEvent, "claims-service", claim.ID.String(), map[string]interface{}{
		"claim_id":       claim.ID,
		"claim_number":   claim.ClaimIdentification.ClaimNumber,
		"policy_id":      claim.PolicyID,
		"customer_id":    claim.CustomerID,
		"incident_type":  claim.ClaimIdentification.ClaimType,
		"claimed_amount": claim.ClaimFinancial.ClaimedAmount,
		"status":         claim.ClaimLifecycle.Status,
		"created_at":     claim.CreatedAt,
	})
}

// BuildFraudDetectedEvent creates a fraud detected event
func BuildFraudDetectedEvent(userID uuid.UUID, fraudType string, score float64, indicators []string) *Event {
	return NewEvent(FraudDetectedEvent, "fraud-service", userID.String(), map[string]interface{}{
		"user_id":     userID,
		"fraud_type":  fraudType,
		"score":       score,
		"indicators":  indicators,
		"severity":    determineFraudSeverity(score),
		"detected_at": time.Now(),
	})
}

// BuildComplianceViolationEvent creates a compliance violation event
func BuildComplianceViolationEvent(userID uuid.UUID, violationType string, details map[string]interface{}) *Event {
	return NewEvent(ComplianceViolationEvent, "compliance-service", userID.String(), map[string]interface{}{
		"user_id":        userID,
		"violation_type": violationType,
		"details":        details,
		"severity":       determineComplianceSeverity(violationType),
		"detected_at":    time.Now(),
	})
}

// Helper functions
func determineFraudSeverity(score float64) string {
	if score >= 80 {
		return "critical"
	} else if score >= 60 {
		return "high"
	} else if score >= 40 {
		return "medium"
	}
	return "low"
}

func determineComplianceSeverity(violationType string) string {
	switch violationType {
	case "sanctions_match", "kyc_failure":
		return "critical"
	case "data_protection_violation":
		return "high"
	case "age_verification_failure":
		return "medium"
	default:
		return "low"
	}
}

// EventStore interface for persisting events
type EventStore interface {
	Store(ctx context.Context, event *Event) error
	GetEvents(ctx context.Context, subject string, fromTime time.Time) ([]*Event, error)
	GetEventsByType(ctx context.Context, eventType EventType, limit int) ([]*Event, error)
}

// InMemoryEventStore provides in-memory event storage
type InMemoryEventStore struct {
	events []Event
	logger *logger.Logger
}

// NewInMemoryEventStore creates a new in-memory event store
func NewInMemoryEventStore(logger *logger.Logger) *InMemoryEventStore {
	return &InMemoryEventStore{
		events: make([]Event, 0),
		logger: logger,
	}
}

// Store stores an event
func (s *InMemoryEventStore) Store(ctx context.Context, event *Event) error {
	s.events = append(s.events, *event)
	s.logger.Debug("Event stored", "event_id", event.ID, "event_type", event.Type)
	return nil
}

// GetEvents retrieves events for a subject since a given time
func (s *InMemoryEventStore) GetEvents(ctx context.Context, subject string, fromTime time.Time) ([]*Event, error) {
	var result []*Event
	for i := range s.events {
		event := &s.events[i]
		if event.Subject == subject && event.Timestamp.After(fromTime) {
			result = append(result, event)
		}
	}
	return result, nil
}

// GetEventsByType retrieves events by type with limit
func (s *InMemoryEventStore) GetEventsByType(ctx context.Context, eventType EventType, limit int) ([]*Event, error) {
	var result []*Event
	count := 0
	
	// Iterate in reverse to get most recent events first
	for i := len(s.events) - 1; i >= 0 && count < limit; i-- {
		event := &s.events[i]
		if event.Type == eventType {
			result = append(result, event)
			count++
		}
	}
	
	return result, nil
}

// EventBus combines publisher and store
type EventBus struct {
	publisher EventPublisher
	store     EventStore
	logger    *logger.Logger
}

// NewEventBus creates a new event bus
func NewEventBus(publisher EventPublisher, store EventStore, logger *logger.Logger) *EventBus {
	return &EventBus{
		publisher: publisher,
		store:     store,
		logger:    logger,
	}
}

// Publish publishes and stores an event
func (b *EventBus) Publish(ctx context.Context, event *Event) error {
	// Store the event first
	if err := b.store.Store(ctx, event); err != nil {
		b.logger.Error("Failed to store event", "event_id", event.ID, "error", err)
		return fmt.Errorf("failed to store event: %w", err)
	}
	
	// Then publish it
	if err := b.publisher.Publish(ctx, event); err != nil {
		b.logger.Error("Failed to publish event", "event_id", event.ID, "error", err)
		return fmt.Errorf("failed to publish event: %w", err)
	}
	
	return nil
}

// Subscribe registers an event handler
func (b *EventBus) Subscribe(eventType EventType, handler EventHandler) {
	if inMemoryPublisher, ok := b.publisher.(*InMemoryEventPublisher); ok {
		inMemoryPublisher.Subscribe(eventType, handler)
	}
}

// GetEvents retrieves stored events
func (b *EventBus) GetEvents(ctx context.Context, subject string, fromTime time.Time) ([]*Event, error) {
	return b.store.GetEvents(ctx, subject, fromTime)
}

// Close closes the event bus
func (b *EventBus) Close() error {
	return b.publisher.Close()
}
