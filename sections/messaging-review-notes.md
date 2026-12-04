# Messaging review notes

Review of the changes after commit `076f138` (messages, channels, cipher keys,
uploads, notifier). This file separates the bugs that were fixed from the
behaviour that still looks odd or needs a product decision.

## Fixed during this review

- `db/init.sql`: `dm_cipher_keys` had a missing comma and used
  `ID int primary key AUTOINCREMENT`, which SQLite rejects. A fresh database
  could not be created.
- `src/db/messages/messages.go`: `BaseMessageSelector` had a missing comma and
  joined `files` using the out-of-scope `fm` alias. Every message read failed.
- `src/db/messages/messages.go`: `Message.CreatedAt` used `db:"file_url"`, so
  `created_at` had no destination field.
- `src/db/messages/messages.go`: `GROUP_CONCAT` results could be `NULL` and
  were scanned into `string`; now `COALESCE` is used.
- `src/db/messages/messages.go`: `GetTalkedTo` selected `u.id` and
  `r.content` into fields tagged `user_id` and `last_message`; the query now
  aliases them and handles `NULL` picture/content.
- `src/db/users/security.go`: `UpdateKeys` used `UPDATE FROM users`, which is
  not valid SQLite. Key upload always failed.
- `src/controllers/users/setup.go`: `PutKeyInfo` existed but was never
  registered. There was no way to upload keys.
- `src/controllers/channels/setup.go`: `POST /channels/new` and
  `PUT /channels/update` were registered with only the role middleware and no
  handler, so the handlers were unreachable.
- `src/router/setup.go`: `channelsC.Setup` was never called, so no channel
  route existed.
- `src/db/channels/operations.go`: `c.id` came back as the uppercase `ID`
  column and `created_by`/`updated_by`/usernames could be `NULL`, so channel
  reads failed. The query now aliases every column and uses `COALESCE`.
- `src/controllers/messages/routes.go`: `GetDirectMessages` trusted
  `from_id`/`towards_id` from the query. Any signed user could read any
  conversation. It now forces `from_id` to the current user.
- `src/controllers/messages/routes.go`: `DeleteMessage` ignored the error from
  `GetIndividualMessage` and dereferenced a nil message.
- `src/controllers/messages/routes.go`: pagination accepted `page <= 0`,
  producing negative offsets.
- `src/db/messages/filemessages.go`: `DeleteMessageFile` used a `DELETE ...
  JOIN` syntax that SQLite does not support and referenced the wrong table
  name (`message_files` vs `messages_files`).
- `src/db/messages/filemessages.go`: `NewMessageFiles` returned ids with
  `WHERE id = messageID` instead of the inserted file ids.
- `src/controllers/messages/post.go`: `TowardsID` had `form:"from_id"`, so
  multipart/form binding could not set the recipient.
- `src/controllers/messages/post.go`: a file-only channel message dereferenced
  a nil `Content`.
- `src/controllers/messages/post.go`: the message row was inserted before the
  files were saved, leaving orphan messages when an upload failed.
- `src/controllers/messages/post.go`: notification failures turned an already
  saved message into a 500 response.
- `src/controllers/messages/post.go`: file ids were concatenated without a
  separator; file types were always `Image`.
- `src/controllers/messages/setup.go`: the message handlers did not call the
  validator, so the `max=10000` content limit and upload limits were not
  enforced.
- `src/controllers/messages/websockets.go`: a missing websocket user or
  counter could panic; the debug `fmt.Println` was removed.
- `src/db/messages/cipherkeys.go`: `NewCipherKey` did not close its rows.
- `src/db/messages/cipherkeys.go`: `SELECT *` returned the uppercase `ID`
  column and sqlx could not map it; explicit aliases are used.
- `src/services/notifier/setup.go`: mentions were searched with the leading
  `@`, then looked up as a username with `@`, so mentions never resolved.
  `@everyone` also never matched.
- `src/domain/users/security.go`: the username regex was not anchored, so
  `"abc!"` was accepted because `"abc"` matched. It is now anchored and keeps
  the hyphen used by existing names such as `new-user`.
