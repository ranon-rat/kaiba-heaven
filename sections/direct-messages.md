# Direct messages (end-to-end encrypted) — implementation plan

Status: draft. This plan covers the work needed after the current backend
foundation (`messages`, `dm_cipher_keys`, `users.public_key`,
`users.encrypted_private_key`, and the `/messages` routes). Channels stay
public and unencrypted; direct messages are the encrypted path.

## 1. Goals and non-goals

Goals:

- The server stores only ciphertext for direct messages and their attachments.
- A user can talk to another user from any device by unlocking the same
  encrypted private key with their password.
- A conversation key is created once and reused for the conversation direction.
- The UI can show a conversation list, decrypt messages, and send text and
  files.
- Password changes do not silently destroy the ability to read old messages.

Non-goals for the first version:

- Forward secrecy / double ratchet. The first version uses long-term ECC keys
  and per-conversation symmetric keys.
- Group encrypted chats. Channels remain public.
- Server-side search over encrypted content.
- Key escrow. If a user loses their password and the private key cannot be
  recovered, old messages stay unreadable.

## 2. Current state

Already present:

- `users.public_key` and `users.encrypted_private_key`.
- `dm_cipher_keys(from_id, towards_id, cipher_key, encrypted_shared_secret)`.
- `messages` and `messages_files`.
- `POST /messages/new-message`, `PUT /messages/modify-message`,
  `DELETE /messages/delete-message`.
- `GET /messages/dms`, `GET /messages/channels`, `GET /messages/talked-to`.
- `GET /messages/cipherkeys/get-all`, `POST /messages/cipherkey/new`,
  `PUT /messages/cipherkeys/update`.
- `GET /messages/dms-ws` and `GET /messages/channels-ws`.
- `PUT /users/key-info` (registered during this review).
- Login returns `key_info` with the encrypted private key.

Frontend status (first version):

- `/dms/index.html` and `/channels/index.html` exist and are linked from the
  sidebar.
- `frontend/lib/crypto/` implements hybrid X25519 + ML-KEM-768 (legacy P-256 still accepted), PBKDF2-SHA256, AES-GCM,
  private-key envelopes, conversation secrets and message envelopes.
- Login provisions keys when they are missing and unlocks them when they
  exist. The unlocked key material stays in memory. The DM password protects outgoing shared secrets and the local private-key copy in `localStorage`; the server private-key backup stays protected with the login password; login, logout, and session expiry clear that copy.
- DMs use `{content, entropy}` JSON encrypted with AES-GCM and the
  conversation shared secret.
- Channels use plaintext messages.
- Both pages use the WebSocket streams with `SignedUserWS` and a query token.
- Both pages load older messages when the user scrolls to the top. The feed
  stops requesting once a page returns fewer than 18 messages and preserves
  the scroll position while prepending.

Missing:

- Attachment encryption.
- A short-lived WebSocket ticket instead of the session JWT in the query.
- Client-side re-encryption of the private key and shared secrets on a normal
  password change.
- A UI to verify or rotate keys.

## 3. Threat model

Protect against:

- Database leak: message content, attachments, and private keys must be
  useless without the user password.
- Honest-but-curious server: the server must not be able to read DMs.
- Network attacker without TLS: mitigate with HTTPS; the server should not
  accept plaintext production traffic.
- XSS / token theft: the token already lives in `localStorage`; a successful
  XSS can read messages while the user is unlocked. CSP and output escaping
  are part of the plan.

Not protected against in v1:

- Metadata: the server still learns who talks to whom, when, and message
  sizes.
- A compromised unlocked device.
- A malicious server that swaps public keys. Key verification is explicitly
  out of scope for this version.

## 4. Key management

### 4.1 Algorithm choice

Recommended:

- ECDH with X25519 for the shared secret.
- HKDF-SHA-256 to derive wrapping keys.
- AES-256-GCM for message and attachment encryption.
- Argon2id (or PBKDF2-HMAC-SHA-256 if a browser-compatible Argon2 library is
  not available) to derive the password key that protects the private key.

Keep the algorithm and parameters in a versioned envelope so they can change
later.

### 4.2 Private key envelope

`users.encrypted_private_key` stores a JSON envelope, not a raw blob:

