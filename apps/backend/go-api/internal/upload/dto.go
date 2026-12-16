package upload

import "github.com/google/uuid"

type CreatePresignUrlRequest struct {
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}

type UploadResult struct {
	PostID    uuid.UUID `json:"post_id"`
	FileID    uuid.UUID `json:"file_id"`
	UploadURL string    `json:"upload_url"`
	FileKey   string    `json:"file_key"`
}
