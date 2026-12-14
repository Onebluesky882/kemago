package member

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type GroupMember struct {
	bun.BaseModel `bun:"table:group_members,alias:gm"`

	ID      uuid.UUID `bun:"id,pk,type:uuid"`
	GroupID uuid.UUID `bun:"group_id,notnull,type:uuid"`
	UserID  string    `bun:"user_id,notnull"`

	Position string `bun:"position,notnull,default:'member'"`
	Status   string `bun:"status,notnull,default:'active'"`

	ActionBy *string `bun:"action_by"`
	Reason   *string `bun:"reason"`

	JoinedAt  *time.Time `bun:"joined_at"`
	CreatedAt time.Time  `bun:"created_at,nullzero,notnull,default:current_timestamp"`
	UpdatedAt time.Time  `bun:"updated_at,nullzero,notnull,default:current_timestamp"`
}
