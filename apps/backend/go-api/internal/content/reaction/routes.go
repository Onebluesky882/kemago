package post

import "github.com/gofiber/fiber/v3"

func RegisterRoutes(router fiber.Router, handler Handler) {
	posts := router.Group("/posts")
	posts.Post("", handler.HandlerCreatePost)
}
