-- Migrations for databases created before these columns existed.
--
-- SQLite does not support ALTER TABLE ... ADD COLUMN IF NOT EXISTS, so the
-- migration runner skips these statements when the column already exists.

ALTER TABLE users ADD COLUMN public_key TEXT;
ALTER TABLE users ADD COLUMN encrypted_private_key TEXT;