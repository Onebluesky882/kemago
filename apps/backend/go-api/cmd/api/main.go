package main

import (
	"context"
	"fmt"
	"go-api/internal/middleware"
	"go-api/internal/server"
	"go-api/internal/storage"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/joho/godotenv/autoload"
)

func gracefulShutdown(fiberServer *server.FiberServer, done chan bool) {
	// Create context that listens for the interrupt signal from the OS.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Listen for the interrupt signal.
	<-ctx.Done()

	log.Println("shutting down gracefully, press Ctrl+C again to force")
	stop() // Allow Ctrl+C to force shutdown

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := fiberServer.ShutdownWithContext(ctx); err != nil {
		log.Printf("Server forced to shutdown with error: %v", err)
	}

	log.Println("Server exiting")

	// Notify the main goroutine that the shutdown is complete
	done <- true
}

func main() {
	ctx := context.Background()
	server := server.New()

	// Initialize R2 Config
	r2Config := storage.LoadConfig()

	// Initialize R2 Client
	r2Client, err := storage.NewClient(ctx, r2Config)
	if err != nil {
		log.Fatalf("Failed to create R2 client: %v", err)
	}

	// Initialize R2 Service
	r2Service := storage.NewR2Service(
		r2Client,
		r2Config.Bucket,
	)

	authMiddleware, err := middleware.NewAuthMiddleware(
		context.Background(),
		os.Getenv("AUTH_JWKS_URL"),
		os.Getenv("AUTH_ISSUER"),
		os.Getenv("AUTH_AUDIENCE"),
	)
	if err != nil {
		log.Fatalf("Failed to initialize auth middleware: %v", err)

	}
	// Register Routes
	server.RegisterFiberRoutes(authMiddleware, r2Service)

	// Create a done channel to signal when the shutdown is complete
	done := make(chan bool, 1)

	go func() {
		port, _ := strconv.Atoi(os.Getenv("PORT"))
		err := server.Listen(fmt.Sprintf(":%d", port))
		if err != nil {
			panic(fmt.Sprintf("http server error: %s", err))
		}
	}()

	// Run graceful shutdown in a separate goroutine
	go gracefulShutdown(server, done)

	// Wait for the graceful shutdown to complete
	<-done
	log.Println("Graceful shutdown complete.")
}
