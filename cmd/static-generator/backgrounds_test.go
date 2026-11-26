package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBackgroundManifestDiscoversImages(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"red circuit.jpg", "eyes.gif", "notes.txt"} {
		writeFixture(t, root, filepath.Join("images", name), "fixture")
	}
	if err := generateBackgrounds(root); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "images", "backgrounds.json"))
	if err != nil {
		t.Fatal(err)
	}
	var images []string
	if err := json.Unmarshal(data, &images); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(images, []string{"/images/eyes.gif", "/images/red%20circuit.jpg"}) {
		t.Fatalf("unexpected backgrounds: %v", images)
	}
}
