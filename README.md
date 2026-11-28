# Kaiba Heaven

A small platform for sharing music and posts with friends. I built it around my own needs and those of my friends, but you are welcome to modify it for your own group.

The backend uses Go, Fiber, and SQLite. The included frontend uses static HTML and TypeScript. I vibe coded the frontend to get a working interface quickly; you can replace it with your preferred framework or use the API directly.

## Features

- Share music from source links and organize tracks into playlists.
- Play music across pages, browse the queue, and continue through search results.
- Publish Markdown posts with syntax highlighting and comment on posts or tracks.
- Receive notifications when someone comments on your content.
- Manage member profiles and permissions through normal, admin, and superadmin roles.
- Request password changes for superadmin approval. Proof of work adds a compute cost to sign-in, password changes, and recovery requests.

## Requirements

- The Go toolchain specified in [go.mod](go.mod), with CGO enabled and a C compiler for the SQLite driver.
- `make`, `unzip`, and TypeScript (`tsc`) on your `PATH` to build the included frontend.
- FFmpeg for audio extraction and thumbnail conversion. Configure a JavaScript runtime such as Deno when the music source requires it.

The server installs yt-dlp during startup, so its initial setup may need network access. Frontend dependencies are bundled in `static/vendor/` as ZIP archives, including their licenses.

## Configuration

Create `.env.local` in the repository root:

```env
# production hides internal error details; use development/local/test to show them.
APP_ENV=production
DIR_DB=./db
DIR_ROOT=./files
DIR_STATIC=./static
PORT=8080

DEFAULT_PASSWORD=replace-with-your-first-admin-password
SIGNATURE=replace-with-a-long-random-secret

# Optional JavaScript runtime for yt-dlp.
JS_RUNTIME=deno:/absolute/path/to/deno

# Required leading hexadecimal zeros for proof of work.
ZEROS_LOGIN=4
ZEROS_PASSWORD_CHANGE=4
ZEROS_FORGOT_PASSWORD=5
```

Set `DEFAULT_PASSWORD` and `SIGNATURE` before starting the server. `DEFAULT_PASSWORD` sets the password for the first generated admin account; changing it later does not reset an existing account.

The loader reads `.env` and `.env.local` separately, so either file can be used on its own. Values already set in the process environment take priority; values from `.env` also take priority over `.env.local`. Restart the server after changing configuration, and rebuild the binary after changing Go code.

`DIR_DB` contains `database.db`. Audio and downloaded thumbnails are stored together in `DIR_ROOT/music/`; other uploaded images are stored in `DIR_ROOT/uploads/`. Relative paths resolve from the directory where you start the server.

Higher proof-of-work values require more computation and can make authentication slow, especially on phones. The example above uses the current defaults. The frontend solves each challenge in a Web Worker and sends the result automatically.

## Build and run

Run these commands from the repository root after creating your configuration:

```sh
make build-web
make make-server
./bin/server
```

`make build-web` extracts the vendor ZIP archives, compiles TypeScript into `static/js/`, and generates pages from `templates/` into `static/`. `make make-server` builds the backend into `bin/server`.

Open [http://localhost:8080/login/index.html](http://localhost:8080/login/index.html), or use your configured port. On a fresh database, the server creates the `admin` account with the password from `DEFAULT_PASSWORD`.

Use HTTPS when accessing the site from another device: the browser's proof-of-work implementation requires HTTPS or localhost. For notes on hosting from your own computer, see [my deployment post](https://ranon-rat.work/blog/posts/3998540795.671.html).

## Project structure

| Path                    | Contents                                                                 |
| ----------------------- | ------------------------------------------------------------------------ |
| `cmd/server/`           | Backend entry point.                                                     |
| `src/`                  | Routes, controllers, domain models, database repositories, and services. |
| `db/init.sql`           | SQLite initialization schema.                                            |
| `frontend/`             | TypeScript modules and API clients.                                      |
| `templates/`            | HTML pages and shared components for the static generator.               |
| `static/`               | Styles, images, SVG icons, vendors, and generated frontend files.        |
| `cmd/static-generator/` | Static HTML generator.                                                   |
| `tests/`                | Browser checks with API fixtures.                                        |

## Documentation and checks

- [API routes](docs/routes.md): endpoints, permissions, request formats, and proof of work.
- [Frontend](frontend/README.md): pages, rendering, playback, notifications, and browser checks.
- [Static generator](cmd/static-generator/README.md): templates, components, and build options.

After building the frontend, run its checks with:

```sh
tsc -p tsconfig.json --noEmit
go test ./cmd/static-generator
node tests/frontend-browser.mjs
```

The browser checks require Node.js and Google Chrome. Set `CHROME_BIN` if Chrome is installed at a different path. They use temporary API fixtures and do not modify the application database.

## License

See [LICENSE](LICENSE) for the project license. Third-party vendor archives include their own licenses.
