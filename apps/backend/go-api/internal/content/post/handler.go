package post

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/gofiber/fiber/v3"
)

type Handler interface {
	HandlerCreatePost(c fiber.Ctx) error
	HandlerGetPostByID(c fiber.Ctx) error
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
	fmt.Printf("body: %+v\n", body)
	fmt.Println("HandlerCreatePost")
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	userID, ok := c.Locals("userID").(string)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	result, err := h.service.CreatePost(ctx, userID, body.GroupID, body.Content)

	if err != nil {
		fmt.Println("Create UserSetting Error:", err)
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(result)
}

func (h *handlerPost) HandlerGetPostByID(c fiber.Ctx) error {
	ctx := c.Context()
	userID, ok := c.Locals("userID").(string)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	// 1. Get Post ID from URL
	postID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return fiber.ErrBadRequest
	}

	// 2. Get Post
	post, err := h.service.GetPostByID(ctx, userID, postID)
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusOK).JSON(post)

}
