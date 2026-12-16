package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type PostImage struct {
	bun.BaseModel `bun:"table:post_images,alias:pi"`
	ID            uuid.UUID `bun:"id,pk,type:uuid"`
	PostID        uuid.UUID `bun:"post_id,type:uuid,notnull"`
	FileID        uuid.UUID `bun:"file_id,type:uuid,notnull"`
	Position      int       `bun:"position,notnull,default:0"`
	CreatedAt     time.Time `bun:"created_at,nullzero,default:current_timestamp"`
}
