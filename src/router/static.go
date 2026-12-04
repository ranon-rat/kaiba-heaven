package router

import (
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
)

// uploadResponseHeaders keeps protected uploads out of shared caches and
// prevents HTML/CSS/JS/PDF uploads from rendering inline in the app origin.
func uploadResponseHeaders(c fiber.Ctx) error {
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set(fiber.HeaderCacheControl, "private, no-store")
	switch strings.ToLower(filepath.Ext(c.Path())) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".mp4", ".webm", ".mp3", ".wav", ".ogg":
		// Media can render inline.
	default:
		c.Set("Content-Disposition", "attachment")
	}
	return nil
}

func frontendFiles(root string) fiber.Handler {
	return static.New(root, static.Config{
		Browse: false,
		Next: func(c fiber.Ctx) bool {
			requestPath := c.Path()
			// Uploaded files must always pass through their authentication middleware.
			if requestPath == "/uploads" || strings.HasPrefix(requestPath, "/uploads/") {
				return true
			}
			if requestPath == "/" || strings.HasSuffix(requestPath, ".html") {
				return false
			}
			for _, prefix := range []string{"/css/", "/js/", "/vendor/", "/images/", "/svgs/", "/logo/"} {
				if strings.HasPrefix(requestPath, prefix) {
					return false
				}
			}
			// Leave API endpoints and protected music files to their existing routes.
			return true
		},
		ModifyResponse: func(c fiber.Ctx) error {
			c.Set(fiber.HeaderCacheControl, "no-cache")
			return nil
		},
	})
}
