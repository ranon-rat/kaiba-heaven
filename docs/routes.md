# API routes

Reference for the code in `src/router` and `src/controllers`. The server listens at `http://localhost:8080` unless `PORT` is set.

## Authentication and formats

Send `Authorization: Bearer <token>` to routes that require a session. The token is also accepted without the `Bearer` prefix. Sign-in issues a JWT that expires after 30 days. Disabled accounts, revoked sessions, and tokens issued before a password change cannot access protected routes.

Roles: `1` = superadmin, `2` = admin, `3` = normal. The superadmin passes the role middleware checks but must still follow explicit restrictions, such as not approving their own password request.

Request bodies use JSON with `Content-Type: application/json`. Routes that accept images also support `multipart/form-data`. Send search parameters and identifiers shown as `?id` in the URL. Searches return up to 18 items per page; `page=1` is the first page. The default sort order is descending.

Successful operations return `200`. Creation routes return `{"id":123}`; other writes usually return `{"message":"done"}`. Reads return an object or a list, except where noted below. Controller errors use `{"message":"..."}`; the internal `details` field is included only when `APP_ENV` is `development`, `local`, or `test`. Authentication errors may include only `message`.

The current code returns `400` for parsing or validation errors, `401` for session failures and some permission denials, `403` for other permission denials, and `500` for database errors. A missing record can also produce `500`; there is no general mapping to `404`.

## Sessions and recovery

| Method | Route | Access | Input | Result |
| --- | --- | --- | --- | --- |
| POST | `/public/login` | No valid session; PoW `0` | JSON: `username`, `password`; `X-Proof-Of-Work` header | `{"token":"..."}`. Rejects disabled accounts. |
| POST | `/public/password-reset` | No valid session; PoW `2` | JSON: `username`, `new_password`; `X-Proof-Of-Work` header | Creates or replaces a request that expires after one hour. Does not change the password yet. |
| DELETE | `/public/unlog` | Session required | No body | Revokes the current session and records the revocation in SQLite. |
| GET | `/public/me` | Session required | No parameters | Basic information about the authenticated user. |
| GET | `/password-resets/` | Superadmin | Optional query: `search` | Lists active requests by username. |
| GET | `/password-resets/validate` | Superadmin | Query: request `id` | Applies the password and deletes the request. Users cannot approve their own request. **Changes data despite using GET.** |
| DELETE | `/password-resets/delete` | Superadmin | Query: request `id` | Deletes the request. |

## Proof of work

Before signing in, requesting a password, or changing one, solve a challenge for that operation. The PoW token is separate from the session token. Send it in `X-Proof-Of-Work: Bearer <token>`. The header also accepts the token without `Bearer`.

| Method | Route | Access | Input | Result |
| --- | --- | --- | --- | --- |
| GET | `/proof-of-work/` | Public | Required query: `intention` (`0`, `1`, or `2`) | JSON: `jwt_challenge`, `challenge_string`, `min_zeros`. |
| POST | `/proof-of-work/` | Public | JSON: `jwt_challenge`, `Nonce` as a string | PoW JWT as **plain text**, without a JSON object or quotation marks. |

| `intention` | Operation | Server setting | Default value |
| --- | --- | --- | --- |
| `0` | `POST /public/login` | `ZEROS_LOGIN` | `6` |
| `1` | `PUT /users/password-change` | `ZEROS_PASSWORD_CHANGE` | `6` |
| `2` | `POST /public/password-reset` | `ZEROS_FORGOT_PASSWORD` | `7` |

1. Request a challenge with the intention for the operation.
2. Find a nonce whose `SHA-256(challenge_string + nonce)` hash starts with at least `min_zeros` **hexadecimal** zeros. Join both strings without a separator and encode the result as UTF-8. The frontend tries decimal integers starting at `"0"`.
3. Send `{"jwt_challenge":"...","Nonce":"..."}` to `POST /proof-of-work/`. Keep the nonce as a string and use the key `Nonce` with an uppercase first letter.
4. Read the response with `response.text()` and send that token in the operation's `X-Proof-Of-Work` header. For a password change, also include `Authorization: Bearer <session token>`.