- `src/cache/users.go`: `GetByUsername` read from the id cache instead of the
  username cache, and `Set`/`Delete` did not keep both caches in sync.
- `src/services/localfiles/storage.go`: the new MIME types used invalid values
  (`text/plaintext`, `text/pdf`, `text/zip`) and `allowExtra` was never true,
  so PDFs, ZIPs, text, and MP4 files could never be saved. `SaveAttachments`
  now enables them and the media type is parsed before comparison.
- `src/domain/filetypes/enum.go`: `video` was unexported.
- `src/services/localfiles/storage.go`: uploads now use
  `/uploads/<uuidv7-folder>/<original-filename>` with a sanitized name and
  the detected extension. `DeleteURLs` accepts both the legacy flat layout
  and the nested layout, rejects traversal, and removes empty folders.
- `src/services/localfiles/storage.go`: `SaveAttachments` returns
  `[]SavedFile` with the detected `filetypes.FileType`, so messages no longer
  guess the type from the URL extension. Text and document uploads keep their
  original extension (`.go`, `.rs`, `.html`, `.css`, `.md`, `.pdf`, ...).
- `src/db/messages/messages.go`: message reads now include `files_types`
  alongside `files_urls` and `files_ids`, so the frontend can render images
  and videos inline and treat documents/text as downloads.
- `src/router/static.go`: uploads are served with
  `Cache-Control: private, no-store`, `X-Content-Type-Options: nosniff`, and
  `Content-Disposition: attachment` for non-media files. This prevents an
  uploaded HTML/CSS/JS file from executing in the app origin and avoids the
  shared-cache issue.
- `src/middlewares/base.go`: added `SignedUserWS`, which accepts the token in
  the query string for the two message WebSocket routes.
- `src/controllers/users`: added `GET /users/key-info` so the frontend can
  unlock keys after a reload.
- Frontend: added `/dms/index.html`, `/channels/index.html`, sidebar links,
  `frontend/lib/crypto/` (P-256 ECDH, PBKDF2, AES-GCM), message/channel API
  clients, WebSocket client, attachment rendering and the two page modules.
  DMs encrypt `{content, entropy}` with AES-GCM; channels stay plaintext.
  Both pages load older messages when scrolled to the top and stop once the
  API returns a short page.
- `src/db/setup.go`: existing databases did not get the new `public_key` and
  `encrypted_private_key` columns. `ApplyMigrations` now adds them
  idempotently, and `cmd/migrate` uses the same function.
- `src/controllers/users/post.go`: `PUT /users/key-info` now detects a
  public-key change and deletes the user's cipher keys and direct messages
  through `DeleteCipherKeys` and `DeleteDirectMessages`.
- `src/controllers/messages/routes.go`: `DELETE /messages/delete-file-upload`
  now fetches the file URL, deletes the row, and removes the physical upload.
- `src/router/setup.go`: `notifier.Setup` was only called from `main`, so
  tests and any other app construction hit a nil cache. It is now part of
  `newApp`.

## Remaining odd behaviour and design questions

### Critical / must decide before the DM frontend

1. **WebSocket authentication uses the token in the query string.**
   `SignedUserWS` accepts `?token=` for the two message WebSocket routes
   because browsers cannot set an `Authorization` header on a WebSocket
   handshake. This works, but the 30-day JWT can appear in proxy logs and
   browser history. A short-lived ticket endpoint is still the better
   long-term design.

2. **The cipher-key columns are now defined by the product.**
   `cipher_key` is the shared secret encrypted for the recipient; the
   recipient unpacks it with their private key. `encrypted_shared_secret` is
   the same shared secret encrypted with the sender's password. The code
   stores strings; the frontend must implement the envelopes.

3. **Password changes need a client-side key step.**
   `POST /users/password-change` only changes the bcrypt hash. On a normal
   password change the client must re-encrypt the private key and every
   `encrypted_shared_secret` with the new password. If the keypair changes
   (different public key), the server now deletes the user's cipher keys and
   direct messages. A superadmin reset must warn that this will happen.

