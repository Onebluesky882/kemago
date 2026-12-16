package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type Group struct {
	bun.BaseModel `bun:"table:groups,alias:g"`

	ID           uuid.UUID `bun:"id,pk,type:uuid"`
	Name         string    `bun:"name,notnull"`
	GroupAddress string    `bun:"group_address,notnull,unique"`

	Description *string `bun:"description"`

	CategoryID *uuid.UUID `bun:"category_id,type:uuid"`
	OwnerID    string     `bun:"owner_id,notnull"`

	CoverImageID *uuid.UUID `bun:"cover_image_id,type:uuid"`

	Visibility string `bun:"visibility,notnull,default:'public'"`
	JoinPolicy string `bun:"join_policy,notnull,default:'open'"`
	Status     string `bun:"status,notnull,default:'active'"`

	MaxMembers  *int `bun:"max_members"`
	MemberCount int  `bun:"member_count,notnull,default:0"`

	CreatedAt time.Time  `bun:"created_at,nullzero,notnull,default:current_timestamp"`
	UpdatedAt time.Time  `bun:"updated_at,nullzero,notnull,default:current_timestamp"`
	DeletedAt *time.Time `bun:"deleted_at,soft_delete"`

	//relationships
	Members []*GroupMember `bun:"rel:has-many,join:id=group_id"`
}

type GroupMember struct {
	bun.BaseModel `bun:"table:group_members,alias:gm"`

	ID      uuid.UUID `bun:"id,pk,type:uuid"`
	GroupID uuid.UUID `bun:"group_id,notnull,type:uuid" json:"group_id"`
	UserID  string    `bun:"user_id,notnull"`

	Position string `bun:"position,notnull,default:'member'" json:"position"`
	Status   string `bun:"status,notnull,default:'pending'" json:"status"`

	ActionBy *string `bun:"action_by"`
	Reason   *string `bun:"reason"`

	JoinedAt  *time.Time `bun:"joined_at"`
	CreatedAt time.Time  `bun:"created_at,nullzero,notnull,default:current_timestamp"`
	UpdatedAt time.Time  `bun:"updated_at,nullzero,notnull,default:current_timestamp"`

	// relationships
	Group *Group `bun:"rel:belongs-to,join:group_id=id"`
}

// type GroupMemberPoint struct {
// 	bun.BaseModel `bun:"table:group_member_points,alias:gmp"`

// 	ID      uuid.UUID `bun:"id,pk,type:uuid"`
// 	GroupID uuid.UUID `bun:"group_id,type:uuid,notnull"`
// 	UserID  uuid.UUID `bun:"user_id,type:uuid,notnull"`

// 	TotalPoints int `bun:"total_points,notnull,default:0"`

// 	CreatedAt time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
// 	UpdatedAt time.Time `bun:"updated_at,nullzero,notnull,default:current_timestamp"`
// }

// type GroupBadge struct {
// 	bun.BaseModel `bun:"table:group_badges,alias:gb"`

// 	ID      uuid.UUID `bun:"id,pk,type:uuid"`
// 	GroupID uuid.UUID `bun:"group_id,type:uuid,notnull"`

// 	Name        string  `bun:"name,notnull"`
// 	Description *string `bun:"description"`
// 	Icon        *string `bun:"icon"`
// 	IsActive    bool    `bun:"is_active,notnull,default:true"`

// 	UpdatedAt time.Time `bun:"updated_at,nullzero,notnull,default:current_timestamp"`

// 	RequiredPoints int `bun:"required_points,notnull,default:0"`

// 	CreatedAt time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
// }

// type GroupPointTransaction struct {
// 	bun.BaseModel `bun:"table:group_point_transactions,alias:gpt"`

// 	ID      uuid.UUID `bun:"id,pk,type:uuid"`
// 	GroupID uuid.UUID `bun:"group_id,type:uuid,notnull"`
// 	UserID  uuid.UUID `bun:"user_id,type:uuid,notnull"`

// 	Points int    `bun:"points,notnull"`
// 	Reason string `bun:"reason,notnull"`

// 	CreatedAt time.Time `bun:"created_at,nullzero,notnull,default:current_timestamp"`
// }
