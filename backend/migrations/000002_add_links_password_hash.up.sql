-- Argon2id PHC-encoded hash; NULL means the link is not password-protected.
ALTER TABLE links ADD COLUMN IF NOT EXISTS password_hash TEXT NULL;
