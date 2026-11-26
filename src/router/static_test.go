package router

import (
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ranon-rat/kaiba-heaven/src/domain"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
)

func TestFrontendStaticRoutes(t *testing.T) {
	previous := consts.DirStatic
	consts.DirStatic = t.TempDir()
	t.Cleanup(func() { consts.DirStatic = previous })

	files := map[string]string{
		"index.html":                           "<h1>Home</h1>",
		"login/index.html":                     "<form>Sign in</form>",
		"users/profile.html":                   "<h1>Profile</h1>",
		"music/index.html":                     "<h1>Music</h1>",
		"css/app.css":                          "body { color: red; }",
		"js/app.js":                            "export {};",
		"js/lib/api/base.js":                   "export const tokenKey = 'test';",
		"vendor/tailwind/dist/index.global.js": "/* Tailwind */",
		"vendor/marked/lib/marked.umd.js":      "/* Marked */",
		"images/walking by.jpg":                "image",
		"svgs/music.svg":                       `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"></svg>`,
		"logo/kaiba-logo.png":                  "logo",
		"users/me":                             "must not shadow API",
		"catkeys/index.html":                   "must not shadow API",
		"uploads/private.png":                  "must remain private",
		"music/private.m4a":                    "must remain private",
	}
	for name, content := range files {
		filename := filepath.Join(consts.DirStatic, name)
		if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filename, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	app := newApp(&domain.Repositories{})
	for _, test := range []struct {
		url         string
		status      int
		contentType string
		body        string
	}{
		{"/", 200, "text/html", files["index.html"]},
		{"/login/index.html", 200, "text/html", files["login/index.html"]},
		{"/users/profile.html", 200, "text/html", files["users/profile.html"]},
		{"/music/index.html", 200, "text/html", files["music/index.html"]},
		{"/css/app.css", 200, "text/css", files["css/app.css"]},
		{"/js/app.js", 200, "javascript", files["js/app.js"]},
		{"/js/lib/api/base.js", 200, "javascript", files["js/lib/api/base.js"]},
		{"/vendor/tailwind/dist/index.global.js", 200, "javascript", files["vendor/tailwind/dist/index.global.js"]},
		{"/vendor/marked/lib/marked.umd.js", 200, "javascript", files["vendor/marked/lib/marked.umd.js"]},
		{"/images/walking%20by.jpg", 200, "image/jpeg", files["images/walking by.jpg"]},
		{"/svgs/music.svg", 200, "image/svg+xml", files["svgs/music.svg"]},
		{"/logo/kaiba-logo.png", 200, "image/png", files["logo/kaiba-logo.png"]},
		{"/users/me", 401, "application/json", ""},
		{"/music/search", 401, "application/json", ""},
		{"/catkeys/", 401, "application/json", ""},
		{"/uploads/private.png", 401, "application/json", ""},
		{"/%75ploads/private.png", 401, "application/json", ""},
		{"/images/../uploads/private.png", 401, "application/json", ""},
		{"/music/private.m4a", 401, "application/json", ""},
		{"/js/missing.js", 404, "", ""},
	} {
		t.Run(test.url, func(t *testing.T) {
			response, err := app.Test(httptest.NewRequest("GET", test.url, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != test.status {
				t.Fatalf("got %d, want %d: %s", response.StatusCode, test.status, body)
			}
			if !strings.Contains(response.Header.Get("Content-Type"), test.contentType) {
				t.Fatalf("unexpected content type: %s", response.Header.Get("Content-Type"))
			}
			if test.status == 200 {
				if string(body) != test.body {
					t.Fatalf("wrong file content: %s", body)
				}
				if response.Header.Get("Cache-Control") != "no-cache" {
					t.Fatalf("frontend assets must revalidate: %v", response.Header)
				}
			}
		})
	}
}
