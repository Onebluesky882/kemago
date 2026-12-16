package post

import (
	"go-api/internal/group"
	"go-api/internal/member"

	"github.com/uptrace/bun"

	"github.com/gofiber/fiber/v3"
)

func Register(router fiber.Router, db *bun.DB) {
	repo := NewRepository(db)

	// Group
	groupRepo := group.NewRepository(db)
	groupService := group.NewService(groupRepo)

	// Member
	memberRepo := member.NewRepository(db)
	memberService := member.NewService(memberRepo, groupRepo)

	service := NewService(repo, groupService, memberService)
	handler := NewHandler(service)

	RegisterRoutes(router, handler)
}
