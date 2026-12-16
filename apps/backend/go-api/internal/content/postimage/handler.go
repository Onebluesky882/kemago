package postimage

import (
	"go-api/internal/upload"

	"github.com/google/uuid"

	"github.com/gofiber/fiber/v3"
)

type Handler interface {
	HandlerCreatePostImage(c fiber.Ctx) error
	HandlerCompleteUpload(c fiber.Ctx) error
}

type postImageHandler struct {
	service Service
}

func NewHandler(service Service) Handler {
	return &postImageHandler{
		service: service,
	}
}

func (h *postImageHandler) HandlerCreatePostImage(c fiber.Ctx) error {

	userID, ok := c.Locals("userID").(string)
	if !ok {
		return fiber.ErrUnauthorized
	}

	var body CreatePostImageRequest

	if err := c.Bind().Body(&body); err != nil {
		return fiber.ErrBadRequest
	}

	if body.PostID == uuid.Nil || body.Position < 1 {
		return fiber.ErrBadRequest
	}

	if body.FileName == "" || body.ContentType == "" || body.Size <= 0 {
		return fiber.ErrBadRequest
	}

	input := upload.CreatePresignUrlRequest{
		FileName:    body.FileName,
		ContentType: body.ContentType,
		Size:        body.Size,
	}

	result, err := h.service.Create(
		c.Context(),
		userID,
		body.PostID,
		body.GroupID,
		input,
		body.Position,
	)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(result)
}

func (h *postImageHandler) HandlerCompleteUpload(c fiber.Ctx) error {

	userID, ok := c.Locals("userID").(string)
	if !ok {
		return fiber.ErrUnauthorized
	}

	var body CompleteUploadRequest

	if err := c.Bind().Body(&body); err != nil {
		return fiber.ErrBadRequest
	}

	if body.FileID == uuid.Nil || body.PostID == uuid.Nil {
		return fiber.ErrBadRequest
	}

	if body.Position < 1 {
		return fiber.ErrBadRequest
	}

	err := h.service.CompleteUpload(
		c.Context(),
		userID,
		body.FileID,
		body.PostID,
		body.Position,
	)

	if err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusOK)
}
