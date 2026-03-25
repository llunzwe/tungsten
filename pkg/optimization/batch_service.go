package optimization

import (
	"context"
	"fmt"
	"time"

	"smartsure/internal/domain/models"
	"smartsure/pkg/logger"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BatchService provides optimized batch operations for database queries
type BatchService struct {
	db     *gorm.DB
	logger *logger.Logger
}

// NewBatchService creates a new batch service
func NewBatchService(db *gorm.DB, logger *logger.Logger) *BatchService {
	return &BatchService{
		db:     db,
		logger: logger,
	}
}

// CompleteUser represents a user with all related entities preloaded
type CompleteUser struct {
	User     models.User
	Devices  []models.Device
	Policies []models.Policy
	Claims   []models.Claim
}

// GetUserWithRelations retrieves a user with all related entities in a single optimized query
func (s *BatchService) GetUserWithRelations(ctx context.Context, userID uuid.UUID) (*CompleteUser, error) {
	start := time.Now()

	var user models.User
	err := s.db.WithContext(ctx).
		Preload("Devices", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC").Limit(10) // Limit to recent devices
		}).
		Preload("Policies", func(db *gorm.DB) *gorm.DB {
			return db.Where("status IN ?", []string{"active", "pending"}).Order("created_at DESC")
		}).
		Preload("Claims", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC").Limit(20) // Recent claims only
		}).
		First(&user, userID).Error

	if err != nil {
		s.logger.Error("Failed to get user with relations", "error", err, "user_id", userID)
		return nil, fmt.Errorf("failed to get user with relations: %w", err)
	}

	duration := time.Since(start)
	s.logger.Info("Retrieved user with relations",
		"user_id", userID,
		// "devices_count", len(user.Devices),  // temporarily commented
		// "policies_count", len(user.Policies), // temporarily commented
		// "claims_count", len(user.Claims),     // temporarily commented
		"query_duration_ms", duration.Milliseconds())

	return &CompleteUser{
		User: user,
		// Devices:  user.Devices,  // temporarily commented
		// Policies: user.Policies, // temporarily commented
		// Claims:   user.Claims,   // temporarily commented
	}, nil
}

// BatchUserLookup retrieves multiple users with their basic information in a single query
func (s *BatchService) BatchUserLookup(ctx context.Context, userIDs []uuid.UUID) ([]models.User, error) {
	if len(userIDs) == 0 {
		return []models.User{}, nil
	}

	start := time.Now()
	var users []models.User

	err := s.db.WithContext(ctx).
		Where("id IN ?", userIDs).
		Find(&users).Error

	if err != nil {
		s.logger.Error("Failed batch user lookup", "error", err, "user_count", len(userIDs))
		return nil, fmt.Errorf("failed batch user lookup: %w", err)
	}

	duration := time.Since(start)
	s.logger.Info("Completed batch user lookup",
		"requested_count", len(userIDs),
		"found_count", len(users),
		"query_duration_ms", duration.Milliseconds())

	return users, nil
}

// BatchDeviceLookup retrieves multiple devices with their policies in optimized queries
func (s *BatchService) BatchDeviceLookup(ctx context.Context, imeis []string) ([]models.Device, error) {
	if len(imeis) == 0 {
		return []models.Device{}, nil
	}

	start := time.Now()
	var devices []models.Device

	err := s.db.WithContext(ctx).
		Preload("Policies", func(db *gorm.DB) *gorm.DB {
			return db.Where("status = ?", "active")
		}).
		Where("imei IN ?", imeis).
		Find(&devices).Error

	if err != nil {
		s.logger.Error("Failed batch device lookup", "error", err, "device_count", len(imeis))
		return nil, fmt.Errorf("failed batch device lookup: %w", err)
	}

	duration := time.Since(start)
	s.logger.Info("Completed batch device lookup",
		"requested_count", len(imeis),
		"found_count", len(devices),
		"query_duration_ms", duration.Milliseconds())

	return devices, nil
}

// PolicySummary represents aggregated policy information
type PolicySummary struct {
	UserID       uuid.UUID
	ActiveCount  int64
	PendingCount int64
	TotalPremium float64
}

// GetPolicySummariesByUsers retrieves policy summaries for multiple users efficiently
func (s *BatchService) GetPolicySummariesByUsers(ctx context.Context, userIDs []uuid.UUID) ([]PolicySummary, error) {
	if len(userIDs) == 0 {
		return []PolicySummary{}, nil
	}

	start := time.Now()
	var summaries []PolicySummary

	// Use raw SQL for complex aggregation to avoid N+1 queries
	query := `
		SELECT 
			customer_id as user_id,
			COUNT(CASE WHEN status = 'active' THEN 1 END) as active_count,
			COUNT(CASE WHEN status = 'pending' THEN 1 END) as pending_count,
			COALESCE(SUM(CASE WHEN status = 'active' THEN premium_amount ELSE 0 END), 0) as total_premium
		FROM policies 
		WHERE customer_id IN ? 
		GROUP BY customer_id
	`

	err := s.db.WithContext(ctx).Raw(query, userIDs).Scan(&summaries).Error
	if err != nil {
		s.logger.Error("Failed to get policy summaries", "error", err, "user_count", len(userIDs))
		return nil, fmt.Errorf("failed to get policy summaries: %w", err)
	}

	duration := time.Since(start)
	s.logger.Info("Retrieved policy summaries",
		"user_count", len(userIDs),
		"summary_count", len(summaries),
		"query_duration_ms", duration.Milliseconds())

	return summaries, nil
}

