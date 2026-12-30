-- +goose Up
ALTER TABLE users ADD COLUMN username TEXT NOT NULL DEFAULT '';

-- +goose StatementBegin
CREATE TRIGGER users_username_is_set_once BEFORE UPDATE OF username ON users
WHEN old.username <> '' AND new.username <> old.username
BEGIN
    SELECT RAISE(ABORT, 'username is set');
END;
-- +goose StatementEnd
