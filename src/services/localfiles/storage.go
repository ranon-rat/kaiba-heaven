package localfiles

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"uuid"

	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
)

const (
	MaxFileSize    = 20 << 20
	MaxUploadBytes = MaxFileSize
	UploadsURLRoot = "/uploads/"
	MaxFiles       = 4
)

var ErrInvalidUpload = errors.New("unsupported file or upload limit exceeded")

type Service struct {
	root string
}

// New creates the service using the directory configured in consts.
func New() *Service {
	return &Service{root: (consts.DirRoot)}
}

// Save stores up to four files and returns their URLs and media types.
func (s *Service) Save(ctx fiber.Ctx, files []*multipart.FileHeader) ([]string, error) {
	if len(files) > MaxFiles {
		return nil, ErrInvalidUpload
	}
	if len(files) == 0 {
		return nil, nil
	}
	if err := os.MkdirAll(filepath.Join(s.root, UploadsURLRoot), 0o750); err != nil {
		return nil, err
	}

	saved := make([]string, 0, len(files))
	for _, header := range files {
		file, err := s.saveOne(ctx, header)
		if err != nil {
			// If an upload fails, remove the files already saved in this batch.
			_ = s.DeleteURLs(saved)
			return nil, err
		}
		saved = append(saved, file)
	}
	return saved, nil
}

// SaveImage stores a single image for a user profile.
func (s *Service) SaveImage(ctx fiber.Ctx, header *multipart.FileHeader) (string, error) {
	if err := os.MkdirAll(filepath.Join(s.root, UploadsURLRoot), 0o750); err != nil {
		return "", err
	}
	file, err := s.saveOne(ctx, header)
	return file, err
}

// saveOne validates a file and stores it under a unique name.
func (s *Service) saveOne(ctx fiber.Ctx, header *multipart.FileHeader) (string, error) {
	if header == nil || header.Size < 1 || header.Size > MaxFileSize {
		return "", ErrInvalidUpload
	}
	source, err := header.Open()
	if err != nil {
		return "", err
	}
	defer source.Close()

	// Detect the type from the file contents rather than its original name.
	contentType, err := sniffContentType(source)
	if err != nil {
		return "", err
	}
	extension, ok := allowedType(contentType)
	if !ok {
		return "", ErrInvalidUpload
	}

	filename := uuid.NewV7().String() + extension
	path := filepath.Join(s.root, UploadsURLRoot, filename)
	if err := ctx.SaveFile(header, path); err != nil {
		_ = os.Remove(path)
		return "", err
	}
	return UploadsURLRoot + filename, nil
}

// sniffContentType reads an initial sample and detects its MIME type.
func sniffContentType(source io.Reader) (string, error) {
	sample := make([]byte, 512)
	n, err := io.ReadFull(source, sample)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "", err
	}
	sample = sample[:n]
	return http.DetectContentType(sample), nil
}

// DeleteURLs removes the local files associated with the supplied URLs.
func (s *Service) DeleteURLs(fileURLs []string) error {
	for _, fileURL := range fileURLs {
		parsed, err := url.Parse(fileURL)
		if err != nil || parsed.IsAbs() {
			continue
		}
		// Accept only filenames to prevent paths from escaping the storage directory.
		if !strings.HasPrefix(parsed.Path, UploadsURLRoot) {
			continue
		}
		filename := strings.TrimPrefix(parsed.Path, UploadsURLRoot)
		if filename == "" || filepath.Base(filename) != filename || filename == UploadsURLRoot {
			continue
		}
		err = os.Remove(filepath.Join(s.root, UploadsURLRoot, filename))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// allowedType returns the extension, video flag, and whether the MIME type is supported.
func allowedType(contentType string) (extension string, ok bool) {
	switch contentType {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/gif":
		return ".gif", true
	case "image/webp":
		return ".webp", true
	case "video/webm":
		return ".webm", true
	default:
		return "", false
	}
}