The challenge expires after five minutes. The solved JWT expires after two minutes and only works for its intention. Each token allows one use. The middleware consumes it before executing the operation, even if sign-in or the write later fails. Obtain a new challenge for each attempt.

After validating the challenge JWT, the server marks it as used even if the nonce is incorrect. An invalid, expired, or reused challenge, or an incorrect nonce, produces `400`. A missing, invalid, expired, reused, or incorrectly scoped PoW token produces `401` on the protected operation.

### Frontend

`frontend/lib/api/proof.ts` requests challenges and submits solutions. `frontend/lib/proof/worker.ts` searches for the nonce with `crypto.subtle.digest("SHA-256", ...)` without blocking the interface. Web Crypto requires HTTPS or localhost.

The `login`, `requestPassword`, and `changePassword` functions solve the PoW before sending their requests. The form displays `Verifying…` and disables the button during the process. Leaving the page cancels the calculation and pending requests. The frontend limits each calculation to four minutes and allows another attempt after a failure. Higher difficulty requires more time; the client uses the `min_zeros` value returned by the server.

The PoW token stays in memory until the operation is sent. It is not stored in `localStorage` or reused. The session token keeps its usual storage behavior.

## Users

All routes in this group require a session.

| Method | Route | Input | Result or permission |
| --- | --- | --- | --- |
| GET | `/users/me` | No parameters | Full information about the current user, without the password hash. |
| GET | `/users/individual` | Query: `id` | Information about a user. |
| GET | `/users/search` | Query: see filters below | `{"hasMore":true,"users":[...]}`. `hasMore` means that 18 rows were returned; it does not guarantee another page. |
| POST | `/users/new-user` | `username`, `name`, `role_id`, `password`; optional images | Superadmins can create any role. Admins can create normal users. Returns `id`. |
| PUT | `/users/individual` | `id`, `username`, `name`, `role_id`; optional images | Normal users can edit their own account; admins can edit normal accounts; superadmins can edit any account. Users cannot change their own role. Admins cannot change roles. |
| PUT | `/users/password-change` | JSON: `user_id`, `new_password`; `X-Proof-Of-Work` header with intention `1` | Normal users and admins can change their own password. Superadmins can change any password. Invalidates earlier tokens for the affected user. |
| POST | `/users/disable` | JSON: `id`, `disable`, optional `disabled_description` | Admins can disable or reactivate normal users; superadmins can do so for other users. Users cannot disable their own account. |

`username` and `name` require between 8 and 255 characters for creation and updates. A password is required when creating an account. Multipart file fields are named `profile_picture` and `banner_picture`, with at most one file per field. Omitting files during an update keeps the current images.

Filters for `/users/search`: `search`, `role`, `disable`, `page`, `order-by` (`0`: creation, `1`: update, `2`: username). The existing `desc=true` parameter enables **ascending** order, according to the code's `Asc` field; the name is kept for compatibility.

## Music

All routes require a session. Normal users can edit music they created. Admins can edit their own music, music by normal users, and records without an author. Superadmins can edit any music.

| Method | Route | Input | Result |
| --- | --- | --- | --- |
| POST | `/music/new` | JSON: required `original_url`; `title`, `subtitle`, `description`, `categories`, `keywords` | Downloads audio and a thumbnail with yt-dlp; returns `id`. Uses the source title if no title is supplied. |
| PUT | `/music/update` | JSON: `id`, `title`, `subtitle`, `description`, `categories`, `keywords` | Updates metadata and replaces categories and keywords. |
| GET | `/music/individual` | Query: music `id` | Music object with metadata, author information, and labels. |
| DELETE | `/music/individual` | Query: music `id` | Deletes the track and its local audio and thumbnail files. Uses the same permissions as editing. |
| GET | `/music/search` | Query: content filters described below | List of music. |
| GET | `/music/playlist` | Query: playlist `id` | List of music in that playlist. |
| POST | `/music/comments/new` | JSON: `music_id`, `content` | Creates a comment as the authenticated user. |
| GET | `/music/comments/get` | Query: music `id` | List of comments. |
| DELETE | `/music/comments/delete` | Query: comment `id` | Deletes the comment according to the permissions below. |

