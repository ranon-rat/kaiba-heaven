package router

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain"
)

func TestRouterAcceptsLargeMultipartUpload(t *testing.T) {
	app := newApp(&domain.Repositories{})
	// Exercise the router's actual body configuration with an upload larger
	// than Fiber's default 4 MiB, independently of authentication and storage.
	const imageSize = 5 << 20
	app.Post("/test-upload-limit", func(c fiber.Ctx) error {
		file, err := c.FormFile("file")
		if err != nil {
			return err
		}
		if file.Size != imageSize {
			t.Errorf("upload size = %d, want %d", file.Size, imageSize)
		}
		return c.SendStatus(fiber.StatusNoContent)
	})

	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", "image.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.CopyN(part, bytes.NewReader(make([]byte, imageSize)), imageSize); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/test-upload-limit", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != fiber.StatusNoContent {
		t.Fatalf("upload status = %d, want %d", res.StatusCode, fiber.StatusNoContent)
	}
}
