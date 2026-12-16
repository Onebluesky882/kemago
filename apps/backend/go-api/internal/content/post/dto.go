package post

import "github.com/google/uuid"

type CreatePostRequest struct {
	GroupID *uuid.UUID `json:"group_id"`
	Content *string    `json:"content"`
}
