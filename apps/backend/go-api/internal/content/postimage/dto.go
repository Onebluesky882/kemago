package postimage

import "github.com/google/uuid"

type CreatePostImageRequest struct {
	PostID      uuid.UUID  `json:"post_id"`
	GroupID     *uuid.UUID `json:"group_id"`
	FileName    string     `json:"file_name"`
	ContentType string     `json:"content_type"`
	Size        int64      `json:"size"`
	Position    int        `json:"position"`
}
type CompleteUploadRequest struct {
	FileID   uuid.UUID `json:"fileID"`
	PostID   uuid.UUID `json:"postID"`
	Position int       `json:"position"`
}
