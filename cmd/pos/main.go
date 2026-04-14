package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/sklinkert/go-ddd/internal/config"
	"github.com/sklinkert/go-ddd/internal/container"
	"github.com/sklinkert/go-ddd/internal/interface/api/rest"
	restMiddleware "github.com/sklinkert/go-ddd/internal/interface/api/rest/middleware"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Load configuration
	cfg := config.LoadConfig()

	// Initialize container (handles all dependency injection)
	ctx := context.Background()
	c, err := container.NewContainer(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize container: %v", err)
	}
	defer c.Close(ctx)

	// Initialize Echo server
	e := echo.New()
	e.Validator = rest.NewValidator()
	e.HTTPErrorHandler = restMiddleware.ErrorHandler

	// Middleware
	e.Use(restMiddleware.Logger())
	e.Use(restMiddleware.CORS())
	e.Use(middleware.Recover())
	e.Use(middleware.RequestID())

	// Register routes using controllers from container
	rest.RegisterRoutes(e, c.Controllers)

	// Start server in a goroutine
	go func() {
		address := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
		log.Printf("🚀 POS Server starting on %s", address)
		log.Printf("📊 Health check: http://%s/api/v1/health", address)

		if err := e.Start(address); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("✅ Server shutdown complete")
}
