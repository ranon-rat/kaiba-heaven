package localfiles

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func uploadFiles(t *testing.T, service *Service, single bool, payloads ...[]byte) (int, []string) {
	t.Helper()
	app := fiber.New()
	app.Post("/", func(c fiber.Ctx) error {
		form, err := c.MultipartForm()
		if err != nil {
			return err
		}
		var urls []string
		if single {
			var url string
			url, err = service.SaveImage(c, form.File["files"][0])
			urls = []string{url}
		} else {
			urls, err = service.Save(c, form.File["files"])
		}
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}
		return c.JSON(urls)
	})
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, payload := range payloads {
		part, err := writer.CreateFormFile("files", "original.jpg")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(payload); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("POST", "/", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var urls []string
	if response.StatusCode == fiber.StatusOK {
		if err := json.NewDecoder(response.Body).Decode(&urls); err != nil {
			t.Fatal(err)
		}
	}
	return response.StatusCode, urls
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+jU1sAAAAASUVORK5CYII=")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestSaveUsesUUIDv7WithoutRecordID(t *testing.T) {
	for _, single := range []bool{false, true} {
		t.Run(map[bool]string{false: "batch", true: "single"}[single], func(t *testing.T) {
			service := &Service{root: t.TempDir()}
			data := pngBytes(t)
			payloads := [][]byte{data}
			if !single {
				payloads = append(payloads, data)
			}
			status, urls := uploadFiles(t, service, single, payloads...)
			if status != 200 || len(urls) != len(payloads) {
				t.Fatalf("save failed: status=%d urls=%v", status, urls)
			}
			pattern := regexp.MustCompile(`^/uploads/[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\.png$`)
			for _, url := range urls {
				if !pattern.MatchString(url) {
					t.Fatalf("expected UUID v7 with detected PNG extension: %s", url)
				}
				stored, err := os.ReadFile(filepath.Join(service.root, "uploads", filepath.Base(url)))
				if err != nil || !bytes.Equal(stored, data) {
					t.Fatalf("stored content changed: %v", err)
				}
			}
			if len(urls) > 1 && urls[0] == urls[1] {
				t.Fatal("uploads with the same original filename must remain distinct")
			}
			if err := service.DeleteURLs(urls); err != nil {
				t.Fatal(err)
			}
			entries, err := os.ReadDir(filepath.Join(service.root, "uploads"))
			if err != nil || len(entries) != 0 {
				t.Fatalf("uploaded files were not deleted: %v %v", entries, err)
			}
		})
	}
}

func TestSaveValidationAndBatchCleanup(t *testing.T) {
	service := &Service{root: t.TempDir()}
	if urls, err := service.Save(nil, nil); err != nil || len(urls) != 0 {
		t.Fatalf("empty upload should not require a record ID or context: %v %v", urls, err)
	}
	if _, err := service.Save(nil, make([]*multipart.FileHeader, MaxFiles+1)); err != ErrInvalidUpload {
		t.Fatalf("file-count limit was not enforced: %v", err)
	}
	for _, header := range []*multipart.FileHeader{nil, {Size: 0}, {Size: MaxFileSize + 1}} {
		if _, err := service.SaveImage(nil, header); err != ErrInvalidUpload {
			t.Fatalf("size limit was not enforced: %v", err)
		}
	}
	status, _ := uploadFiles(t, service, false, pngBytes(t), []byte("not an allowed file"))
	if status != 400 {
		t.Fatalf("unsupported file was accepted: %d", status)
	}
	entries, err := os.ReadDir(filepath.Join(service.root, "uploads"))
	if err != nil || len(entries) != 0 {
		t.Fatalf("a failed batch left uploaded files behind: %v %v", entries, err)
	}
}

func TestDeleteURLsAcceptsLegacyNamesAndRejectsPathsOutsideUploads(t *testing.T) {
	service := &Service{root: t.TempDir()}
	uploads := filepath.Join(service.root, "uploads")
	if err := os.MkdirAll(filepath.Join(uploads, "nested"), 0o750); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"0195506c-1dc0-7000-8000-000000000001.png", "7-old-owner.png", "legacy.png", "keep.png", "nested/keep.png", "../outside.png"} {
		if err := os.WriteFile(filepath.Join(uploads, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	urls := []string{
		"/uploads/0195506c-1dc0-7000-8000-000000000001.png", "/uploads/7-old-owner.png", "/uploads/legacy.png",
		"/uploads/../outside.png", "/uploads/%2e%2e%2foutside.png", "/uploads/nested/keep.png",
		"https://example.com/uploads/keep.png", "//example.com/uploads/keep.png", "/music/keep.png", "/uploads/", "/uploads/missing.png",
	}
	if err := service.DeleteURLs(urls); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"0195506c-1dc0-7000-8000-000000000001.png", "7-old-owner.png", "legacy.png"} {
		if _, err := os.Stat(filepath.Join(uploads, name)); !os.IsNotExist(err) {
			t.Fatalf("file should have been deleted: %s (%v)", name, err)
		}
	}
	for _, name := range []string{"keep.png", "nested/keep.png", "../outside.png"} {
		if _, err := os.Stat(filepath.Join(uploads, name)); err != nil {
			t.Fatalf("unrelated file was deleted: %s (%v)", name, err)
		}
	}
}
