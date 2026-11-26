package main

import (
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
)

type pageData struct {
	Route string
}

func main() {
	source := flag.String("templates", "templates", "directory containing HTML pages and components")
	output := flag.String("out", "static", "directory for generated HTML files")
	flag.Parse()

	if err := generate(*source, *output); err != nil {
		log.Fatal(err)
	}
	if err := generateBackgrounds(*output); err != nil {
		log.Fatal(err)
	}
}

func generate(source, output string) error {
	source, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	output, err = filepath.Abs(output)
	if err != nil {
		return err
	}
	if relative, err := filepath.Rel(source, output); err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return fmt.Errorf("output directory must be outside the templates directory")
	}

	var pages, components []string
	err = filepath.WalkDir(source, func(filename string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || filepath.Ext(filename) != ".html" {
			return nil
		}
		relative, err := filepath.Rel(source, filename)
		if err != nil {
			return err
		}
		if strings.HasPrefix(relative, "components"+string(filepath.Separator)) {
			components = append(components, filename)
		} else {
			pages = append(pages, filename)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(pages) == 0 {
		return fmt.Errorf("no HTML pages found in %s", source)
	}

	shared := template.New("components").Funcs(template.FuncMap{"dict": dict})
	if len(components) > 0 {
		shared, err = shared.ParseFiles(components...)
		if err != nil {
			return fmt.Errorf("parse components: %w", err)
		}
	}

	// Render every page before writing, so template errors leave existing files intact.
	type renderedPage struct {
		relative string
		content  []byte
	}
	rendered := make([]renderedPage, 0, len(pages))
	for _, filename := range pages {
		relative, err := filepath.Rel(source, filename)
		if err != nil {
			return err
		}
		page, err := shared.Clone()
		if err != nil {
			return err
		}
		content, err := os.ReadFile(filename)
		if err != nil {
			return err
		}
		// A separate template set lets each page override the same layout blocks.
		const entryName = "__page__"
		page, err = page.New(entryName).Parse(string(content))
		if err != nil {
			return fmt.Errorf("parse %s: %w", relative, err)
		}
		var buffer bytes.Buffer
		data := pageData{Route: "/" + filepath.ToSlash(relative)}
		if err := page.ExecuteTemplate(&buffer, entryName, data); err != nil {
			return fmt.Errorf("render %s: %w", relative, err)
		}
		rendered = append(rendered, renderedPage{relative: relative, content: buffer.Bytes()})
	}

	for _, page := range rendered {
		filename := filepath.Join(output, page.relative)
		if err := os.MkdirAll(filepath.Dir(filename), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filename, page.content, 0o644); err != nil {
			return err
		}
		log.Printf("generated %s", filename)
	}
	return nil
}

// dict supplies named properties to a component: {{template "card" (dict "Title" "Hello")}}.
func dict(values ...any) (map[string]any, error) {
	if len(values)%2 != 0 {
		return nil, fmt.Errorf("dict expects key/value pairs")
	}
	result := make(map[string]any, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		key, ok := values[i].(string)
		if !ok {
			return nil, fmt.Errorf("dict keys must be strings")
		}
		result[key] = values[i+1]
	}
	return result, nil
}
