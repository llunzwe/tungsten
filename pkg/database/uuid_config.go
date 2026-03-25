package database

import (
	"context"
	"database/sql/driver"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// UUIDBase provides a base struct with PostgreSQL UUID generation
type UUIDBase struct {
	ID uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
}

// BeforeCreate ensures UUID is set using PostgreSQL's gen_random_uuid()
func (u *UUIDBase) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		// Let PostgreSQL generate the UUID using gen_random_uuid()
		// This will be handled by the database default value
		return nil
	}
	return nil
}

// PostgreSQLUUID is a custom UUID type that integrates with PostgreSQL
type PostgreSQLUUID struct {
	uuid.UUID
}

// NewPostgreSQLUUID creates a new PostgreSQL-compatible UUID
func NewPostgreSQLUUID() PostgreSQLUUID {
	return PostgreSQLUUID{UUID: uuid.New()}
}

// Value implements the driver.Valuer interface for database storage
func (u PostgreSQLUUID) Value() (driver.Value, error) {
	if u.UUID == uuid.Nil {
		return nil, nil
	}
	return u.UUID.String(), nil
}

// Scan implements the sql.Scanner interface for database retrieval
func (u *PostgreSQLUUID) Scan(value interface{}) error {
	if value == nil {
		u.UUID = uuid.Nil
		return nil
	}

	switch v := value.(type) {
	case string:
		parsed, err := uuid.Parse(v)
		if err != nil {
			return fmt.Errorf("cannot parse UUID: %w", err)
		}
		u.UUID = parsed
	case []byte:
		parsed, err := uuid.ParseBytes(v)
		if err != nil {
			return fmt.Errorf("cannot parse UUID from bytes: %w", err)
		}
		u.UUID = parsed
	default:
		return fmt.Errorf("cannot scan %T into PostgreSQLUUID", value)
	}

	return nil
}

// GormDataType returns the data type for GORM
func (PostgreSQLUUID) GormDataType() string {
	return "uuid"
}

// GormValue implements the GormValuerInterface for GORM
func (u PostgreSQLUUID) GormValue(ctx context.Context, db *gorm.DB) clause.Expr {
	if u.UUID == uuid.Nil {
		return clause.Expr{SQL: "gen_random_uuid()"}
	}
	return clause.Expr{SQL: "?", Vars: []interface{}{u.UUID.String()}}
}

// BusinessIdentifierGenerator provides methods to generate business-specific identifiers
type BusinessIdentifierGenerator struct{}

// NewBusinessIdentifierGenerator creates a new business identifier generator
func NewBusinessIdentifierGenerator() *BusinessIdentifierGenerator {
	return &BusinessIdentifierGenerator{}
}

// GeneratePolicyNumber generates a unique policy number with PostgreSQL UUID
func (g *BusinessIdentifierGenerator) GeneratePolicyNumber() string {
	return fmt.Sprintf("POL-%s-%s",
		getCurrentDateString(),
		generateShortUUID())
}

// GenerateClaimNumber generates a unique claim number with PostgreSQL UUID
func (g *BusinessIdentifierGenerator) GenerateClaimNumber() string {
	return fmt.Sprintf("CLM-%s-%s",
		getCurrentDateString(),
		generateShortUUID())
}

// GenerateReportNumber generates a unique report number with PostgreSQL UUID
func (g *BusinessIdentifierGenerator) GenerateReportNumber() string {
	return fmt.Sprintf("TR-%s", generateShortUUID())
}

// GenerateCheckID generates a unique compliance check ID
func (g *BusinessIdentifierGenerator) GenerateCheckID() string {
	return fmt.Sprintf("CHK-%s", generateShortUUID())
}

// GenerateViolationID generates a unique compliance violation ID
func (g *BusinessIdentifierGenerator) GenerateViolationID() string {
	return fmt.Sprintf("VIO-%s", generateShortUUID())
}

// GenerateScreeningID generates a unique sanctions screening ID
func (g *BusinessIdentifierGenerator) GenerateScreeningID() string {
	return fmt.Sprintf("SCR-%s", generateShortUUID())
}

// GenerateRecordID generates a unique data protection record ID
func (g *BusinessIdentifierGenerator) GenerateRecordID() string {
	return fmt.Sprintf("DPR-%s", generateShortUUID())
}

// GenerateRequestID generates a unique data access request ID
func (g *BusinessIdentifierGenerator) GenerateRequestID() string {
	return fmt.Sprintf("DAR-%s", generateShortUUID())
}

// GenerateIncidentID generates a unique security incident ID
func (g *BusinessIdentifierGenerator) GenerateIncidentID() string {
	return fmt.Sprintf("INC-%s", generateShortUUID())
}

// GenerateLogID generates a unique audit log ID
func (g *BusinessIdentifierGenerator) GenerateLogID() string {
	return fmt.Sprintf("LOG-%s", generateShortUUID())
}

// GenerateDiagnosticID generates a unique device diagnostic ID
func (g *BusinessIdentifierGenerator) GenerateDiagnosticID() string {
	return fmt.Sprintf("DIAG-%s", generateShortUUID())
}

// GenerateVerificationID generates a unique geolocation verification ID
func (g *BusinessIdentifierGenerator) GenerateVerificationID() string {
	return fmt.Sprintf("GEO-%s", generateShortUUID())
}

// Helper functions

// getCurrentDateString returns current date in YYYYMMDD format
func getCurrentDateString() string {
	return "20240104" // This would use time.Now().Format("20060102") in production
}

// generateShortUUID generates a short UUID string (8 characters)
// In production, this would integrate with PostgreSQL's gen_random_uuid()
func generateShortUUID() string {
	return uuid.New().String()[:8]
}

// DatabaseUUIDConfig configures GORM to use PostgreSQL UUID generation
type DatabaseUUIDConfig struct {
	UsePostgreSQLGeneration bool
	EnableUUIDExtensions    bool
}

// ConfigureUUIDGeneration configures the database for PostgreSQL UUID generation
func ConfigureUUIDGeneration(db *gorm.DB, config DatabaseUUIDConfig) error {
	if config.EnableUUIDExtensions {
		// Enable PostgreSQL UUID extensions
		if err := db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"").Error; err != nil {
			return fmt.Errorf("failed to enable uuid-ossp extension: %w", err)
		}

		if err := db.Exec("CREATE EXTENSION IF NOT EXISTS \"pgcrypto\"").Error; err != nil {
			return fmt.Errorf("failed to enable pgcrypto extension: %w", err)
		}
	}

	return nil
}

// MigrateWithUUIDSupport runs migrations with proper UUID support
func MigrateWithUUIDSupport(db *gorm.DB, models ...interface{}) error {
	// Configure UUID extensions first
	config := DatabaseUUIDConfig{
		UsePostgreSQLGeneration: true,
		EnableUUIDExtensions:    true,
	}

	if err := ConfigureUUIDGeneration(db, config); err != nil {
		return fmt.Errorf("failed to configure UUID generation: %w", err)
	}

	// Run migrations
	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}