```json
{
  "v": 1,
  "kdf": "argon2id",
  "kdf_params": {"m": 65536, "t": 3, "p": 1, "salt": "base64"},
  "cipher": "aes-256-gcm",
  "nonce": "base64",
  "ciphertext": "base64"
}
```

The client decrypts this envelope with the password after login. The private
key stays in memory only; it is never written to `localStorage`.

### 4.3 Provisioning

- On the first successful login, if `public_key` or
  `encrypted_private_key` is empty, the client generates an X25519 keypair,
  encrypts the private key with the password, and calls
  `PUT /users/key-info`.
- `PUT /users/key-info` must require both fields and reject empty values.
- Existing users without keys get the same first-login provisioning flow.
- The server never generates or sees the private key.

### 4.4 Password changes

Normal password change (same keypair):

- The client decrypts the private key with the old password and re-encrypts
  the same private key with the new password.
- The client decrypts every `encrypted_shared_secret` where it is the
  `from_id` with the old password, re-encrypts it with the new password, and
  calls `PUT /messages/cipherkeys/update`. This is exactly what
  `UpdateVariousCipherKeys` is for. Rows where the user is `towards_id` belong
  to the other person's password and must not be touched.
- The client uploads the re-encrypted private key with
  `PUT /users/key-info`.
- Messages and conversation keys stay valid because the public key did not
  change.

Keypair change (new private key, different public key):

- The old shared secrets were encrypted for the old public key and cannot be
  recovered. The server detects the public-key change in `PUT /users/key-info`
  and deletes the user's cipher keys and direct messages.
- This is the path used after a superadmin password reset, or when the client
  deliberately regenerates its keys.
- The UI must warn that this deletes the encrypted conversation history.

`DeleteDirectMessages` and `DeleteCipherKeys` are the cleanup operations for
the keypair-change path. They are not used for a normal password change.

## 5. Conversation keys

For a row `(from_id = A, towards_id = B)`:

- `S` is a random 32-byte shared secret generated by A. It is the symmetric
  key used for messages from A to B.
- `cipher_key` is `S` encrypted for B. B receives this value and unpacks it
  with their private key to obtain `S`.
- `encrypted_shared_secret` is the same `S` encrypted with A's password on
  the frontend. A uses it to recover `S` on another device after unlocking
  the private key with the password.

Each direction has its own row and its own shared secret:

- A -> B: row `(A, B)`, `S1`.
- B -> A: row `(B, A)`, `S2`.

This matches the existing `UNIQUE(from_id, towards_id)` constraint.

`cipher_key` can be implemented as ECIES with B's public key, or as AES-GCM
with a key derived from X25519(A private, B public). The important contract is
that only B can recover `S` from `cipher_key`, and only A can recover `S`
from `encrypted_shared_secret` with the password.

### 5.1 Key rotation

There is no versioned key rotation in v1:

- Normal password change keeps the same keypair and re-encrypts
  `encrypted_shared_secret` with the new password.
- A new keypair (different public key) invalidates every shared secret, so
  the server deletes the user's cipher keys and direct messages.
- If key rotation without deleting history is needed later, add `version`,
  `created_at`, `updated_at`, and a `cipher_key_id` on messages.

## 6. Message format

Direct message `content` is a versioned JSON envelope:

```json
{
  "v": 1,
  "alg": "aes-256-gcm",
  "kid": 42,
  "iv": "base64",
  "ct": "base64"
}
```

- `kid` is the `dm_cipher_keys.id` whose shared secret `S` encrypted this
  message.
- `iv` is a fresh random 12-byte nonce for every message.
- `ct` is the ciphertext of the UTF-8 message body, encrypted with `S`.
- Use associated data that binds the message to its context, for example
  `from_id|towards_id|v`. If the server assigns the message id after insert,
  do not use the id as AAD unless the client sends a `client_id` first.
- Reject malformed envelopes, oversized ciphertext, and reused nonces on the
  client.

Channel messages remain plaintext in `messages.content`.

## 7. Attachment encryption

Current state: attachments are stored unencrypted, so the storage service can
sniff the content and return a reliable `SavedFile.Type` (image, video,
document, text). Once attachment encryption is implemented, the server sees
opaque bytes; the client must send the type in the encrypted metadata and the
server must stop sniffing it.

- Encrypt the file bytes with the conversation shared secret `S` (or a
  random per-file key wrapped with `S`).
