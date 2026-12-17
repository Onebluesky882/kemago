package groupmember

import (
	"go-api/internal/group"

	"github.com/gofiber/fiber/v3"
	"github.com/uptrace/bun"
)

func Register(router fiber.Router, db *bun.DB) {
	repo := NewRepository(db)
	group := group.NewRepository(db)
	service := NewService(repo, group)
	handler := NewHandler(service)

	RegisterRoutes(router, handler)
}
