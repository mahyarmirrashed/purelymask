-- +goose Up
ALTER TABLE users ADD COLUMN state TEXT NOT NULL DEFAULT 'enabled' CHECK (state IN ('enabled', 'disabled'));

-- +goose StatementBegin
CREATE TRIGGER users_admin_is_enabled BEFORE UPDATE OF state ON users
WHEN old.role = 'admin' AND new.state <> 'enabled'
BEGIN
    SELECT RAISE(ABORT, 'admin is enabled');
END;
-- +goose StatementEnd
