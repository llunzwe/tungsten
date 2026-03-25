package resilience

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// IdempotencyKey represents an idempotency key record
type IdempotencyKey struct {
	ID            uuid.UUID  `gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	Key           string     `gorm:"type:varchar(255);unique_index;not null"`
	Operation     string     `gorm:"type:varchar(100);not null;index"`
	EntityType    string     `gorm:"type:varchar(50);not null;index"`
	EntityID      *uuid.UUID `gorm:"type:uuid;index"`
	RequestHash   string     `gorm:"type:varchar(64);not null"`
	Response      string     `gorm:"type:text"`
	Status        string     `gorm:"type:varchar(50);not null;default:'pending';index"` // "pending", "processing", "completed", "failed"
	CreatedAt     time.Time  `gorm:"type:timestamp;default:CURRENT_TIMESTAMP"`
	ExpiresAt     time.Time  `gorm:"type:timestamp;not null;index"`
}

// TableName specifies the table name
func (IdempotencyKey) TableName() string {
	return "idempotency_keys"
}

// IdempotencyService provides idempotency key management
type IdempotencyService struct {
	db     *gorm.DB
	ttl    time.Duration
}

// NewIdempotencyService creates a new idempotency service
func NewIdempotencyService(db *gorm.DB, ttl time.Duration) *IdempotencyService {
	if ttl == 0 {
		ttl = 24 * time.Hour
	}
	return &IdempotencyService{
		db:  db,
		ttl: ttl,
	}
}

// GenerateKey generates an idempotency key from request data
func (s *IdempotencyService) GenerateKey(operation, entityType string, requestData interface{}) string {
	data := fmt.Sprintf("%s:%s:%v", operation, entityType, requestData)
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// CheckOrReserve checks if key exists or reserves a new one
func (s *IdempotencyService) CheckOrReserve(ctx context.Context, key, operation, entityType, requestHash string) (*IdempotencyKey, bool, error) {
	var existing IdempotencyKey
	err := s.db.WithContext(ctx).Where("key = ?", key).First(&existing).Error

	if err == nil {
		// Key exists
		if existing.Status == "completed" {
			// Return cached response
			return &existing, true, nil
		}
		// Key is pending or processing - return conflict
		return &existing, false, fmt.Errorf("idempotency key already in use")
	}

	if err != gorm.ErrRecordNotFound {
		return nil, false, err
	}

	// Create new key
	newKey := &IdempotencyKey{
		Key:         key,
		Operation:   operation,
		EntityType:  entityType,
		RequestHash: requestHash,
		Status:      "pending",
		ExpiresAt:   time.Now().Add(s.ttl),
	}

	if err := s.db.WithContext(ctx).Create(newKey).Error; err != nil {
		return nil, false, err
	}

	return newKey, false, nil
}

// MarkProcessing marks key as processing
func (s *IdempotencyService) MarkProcessing(ctx context.Context, key string) error {
	return s.db.WithContext(ctx).Model(&IdempotencyKey{}).
		Where("key = ?", key).
		Update("status", "processing").Error
}

// MarkCompleted marks key as completed with response
func (s *IdempotencyService) MarkCompleted(ctx context.Context, key string, entityID uuid.UUID, response string) error {
	return s.db.WithContext(ctx).Model(&IdempotencyKey{}).
		Where("key = ?", key).
		Updates(map[string]interface{}{
			"status":     "completed",
			"entity_id":  entityID,
			"response":   response,
		}).Error
}

// MarkFailed marks key as failed
func (s *IdempotencyService) MarkFailed(ctx context.Context, key string) error {
	return s.db.WithContext(ctx).Model(&IdempotencyKey{}).
		Where("key = ?", key).
		Update("status", "failed").Error
}

// CleanupExpired removes expired keys
func (s *IdempotencyService) CleanupExpired(ctx context.Context) error {
	return s.db.WithContext(ctx).
		Where("expires_at < ?", time.Now()).
		Delete(&IdempotencyKey{}).Error
}

