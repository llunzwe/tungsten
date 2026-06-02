package embedding

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type EntityEmbedding struct {
	ID         uuid.UUID       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EntityType string          `gorm:"type:text;not null;uniqueIndex:idx_entity_chunk"`
	EntityID   string          `gorm:"type:text;not null;uniqueIndex:idx_entity_chunk"`
	ChunkType  string          `gorm:"type:text;not null;uniqueIndex:idx_entity_chunk"`
	Content    string          `gorm:"type:text;not null"`
	Embedding  pgvector.Vector `gorm:"type:vector(1536);not null"`
	Priority   int             `gorm:"default:3"`
	Metadata   datatypes.JSON  `gorm:"type:jsonb;not null;default:'{}'"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
