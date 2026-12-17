package models

import (
	"time"

	"github.com/uptrace/bun"
)

type UserSetting struct {
	bun.BaseModel `bun:"table:user_settings,alias:us"`

	UserID string `bun:"user_id,pk,notnull" json:"user_id"`

	// Privacy
	IsPrivate bool `bun:"is_private,notnull,default:false" json:"is_private"`

	// Profile
	UserName    *string `bun:"username,unique" json:"username"`
	UserProfile *string `bun:"user_profile" json:"user_profile,omitempty"`

	// Account status
	Status string `bun:"status,notnull,default:'active'" json:"status"`

	// Verification
	IsVerified bool `bun:"is_verified,notnull,default:false" json:"is_verified"`

	// Account
	CloseAccount bool `bun:"close_account,notnull,default:false" json:"close_account"`

	CreatedAt time.Time `bun:"created_at,nullzero,default:current_timestamp" json:"created_at"`
	UpdatedAt time.Time `bun:"updated_at,nullzero,default:current_timestamp" json:"updated_at"`
}
