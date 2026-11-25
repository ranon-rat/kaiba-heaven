package download

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
)

func TestDownloadStoresAudioAndThumbnailUnderRootMusic(t *testing.T) {
	ytdlp, err := exec.LookPath("yt-dlp")
	if err != nil {
		t.Skip("yt-dlp is required for the local download test")
	}
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is required for the local download test")
	}
	root := t.TempDir()
	previous := consts.DirRoot
	consts.DirRoot = filepath.Join(root, "files")
	t.Cleanup(func() { consts.DirRoot = previous })
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	audio := filepath.Join(root, "source.m4a")
	thumbnail := filepath.Join(root, "source.jpg")
	for _, args := range [][]string{
		{"-v", "error", "-f", "lavfi", "-i", "anullsrc=r=8000:cl=mono", "-t", "0.1", "-c:a", "aac", audio},
		{"-v", "error", "-f", "lavfi", "-i", "color=c=red:s=16x16", "-frames:v", "1", thumbnail},
	} {
		if output, err := exec.CommandContext(ctx, ffmpeg, args...).CombinedOutput(); err != nil {
			t.Fatalf("prepare media: %v: %s", err, output)
		}
	}
	fileURL := func(filename string) string {
		return (&url.URL{Scheme: "file", Path: filename}).String()
	}
	info, err := json.Marshal(map[string]string{
		"id": "fixture", "title": "Title / with punctuation?",
		"extractor": "generic", "extractor_key": "Generic",
		"url": fileURL(audio), "webpage_url": fileURL(audio),
		"ext": "m4a", "vcodec": "none", "acodec": "aac",
		"thumbnail": fileURL(thumbnail),
	})
	if err != nil {
		t.Fatal(err)
	}
	infoFile := filepath.Join(root, "info.json")
	if err := os.WriteFile(infoFile, info, 0o600); err != nil {
		t.Fatal(err)
	}
	command, id, err := StartDownloader()
	if err != nil {
		t.Fatal(err)
	}
	_, err = command.SetExecutable(ytdlp).EnableFileURLs().LoadInfoJSON(infoFile).Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	musicURL, thumbnailURL := GetMusicThumbnailFilename(id)
	for _, publicURL := range []string{musicURL, thumbnailURL} {
		parsed, err := url.Parse(publicURL)
		if err != nil {
			t.Fatal(err)
		}
		if parsed.Path != "/music/"+filepath.Base(parsed.Path) {
			t.Fatalf("invalid public URL: %s", publicURL)
		}
		filename := filepath.Join(consts.DirRoot, "music", filepath.Base(parsed.Path))
		if stat, err := os.Stat(filename); err != nil || stat.Size() == 0 {
			t.Fatalf("downloaded file missing or empty: %s: %v", filename, err)
		}
	}
	entries, err := os.ReadDir(consts.DirRoot)
	if err != nil || len(entries) != 1 || entries[0].Name() != "music" {
		t.Fatalf("files must only be stored in DIR_ROOT/music: %v %v", entries, err)
	}
}
