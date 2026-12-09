package upload

import (
	"github.com/gofiber/fiber/v3"
)

func RegisterRoutes(router fiber.Router, handler Handler) {

	router.Post("/presign-url", handler.CreatePresignedUpload)
	router.Post("/:fileID/complete", handler.HandlerCompleteUpload)
}
