package httpserver

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/KritikaTri/streak/database"
	"github.com/gofiber/fiber/v2"
)

func newHealthTestApp() *fiber.App {
	app := fiber.New()
	registerHealthRoutes(app)
	return app
}

func TestHealthzAlwaysReturnsOkEvenWhenCheckFails(t *testing.T) {
	original := readinessCheck
	defer func() { readinessCheck = original }()
	readinessCheck = func() error { return errors.New("db is down") }

	app := newHealthTestApp()
	resp, err := app.Test(httptest.NewRequest("GET", "/healthz", nil))
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected %d, got %d", fiber.StatusOK, resp.StatusCode)
	}
}

func TestReadyzFollowsTheReadinessCheck(t *testing.T) {
	original := readinessCheck
	defer func() { readinessCheck = original }()

	cases := []struct {
		name       string
		check      func() error
		wantStatus int
	}{
		{"check succeeds", func() error { return nil }, fiber.StatusOK},
		{"check fails", func() error { return errors.New("db is down") }, fiber.StatusServiceUnavailable},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			readinessCheck = tc.check

			app := newHealthTestApp()
			resp, err := app.Test(httptest.NewRequest("GET", "/readyz", nil))
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			if resp.StatusCode != tc.wantStatus {
				t.Fatalf("expected %d, got %d", tc.wantStatus, resp.StatusCode)
			}
		})
	}
}

func TestDefaultReadinessCheckHandlesNilDBWithoutPanicking(t *testing.T) {
	original := database.DB
	defer func() { database.DB = original }()
	database.DB = nil

	if err := defaultReadinessCheck(); err == nil {
		t.Fatal("expected an error when database.DB is nil, got nil")
	}
}
