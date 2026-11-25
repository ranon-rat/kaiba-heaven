package download

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
)

func DeleteFiles(fileURLs ...string) error {
	for _, value := range fileURLs {
		parsed, err := url.Parse(value)
		if err != nil || parsed.IsAbs() || parsed.Host != "" || !strings.HasPrefix(parsed.Path, MusicUrlRoot) {
			continue
		}
		filename := strings.TrimPrefix(parsed.Path, MusicUrlRoot)
		if filename == "" || filename == "." || filename == ".." || filepath.Base(filename) != filename {
			continue
		}
		if err := os.Remove(filepath.Join(consts.DirRoot, "music", filename)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}
