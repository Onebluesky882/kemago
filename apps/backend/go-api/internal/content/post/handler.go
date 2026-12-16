package post

import (
	"github.com/gofiber/fiber/v3"
)

type Handler interface {
	HandlerCreatePost(c fiber.Ctx) error
}

type handlerPost struct {
	service Service
}

func NewHandler(service Service) Handler {
	return &handlerPost{
		service: service,
	}
}

func (h *handlerPost) HandlerCreatePost(c fiber.Ctx) error {
	ctx := c.Context()

	var body CreatePostRequest

	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	userID, ok := c.Locals("userID").(string)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	result, err := h.service.CreatePost(ctx, userID, body.GroupID, body.Content)

	if err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(result)
}
