package embedding

type SearchChunk struct {
	EntityID   string                 `json:"entity_id"`   // e.g. "device:550e8400..."
	EntityType string                 `json:"entity_type"` // "device", "policy", "claim", ...
	ChunkType  string                 `json:"chunk_type"`  // "summary", "specs", "insurance", ...
	Content    string                 `json:"content"`
	Priority   int                    `json:"priority"` // 1=most important
	Metadata   map[string]interface{} `json:"metadata"` // for pre‑filtering
}

type Embeddable interface {
	ToSearchableChunks() []SearchChunk
}
