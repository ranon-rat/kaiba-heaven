package download

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"uuid"

	"github.com/lrstanley/go-ytdlp"
	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
)

const (
	defaultAudioFormat = "m4a"
	defaultImageFormat = "jpg"
	// this can be from 0(best) to 10(worst)
	audioQuality = "0"
	MusicUrlRoot = "/music/"
)

func Setup() {
	ytdlp.MustInstall(context.TODO(), nil)
}

// if you dont set the title it will use the one of the video or file
func StartDownloader(title string) (*ytdlp.Command, uuid.UUID) {
	id := uuid.NewV7()
	titleFormat := "%(title)s"
	if strings.TrimSpace(title) != "" {
		titleFormat = strings.ReplaceAll(title, "/", "_")
	}
	formatFile := fmt.Sprintf("%s/%%(extractor)s - %s %s.%%(ext)s", MusicUrlRoot, id.String(), titleFormat)
	downloadPath := path.Join(consts.DirRoot, formatFile)
	return ytdlp.New().
		JsRuntimes(consts.JsRuntime).
		ExtractAudio().
		AudioFormat(defaultAudioFormat).
		AudioQuality(audioQuality).
		PrintJSON().
		WriteThumbnail().
		ConvertThumbnails(defaultImageFormat).
		CompatOptions("filename-sanitization").
		Output(downloadPath), id
}

// this just sa
func GetMusicThumbnailFilename(extractor, title string, id uuid.UUID) (string, string) {
	// obviously we will have to sanitize it
	title = strings.ReplaceAll(title, "/", "_")
	filenameBase := fmt.Sprintf("%s/%s - %s %s.", MusicUrlRoot, extractor, id.String(), title)
	return filenameBase + defaultAudioFormat,
		filenameBase + defaultImageFormat
}

// this returns music_path url_path
// if you dont define the title it will by default use the title of the video
// that was set in the platform
func Download(link, title string) (string, string, string, error) {
	downloader, id := StartDownloader(title)
	fmt.Println(id)
	res, err := downloader.Run(context.TODO(), link)
	if err != nil {
		return "", "", "", err
	}
	infos, err := res.GetExtractedInfo()
	if err != nil {
		return "", "", "", err
	}
	if len(infos) < 1 {
		return "", "", "", errors.New("no information available?")
	}
	info := *infos[0]

	if info.Title == nil {
		return "", "", "", errors.New("Title not defined")
	}
	if info.Extractor == nil {
		return "", "", "", errors.New("Extractor not defined")
	}

	fmt.Println(info)
	if title == "" {
		title = *info.Title
	}
	extractor := *info.Extractor
	music, thumbnail := GetMusicThumbnailFilename(extractor, title, id)
	return title, music, thumbnail, nil

}
