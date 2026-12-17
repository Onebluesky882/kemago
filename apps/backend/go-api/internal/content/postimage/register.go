package postimage

import (
	"go-api/internal/content/post"
	"go-api/internal/group"
	groupMember "go-api/internal/group_member"
	"go-api/internal/storage"
	"go-api/internal/upload"

	"github.com/gofiber/fiber/v3"
	"github.com/uptrace/bun"
)

func Register(router fiber.Router, db *bun.DB, r2 *storage.R2Service) {
	repo := NewRepository(db)

	// upload
	uploadRepo := upload.NewRepository(db)
	uploadService := upload.NewService(uploadRepo, r2)

	// Group

	groupRepo := group.NewRepository(db)
	groupService := group.NewService(groupRepo)

	// Member
	memberRepo := groupMember.NewRepository(db)
	memberService := groupMember.NewService(memberRepo, groupRepo)

	// post
	postRepo := post.NewRepository(db)
	postService := post.NewService(postRepo, groupService, memberService)

	service := NewService(repo, uploadService, postService)
	handler := NewHandler(service)

	RegisterRoutes(router, handler)

}
