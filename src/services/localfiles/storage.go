package localfiles

import (
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"uuid"

	"github.com/gabriel-vasile/mimetype"
	"github.com/gofiber/fiber/v3"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"github.com/ranon-rat/kaiba-heaven/src/domain/filetypes"
)

const (
	MaxFileSize    = 20 << 20
	MaxFiles       = 4
	MaxUploadBytes = MaxFileSize * MaxFiles
	UploadsURLRoot = "/uploads/"
)

var ErrInvalidUpload = errors.New("unsupported file or upload limit exceeded")

// SavedFile is the result of storing one upload. Type is the detected
// category (image, video, document, text, ...), so callers do not need to
// parse the URL extension.
type SavedFile struct {
	URL  string             `json:"url"`
	Type filetypes.FileType `json:"type"`
}

type Service struct {
	root string
}

// New creates the service using the directory configured in consts.
func New() *Service {
	return &Service{root: consts.DirRoot}
}

// Save stores up to four images under a UUID v7 folder.
func (s *Service) Save(ctx fiber.Ctx, files []*multipart.FileHeader) ([]string, error) {
	saved, err := s.save(ctx, files, false)
	if err != nil {
		return nil, err
	}
	urls := make([]string, len(saved))
	for i, file := range saved {
		urls[i] = file.URL
	}
	return urls, nil
}

// SaveAttachments stores up to four files and also accepts documents, source
// code, plain text and common video formats. It is meant for message
// attachments and returns the detected type for each file.
func (s *Service) SaveAttachments(ctx fiber.Ctx, files []*multipart.FileHeader) ([]SavedFile, error) {
	return s.save(ctx, files, true)
}

func (s *Service) save(ctx fiber.Ctx, files []*multipart.FileHeader, allowExtra bool) ([]SavedFile, error) {
	if len(files) > MaxFiles {
		return nil, ErrInvalidUpload
	}
	if len(files) == 0 {
		return nil, nil
	}
	if err := os.MkdirAll(filepath.Join(s.root, UploadsURLRoot), 0o750); err != nil {
		return nil, err
	}

	saved := make([]SavedFile, 0, len(files))
	for _, header := range files {
		file, err := s.saveOne(ctx, header, allowExtra)
		if err != nil {
			// If an upload fails, remove the files already saved in this batch.
			s.deleteFiles(saved)
			return nil, err
		}
		saved = append(saved, file)
	}
	return saved, nil
}

// SaveImage stores a single upload under a UUID v7 folder.
func (s *Service) SaveImage(ctx fiber.Ctx, header *multipart.FileHeader) (string, error) {
	if err := os.MkdirAll(filepath.Join(s.root, UploadsURLRoot), 0o750); err != nil {
		return "", err
	}
	file, err := s.saveOne(ctx, header, false)
	if err != nil {
		return "", err
	}
	return file.URL, nil
}

// saveOne validates a file and stores it under a UUID v7 folder.
func (s *Service) saveOne(ctx fiber.Ctx, header *multipart.FileHeader, allowExtra bool) (SavedFile, error) {
	if header == nil || header.Size < 1 || header.Size > MaxFileSize {
		return SavedFile{}, ErrInvalidUpload
	}
	source, err := header.Open()
	if err != nil {
		return SavedFile{}, err
	}
	defer source.Close()

	// Detect the type from the file contents rather than its original name.
	contentType, err := sniffContentType(source)
	if err != nil {
		return SavedFile{}, err
	}
	extension, fileType, ok := allowedType(contentType, allowExtra)
	if !ok {
		return SavedFile{}, ErrInvalidUpload
	}

	folder := uuid.NewV7().String()
	filename := storedFilename(header.Filename, extension, fileType)
	dir := filepath.Join(s.root, UploadsURLRoot, folder)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return SavedFile{}, err
	}
	path := filepath.Join(dir, filename)
	if err := ctx.SaveFile(header, path); err != nil {
		_ = os.Remove(path)
		_ = os.Remove(dir)
		return SavedFile{}, err
	}
	return SavedFile{
		URL:  UploadsURLRoot + folder + "/" + url.PathEscape(filename),
		Type: fileType,
	}, nil
}

// storedFilename keeps the original name as far as possible. Images, videos
// and audio use the detected extension so they are served correctly. Text and
// documents keep the original extension (for example .go, .rs, .html, .md).
func storedFilename(original, detectedExtension string, fileType filetypes.FileType) string {
	base := filepath.Base(strings.TrimSpace(original))
	originalExtension := filepath.Ext(base)
	stem := strings.TrimSuffix(base, originalExtension)
	stem = sanitizeStem(stem)
	if stem == "" {
		stem = "file"
	}
	if len(stem) > 100 {
		stem = stem[:100]
	}
	extension := detectedExtension
	if (fileType == filetypes.Text || fileType == filetypes.Doc) &&
		originalExtension != "" && !isMediaExtension(originalExtension) {
		extension = originalExtension
	}
	return stem + extension
}

