package upload

import (
	"go-api/internal/utils"

	"github.com/gofiber/fiber/v3"
)

type Handler interface {
	CreatePresignedUpload(c fiber.Ctx) error
	HandlerCompleteUpload(c fiber.Ctx) error
}

type handlerUpload struct {
	service Service
}

func NewHandler(service Service) Handler {
	return &handlerUpload{
		service: service,
	}
}

func (h *handlerUpload) CreatePresignedUpload(c fiber.Ctx) error {
	ctx := c.Context()

	// 1. Parse request body
	var body CreatePresignUrlRequest
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(
			fiber.StatusBadRequest,
			"invalid request body",
		)

	}

	// 2. Get authenticated user
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	// 3. Validate request
	if body.FileName == "" || body.ContentType == "" {
		return fiber.NewError(
			fiber.StatusBadRequest,
			"invalid upload information",
		)
	}

	// 4. Call service
	result, err := h.service.CreatePresignedUpload(ctx, userID, body)

	if err != nil {
		return err
	}

	// 5. Return response
	return c.Status(fiber.StatusCreated).JSON(result)
}

func (h *handlerUpload) HandlerCompleteUpload(c fiber.Ctx) error {

	userID := c.Locals("userID").(string)

	fileID, err := utils.ParseUUID(c.Params("fileID"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid file ID")
	}

	err = h.service.CompleteUpload(
		c.Context(),
		userID,
		fileID,
	)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Upload completed successfully",
	})
}