- Store the ciphertext as the uploaded file. The server must not be able to
  read it.
- Encrypt the original filename, MIME type, and size inside the message
  envelope or in a separate encrypted metadata blob. The storage filename can
  be opaque.
- The message row references the stored file URL; the client downloads the
  ciphertext and decrypts it locally.
- Enforce a maximum plaintext size and a maximum ciphertext size.
- Do not trust the client-provided MIME type for serving; the server serves
  opaque bytes with `application/octet-stream`.

## 8. Storage layout for images and attachments

Proposal from the product side: keep the original filename but store it under
a UUID v7 folder:

```text
/uploads/<uuidv7-folder>/<filename>
```

The storage service now uses this layout. `messages_files.file_url` and
`channels.channel_image_url` are `TEXT` in the current schema. The remaining
work is metadata encryption.

Implemented details:

- Use one folder per uploaded file, not one folder per batch. Two files named
  `photo.png` in the same batch must not collide.
- Sanitize the original filename:
  - take `filepath.Base`,
  - remove control characters and path separators,
  - reject `.` and `..`,
  - limit the stem length.
- Images, videos and audio use the extension detected from the contents so
  they are served correctly. Text and document uploads keep the original
  extension (`.go`, `.rs`, `.py`, `.html`, `.css`, `.md`, `.pdf`, ...).
- `SaveAttachments` returns `SavedFile{URL, Type}`. `Type` is the detected
  `filetypes.FileType` (image, video, document, text), so message code does
  not parse the URL extension.
- URL-escape the filename in the returned URL.
- `DeleteURLs` must accept both layouts:
  - legacy `/uploads/<filename>`,
  - new `/uploads/<uuid>/<filename>`.
- Reject absolute URLs, hosts, `..`, encoded traversal, extra path segments,
  and folders that are not valid UUIDs.
- Remove the empty folder after deleting the last file.
- `messages_files.file_url` and `channels.channel_image_url` are `TEXT` so
  long nested URLs fit.
- Keep old flat URLs working; do not rewrite existing rows.
- If the filename itself is sensitive, encrypt it in the message metadata and
  use an opaque storage name. Preserving the filename leaks metadata to the
  server and to anyone with the URL.

This layout is independent from encryption, but it is the right time to
decide it because attachments will use the same storage service.

## 9. Sending flow

1. The client unlocks the private key after login.
2. The client loads conversation keys with
   `GET /messages/cipherkeys/get-all`.
3. If there is no row for `(me, other)`, the client creates one with
   `POST /messages/cipherkey/new`.
4. The client encrypts the message and optional attachments.
5. The client calls `POST /messages/new-message` with `towards_id`,
   `content` (envelope), and files.
6. The server validates, stores, and publishes a `DirectMessageEvent` over
   the recipient's WebSocket and the sender's other connections.
7. If the recipient is offline, the server creates a notification. The
   recipient fetches the ciphertext and keys on the next login.

## 10. Receiving and synchronization

- `GET /messages/dms?towards_id=...&page=...` returns ciphertext. The client
  decrypts each message with the matching `kid`.
- Message rows include `files_urls`, `files_ids` and `files_types` so the
  client can render images/videos inline and offer documents/text as
  downloads without guessing from the extension.
- `GET /messages/talked-to` returns the conversation list. The last message
  is ciphertext; the client decrypts it for the preview.
- `GET /messages/cipherkeys/get-all` returns all rows where the user is either
  side. The client filters by `from_id == me` when sending.
- WebSocket events carry the same ciphertext envelope; the client decrypts on
  arrival.
- Add a `client_id` (UUID) to messages for idempotency and optimistic UI.
- Unread counts are out of scope for v1.

## 11. WebSocket authentication

Browsers cannot set custom headers on `new WebSocket(...)`. The first
frontend version uses `middlewares.SignedUserWS()`, which accepts the token in
the query string for `/messages/dms-ws` and `/messages/channels-ws`.

This works, but the 30-day JWT can appear in proxy logs and browser history.
The recommended next step is a short-lived one-time ticket:

1. `POST /messages/ws-ticket` returns a random ticket stored in the cache for
   a few seconds.
2. The WebSocket URL includes the ticket instead of the session JWT.
3. The ticket is consumed on the handshake.

A cookie-based session is the cleanest long-term option but changes the auth
model.

