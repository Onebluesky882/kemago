package postimage

import "github.com/gofiber/fiber/v3"

func RegisterRoutes(router fiber.Router, handler Handler) {
	postImage := router.Group("/post-image")

	// 1. Generate Presigned URL
	postImage.Post("/presign", handler.HandlerCreatePostImage)
	// 2. Complete Upload + Create PostImage
	postImage.Post("/complete", handler.HandlerCompleteUpload)
}
