package server

import (
	"context"
	"log"
	"os"

	"github.com/gofiber/fiber/v3"

	"go-api/internal/database"
	"go-api/internal/middleware"
	"go-api/internal/migration"
	"go-api/internal/storage"
)

type FiberServer struct {
	*fiber.App

	db database.Service
}

func New() *FiberServer {
	db := database.New()

	ctx := context.Background()

	// Initialize Tables
	if err := migration.Run(ctx, db.DB()); err != nil {
		log.Fatal("Migration failed:", err)
	}

	// Inspect Database
	if err := database.InspectDatabase(ctx, db.DB()); err != nil {
		log.Fatal(err)
	}

	server := &FiberServer{
		App: fiber.New(fiber.Config{
			ServerHeader: "go-api",
			AppName:      "go-api",
		}),
		db: db,
	}

	// Initialize JWT Middleware
	authMiddleware, err := middleware.NewAuthMiddleware(
		ctx,
		os.Getenv("AUTH_JWKS_URL"),
		os.Getenv("AUTH_ISSUER"),
		os.Getenv("AUTH_AUDIENCE"),
	)

	if err != nil {
		log.Fatal("Failed to initialize auth middleware:", err)
	}

	// Initialize R2 Bucket
	r2Config := storage.LoadConfig()
	r2Client, err := storage.NewClient(ctx, r2Config)
	if err != nil {
		log.Fatal("Failed to initialize R2:", err)
	}

	r2Service := storage.NewR2Service(
		r2Client, r2Config.Bucket,
	)

	// Register Middleware and Routes
	server.RegisterFiberRoutes(authMiddleware, r2Service)

	return server
}
