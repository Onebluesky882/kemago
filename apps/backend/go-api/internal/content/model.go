package content

import (
	"time"

	"github.com/google/uuid"

	"github.com/uptrace/bun"
)

const (
	TargetPost    = "post"
	TargetComment = "comment"
	TargetStory   = "story"
)

type Post struct {
	bun.BaseModel `bun:"table:posts,alias:p"`
	ID            uuid.UUID  `bun:"id,pk,type:uuid"`
	UserID        string     `bun:"user_id,notnull"`
	GroupID       *uuid.UUID `bun:"group_id,type:uuid" json:"group_id"`
	Content       *string    `bun:"content"`
	CreatedAt     time.Time  `bun:"created_at,nullzero,default:current_timestamp"`
	UpdatedAt     time.Time  `bun:"updated_at,nullzero,default:current_timestamp"`

	// relation
	Images   []Image   `bun:"rel:has-many,join:id=post_id"`
	Videos   []Video   `bun:"rel:has-many,join:id=post_id"`
	Comments []Comment `bun:"rel:has-many,join:id=post_id"`
}

type Reaction struct {
	bun.BaseModel `bun:"table:reactions,alias:r"`

	ID     uuid.UUID `bun:"id,pk,type:uuid"`
	UserID string    `bun:"user_id,notnull"`

	TargetID   uuid.UUID `bun:"target_id,type:uuid,notnull"`
	TargetType string    `bun:"target_type,notnull"`

	Type      string    `bun:"type,notnull"`
	CreatedAt time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
}

type Comment struct {
	bun.BaseModel `bun:"table:comments,alias:c"`
	ID            uuid.UUID  `bun:"id,pk,type:uuid"`
	UserID        string     `bun:"user_id,notnull"`
	PostID        uuid.UUID  `bun:"post_id,type:uuid,notnull"`
	ParentID      *uuid.UUID `bun:"parent_id,type:uuid"`
	Content       string     `bun:"content,notnull"`

	CreatedAt time.Time `bun:"created_at,nullzero,default:current_timestamp"`
	UpdatedAt time.Time `bun:"updated_at,nullzero,default:current_timestamp"`

	// Relations

	Replies []Comment `bun:"rel:has-many,join:id=parent_id"`
}

type Story struct {
	bun.BaseModel `bun:"table:stories,alias:s"`
	ID            uuid.UUID `bun:"id,pk,type:uuid"`
	UserID        string    `bun:"user_id,notnull"`
	FileID        uuid.UUID `bun:"file_id,type:uuid,notnull"`
	Content       *string   `bun:"content"`
	MediaType     string    `bun:"media_type,notnull"`
	ExpiresAt     time.Time `bun:"expires_at,notnull"`
	CreatedAt     time.Time `bun:"created_at,nullzero,default:current_timestamp"`
}

type Video struct {
	bun.BaseModel `bun:"table:post_videos,alias:pv"`
	ID            uuid.UUID `bun:"id,pk,type:uuid"`
	PostID        uuid.UUID `bun:"post_id,type:uuid,notnull"`
	FileID        uuid.UUID `bun:"file_id,type:uuid,notnull"`
	Duration      int       `bun:"duration,notnull,default:0"`
	Thumbnail     *string   `bun:"thumbnail"`
	CreatedAt     time.Time `bun:"created_at,nullzero,default:current_timestamp"`
}

type Image struct {
	bun.BaseModel `bun:"table:post_images,alias:pi"`
	ID            uuid.UUID `bun:"id,pk,type:uuid"`
	PostID        uuid.UUID `bun:"post_id,type:uuid,notnull"`
	FileID        uuid.UUID `bun:"file_id,type:uuid,notnull"`
	Position      int       `bun:"position,notnull,default:0"`
	CreatedAt     time.Time `bun:"created_at,nullzero,default:current_timestamp"`
}