## 12. API changes

Keep the existing routes and add:

- `PUT /users/key-info` (already registered) with validation that both keys
  are present. If the public key changes, it deletes the user's cipher keys
  and direct messages.
- `GET /users/key-info` if the client needs to refresh keys without logging
  in again.
- `POST /messages/ws-ticket` for WebSocket authentication.
- `GET /messages/dms` with a cursor or explicit page size. The current
  `page`/`LimitElements` pagination is enough for v1.
- `POST /messages/new-message` returns an acknowledgement (`id` is useful for
  optimistic UI). The full message is delivered through the WebSocket stream.
- `DELETE /messages/delete-file-upload` deletes the physical file and the
  row.

## 13. Database changes

- `dm_cipher_keys`: document the meaning of `cipher_key` and
  `encrypted_shared_secret`; add `created_at` if ordering is needed. No
  version column in v1 because a keypair change deletes the old keys.
- `messages`: add `client_id TEXT UNIQUE` and `cipher_key_id INTEGER` so the
  client knows which shared secret to use. Add `updated_at` if edits are
  shown.
- `messages_files`: `file_url` is already `TEXT` in the current schema; add
  `file_name`, `file_size`, `mime_type`, and encryption metadata if they are
  not embedded in the message envelope.
- Add indexes:
  - `messages(from_id, towards_id, created_at)`
  - `messages(to_channel, created_at)`
  - `messages_files(message_id)`
  - `dm_cipher_keys(towards_id)`
- Add migrations through `src/db/migrations.go`; keep the schema idempotent.

## 14. Frontend plan

New modules:

- `frontend/lib/crypto/keys.ts`: keypair generation, private-key envelope,
  password KDF.
- `frontend/lib/crypto/conversation.ts`: X25519, HKDF, conversation key
  creation and recovery.
- `frontend/lib/crypto/message.ts`: AES-GCM envelope encode/decode.
- `frontend/lib/crypto/attachments.ts`: file encryption/decryption.
- `frontend/lib/api/messages.ts`: typed API calls.
- `frontend/pages/dms.ts`: conversation list and chat view.
- `frontend/lib/ws.ts`: authenticated WebSocket with reconnect.

Flow:

- After login, unlock the private key. If the user has no keys, provision
  them first.
- Keep the unlocked private key in memory only.
- On opening a conversation, load keys and messages, decrypt, render.
- On send, encrypt, upload, and show an optimistic bubble.
- On WebSocket event, decrypt and append.
- On a normal password change, re-encrypt the private key and every
  `encrypted_shared_secret`, then upload both. If the client generates a new
  keypair, warn that the server will delete the user's cipher keys and direct
  messages.
- Show a clear "cannot decrypt" state when a key is missing or the envelope
  is malformed.

## 15. Testing plan

- Unit tests for the private-key envelope, KDF parameters, X25519, HKDF, and
  AES-GCM round trips.
- Unit tests for filename sanitization and `DeleteURLs` traversal rejection.
- Database tests for messages, files, cipher keys, and `GetTalkedTo`.
- Integration tests for:
  - user A sends to B and B decrypts,
  - B replies with a separate key,
  - offline recipient gets a notification and fetches later,
  - a user cannot read another user's conversation,
  - a user cannot delete another user's message,
  - a malformed envelope is rejected,
  - a missing key produces a controlled error,
  - a normal password change keeps the conversation keys,
  - a keypair change deletes the cipher keys and direct messages.
- WebSocket tests with the ticket flow.
- Migration tests from a database without the key columns.

## 16. Rollout phases

1. Backend correctness: schema, queries, routes, authorization, tests.
2. Key provisioning: `/users/key-info`, login unlock, password-change
   rotation.
3. Text DMs: conversation keys, encryption, send/receive, WebSocket auth.
4. Attachments: encrypted files, storage layout, deletion.
5. Frontend: conversation list, chat view, notifications, error states.
6. Hardening: replay protection, rate limits, metadata review, optional
   ratchet.

## 17. Open decisions

- X25519 vs P-256.
- Argon2id vs PBKDF2 in the browser.
- How to handle superadmin password resets without destroying old messages.
- Whether to encrypt attachment filenames and metadata.
- WebSocket auth: ticket vs cookie vs subprotocol.
- Whether v1 needs forward secrecy.