4. **New users have no keys.**
   `InsertUser` does not write `public_key` or `encrypted_private_key`. The
   first-login provisioning flow is required. `PUT /users/key-info` now
   rejects empty values, but it still cannot create keys by itself.

5. **Key verification is out of scope.**
   The product decided that fingerprint verification is not needed for this
   version. The server can still substitute public keys; this is accepted.

### Message and conversation behaviour

6. **Pagination now returns the newest page first and loads older messages
   on scroll.**
   `GetMessagesFromDirectMessage` and `GetMessagesFromChannel` use
   `ORDER BY created_at DESC, id DESC` with `LIMIT/OFFSET`. The frontend
   reverses each page, prepends older pages when the list is scrolled to the
   top, preserves the scroll position, and stops requesting after a page with
   fewer than 18 messages.

7. **`NewMessage.NewCipherKey` was removed.**
   The field existed in the request model, but `NewMessage` never read it.
   Conversation keys are created with `POST /messages/cipherkey/new` before
   the first message.

8. **`DeleteDirectMessages` is used for a keypair change.**
   `PUT /users/key-info` calls it (and `DeleteCipherKeys`) when the public key
   changes. It is not used for a normal password change, which keeps the same
   keypair and re-encrypts the shared secrets.

9. **`DeleteMessageFile` now deletes the physical file.**
   The controller fetches the file URL first, deletes the row, then removes
   the upload. A cleanup failure is logged but does not fail the request.

10. **`NewMessage` returns only `"done"` and the id.**
    This is intentional: the client is connected to the direct-message or
    channel WebSocket and receives the full message there. The HTTP response
    is only an acknowledgement.

11. **Direct messages can only be deleted by the sender.**
    The recipient cannot remove their copy. This may be intentional, but it
    is worth confirming.

12. **Unread counts are out of scope.**
    The conversation list shows the last message only. The product decided
    that unread state is not needed for v1.

13. **`GetAllCipherKeysByID` returns both directions.**
    The client must filter `from_id == me` when choosing a key to send. This
    is easy to get wrong; a `direction` field or separate endpoints would be
    clearer.

14. **Cipher keys have no version or timestamp.**
    This is acceptable for v1 because a keypair change deletes the old keys
    and messages. If key rotation without deleting history is needed later,
    add `version`, `created_at`, and a `cipher_key_id` on messages.

15. **`UpdateVariousCipherKeys` is for a normal password change.**
    It re-encrypts `encrypted_shared_secret` for rows where the user is
    `from_id` with the new password. Rows where the user is `towards_id` hold
    the other person's password-encrypted secret and must not be touched. It
    cannot rotate `cipher_key`; that is the keypair-change path, which deletes
    the old conversations.

16. **Duplicate cipher keys return a database error.**
    `POST /messages/cipherkey/new` has no upsert or conflict handling. A
    retry or a second tab produces a 500.

### Channels and WebSockets

17. **Channel messages are broadcast to every connected user.**
    `ChannelsMessage` subscribes to one global stream, so every channel
    message is sent to every socket. Channels are public, but this wastes
    bandwidth. A per-channel subscription or a channel id filter is better.

18. **Direct-message stream creation has a race.**
    Two simultaneous connections for the same user can both create a stream;
    one overwrites the other and the first connection stops receiving. A
    `GetOrCreate` operation on `safe.Map` or a mutex around the pair
    `(stream, counter)` would fix it.

19. **The stream buffer is one message.**
    `safe.Stream` drops the oldest frame when a viewer is slow. A slow client
    can lose messages. For chat, consider a larger buffer or a per-client
    queue with a disconnect policy.

20. **No WebSocket ping/pong or read deadline.**
    Dead connections may stay registered until the TCP stack notices. Add
    ping/pong and a read deadline.

21. **`context.TODO()` is used for websocket lifetimes.**
    There is no timeout or cancellation other than the connection itself.