`title` and `subtitle` allow up to 510 characters, `description` up to 86016, `categories` up to 10 items, and `keywords` up to 20. Comments allow up to 10752 characters. Deleting music also removes comments, associated labels, and playlist memberships through foreign keys.

## Posts

All routes require a session. Normal users can edit or delete their own posts. Admins can manage their own posts, posts by normal users, and posts without an author. Superadmins can manage any post.

| Method | Route | Input | Result |
| --- | --- | --- | --- |
| POST | `/posts/new` | `title`, `content`, `categories`, `keywords`; optional `thumbnail` file | Creates a post; returns `id`. |
| PUT | `/posts/update` | The same fields plus `id` | Updates the post and replaces its labels. Keeps the thumbnail if no file is sent. |
| DELETE | `/posts/individual` | Query: post `id` | Deletes the post and its local thumbnail. |
| GET | `/posts/individual` | Query: post `id` | Post object. |
| GET | `/posts/by-user` | Query: user `id` | List of posts by the user. |
| GET | `/posts/search` | Query: content filters described below | List of posts. |
| POST | `/posts/comments/new` | JSON: `post_id`, `content` | Creates a comment as the authenticated user. |
| GET | `/posts/comments/by-post` | Query: post `id` | List of comments. |
| DELETE | `/posts/comments/delete` | Query: comment `id` | Deletes the comment according to the permissions below. |

`title` allows up to 510 characters, `content` up to 86016, `categories` up to 10 items, and `keywords` up to 20. One thumbnail is allowed per request. The response keeps the existing field name `updated` for the update timestamp.

For music and post comments, normal users can delete their own comments. Admins can delete their own comments, comments by normal users, and comments without an author. Superadmins can delete any comment.

### Content filters

`/music/search` and `/posts/search` accept `search_title`, `author` (username), `categories`, `keywords`, `page`, `asc`, and `order_by`. Filters use AND and match values with SQLite LIKE. For multiple values in a filter, repeat the parameter, for example `categories=rock&categories=live`.

`order_by`: `0` = creation, `1` = update, `2` = author's username, `3` = title. `asc=true` enables ascending order. The declared `searched_by` field is not applied as a filter.

## Playlists

All routes require a session.

| Method | Route | Input | Result or permission |
| --- | --- | --- | --- |
| POST | `/playlist/new` | `name`, `description`, `categories`, `keywords`; optional `thumbnail` and `background` files | Creates a playlist owned by the current user and returns `id`. |
| GET | `/playlist/individual` | Query: playlist `id` | Playlist object. |
| GET | `/playlist/search` | Query: `search`, `categories`, `keywords`, `page`, `order-by`, `desc` | Searches by name. `order-by=0`: creation; `1`: update. As with users, `desc=true` enables ascending order. |
| GET | `/playlist/by-member` | Query: music `id` | Playlists that contain that music. |
| PUT | `/playlist/put` | `id`, `name`, `description`, `categories`, `keywords`; optional files | Normal users can edit their own playlists; admins can also edit those owned by normal users or without an author; superadmins can edit any playlist. Keeps omitted images. |
| POST | `/playlist/members/new` | JSON: `music_id`, `playlist_id` | Only the owner can add a track. |
| DELETE | `/playlist/members/del` | JSON: `music_id`, `playlist_id` | Only the owner can remove a track. |

Each file field allows at most one file. There is no HTTP route for deleting a playlist.

