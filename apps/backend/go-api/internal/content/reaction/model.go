package post

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type Post struct {
	bun.BaseModel `bun:"table:posts,alias:p"`
	ID            uuid.UUID  `bun:"id,pk,type:uuid"`
	UserID        string     `bun:"user_id,notnull"`
	GroupID       *uuid.UUID `bun:"group_id,type:uuid" json:"group_id"`
	Content       *string    `bun:"content"`
	CreatedAt     time.Time  `bun:"created_at,nullzero,default:current_timestamp"`
	UpdatedAt     time.Time  `bun:"updated_at,nullzero,default:current_timestamp"`
}

type CreatePostRequest struct {
	Content *string `json:"content"`
}
