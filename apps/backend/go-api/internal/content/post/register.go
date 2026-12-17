package post

import (
	"go-api/internal/group"
	groupmember "go-api/internal/group_member"

	"github.com/uptrace/bun"

	"github.com/gofiber/fiber/v3"
)

func Register(router fiber.Router, db *bun.DB) {
	repo := NewRepository(db)

	// Group
	groupRepo := group.NewRepository(db)
	groupService := group.NewService(groupRepo)

	// Member
	memberRepo := groupmember.NewRepository(db)
	memberService := groupmember.NewService(memberRepo, groupRepo)

	service := NewService(repo, groupService, memberService)
	handler := NewHandler(service)

	RegisterRoutes(router, handler)
}
