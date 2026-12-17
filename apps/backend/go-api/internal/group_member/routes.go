package groupmember

import "github.com/gofiber/fiber/v3"

func RegisterRoutes(router fiber.Router, handler Handler) {
	group := router.Group("/group/member")
	group.Post("/join", handler.JoinGroup)
	group.Post("/leave", handler.LeaveGroup)
	group.Get("/me", handler.FindMyGroups)
	// group.Post("/pending", handler.PendingMember)
	// group.Post("/accept", handler.AcceptMember)
	// group.Post("/reject", handler.RejectMember)
}
