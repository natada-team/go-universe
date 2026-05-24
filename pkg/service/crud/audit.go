package crud

import (
	"time"

	"github.com/google/uuid"
)

type EntityAuditMetadata struct {
	CreatedByUserID   uuid.UUID `json:"createdByUserID"`
	CreatedByUserName string    `json:"createdByUserName"`
	UpdatedByUserID   uuid.UUID `json:"updatedByUserID"`
	UpdatedByUserName string    `json:"updatedByUserName"`
	DeletedByUserID   uuid.UUID `json:"deletedByUserID"`
	DeletedByUserName string    `json:"deletedByUserName"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	DeletedAt time.Time `json:"deletedAt"`

	IsDeleted bool `json:"isDeleted"`

	Version uuid.UUID `json:"version"`
}
