-- Migration 014: Make non-name person fields optional (SQLite)

CREATE UNIQUE INDEX IF NOT EXISTS idx_persons_email_unique ON persons(email) WHERE email IS NOT NULL AND email != '';
