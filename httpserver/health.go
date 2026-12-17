package httpserver

import (
	"context"
	"errors"
	"time"

	"github.com/KritikaTri/streak/database"
	"github.com/gofiber/fiber/v2"
)

// errDatabaseNotReady is returned by defaultReadinessCheck when the database
// hasn't finished connecting yet (database.Connect runs in parallel with the
// HTTP server starting up).
var errDatabaseNotReady = errors.New("database not ready")

// readinessCheck backs /readyz. It's a package-level var so tests can swap
// in a fake instead of needing a real database connection.
var readinessCheck = defaultReadinessCheck

// defaultReadinessCheck pings the database with a short timeout so a hung
// connection doesn't block the readiness probe forever.
func defaultReadinessCheck() error {
	if database.DB == nil {
		return errDatabaseNotReady
	}

	sqlDB, err := database.DB.DB()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return sqlDB.PingContext(ctx)
}

// registerHealthRoutes exposes the liveness and readiness probes Kubernetes
// uses to decide whether a pod should receive traffic or be restarted.
func registerHealthRoutes(app *fiber.App) {
	// Liveness: always 200, must never depend on the database or any other
	// downstream service, otherwise a slow dependency gets the pod killed.
	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).SendString("ok")
	})

	// Readiness: 200 once the database answers, 503 otherwise. Error
	// details are intentionally not sent back to the caller.
	app.Get("/readyz", func(c *fiber.Ctx) error {
		if err := readinessCheck(); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).SendString("not ready")
		}
		return c.Status(fiber.StatusOK).SendString("ready")
	})
}
