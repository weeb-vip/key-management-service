package key

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// idPrefix mirrors the prefixed identifier scheme used by the rest of the
// platform, e.g. key_01H8XGJWBWBAQ4X0QY7B1QY7B1.
const idPrefix = "key_"

type Key struct {
	ID        string     `gorm:"column:id;primaryKey" json:"id"`
	Body      string     `gorm:"column:body" json:"body"`
	CreatedAt time.Time  `gorm:"column:created_at" json:"created_at"`
	DeletedAt *time.Time `gorm:"column:deleted_at" json:"deleted_at"`
}

// TableName sets the table name.
func (Key) TableName() string {
	return "keys"
}

// BeforeCreate fills in the identifier and creation timestamp, which the
// caller is not expected to provide.
func (k *Key) BeforeCreate(*gorm.DB) error {
	if k.ID == "" {
		k.ID = NewID()
	}
	if k.CreatedAt.IsZero() {
		k.CreatedAt = time.Now().UTC()
	}

	return nil
}

// NewID returns a new prefixed ULID for a key.
func NewID() string {
	return idPrefix + ulid.Make().String()
}
