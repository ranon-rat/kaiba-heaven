# Frontend integration notes

These observations refer to the current local code. The frontend work originally left backend files unchanged. The static route mounting was subsequently corrected while fixing browser 404 responses. A permission-checked `DELETE /music/individual?id=...` endpoint was added when music management was requested; it removes the audio and thumbnail from `DIR_ROOT/music/`.

## Static routes

Resolved: `src/router/setup.go` now mounts the generated frontend through a wildcard route. `src/router/static.go` serves HTML pages and the CSS, JavaScript, vendor and image directories from `DIR_STATIC`.

API endpoints and protected uploads/audio continue through their existing middleware, even when similarly named files exist in the static folder. The router decodes escaped URL paths so filenames containing spaces resolve correctly. Public frontend responses use `Cache-Control: no-cache`, so browsers revalidate changed files. The router test verifies the asset paths, content types, missing files and authentication boundaries.

Rebuild the frontend with `make build-web` and restart the Go server after changing the router. A browser that cached the previous one-hour stylesheet response may need a hard reload once.

## Music column names

The updated music model and query now include `music_url`, `thumbnail_url` and `original_url`. The frontend uses them.

The initial schema declares `Music_url` and `Thumbnail_url` with capital letters. SQLite returns those original column names when the query selects `mu.music_url` and `mu.thumbnail_url` without aliases. The Go structs use lower-case `db` tags, and sqlx matches the returned names to those tags.

Explicit aliases (`mu.music_url AS music_url`, `mu.thumbnail_url AS thumbnail_url`) would align the query with the struct tags for databases created from that schema. Verify this on the target database before considering music integration complete.

## Music storage

Both audio and its thumbnail are stored together in `DIR_ROOT/music/`. The authenticated `/music/<filename>` route serves that directory. `DIR_ROOT` defaults to `./files`; there is no separate music-directory environment variable.

New downloads use a UUID as their filename so characters in a track title cannot change the generated file path. The title remains in the music metadata. Public URLs use a single `/music/` prefix.

## Authenticated media

`/uploads/*` and `/music/*` require the Authorization header. Native image and audio elements cannot attach that header themselves. The frontend requests local protected files with the token, then uses a temporary object URL. It releases object URLs when leaving a page or closing the player.

For audio, this currently downloads the file before playing. Native seeking works after loading. Playback continues while navigating within the frontend, but a full browser reload stops playback.

## Existing permission behavior

The account update handler allows admins to edit normal users, but rejects an admin editing their own admin profile. The frontend follows that check and does not display an unsupported edit action. Password changes for one's own account remain available through the backend, but no additional account management flow has been added to bypass the edit rule.