func isMediaExtension(extension string) bool {
	switch strings.ToLower(extension) {
	case ".jpg", ".jpeg", ".png", ".gif", ".webp",
		".mp4", ".webm", ".mp3", ".wav", ".ogg":
		return true
	default:
		return false
	}
}

func sanitizeStem(stem string) string {
	var out strings.Builder
	for _, r := range stem {
		switch {
		case r < 32 || r == 127:
			continue
		case r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' ||
			r == '"' || r == '<' || r == '>' || r == '|':
			out.WriteRune('_')
		default:
			out.WriteRune(r)
		}
	}
	cleaned := strings.Trim(out.String(), ". ")
	if cleaned == "" || cleaned == "." || cleaned == ".." {
		return "file"
	}
	return cleaned
}

// sniffContentType reads an initial sample and detects its MIME type.
func sniffContentType(source io.Reader) (string, error) {
	sample := make([]byte, 512)
	n, err := io.ReadFull(source, sample)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "", err
	}
	sample = sample[:n]
	contentType := http.DetectContentType(sample)
	if contentType == "application/octet-stream" {
		// The standard sniffer only recognizes MP4 brands prefixed with "mp4".
		// Inspect the container signature for other ISO BMFF brands (isom/avc1).
		contentType = mimetype.Detect(sample).String()
	}
	return contentType, nil
}

// DeleteURLs removes local uploads. Callers must check permissions and use
// URLs from stored records or files they have just uploaded.
func (s *Service) DeleteURLs(fileURLs []string) error {
	for _, fileURL := range fileURLs {
		relative, ok := s.uploadPath(fileURL)
		if !ok {
			continue
		}
		path := filepath.Join(s.root, UploadsURLRoot, relative)
		err := os.Remove(path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		s.removeEmptyFolder(path)
	}
	return nil
}

// deleteFiles removes files from a batch that was just saved by this process.
func (s *Service) deleteFiles(files []SavedFile) {
	for _, file := range files {
		relative, ok := s.uploadPath(file.URL)
		if !ok {
			continue
		}
		path := filepath.Join(s.root, UploadsURLRoot, relative)
		_ = os.Remove(path)
		s.removeEmptyFolder(path)
	}
}

func (s *Service) removeEmptyFolder(path string) {
	dir := filepath.Dir(path)
	if dir == filepath.Join(s.root, UploadsURLRoot) {
		return
	}
	_ = os.Remove(dir)
}

// uploadPath accepts both the legacy /uploads/<filename> layout and the
// current /uploads/<uuid>/<filename> layout. It rejects absolute URLs, hosts,
// traversal, extra path segments, and folders that are not UUIDs.
func (s *Service) uploadPath(fileURL string) (string, bool) {
	parsed, err := url.Parse(fileURL)
	if err != nil || parsed.IsAbs() || parsed.Host != "" {
		return "", false
	}
	if !strings.HasPrefix(parsed.Path, UploadsURLRoot) {
		return "", false
	}
	relative := strings.TrimPrefix(parsed.Path, UploadsURLRoot)
	parts := strings.Split(relative, "/")
	switch len(parts) {
	case 1:
		if !validUploadName(parts[0]) {
			return "", false
		}
		return parts[0], true
	case 2:
		folder, filename := parts[0], parts[1]
		if _, err := uuid.Parse(folder); err != nil {
			return "", false
		}
		if !validUploadName(filename) {
			return "", false
		}
		return filepath.Join(folder, filename), true
	default:
		return "", false
	}
}

func validUploadName(name string) bool {
	return name != "" && name != "." && name != ".." && filepath.Base(name) == name
}

// allowedType returns the fallback extension, the detected file category and
// whether the MIME type is supported. http.DetectContentType may append
// parameters such as "; charset=utf-8", so the media type is parsed first.
func allowedType(contentType string, allowExtra bool) (extension string, fileType filetypes.FileType, ok bool) {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		mediaType = contentType
	}
	switch mediaType {
	case "image/jpeg":
		return ".jpg", filetypes.Image, true
	case "image/png":
		return ".png", filetypes.Image, true
	case "image/gif":
		return ".gif", filetypes.Image, true
	case "image/webp":
		return ".webp", filetypes.Image, true
	case "video/webm":
		return ".webm", filetypes.Video, true
	case "video/mp4":
		return ".mp4", filetypes.Video, allowExtra
	case "application/pdf":
		return ".pdf", filetypes.Doc, allowExtra
	case "application/zip":
		return ".zip", filetypes.Doc, allowExtra
	}
	if allowExtra && isTextMediaType(mediaType) {
		return ".txt", filetypes.Text, true
	}
	return "", 0, false
}

func isTextMediaType(mediaType string) bool {
	if strings.HasPrefix(mediaType, "text/") {
		return true
	}
	switch mediaType {
	case "application/json",
		"application/xml",
		"application/javascript",
		"application/x-javascript",
		"application/x-sh",
		"application/x-yaml",
		"application/yaml":
		return true
	default:
		return false
	}
}
