package post

import (
	"github.com/uptrace/bun"

	"github.com/gofiber/fiber/v3"
)

func Register(router fiber.Router, db *bun.DB) {
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service)

	RegisterRoutes(router, handler)
} 