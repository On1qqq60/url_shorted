package probe

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestHealthStaysUpWhenDatabaseIsDown(t *testing.T) {
	app := fiber.New()
	app.Get("/health", Health)
	app.Get("/ready", Ready(func(context.Context) error {
		return errors.New("mongo down")
	}))
	app.Get("/:end", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusTeapot)
	})

	health := get(t, app, "/health")
	if health.StatusCode != http.StatusOK {
		t.Fatalf("health: статус %d", health.StatusCode)
	}
	body, _ := io.ReadAll(health.Body)
	if string(body) != `{"status":"ok"}` {
		t.Fatalf("health: тело %s", body)
	}

	ready := get(t, app, "/ready")
	if ready.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("ready при мёртвой базе: статус %d", ready.StatusCode)
	}
}

func TestReadyWhenPingSucceeds(t *testing.T) {
	app := fiber.New()
	app.Get("/ready", Ready(func(context.Context) error { return nil }))

	ready := get(t, app, "/ready")
	if ready.StatusCode != http.StatusOK {
		t.Fatalf("ready: статус %d", ready.StatusCode)
	}
	body, _ := io.ReadAll(ready.Body)
	if string(body) != `{"status":"ready"}` {
		t.Fatalf("ready: тело %s", body)
	}
}

func get(t *testing.T, app *fiber.App, path string) *http.Response {
	t.Helper()
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
	if err != nil {
		t.Fatal(err)
	}
	return resp
}
