package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type File struct {
	bun.BaseModel `bun:"table:files,alias:f"`

	ID          uuid.UUID `bun:"id,pk,type:uuid"`
	UserID      string    `bun:"user_id,notnull"`
	FileKey     string    `bun:"file_key,notnull,unique"`
	FileName    string    `bun:"filename,notnull"`
	ContentType string    `bun:"content_type,notnull"`
	MediaType   string    `bun:"media_type,notnull"`
	Size        int64     `bun:"size,notnull"`
	Status      string    `bun:"status,notnull"`
	PublicURL   string    `bun:"public_url,notnull"`
	CreatedAt   time.Time `bun:"created_at,nullzero,default:current_timestamp"`
	UpdatedAt   time.Time `bun:"updated_at,nullzero,default:current_timestamp"`
}
