package upload

import "github.com/google/uuid"

type CreatePresignUrlRequest struct {
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}

type UploadResult struct {
	FileID    uuid.UUID `json:"fileId"`
	UploadURL string    `json:"uploadUrl"`
	FileKey   string    `json:"fileKey"`
}
