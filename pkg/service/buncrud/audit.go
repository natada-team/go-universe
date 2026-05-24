package buncrud

import (
	"time"

	"github.com/google/uuid"
)

type BunEntityAuditMetadata struct {
	CreatedByUserID   uuid.UUID `bun:"created_by_user_id,type:uuid"`
	CreatedByUserName string    `bun:"created_by_user_name"`
	UpdatedByUserID   uuid.UUID `bun:"updated_by_user_id,type:uuid"`
	UpdatedByUserName string    `bun:"updated_by_user_name"`
	DeletedByUserID   uuid.UUID `bun:"deleted_by_user_id,type:uuid"`
	DeletedByUserName string    `bun:"deleted_by_user_name"`

	CreatedAt time.Time `bun:"created_at,notnull"`
	UpdatedAt time.Time `bun:"updated_at,notnull"`
	DeletedAt time.Time `bun:"deleted_at,soft_delete,notnull"`

	IsDeleted bool `bun:"is_deleted"` // alternative flag of soft delete, useful for easy custom query

	Version uuid.UUID `bun:"version,notnull,type:uuid"`
}
