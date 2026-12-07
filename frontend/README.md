# Frontend

A static HTML frontend with TypeScript modules. No UI framework, runtime HTML rendering on the server, or new backend endpoints.

## Build

From the repository root:

```sh
make build-web
```

The command requires Go, TypeScript (`tsc`, tested with 5.9.3) and `unzip`. It extracts the ZIP packages in `static/vendor/`, compiles TypeScript into `static/js/`, then generates HTML from `templates/` into `static/`.

Tailwind, Marked, and Highlight.js are stored locally, including their ZIP archives and licenses. Builds do not download dependencies. The Tailwind browser package is the existing development version supplied for this project.

All text, including page titles and the brand, uses the system Courier font stack. No font files are bundled.

## Structure

- `templates/`: page HTML, with shared layouts and markup in `templates/components/`.
- `frontend/lib/api/`: one module per API group. `base.ts` handles requests, query strings, token storage and authenticated media.
- `frontend/lib/api/roles.ts`: the shared `Role` enum, with the backend's numeric values.
- `frontend/lib/ui/`: shared cards, search/pagination and Markdown comment threads.
- `frontend/pages/`: behavior for each section.
- `frontend/lib/navigation.ts`: replaces the page content using the generated HTML. The shell and audio element stay mounted.
- `static/css/`: shared styling, split into base, shell, components and pages.

## Pages

| Path | Purpose |
| --- | --- |
| `/login/index.html` | Sign in; sends the user to their profile. |
| `/password-reset/index.html` | Request a new password for superadmin approval. |
| `/index.html`, `/users/profile.html` | Current profile, or another member via `?id=...`. |
| `/users/index.html` | Search the member directory. |
| `/users/edit.html` | Edit a permitted account via `?id=...`, or add one via `?new=true`. |
| `/music/index.html` | Search music and publish a track from its source link. |
| `/music/comments.html?id=...` | Track description, playback, discussion and permitted edit/delete actions. |
| `/music/edit.html?id=...` | Edit track information and labels. |
| `/posts/index.html` | Search posts. |
| `/posts/individual.html?id=...` | Read a post, its discussion and permitted edit/delete actions. |
| `/posts/edit.html` | Publish a post, or edit one via `?id=...`. |
| `/notifications/index.html` | Read notifications, open discussions, mark all as seen, or delete all. |
| `/dms/index.html` | End-to-end encrypted direct messages. |
| `/channels/index.html` | Public channel conversations. |
| `/catkeys/index.html` | Category and keyword list for administrators, with deletion for the superadmin. |
| `/password-requests/index.html` | Superadmin review of password requests. |

The token is stored in `localStorage` under `kaiba.token`. API calls use the current origin. UI visibility follows the backend permissions; the API must still enforce them.

Plain text uses `textContent`. Markdown first escapes `&`, `<` and `>`, then uses Marked. A separate allowlist copies only approved nodes and safe link protocols into the live DOM. Inline HTML, event handlers, embedded media and executable links cannot survive that step.

Markdown code blocks use Highlight.js 11.12.0 with the GitHub Dark theme. `static/vendor/highlightjs.zip` contains the official browser bundle with common languages, the stylesheet, the BSD-3-Clause license, and source checksums. `make build-web` extracts it into `static/vendor/highlightjs/`; pages load those local files.

Add a language after the opening code fence, such as `javascript`, `go`, `python`, or `html`, to select its syntax. Blocks without a language use automatic detection. Unsupported languages remain plain code. The shared Markdown renderer highlights posts, comments, track descriptions, and editor previews after building the sanitized DOM. Code remains text, including HTML examples and literal entities. Inline code keeps its existing styling.

The music page includes a New music form. It posts the source URL and optional title, subtitle, description, categories and keywords to `/music/new`. It prevents duplicate submissions while downloading, preserves the form on errors and opens the published track on success.

Posts support Markdown, thumbnails, categories and keywords. Editing preserves an omitted thumbnail. Delete actions ask for confirmation. Normal users manage their own content; admins also manage content by normal users and deleted authors; superadmins manage all content. Direct editor URLs check these same permissions before showing a form.

The player supports native seeking and remains mounted during internal navigation. It plays the current search list first, requests and appends another page only when needed, and loops back to the beginning when the results are exhausted. Selecting a playlist uses that playlist as the queue. Clicking the track area in the player opens its internal discussion section without stopping the audio. The Next track button uses the same queue and pagination as automatic advancement. Up next shows the loaded upcoming tracks, allows selecting one directly, and marks the wrap back to the beginning. Opening this list does not fetch another search page. Reloading the whole page stops playback. Authenticated local audio loads as a Blob before playback.

