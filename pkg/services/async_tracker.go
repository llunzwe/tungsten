package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"smartsure/internal/domain/models"
)

// AsyncTracker tracks asynchronous operations
type AsyncTracker struct {
	db     *gorm.DB
	logger *logrus.Logger
}

// NewAsyncTracker creates a new async tracker
func NewAsyncTracker(db *gorm.DB, logger *logrus.Logger) *AsyncTracker {
	return &AsyncTracker{
		db:     db,
		logger: logger,
	}
}

// StartOperation starts tracking an async operation
func (t *AsyncTracker) StartOperation(ctx context.Context, operationType, entityType string, entityID uuid.UUID) (*models.AsyncOperation, error) {
	operation := &models.AsyncOperation{
		OperationType: operationType,
		EntityType:    entityType,
		EntityID:      entityID,
		Status:        "pending",
		Progress:      0,
	}

	if err := t.db.WithContext(ctx).Create(operation).Error; err != nil {
		return nil, fmt.Errorf("failed to create async operation: %w", err)
	}

	return operation, nil
}

// MarkProcessing marks operation as processing
func (t *AsyncTracker) MarkProcessing(ctx context.Context, operationID uuid.UUID) error {
	operation := &models.AsyncOperation{}
	if err := t.db.WithContext(ctx).First(operation, operationID).Error; err != nil {
		return fmt.Errorf("failed to find operation: %w", err)
	}

	operation.MarkProcessing()
	return t.db.WithContext(ctx).Save(operation).Error
}

// UpdateProgress updates operation progress
func (t *AsyncTracker) UpdateProgress(ctx context.Context, operationID uuid.UUID, progress int) error {
	operation := &models.AsyncOperation{}
	if err := t.db.WithContext(ctx).First(operation, operationID).Error; err != nil {
		return fmt.Errorf("failed to find operation: %w", err)
	}

	operation.UpdateProgress(progress)
	return t.db.WithContext(ctx).Save(operation).Error
}

// MarkCompleted marks operation as completed
func (t *AsyncTracker) MarkCompleted(ctx context.Context, operationID uuid.UUID, result string) error {
	operation := &models.AsyncOperation{}
	if err := t.db.WithContext(ctx).First(operation, operationID).Error; err != nil {
		return fmt.Errorf("failed to find operation: %w", err)
	}

	operation.MarkCompleted(result)
	return t.db.WithContext(ctx).Save(operation).Error
}

// MarkFailed marks operation as failed
func (t *AsyncTracker) MarkFailed(ctx context.Context, operationID uuid.UUID, err error) error {
	operation := &models.AsyncOperation{}
	if dbErr := t.db.WithContext(ctx).First(operation, operationID).Error; dbErr != nil {
		return fmt.Errorf("failed to find operation: %w", dbErr)
	}

	operation.MarkFailed(err)
	return t.db.WithContext(ctx).Save(operation).Error
}

// GetOperation retrieves an operation by ID
func (t *AsyncTracker) GetOperation(ctx context.Context, operationID uuid.UUID) (*models.AsyncOperation, error) {
	var operation models.AsyncOperation
	if err := t.db.WithContext(ctx).First(&operation, operationID).Error; err != nil {
		return nil, fmt.Errorf("failed to get operation: %w", err)
	}
	return &operation, nil
}

// GetOperationsByEntity retrieves operations for an entity
func (t *AsyncTracker) GetOperationsByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]*models.AsyncOperation, error) {
	var operations []*models.AsyncOperation
	if err := t.db.WithContext(ctx).
		Where("entity_type = ? AND entity_id = ?", entityType, entityID).
		Order("created_at DESC").
		Find(&operations).Error; err != nil {
		return nil, fmt.Errorf("failed to get operations: %w", err)
	}
	return operations, nil
}

// CleanupOldOperations removes old completed/failed operations
func (t *AsyncTracker) CleanupOldOperations(ctx context.Context, olderThan time.Duration) error {
	cutoff := time.Now().Add(-olderThan)
	return t.db.WithContext(ctx).
		Where("status IN ? AND completed_at < ?", []string{"completed", "failed"}, cutoff).
		Delete(&models.AsyncOperation{}).Error
}

