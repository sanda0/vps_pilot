-- Bumped when an admin resets a user's password. Session tokens carry the
-- version they were issued with, so a reset signs the user out everywhere.
ALTER TABLE users ADD COLUMN session_version INTEGER NOT NULL DEFAULT 0;
