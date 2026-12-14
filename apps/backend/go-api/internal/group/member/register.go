package member

import (
	"github.com/gofiber/fiber/v3"
	"github.com/uptrace/bun"
)

func Register(router fiber.Router, db *bun.DB) {
	repo := NewGroupMemberRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	RegisterRoutes(router, handler)
}
