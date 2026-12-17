package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type UserFollow struct {
	bun.BaseModel `bun:"table:user_follows,alias:uf"`

	ID          uuid.UUID `bun:"id,pk,type:uuid" json:"id"`
	FollowerID  string    `bun:"follower_id,notnull" json:"follower_id"`
	FollowingID string    `bun:"following_id,notnull" json:"following_id"`

	Status string `bun:"status,notnull,default:'pending'" json:"status"`

	CreatedAt time.Time `bun:"created_at,nullzero,default:current_timestamp"`
	UpdatedAt time.Time `bun:"updated_at,nullzero,default:current_timestamp"`
}
