package group

import (
	"github.com/google/uuid"
)

type CreateGroupRequest struct {
	Name         string     `json:"name" validate:"required"`
	GroupAddress string     `json:"group_address" validate:"required"`
	Description  *string    `json:"description,omitempty"`
	CategoryID   string     `json:"category_id" validate:"required,uuid"`
	CoverImageID *uuid.UUID `json:"cover_image_id,omitempty"`
	JoinPolicy   *string    `json:"join_policy,omitempty" validate:"omitempty,oneof=open invite_only"`
	MaxMembers   *int       `json:"max_members,omitempty" validate:"omitempty,min=1"`
}

type UpdateGroupRequest struct {
	Name         *string    `json:"name,omitempty"`
	Description  *string    `json:"description,omitempty"`
	CoverImageID *uuid.UUID `json:"cover_image_id,omitempty"`
	JoinPolicy   *string    `json:"join_policy,omitempty" validate:"omitempty,oneof=open invite_only"`
	MaxMembers   *int       `json:"max_members,omitempty" validate:"omitempty,min=1"`
}
