package upload

import (
	"go-api/internal/storage"

	"github.com/gofiber/fiber/v3"
	"github.com/uptrace/bun"
)

func Register(
	router fiber.Router,
	db *bun.DB,
	r2 *storage.R2Service,
) {
	repo := NewRepository(db)
	service := NewService(repo, r2) // Replace with actual public URL
	handler := NewHandler(service)
	RegisterRoutes(router, handler)
}
