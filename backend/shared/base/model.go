package base

import "time"

// BaseID is the immutable UUID primary key used by entity models.
type BaseID struct {
	ID string `gorm:"type:uuid;primaryKey;default:gen_random_uuid();<-:create" json:"id"`
}

// Timestamp records when an entity was created and updated.
type Timestamp struct {
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP;<-:create" json:"createdAt"`
	UpdatedAt time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"updatedAt"`
}

// Model combines the standard UUID key and timestamps.
type Model struct {
	BaseID
	Timestamp
}