## Notifications

All notification routes require a session and only affect the authenticated user's notifications.

| Method | Route | Input | Result |
| --- | --- | --- | --- |
| GET | `/notifications/search` | Optional query: `search`, `seen`, `page` (starting at `1`) | Up to 18 notifications. Each includes `id`, `user_id`, `content` (text), `redirect_to`, `created_at`, and `seen`. |
| GET | `/notifications/not-seen` | No parameters | `{"count":123}` with the number of unread notifications. |
| PUT | `/notifications/make-seen` | No body | Marks all of the current user's notifications as seen. Returns `{"message":"done"}`. |
| DELETE | `/notifications/delete-all` | No body | Deletes all of the current user's notifications. Returns `{"message":"done"}`. |

After saving a post or music comment, its controller calls the notification repository to notify the content's author. The message includes the commenter's username and the post or track title. `redirect_to` links to `/posts/individual.html?id=...#discussion` or `/music/comments.html?id=...#discussion`.

Comments on the author's own content and content without an author do not generate notifications. Notifications start with `seen=false`. A notification error is logged; the saved comment still succeeds.

## Categories and keywords

| Method | Route | Access | Input and result |
| --- | --- | --- | --- |
| GET | `/catkeys/` | Session required | List of `{id,is_keyword,content}`. |
| DELETE | `/catkeys/` | Superadmin | Query: `id`. Deletes the label and its associations through foreign keys. |

Labels are created or reused when saving music and posts; there is no separate creation route.

## Files

`GET /uploads/<file>` serves uploaded images and files. `GET /music/<file>` serves downloaded audio and thumbnails. Both require a session, disable directory listing, and use a cache duration of 3600 seconds.

The storage service accepts uploaded JPEG, PNG, GIF, WebP, and WebM files, with a maximum size of 20 MiB per file. Fiber's global request body limit may reject a large request before it reaches the storage service. Music metadata routes share the `/music` prefix with files.

New uploads use `/uploads/<uuid-v7>.<extension>`. The extension comes from the detected file type; the filename contains no user or record ID. Existing upload URLs remain valid.

The local storage API is `Save(ctx, files)`, `SaveImage(ctx, file)`, and `DeleteURLs(urls)`. Controllers check permissions before saving or deleting files and use URLs from stored records or newly saved uploads. Deletion accepts only direct local paths under `/uploads/`, including older filenames. Creating a user saves its images before inserting the record, so uploads do not require a database ID.

## Examples

To obtain a PoW token for sign-in, first request a challenge and calculate its nonce as described above:

```sh
curl 'http://localhost:8080/proof-of-work/?intention=0'

# Replace both values with the challenge JWT and the calculated nonce.
curl -X POST http://localhost:8080/proof-of-work/ \
  -H 'Content-Type: application/json' \
  -d '{"jwt_challenge":"<CHALLENGE_JWT>","Nonce":"<CALCULATED_NONCE>"}'
```

Save the plain-text response in `PROOF_TOKEN` and use it once:

```sh
curl -X POST http://localhost:8080/public/login \
  -H 'Content-Type: application/json' \
  -H "X-Proof-Of-Work: Bearer $PROOF_TOKEN" \
  -d '{"username":"myusername","password":"mypassword"}'

curl 'http://localhost:8080/music/search?search_title=Song&page=1&asc=true' \
  -H "Authorization: Bearer $TOKEN"

curl -X POST http://localhost:8080/posts/new \
  -H "Authorization: Bearer $TOKEN" \
  -F 'title=My post' -F 'content=Content' \
  -F 'thumbnail=@cover.png'
```

## Database scope

The initialization schema is in `db/init.sql`, and database operations are in `src/db`. Foreign keys are enabled for every SQLite connection. Schema corrections apply when creating new tables: `CREATE TABLE IF NOT EXISTS` does not migrate existing tables. There is no automatic migration that rebuilds tables containing data.
