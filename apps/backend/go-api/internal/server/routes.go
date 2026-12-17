package server

import (
	"go-api/internal/content/post"
	"go-api/internal/content/postimage"
	"go-api/internal/group"
	groupMember "go-api/internal/group_member"

	"go-api/internal/storage"
	"go-api/internal/upload"
	"log"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)

func (s *FiberServer) RegisterFiberRoutes(
	authMiddleware fiber.Handler,
	r2 *storage.R2Service,
) {
	// CORS Middleware
	s.App.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{
			"GET",
			"POST",
			"PUT",
			"DELETE",
			"OPTIONS",
			"PATCH",
		},
		AllowHeaders: []string{
			"Accept",
			"Authorization",
			"Content-Type",
		},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Public Routes
	s.App.Get("/health", s.healthHandler)

	// API Routes
	RegisterRoutes(s, authMiddleware, r2)
}

func (s *FiberServer) healthHandler(c fiber.Ctx) error {
	return c.JSON(s.db.Health())
}

// Register API Routes
func RegisterRoutes(
	s *FiberServer,
	authMiddleware fiber.Handler,
	r2 *storage.R2Service,
) {
	api := s.App.Group("/api/v1")

	// Protected Routes
	protected := api.Group("", authMiddleware)

	// Post Domain
	post.Register(protected, s.db.DB())

	// upload domain
	upload.Register(protected.Group("/upload"), s.db.DB(), r2)

	// group domain
	group.Register(protected, s.db.DB())

	// group member domain
	groupMember.Register(protected, s.db.DB())

	// post-image domain
	postimage.Register(protected, s.db.DB(), r2)

	// list api
	for _, routes := range s.App.Stack() {
		for _, route := range routes {
			log.Printf("%s %s", route.Method, route.Path)
		}
	}
}
