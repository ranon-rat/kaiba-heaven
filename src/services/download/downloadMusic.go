package download

import (
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
	"uuid"

	"github.com/lrstanley/go-ytdlp"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
	"golang.org/x/sync/semaphore"
)

const (
	defaultAudioFormat = "m4a"
	defaultImageFormat = "jpg"
	// This can be from 0 (best) to 10 (worst).
	audioQuality = "0"
	MusicUrlRoot = "/music/"

	downloadTimeout = 60 * 6 * time.Hour
	maxDownloadSize = "500M"
)

var (
	// ErrInvalidSource is returned when the source cannot be safely passed to
	// yt-dlp.
	ErrInvalidSource = errors.New("invalid source url")

	// Keep expensive downloads bounded even when many users submit at once.
	semDownload = semaphore.NewWeighted(2)
)

func Setup() {
	ytdlp.MustInstall(context.TODO(), nil)
}

func StartDownloader() (*ytdlp.Command, uuid.UUID, error) {
	id := uuid.NewV7()
	musicDir, err := filepath.Abs(filepath.Join(consts.DirRoot, MusicUrlRoot))
	if err != nil {
		return nil, id, err
	}
	if err := os.MkdirAll(musicDir, 0o750); err != nil {
		return nil, id, err
	}
	// File paths are independent of public URL prefixes and user-provided titles.
	builder := ytdlp.New()
	if strings.TrimSpace(consts.JsRuntime) != "" {
		builder = builder.JsRuntimes(consts.JsRuntime)
	}
	command := builder.
		ExtractAudio().
		AudioFormat(defaultAudioFormat).
		AudioQuality(audioQuality).
		NoPlaylist().
		MaxFileSize(maxDownloadSize).
		PrintJSON().
		WriteThumbnail().
		ConvertThumbnails(defaultImageFormat).
		Paths(musicDir).
		Output(id.String() + ".%(ext)s")
	return command, id, nil
}

func GetMusicThumbnailFilename(id uuid.UUID) (string, string) {
	return path.Join(MusicUrlRoot, id.String()+"."+defaultAudioFormat),
		path.Join(MusicUrlRoot, id.String()+"."+defaultImageFormat)
}

func Download(link, title string) (string, string, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), downloadTimeout)
	defer cancel()

	// Limit concurrent downloads before doing DNS validation or spawning yt-dlp.
	if err := semDownload.Acquire(ctx, 1); err != nil {
		return "", "", "", err
	}
	defer semDownload.Release(1)

	source, err := validateSourceURL(ctx, link)
	if err != nil {
		return "", "", "", err
	}

	downloader, id, err := StartDownloader()
	if err != nil {
		return "", "", "", err
	}
	// The "--" separator prevents a source string from being interpreted as a
	// yt-dlp option (for example --exec or --output).
	res, err := downloader.Run(ctx, "--", source.String())
	if err != nil {
		return "", "", "", err
	}
	infos, err := res.GetExtractedInfo()
	if err != nil {
		return "", "", "", err
	}
	if len(infos) < 1 || infos[0].Title == nil {
		return "", "", "", errors.New("download did not return a title")
	}
	if strings.TrimSpace(title) == "" {
		title = *infos[0].Title
	}
	music, thumbnail := GetMusicThumbnailFilename(id)
	return title, music, thumbnail, nil
}

// validateSourceURL keeps user input from becoming a yt-dlp option and blocks
// the most obvious SSRF targets. Network-level egress filtering is still
// recommended because redirects and DNS rebinding cannot be fully prevented
// at this layer.
func validateSourceURL(ctx context.Context, raw string) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.HasPrefix(raw, "-") || strings.ContainsAny(raw, "\x00\r\n\t") {
		return nil, ErrInvalidSource
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil {
		return nil, ErrInvalidSource
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, ErrInvalidSource
	}

	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return nil, ErrInvalidSource
	}

	if ip := net.ParseIP(host); ip != nil {
		if isBlockedIP(ip) {
			return nil, ErrInvalidSource
		}
		return u, nil
	}

	// If the host resolves, reject private/loopback/link-local addresses. A
	// lookup failure is left to yt-dlp; it will fail to connect anyway.
	if addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host); err == nil {
		for _, addr := range addrs {
			if isBlockedIP(addr.IP) {
				return nil, ErrInvalidSource
			}
		}
	}
	return u, nil
}

func isBlockedIP(ip net.IP) bool {
	return ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified()
}
