-- Roles for multiple users. New rows default to the least privilege; every
-- user that exists before this migration was created as the superuser, so
-- they all become admins.
ALTER TABLE users ADD COLUMN role TEXT NOT NULL DEFAULT 'viewer'
  CHECK (role IN ('admin', 'operator', 'viewer'));
UPDATE users SET role = 'admin';
