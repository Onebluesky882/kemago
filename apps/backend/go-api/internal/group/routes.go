package group

import "github.com/gofiber/fiber/v3"

func RegisterRoutes(router fiber.Router, handler Handler) {
	group := router.Group("/group")
	group.Post("", handler.HandleCreateGroup)
}
