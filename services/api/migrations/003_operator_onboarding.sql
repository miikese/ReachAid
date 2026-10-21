-- Temporary operator credentials cannot access privileged operations until replaced.
ALTER TABLE users ADD COLUMN password_change_required boolean NOT NULL DEFAULT false;
