package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"example.com/auth/internal/config"
	"example.com/auth/internal/database"
	httpHandler "example.com/auth/internal/http"
	"github.com/gofiber/fiber/v3"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("application failed: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		// Driver errors can include connection details.
		// Keep the logged startup message free of those details.
		return fmt.Errorf("database initialization failed; check connection settings and availability")
	}
	defer pool.Close()

	cancel()

	log.Print("database connection verified")

	app := fiber.New()
	app.Get("/health", httpHandler.Health)

	address := fmt.Sprintf(":%d", cfg.HTTPPort)
	log.Printf("starting HTTP server on %s", address)

	if err := app.Listen(address); err != nil {
		return fmt.Errorf("HTTP server: %w", err)
	}

	return nil
}
