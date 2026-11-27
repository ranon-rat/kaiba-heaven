# Static generator

From the repository root:

```sh
make build-web
```

`build-web` first extracts all ZIP archives from `static/vendor/` into that directory, then generates the pages. It keeps the ZIP archives and overwrites the extracted files. Go, `unzip`, and TypeScript (`tsc`) must be installed. It also compiles `frontend/` into `static/js/` before generating HTML. `make generate-static` is an alias for the same command.

The command converts each `.html` file in `templates/` into a file under `static/`, keeping the same relative path:

| Template | Generated file |
| --- | --- |
| `templates/index.html` | `static/index.html` |
| `templates/examples/components.html` | `static/examples/components.html` |

Files in `templates/components/` are loaded as shared components and do not generate pages. Use unique names in their `define` declarations.

## Pages and components

A page can use the shared layout and replace its `title`, `head`, `content`, and `scripts` blocks:

```html
{{define "title"}}My page{{end}}
{{define "content"}}
<h1>My page</h1>
{{template "card" (dict "Title" "Hello" "Text" "Card content.")}}
{{end}}
{{template "layout" .}}
```

`dict` passes properties to a component as name-value pairs. You can also use the Go template actions `if`, `range`, and `with`. The generator uses `html/template` to escape values for their HTML context.

Each page is processed separately, so its blocks do not affect other pages. `.Route` contains the path relative to the site, such as `/examples/components.html`; the header uses it to mark the active link.

To add a route, create another HTML file outside `components/` and run the command. Subdirectories are preserved. Example links start at the site root.

## Output and future API connection

You can choose other directories:

```sh
go run ./cmd/static-generator -templates templates -out /tmp/kaiba-static
```

Running the Go generator directly only generates HTML; vendor extraction is part of `make build-web`.

The generator validates and renders all templates before writing files. It overwrites generated HTML, keeps other output files, and does not delete old pages when their templates are removed. It does not copy CSS, JavaScript, or other assets; shared styles are in `static/css/`.

The output is static HTML. The API server does not interpret these templates or register routes from them. This generator does not configure how `static/` is served. Page JavaScript can call the API from the browser and can be included through the `scripts` block.

The command also discovers images in the output directory's `images/` folder and generates `images/backgrounds.json`, which the frontend uses to select backgrounds for each section.
