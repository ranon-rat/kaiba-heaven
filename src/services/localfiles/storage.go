package localfiles

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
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

var (
	ErrInvalidUpload = errors.New("unsupported file or upload limit exceeded")
	ErrInvalidOwner  = errors.New("invalid upload owner")
)

type Service struct {
	root string
}

// New creates the service using the directory configured in consts.
func New() *Service {
	return &Service{root: (consts.DirRoot)}
}

// SaveFor stores up to four files for the given owner.
// The owner is part of the filename, so a later delete can verify that the
// caller is allowed to remove the file.
func (s *Service) SaveFor(ctx fiber.Ctx, ownerID int, files []*multipart.FileHeader) ([]string, error) {
	if ownerID <= 0 {
		return nil, ErrInvalidOwner
	}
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
		file, err := s.saveOne(ctx, ownerID, header)
		if err != nil {
			// If an upload fails, remove the files already saved in this batch.
			s.deleteFiles(saved)
			return nil, err
		}
		saved = append(saved, file)
	}
	return saved, nil
}

// SaveImageFor stores a single image for a user profile.
func (s *Service) SaveImageFor(ctx fiber.Ctx, ownerID int, header *multipart.FileHeader) (string, error) {
	if ownerID <= 0 {
		return "", ErrInvalidOwner
	}
	if err := os.MkdirAll(filepath.Join(s.root, UploadsURLRoot), 0o750); err != nil {
		return "", err
	}
	file, err := s.saveOne(ctx, ownerID, header)
	return file, err
}

// saveOne validates a file and stores it under a unique, owner-tagged name.
func (s *Service) saveOne(ctx fiber.Ctx, ownerID int, header *multipart.FileHeader) (string, error) {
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

	filename := fmt.Sprintf("%d-%s%s", ownerID, uuid.NewV7().String(), extension)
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

// DeleteURLsFor removes files that belong to ownerID. Files created before
// ownership tagging existed, or files owned by another user, are left alone.
func (s *Service) DeleteURLsFor(ownerID int, fileURLs []string) error {
	if ownerID <= 0 {
		return nil
	}
	prefix := strconv.Itoa(ownerID) + "-"
	for _, fileURL := range fileURLs {
		filename, ok := s.uploadFilename(fileURL)
		if !ok || !strings.HasPrefix(filename, prefix) {
			continue
		}
		err := os.Remove(filepath.Join(s.root, UploadsURLRoot, filename))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// deleteFiles removes files from a batch that was just saved by this process.
func (s *Service) deleteFiles(fileURLs []string) {
	for _, fileURL := range fileURLs {
		filename, ok := s.uploadFilename(fileURL)
		if !ok {
			continue
		}
		_ = os.Remove(filepath.Join(s.root, UploadsURLRoot, filename))
	}
}

// uploadFilename accepts only a single filename directly under /uploads/.
func (s *Service) uploadFilename(fileURL string) (string, bool) {
	parsed, err := url.Parse(fileURL)
	if err != nil || parsed.IsAbs() || parsed.Host != "" {
		return "", false
	}
	if !strings.HasPrefix(parsed.Path, UploadsURLRoot) {
		return "", false
	}
	filename := strings.TrimPrefix(parsed.Path, UploadsURLRoot)
	if filename == "" || filename == "." || filename == ".." || filepath.Base(filename) != filename {
		return "", false
	}
	return filename, true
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
