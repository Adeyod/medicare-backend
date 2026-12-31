// @title Medicare-clinic API
// @version 1.0
// @description API documentation for Medicare-clinic platform.
// @BasePath /api/v1
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter your JWT token using the Bearer prefix. Example: Bearer eyJhbGciOi...
//
// @securityDefinitions.apikey RefreshTokenAuth
// @in header
// @name x-refresh-token
// @description Enter your refresh token directly, without the Bearer prefix.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/Adeyod/medicare-backend/internal/app"
)

func main() {
	log.Println("[BOOT] Starting API process")

	if err := run(); err != nil {
		log.Printf("[FATAL] %v", err)
		os.Exit(1)
	}
}

func run() (runErr error) {
	log.Println("[BOOT] Initializing application...")

	application, err := app.New()
	if err != nil {
		return fmt.Errorf("initialize application: %w", err)
	}

	log.Println("[BOOT] Application initialized successfully")

	defer func() {
		log.Println("[SHUTDOWN] Closing infrastructure...")

		if err := application.Close(); err != nil {
			if runErr != nil {
				runErr = fmt.Errorf(
					"%w; close infrastructure: %v",
					runErr,
					err,
				)
			} else {
				runErr = fmt.Errorf(
					"close infrastructure: %w",
					err,
				)
			}
		}

		log.Println("[SHUTDOWN] Infrastructure cleanup finished")
	}()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	log.Println("[BOOT] Starting application lifecycle...")

	if err := application.Run(ctx); err != nil {
		return fmt.Errorf("run application: %w", err)
	}

	return nil
}
