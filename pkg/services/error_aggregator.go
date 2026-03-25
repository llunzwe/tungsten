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

// ErrorAggregator aggregates and tracks errors
type ErrorAggregator struct {
	db     *gorm.DB
	logger *logrus.Logger
}

// NewErrorAggregator creates a new error aggregator
func NewErrorAggregator(db *gorm.DB, logger *logrus.Logger) *ErrorAggregator {
	return &ErrorAggregator{
		db:     db,
		logger: logger,
	}
}

// LogError logs an error and aggregates it
func (e *ErrorAggregator) LogError(ctx context.Context, errorType, severity, service, operation string, err error, contextData map[string]interface{}) error {
	errorLog := &models.ErrorLog{
		ErrorType:    errorType,
		Severity:     severity,
		Service:      service,
		Operation:    operation,
		ErrorMessage: err.Error(),
		FirstOccurredAt: time.Now(),
		LastOccurredAt:  time.Now(),
		OccurrenceCount:  1,
	}

	// Check if similar error exists
	var existing models.ErrorLog
	query := e.db.WithContext(ctx).
		Where("error_type = ? AND service = ? AND operation = ? AND severity = ? AND resolved = false",
			errorType, service, operation, severity).
		Order("last_occurred_at DESC").
		First(&existing)

	if query.Error == nil {
		// Update existing error
		existing.IncrementOccurrence()
		if contextData != nil {
			// Merge context data
			existing.Context = fmt.Sprintf("%v", contextData)
		}
		return e.db.WithContext(ctx).Save(&existing).Error
	}

	// Create new error log
	if contextData != nil {
		errorLog.Context = fmt.Sprintf("%v", contextData)
	}

	return e.db.WithContext(ctx).Create(errorLog).Error
}

// GetCriticalErrors retrieves critical errors
func (e *ErrorAggregator) GetCriticalErrors(ctx context.Context, limit int) ([]*models.ErrorLog, error) {
	if limit <= 0 {
		limit = 10
	}

	var errors []*models.ErrorLog
	if err := e.db.WithContext(ctx).
		Where("severity = ? AND resolved = false", "critical").
		Order("last_occurred_at DESC").
		Limit(limit).
		Find(&errors).Error; err != nil {
		return nil, fmt.Errorf("failed to get critical errors: %w", err)
	}
	return errors, nil
}

// ResolveError marks an error as resolved
func (e *ErrorAggregator) ResolveError(ctx context.Context, errorID uuid.UUID, resolvedBy uuid.UUID, resolution string) error {
	return e.db.WithContext(ctx).Model(&models.ErrorLog{}).
		Where("id = ?", errorID).
		Updates(map[string]interface{}{
			"resolved":    true,
			"resolved_at": time.Now(),
			"resolved_by": resolvedBy,
			"resolution":  resolution,
		}).Error
}

// GetErrorStats retrieves error statistics
func (e *ErrorAggregator) GetErrorStats(ctx context.Context, since time.Time) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Count by severity
	var severityCounts []struct {
		Severity string
		Count    int
	}
	if err := e.db.WithContext(ctx).
		Model(&models.ErrorLog{}).
		Select("severity, COUNT(*) as count").
		Where("created_at >= ?", since).
		Group("severity").
		Scan(&severityCounts).Error; err != nil {
		return nil, fmt.Errorf("failed to get severity counts: %w", err)
	}

	stats["by_severity"] = severityCounts

	// Count by service
	var serviceCounts []struct {
		Service string
		Count   int
	}
	if err := e.db.WithContext(ctx).
		Model(&models.ErrorLog{}).
		Select("service, COUNT(*) as count").
		Where("created_at >= ?", since).
		Group("service").
		Order("count DESC").
		Limit(10).
		Scan(&serviceCounts).Error; err != nil {
		return nil, fmt.Errorf("failed to get service counts: %w", err)
	}

	stats["by_service"] = serviceCounts

	// Unresolved critical errors
	var criticalCount int64
	if err := e.db.WithContext(ctx).
		Model(&models.ErrorLog{}).
		Where("severity = ? AND resolved = false", "critical").
		Count(&criticalCount).Error; err != nil {
		return nil, fmt.Errorf("failed to get critical count: %w", err)
	}

	stats["unresolved_critical"] = criticalCount

	return stats, nil
}

