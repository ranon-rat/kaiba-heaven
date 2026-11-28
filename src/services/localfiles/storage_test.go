package localfiles

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ranon-rat/kaiba-heaven/src/domain/consts"
)

func TestDeleteURLsForOnlyRemovesOwnedFiles(t *testing.T) {
	previous := consts.DirRoot
	consts.DirRoot = t.TempDir()
	t.Cleanup(func() { consts.DirRoot = previous })

	uploads := filepath.Join(consts.DirRoot, "uploads")
	if err := os.MkdirAll(uploads, 0o750); err != nil {
		t.Fatal(err)
	}
	// Two files with different owner prefixes, plus a legacy file without a
	// prefix that must never be deleted through this path.
	for _, name := range []string{"1-own.png", "2-other.png", "legacy.png"} {
		if err := os.WriteFile(filepath.Join(uploads, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	service := New()
	if err := service.DeleteURLsFor(1, []string{
		"/uploads/1-own.png",
		"/uploads/2-other.png",
		"/uploads/legacy.png",
		"/uploads/../1-own.png",
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(uploads, "1-own.png")); !os.IsNotExist(err) {
		t.Fatalf("owned file was not deleted: %v", err)
	}
	for _, name := range []string{"2-other.png", "legacy.png"} {
		if _, err := os.Stat(filepath.Join(uploads, name)); err != nil {
			t.Fatalf("file %s should still exist: %v", name, err)
		}
	}
}

func TestSaveForRejectsMissingOwner(t *testing.T) {
	service := New()
	if _, err := service.SaveFor(nil, 0, nil); err != ErrInvalidOwner {
		t.Fatalf("expected ErrInvalidOwner, got %v", err)
	}
}
