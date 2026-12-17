package usersetting

import "github.com/gofiber/fiber/v3"

func RegisterRoutes(router fiber.Router, handler Handler) {
	group := router.Group("/user-setting")
	// Create or update user settings
	group.Put("", handler.HandlerCreate)

	// Get current user's settings
	group.Get("", handler.HandlerGetByUserID)
}
