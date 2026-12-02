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
	MaxFiles       = 4
	MaxUploadBytes = MaxFileSize * MaxFiles
	UploadsURLRoot = "/uploads/"
)

var ErrInvalidUpload = errors.New("unsupported file or upload limit exceeded")

type Service struct {
	root string
}

// New creates the service using the directory configured in consts.
func New() *Service {
	return &Service{root: consts.DirRoot}
}

// Save stores up to four files with UUID v7 filenames.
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
		file, err := s.saveOne(ctx, header, false)
		if err != nil {
			// If an upload fails, remove the files already saved in this batch.
			s.deleteFiles(saved)
			return nil, err
		}
		saved = append(saved, file)
	}
	return saved, nil
}

// SaveImage stores a single upload with a UUID v7 filename.
func (s *Service) SaveImage(ctx fiber.Ctx, header *multipart.FileHeader) (string, error) {
	if err := os.MkdirAll(filepath.Join(s.root, UploadsURLRoot), 0o750); err != nil {
		return "", err
	}
	file, err := s.saveOne(ctx, header, false)
	return file, err
}

// saveOne validates a file and stores it under a UUID v7 name.
func (s *Service) saveOne(ctx fiber.Ctx, header *multipart.FileHeader, allowExtra bool) (string, error) {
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
	extension, ok := allowedType(contentType, allowExtra)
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

// DeleteURLs removes local uploads. Callers must check permissions and use
// URLs from stored records or files they have just uploaded.
func (s *Service) DeleteURLs(fileURLs []string) error {
	for _, fileURL := range fileURLs {
		filename, ok := s.uploadFilename(fileURL)
		if !ok {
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

// allowedType returns the extension and whether the MIME type is supported.
func allowedType(contentType string, allowExtra bool) (extension string, ok bool) {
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
		return ".webm", true == allowExtra
	case "video/mp4":
		return ".mp4", true == allowExtra
	case "text/plaintext":
		return ".txt", true == allowExtra
	case "text/pdf":
		return ".pdf", true == allowExtra
	case "text/zip":
		return ".zip", true == allowExtra
	default:
		return "", false
	}
}
