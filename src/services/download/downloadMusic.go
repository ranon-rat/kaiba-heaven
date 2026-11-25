package download

import (
	"context"
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
	"uuid"

	"github.com/lrstanley/go-ytdlp"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
)

const (
	defaultAudioFormat = "m4a"
	defaultImageFormat = "jpg"
	// This can be from 0 (best) to 10 (worst).
	audioQuality = "0"
	MusicUrlRoot = "/music/"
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
	command := ytdlp.New().
		JsRuntimes(consts.JsRuntime).
		ExtractAudio().
		AudioFormat(defaultAudioFormat).
		AudioQuality(audioQuality).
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
	downloader, id, err := StartDownloader()
	if err != nil {
		return "", "", "", err
	}
	res, err := downloader.Run(context.TODO(), link)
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
