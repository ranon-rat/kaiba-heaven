package globalsH

import (
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
)

func errorBody(t *testing.T, environment string, handler fiber.Handler) string {
	t.Helper()
	previous := consts.Environment
	consts.Environment = environment
	t.Cleanup(func() { consts.Environment = previous })

	app := fiber.New()
	app.Get("/error", handler)
	res, err := app.Test(httptest.NewRequest("GET", "/error", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestManageErrorsHidesDetailsInProduction(t *testing.T) {
	body := errorBody(t, "production", func(c fiber.Ctx) error {
		return ManageErrors(c, fiber.StatusInternalServerError, "internal server error", errors.New("secret details"))
	})
	if strings.Contains(body, "secret details") {
		t.Fatalf("production response leaked error details: %s", body)
	}
	if !strings.Contains(body, `"message":"internal server error"`) {
		t.Fatalf("unexpected response body: %s", body)
	}
}

func TestManageErrorsShowsDetailsInDevelopment(t *testing.T) {
	body := errorBody(t, "development", func(c fiber.Ctx) error {
		return ManageErrors(c, fiber.StatusInternalServerError, "internal server error", errors.New("secret details"))
	})
	if !strings.Contains(body, "secret details") {
		t.Fatalf("development response did not include details: %s", body)
	}
}

func TestParsingErrorDoesNotLeakMessageInProduction(t *testing.T) {
	body := errorBody(t, "production", func(c fiber.Ctx) error {
		return ParsingError(c, errors.New("validation failed for internal field"))
	})
	if strings.Contains(body, "validation failed") {
		t.Fatalf("production parsing error leaked details: %s", body)
	}
	if !strings.Contains(body, `"message":"invalid request"`) {
		t.Fatalf("unexpected response body: %s", body)
	}
}
