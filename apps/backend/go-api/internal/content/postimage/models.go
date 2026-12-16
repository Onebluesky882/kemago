package postimage

import (
	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type PostImage struct {
	bun.BaseModel `bun:"table:post_images,alias:pi"`

	ID       uuid.UUID `bun:"id,pk,type:uuid"`
	PostID   uuid.UUID `bun:"post_id,notnull"`
	FileID   uuid.UUID `bun:"file_id,notnull"`
	Position int       `bun:"position,notnull"`
}
