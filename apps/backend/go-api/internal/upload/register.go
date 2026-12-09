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
	println("[UPLOAD] Register started")
	repo := NewRepository(db)
	service := NewService(repo, r2)
	handler := NewHandler(service)
	RegisterRoutes(router, handler)
}