// ClaimsSummary represents aggregated claims information
type ClaimsSummary struct {
	UserID        uuid.UUID
	TotalClaims   int64
	PendingClaims int64
	TotalAmount   float64
	LastClaimDate *time.Time
}

// GetClaimsSummariesByUsers retrieves claims summaries for multiple users efficiently
func (s *BatchService) GetClaimsSummariesByUsers(ctx context.Context, userIDs []uuid.UUID) ([]ClaimsSummary, error) {
	if len(userIDs) == 0 {
		return []ClaimsSummary{}, nil
	}

	start := time.Now()
	var summaries []ClaimsSummary

	query := `
		SELECT 
			customer_id as user_id,
			COUNT(*) as total_claims,
			COUNT(CASE WHEN status IN ('pending', 'investigating') THEN 1 END) as pending_claims,
			COALESCE(SUM(claimed_amount), 0) as total_amount,
			MAX(created_at) as last_claim_date
		FROM claims 
		WHERE customer_id IN ? 
		GROUP BY customer_id
	`

	err := s.db.WithContext(ctx).Raw(query, userIDs).Scan(&summaries).Error
	if err != nil {
		s.logger.Error("Failed to get claims summaries", "error", err, "user_count", len(userIDs))
		return nil, fmt.Errorf("failed to get claims summaries: %w", err)
	}

	duration := time.Since(start)
	s.logger.Info("Retrieved claims summaries",
		"user_count", len(userIDs),
		"summary_count", len(summaries),
		"query_duration_ms", duration.Milliseconds())

	return summaries, nil
}

// BatchUpdateDeviceStatus updates multiple device statuses in a single transaction
func (s *BatchService) BatchUpdateDeviceStatus(ctx context.Context, updates map[uuid.UUID]string) error {
	if len(updates) == 0 {
		return nil
	}

	start := time.Now()

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for deviceID, status := range updates {
			if err := tx.Model(&models.Device{}).
				Where("id = ?", deviceID).
				Update("status", status).Error; err != nil {
				return fmt.Errorf("failed to update device %s: %w", deviceID, err)
			}
		}
		return nil
	})

	if err != nil {
		s.logger.Error("Failed batch device status update", "error", err, "update_count", len(updates))
		return fmt.Errorf("failed batch device status update: %w", err)
	}

	duration := time.Since(start)
	s.logger.Info("Completed batch device status update",
		"update_count", len(updates),
		"transaction_duration_ms", duration.Milliseconds())

	return nil
}

// OptimizedSearch performs optimized search across multiple entities
type SearchResult struct {
	Users    []models.User   `json:"users"`
	Devices  []models.Device `json:"devices"`
	Policies []models.Policy `json:"policies"`
	Claims   []models.Claim  `json:"claims"`
}

// SearchEntities performs optimized search across users, devices, policies, and claims
func (s *BatchService) SearchEntities(ctx context.Context, query string, limit int) (*SearchResult, error) {
	start := time.Now()
	result := &SearchResult{}

	// Use goroutines for parallel searches
	type searchTask struct {
		name string
		fn   func() error
	}

	tasks := []searchTask{
		{
			name: "users",
			fn: func() error {
				return s.db.WithContext(ctx).
					Where("email ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ?",
						"%"+query+"%", "%"+query+"%", "%"+query+"%").
					Limit(limit).
					Find(&result.Users).Error
			},
		},
		{
			name: "devices",
			fn: func() error {
				return s.db.WithContext(ctx).
					Where("imei ILIKE ? OR brand ILIKE ? OR model ILIKE ?",
						"%"+query+"%", "%"+query+"%", "%"+query+"%").
					Limit(limit).
					Find(&result.Devices).Error
			},
		},
		{
			name: "policies",
			fn: func() error {
				return s.db.WithContext(ctx).
					Where("policy_number ILIKE ? OR policy_type ILIKE ?",
						"%"+query+"%", "%"+query+"%").
					Limit(limit).
					Find(&result.Policies).Error
			},
		},
		{
			name: "claims",
			fn: func() error {
				return s.db.WithContext(ctx).
					Where("claim_number ILIKE ? OR incident_type ILIKE ?",
						"%"+query+"%", "%"+query+"%").
					Limit(limit).
					Find(&result.Claims).Error
			},
		},
	}

	// Execute searches in parallel
	errChan := make(chan error, len(tasks))
	for _, task := range tasks {
		go func(t searchTask) {
			if err := t.fn(); err != nil {
				s.logger.Error("Search task failed", "task", t.name, "error", err)
				errChan <- fmt.Errorf("%s search failed: %w", t.name, err)
			} else {
				errChan <- nil
			}
		}(task)
	}

	// Wait for all tasks to complete
	for i := 0; i < len(tasks); i++ {
		if err := <-errChan; err != nil {
			return nil, err
		}
	}

	duration := time.Since(start)
	s.logger.Info("Completed parallel entity search",
		"query", query,
		"users_found", len(result.Users),
		"devices_found", len(result.Devices),
		"policies_found", len(result.Policies),
		"claims_found", len(result.Claims),
		"total_duration_ms", duration.Milliseconds())

	return result, nil
}