### Uploads and storage

22. **`MaxUploadBytes` is unused.**
    Fiber's default body limit is 4 MiB, while `MaxFileSize` is 20 MiB and
    `MaxFiles` is 4. A 20 MiB upload is rejected by the framework before the
    storage service sees it. Set an explicit `BodyLimit` or use per-route
    limits, and add concurrency limits if the limit is raised.

23. **`Save` still accepts `video/webm` for profile images.**
    `SaveImage` and `Save` use the same `allowedType` path. If profiles should
    be images only, split the allowed sets.

24. **`messages_files.file_url` was `VARCHAR(255)`.**
    The new nested URL plus a long original filename can exceed the declared
    length. `db/init.sql` now uses `TEXT`; existing databases keep SQLite's
    dynamic typing.

25. **Attachments and their metadata are not encrypted.**
    The storage service sniffs the content and returns `SavedFile.Type`, which
    is reliable while attachments are plaintext. The original filename is also
    preserved on disk, so the server learns it. When attachment encryption is
    implemented, the server will see opaque bytes; the client must send the
    type and filename in the encrypted metadata, and the server must stop
    sniffing them.

26. **The storage layout is implemented, but old rows are not rewritten.**
    Existing flat `/uploads/<filename>` URLs keep working because
    `DeleteURLs` accepts both layouts. No migration is needed for the files
    themselves.

### Smaller correctness notes

27. **`messages` has no `updated_at`.**
    `PUT /messages/modify-message` changes `content` but the edit time is not
    recorded.

28. **`messages` has no check constraint for exactly one destination.**
    The controller now enforces it, but a direct SQL insert can create a row
    with both `towards_id` and `to_channel`, or neither.

29. **`messages.content` has no database size limit.**
    The validator now enforces 10,000 characters in the controller, but the
    schema does not.

30. **`messages_files.file_url` is `VARCHAR(255)`.**
    A nested UUID folder plus a long original filename can exceed it. Use
    `TEXT`.

31. **`GetIndividualMessage` has no authorization check.**
    It is only used internally by `DeleteMessage` today, but it should not be
    exposed directly without an ownership check.

32. **`GetChannelMessages` does not check that the channel exists.**
    It returns an empty list for an unknown id. That is acceptable, but the
    frontend cannot distinguish "empty channel" from "wrong id".

33. **`AllowedUsername` now rejects names that were previously accepted
    through substring matching.**
    Existing rows with spaces or other invalid characters may fail when
    edited. A one-time audit or a looser migration rule may be needed.

34. **`migration.sql` is now redundant.**
    `ApplyMigrations` performs the idempotent column checks. The embedded
    `MigrationSQL` is still present and `db/migration.sql` still contains
    plain `ALTER TABLE` statements that fail if run twice. Keep it only as
    documentation or remove it.

35. **`db/init.sql` declares `dm_cipher_keys.ID` in uppercase.**
    Queries now alias the column, but lower-case `id` would be less
    surprising and consistent with the other tables.

36. **`NewCipherKey` does not verify the recipient exists before inserting.**
    The foreign key catches it, but the client gets a generic database error
    instead of a clear 400.

37. **`NewCipherKey` publishes to both users even if the sender has multiple
    tabs.**
    That is fine, but the event does not include a timestamp or version, so
    ordering across reconnects is ambiguous.

38. **`GetAllCipherKeysByID` has no pagination.**
    A long-lived account accumulates one row per conversation direction. It
    is probably small, but it is unbounded.

39. **A keypair change deletes the message rows but not the physical files.**
    `DeleteDirectMessages` removes `messages` and cascades to
    `messages_files`, but the uploads stay on disk. If the cleanup must be
    complete, fetch the file URLs before deleting and call `DeleteURLs`.

40. **The keypair-change cleanup is not atomic with the key update.**
    `PutKeyInfo` deletes the cipher keys and direct messages before updating
    the keys. If the key update then fails, the conversations are already
    gone. A transaction across both repositories would be safer.
