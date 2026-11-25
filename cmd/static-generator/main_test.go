package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFixture(t *testing.T, root, filename, content string) {
	t.Helper()
	filename = filepath.Join(root, filename)
	if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filename, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGenerateReusableComponentsAndIndependentPages(t *testing.T) {
	root := t.TempDir()
	source, output := filepath.Join(root, "templates"), filepath.Join(root, "static")
	writeFixture(t, source, "components/layout.html", `{{define "layout"}}<title>{{block "title" .}}Default{{end}}</title>{{block "content" .}}{{end}}<footer>{{.Route}}</footer>{{end}}`)
	writeFixture(t, source, "components/card.html", `{{define "card"}}<p>{{.Text}}</p>{{end}}`)
	writeFixture(t, source, "index.html", `{{define "title"}}Home{{end}}{{define "content"}}{{template "card" (dict "Text" "<script>unsafe</script>")}}{{end}}{{template "layout" .}}`)
	writeFixture(t, source, "nested/example.html", `{{define "content"}}{{template "card" (dict "Text" "Example")}}{{end}}{{template "layout" .}}`)

	if err := generate(source, output); err != nil {
		t.Fatal(err)
	}
	for filename, expected := range map[string]string{
		"index.html":          `<title>Home</title><p>&lt;script&gt;unsafe&lt;/script&gt;</p><footer>/index.html</footer>`,
		"nested/example.html": `<title>Default</title><p>Example</p><footer>/nested/example.html</footer>`,
	} {
		content, err := os.ReadFile(filepath.Join(output, filename))
		if err != nil || string(content) != expected {
			t.Fatalf("%s: got %s, want %s; error: %v", filename, content, expected, err)
		}
	}
	if _, err := os.Stat(filepath.Join(output, "components")); !os.IsNotExist(err) {
		t.Fatalf("components must not produce routes: %v", err)
	}
}

func TestTemplateErrorPreservesGeneratedFiles(t *testing.T) {
	root := t.TempDir()
	source, output := filepath.Join(root, "templates"), filepath.Join(root, "static")
	writeFixture(t, source, "index.html", "New content")
	writeFixture(t, source, "invalid.html", `{{template "missing" .}}`)
	writeFixture(t, output, "index.html", "Previous content")

	if err := generate(source, output); err == nil || !strings.Contains(err.Error(), "invalid.html") {
		t.Fatalf("expected an error identifying the page, got %v", err)
	}
	content, err := os.ReadFile(filepath.Join(output, "index.html"))
	if err != nil || string(content) != "Previous content" {
		t.Fatalf("existing file changed after a template error: %s %v", content, err)
	}
}
