package database

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseModel provides a standardized base for all domain models with PostgreSQL UUID support
type BaseModel struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

// BeforeCreate hook for BaseModel - lets PostgreSQL handle UUID generation
func (b *BaseModel) BeforeCreate(tx *gorm.DB) error {
	// If ID is not set, let PostgreSQL generate it using gen_random_uuid()
	// This is handled by the database default value in the schema
	if b.ID == uuid.Nil {
		// PostgreSQL will generate the UUID automatically
		return nil
	}
	return nil
}

// BusinessIdentifierModel extends BaseModel with business identifier generation
type BusinessIdentifierModel struct {
	BaseModel
}

// BeforeCreate hook for BusinessIdentifierModel
func (b *BusinessIdentifierModel) BeforeCreate(tx *gorm.DB) error {
	// Call parent BeforeCreate first
	if err := b.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Business-specific identifier generation will be handled in individual models
	return nil
}

// AuditableModel extends BaseModel with audit trail support
type AuditableModel struct {
	BaseModel
	CreatedBy uuid.UUID `gorm:"type:uuid" json:"created_by,omitempty"`
	UpdatedBy uuid.UUID `gorm:"type:uuid" json:"updated_by,omitempty"`
}

// BeforeCreate hook for AuditableModel
func (a *AuditableModel) BeforeCreate(tx *gorm.DB) error {
	// Call parent BeforeCreate first
	if err := a.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Set created_by from context if available
	if userID := GetUserIDFromContext(tx.Statement.Context); userID != uuid.Nil {
		a.CreatedBy = userID
	}

	return nil
}

// BeforeUpdate hook for AuditableModel
func (a *AuditableModel) BeforeUpdate(tx *gorm.DB) error {
	// Set updated_by from context if available
	if userID := GetUserIDFromContext(tx.Statement.Context); userID != uuid.Nil {
		a.UpdatedBy = userID
	}

	return nil
}

// TenantModel extends BaseModel with multi-tenant support
type TenantModel struct {
	BaseModel
	TenantID uuid.UUID `gorm:"type:uuid;index" json:"tenant_id,omitempty"`
}

// BeforeCreate hook for TenantModel
func (t *TenantModel) BeforeCreate(tx *gorm.DB) error {
	// Call parent BeforeCreate first
	if err := t.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Set tenant_id from context if available
	if tenantID := GetTenantIDFromContext(tx.Statement.Context); tenantID != uuid.Nil {
		t.TenantID = tenantID
	}

	return nil
}

// ComplianceModel extends AuditableModel with compliance tracking
type ComplianceModel struct {
	AuditableModel
	ComplianceVersion string    `gorm:"size:50" json:"compliance_version,omitempty"`
	LastAuditDate     time.Time `json:"last_audit_date,omitempty"`
	NextAuditDate     time.Time `json:"next_audit_date,omitempty"`
}

// BeforeCreate hook for ComplianceModel
func (c *ComplianceModel) BeforeCreate(tx *gorm.DB) error {
	// Call parent BeforeCreate first
	if err := c.AuditableModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Set compliance version if not provided
	if c.ComplianceVersion == "" {
		c.ComplianceVersion = "v1.0"
	}

	// Set initial audit dates
	if c.LastAuditDate.IsZero() {
		c.LastAuditDate = time.Now()
	}
	if c.NextAuditDate.IsZero() {
		c.NextAuditDate = time.Now().AddDate(1, 0, 0) // Next audit in 1 year
	}

	return nil
}

// SecurityModel extends AuditableModel with security tracking
type SecurityModel struct {
	AuditableModel
	SecurityLevel    string    `gorm:"size:20;default:'standard'" json:"security_level"`
	EncryptionStatus string    `gorm:"size:20;default:'encrypted'" json:"encryption_status"`
	LastSecurityScan time.Time `json:"last_security_scan,omitempty"`
}

// BeforeCreate hook for SecurityModel
func (s *SecurityModel) BeforeCreate(tx *gorm.DB) error {
	// Call parent BeforeCreate first
	if err := s.AuditableModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Set default security settings
	if s.SecurityLevel == "" {
		s.SecurityLevel = "standard"
	}
	if s.EncryptionStatus == "" {
		s.EncryptionStatus = "encrypted"
	}
	if s.LastSecurityScan.IsZero() {
		s.LastSecurityScan = time.Now()
	}

	return nil
}

// VersionedModel extends BaseModel with versioning support
type VersionedModel struct {
	BaseModel
	Version     int       `gorm:"default:1" json:"version"`
	PreviousID  uuid.UUID `gorm:"type:uuid" json:"previous_id,omitempty"`
	IsLatest    bool      `gorm:"default:true" json:"is_latest"`
	VersionedAt time.Time `gorm:"autoCreateTime" json:"versioned_at"`
}

// BeforeCreate hook for VersionedModel
func (v *VersionedModel) BeforeCreate(tx *gorm.DB) error {
	// Call parent BeforeCreate first
	if err := v.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Set initial version if not provided
	if v.Version == 0 {
		v.Version = 1
	}

	// Set as latest version
	v.IsLatest = true
	v.VersionedAt = time.Now()

	return nil
}

// AnalyticsModel extends BaseModel with analytics tracking
type AnalyticsModel struct {
	BaseModel
	MetricType  string                 `gorm:"size:50;index" json:"metric_type"`
	MetricValue float64                `json:"metric_value"`
	MetricUnit  string                 `gorm:"size:20" json:"metric_unit,omitempty"`
	Dimensions  map[string]interface{} `gorm:"type:jsonb" json:"dimensions,omitempty"`
	CollectedAt time.Time              `gorm:"index" json:"collected_at"`
	ProcessedAt time.Time              `json:"processed_at,omitempty"`
}

// BeforeCreate hook for AnalyticsModel
func (a *AnalyticsModel) BeforeCreate(tx *gorm.DB) error {
	// Call parent BeforeCreate first
	if err := a.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Set collection timestamp if not provided
	if a.CollectedAt.IsZero() {
		a.CollectedAt = time.Now()
	}

	return nil
}

// EventModel extends BaseModel with event sourcing support
type EventModel struct {
	BaseModel
	EventType    string                 `gorm:"size:100;index" json:"event_type"`
	AggregateID  uuid.UUID              `gorm:"type:uuid;index" json:"aggregate_id"`
	EventData    map[string]interface{} `gorm:"type:jsonb" json:"event_data"`
	EventVersion int                    `gorm:"default:1" json:"event_version"`
	OccurredAt   time.Time              `gorm:"index" json:"occurred_at"`
	ProcessedAt  time.Time              `json:"processed_at,omitempty"`
}

// BeforeCreate hook for EventModel
func (e *EventModel) BeforeCreate(tx *gorm.DB) error {
	// Call parent BeforeCreate first
	if err := e.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Set event timestamp if not provided
	if e.OccurredAt.IsZero() {
		e.OccurredAt = time.Now()
	}

	// Set event version if not provided
	if e.EventVersion == 0 {
		e.EventVersion = 1
	}

	return nil
}