## Direct messages and channels

`/dms/index.html` asks for a message password, separate from the login password. The server's private-key backup stays encrypted with the account password. The browser stores a separate copy of the private key and DM wrapping key in `localStorage`, encrypted with the DM password using PBKDF2-SHA256 and AES-GCM. DM entry, setup, unlocking and password changes never GET or PUT `/users/key-info`. Account-key initialization is separate and runs only during account login. On your own Edit member page, "Update encryption keys" asks for the account password, checks it by opening the current server backup, and then uploads a new X25519 + ML-KEM-768 keypair. The server deletes your DMs and cipher keys when the public key changes, so DMs ask for a new message password afterwards. Unlocked keys stay in memory. Outgoing shared secrets are encrypted with the DM password; changing it rewraps them through the existing `/messages/cipherkeys/update` route and preserves the keypair, its server backup and message history. Only your own Edit member page shows the change form, which requires the current DM password. Reloading or selecting Lock asks for the DM password again. Login, logout and authenticated session expiry clear the local copy. “Forgot your password?” confirms deletion, then calls `/messages/password/reset` to delete the current user's DMs and cipher keys using the existing repository methods. It keeps the account keys and public channels. After signing in on another computer, the same DM password can recover outgoing secrets. If there are no outgoing secrets and no saved local copy, choose a new DM password. Legacy outgoing secrets are rewrapped from the login key during first setup. Passwords never reach the cipher-key endpoints. Message text uses AES-GCM with random conversation secrets; recipients recover those secrets through a hybrid of X25519 ECDH and ML-KEM-768 (`@noble/post-quantum`), combined with HKDF-SHA-256. Accounts created before the switch keep their P-256 keys and can only talk to other P-256 accounts. Attachments are not encrypted.

The two message pages use the WebSocket streams. Because browsers cannot set an `Authorization` header on a WebSocket handshake, the socket URL carries the session token in the query string. This is a first-version tradeoff; a short-lived ticket is the preferred follow-up.

## Notifications

The bell uses `static/svgs/bell.svg`, or `bell-ring.svg` when notifications are unread. It appears in the sidebar and mobile header with the current user's unread count from `/notifications/not-seen`. The count refreshes during navigation, when the window gains focus, and after notification actions.

The notification page initially shows unread messages. Search, status filters, and pagination use `/notifications/search`. Selecting a notification opens its discussion. `Mark all seen` calls `/notifications/make-seen` and updates the list and counter. `Delete all` asks for confirmation before calling `/notifications/delete-all`. Opening the page or a message does not automatically mark notifications as seen.

Notification text uses `textContent`. Only links to HTML pages on the current origin are clickable. Each API call uses the current session token; notification data is not stored in the browser.

## Verification

```sh
tsc -p tsconfig.json --noEmit
go test ./cmd/static-generator
node tests/frontend-browser.mjs
```

The browser test uses Node's built-in modules and a local Google Chrome installation (`CHROME_BIN` can override its path). It runs a temporary server with API fixtures, without modifying the application database. It checks sign-in, recovery, role visibility, permissions, notifications and unread counts, search, Markdown/XSS, comments, authenticated files, playback across navigation, the mobile menu and sign-out. Screenshots are written to the system temporary folder.

The Go router serves generated pages and frontend assets from `DIR_STATIC`. Its dedicated static-route test checks serving and authentication boundaries. See `sections/backend-notes.md` for the remaining database integration observations; passing browser tests with fixtures does not establish that every query works against a real database.

## Playlists and backgrounds

The Playlists section provides search by name, categories and keywords, creation, editing, images and playback. Track membership is managed on a separate music-picker page. Only the playlist owner can add or remove tracks, including when the viewer is an administrator. Metadata editing follows the shared content permissions. There is currently no HTTP route for deleting an entire playlist, so the UI does not offer that action.

`make build-web` discovers supported image files directly inside `static/images/` and writes `images/backgrounds.json`. Sign-in and password recovery always use `static/images/watchdog eyes.gif`. Other sections randomly choose one background and keep it across their own pages during navigation. A full reload chooses again. New sections prefer images not yet chosen in that session. Playlist-specific background uploads appear in the playlist header.
