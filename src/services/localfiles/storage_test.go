package localfiles

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/filetypes"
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

func TestSaveUsesUUIDv7FolderAndOriginalFilename(t *testing.T) {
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
			pattern := regexp.MustCompile(`^/uploads/[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}/original\.png$`)
			for _, url := range urls {
				if !pattern.MatchString(url) {
					t.Fatalf("expected UUID v7 folder with the original filename and detected PNG extension: %s", url)
				}
				stored, err := os.ReadFile(filepath.Join(service.root, "uploads", strings.TrimPrefix(url, "/uploads/")))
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

func TestDeleteURLsAcceptsLegacyAndNestedNamesAndRejectsTraversal(t *testing.T) {
	service := &Service{root: t.TempDir()}
	uploads := filepath.Join(service.root, "uploads")
	const (
		folder      = "0195506c-1dc0-7000-8000-000000000001"
		emptyFolder = "0195506c-1dc0-7000-8000-000000000002"
	)
	for _, dir := range []string{
		filepath.Join(uploads, "nested"),
		filepath.Join(uploads, folder, "nested"),
		filepath.Join(uploads, "not-a-uuid"),
		filepath.Join(uploads, emptyFolder),
	} {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{
		"0195506c-1dc0-7000-8000-000000000001.png",
		"7-old-owner.png",
		"legacy.png",
		"keep.png",
		"nested/keep.png",
		"../outside.png",
		folder + "/delete.png",
		folder + "/keep.png",
		folder + "/nested/keep.png",
		"not-a-uuid/keep.png",
		emptyFolder + "/only.png",
	} {
		if err := os.WriteFile(filepath.Join(uploads, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	urls := []string{
		"/uploads/0195506c-1dc0-7000-8000-000000000001.png", "/uploads/7-old-owner.png", "/uploads/legacy.png",
		"/uploads/" + folder + "/delete.png", "/uploads/" + emptyFolder + "/only.png",
		"/uploads/../outside.png", "/uploads/%2e%2e%2foutside.png", "/uploads/nested/keep.png",
		"/uploads/" + folder + "/../keep.png", "/uploads/not-a-uuid/keep.png",
		"/uploads/" + folder + "/nested/keep.png",
		"https://example.com/uploads/keep.png", "//example.com/uploads/keep.png", "/music/keep.png", "/uploads/", "/uploads/missing.png",
	}
	if err := service.DeleteURLs(urls); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"0195506c-1dc0-7000-8000-000000000001.png",
		"7-old-owner.png",
		"legacy.png",
		folder + "/delete.png",
		emptyFolder + "/only.png",
	} {
		if _, err := os.Stat(filepath.Join(uploads, name)); !os.IsNotExist(err) {
			t.Fatalf("file should have been deleted: %s (%v)", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(uploads, emptyFolder)); !os.IsNotExist(err) {
		t.Fatalf("empty upload folder should have been removed: %v", err)
	}
	for _, name := range []string{
		"keep.png",
		"nested/keep.png",
		"../outside.png",
		folder + "/keep.png",
		folder + "/nested/keep.png",
		"not-a-uuid/keep.png",
	} {
		if _, err := os.Stat(filepath.Join(uploads, name)); err != nil {
			t.Fatalf("unrelated file was deleted: %s (%v)", name, err)
		}
	}
}

func TestSaveAttachmentsReturnsTypesAndKeepsTextExtensions(t *testing.T) {
	service := &Service{root: t.TempDir()}
	app := fiber.New()
	app.Post("/", func(c fiber.Ctx) error {
		form, err := c.MultipartForm()
		if err != nil {
			return err
		}
		saved, err := service.SaveAttachments(c, form.File["files"])
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}
		return c.JSON(saved)
	})

	type payload struct {
		name string
		data []byte
	}
	save := func(payloads []payload) []SavedFile {
		t.Helper()
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		for _, item := range payloads {
			part, err := writer.CreateFormFile("files", item.name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write(item.data); err != nil {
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
		if response.StatusCode != fiber.StatusOK {
			body, _ := io.ReadAll(response.Body)
			t.Fatalf("unexpected status: %d body=%s", response.StatusCode, body)
		}
		var saved []SavedFile
		if err := json.NewDecoder(response.Body).Decode(&saved); err != nil {
			t.Fatal(err)
		}
		if len(saved) != len(payloads) {
			t.Fatalf("unexpected saved files: %+v", saved)
		}
		return saved
	}

	wantTypes := map[string]filetypes.FileType{
		"photo.png":  filetypes.Image,
		"manual.pdf": filetypes.Doc,
		"clip.mp4":   filetypes.Video,
		"main.go":    filetypes.Text,
		"index.html": filetypes.Text,
		"style.css":  filetypes.Text,
		"README.md":  filetypes.Text,
	}
	for _, batch := range [][]payload{
		{
			{name: "photo.png", data: pngBytes(t)},
			{name: "manual.pdf", data: []byte("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")},
			{name: "main.go", data: []byte("package main\n\nfunc main() {}\n")},
			{name: "index.html", data: []byte("<!DOCTYPE html><html><body>hello</body></html>")},
		},
		{
			// MP4 containers need not include an mp4-prefixed compatible brand.
			{name: "clip.mp4", data: append([]byte{0, 0, 0, 24}, []byte("ftypisom\x00\x00\x00\x00isomavc1")...)},
			{name: "style.css", data: []byte("body { color: red; }\n")},
			{name: "README.md", data: []byte("# Title\n")},
		},
	} {
		saved := save(batch)
		for i, file := range saved {
			name := batch[i].name
			if file.Type != wantTypes[name] {
				t.Fatalf("%s: got type %d want %d", name, file.Type, wantTypes[name])
			}
			if !strings.HasSuffix(file.URL, "/"+name) {
				t.Fatalf("%s: original filename was not preserved: %s", name, file.URL)
			}
		}
	}
}
